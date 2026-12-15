package ruleix

import (
	"math/bits"
	"slices"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
)

// Strategy controls are private. The bitmap is always available for Local,
// enumeration, cardinality, exclusions and large whole-set intersections.
type intersectionMode uint8

const (
	intersectionCurrent intersectionMode = iota
	intersectionArray
	intersectionContains
	intersectionAnd
	intersectionDense
	intersectionBits
	intersectionAuto
)
const defaultIntersection = intersectionAuto

// After insertion, a bitmap posting has no short array. Use those fields
// for a read-only projection without widening the common singleton. The
// first word records the number of following uint32s. size remains zero.
func (s *equalitySet) projection() []uint32 {
	return unsafe.Slice(s.data, int(*s.data)+1)[1:]
}

func (s *equalitySet) denseHit(id uint32) bool {
	word := id >> 5
	return word < *s.data && s.projection()[word]&(1<<(id&31)) != 0
}

func (s *equalitySet) project(mode intersectionMode, n int) {
	s.capacity = uint8(mode)
	switch mode {
	case intersectionArray, intersectionAdaptiveArray:
		data := make([]uint32, int(s.cardinality())+1)
		data[0] = uint32(len(data) - 1)
		batchPostingIDs(s, data[1:1])
		s.data = &data[0]
	case intersectionBits, intersectionDense, intersectionAdaptiveDense:
		data := make([]uint32, (n+31)/32+1)
		data[0] = uint32(len(data) - 1)
		s.bits.Iterate(func(id uint32) bool { data[1+id/32] |= 1 << (id & 31); return true })
		s.data = &data[0]
	}
}

// A full posting can be compressed before preparing copy-on-write.
// Only use half the measured saving, leaving room for allocator rounding.
// A bounded sample controls planning time on high-cardinality columns.
func intersectionBudget[T any](r *allRule[T], n int) int {
	budget := 0
	for _, child := range r.children {
		src, ok := child.(groupSource)
		if !ok {
			continue
		}
		sets := src.groupSets()
		for i := range sets[:min(16, len(sets))] {
			s := &sets[i]
			if s.bits == nil || s.cardinality() != uint64(n) {
				continue
			}
			before := s.bits.GetSizeInBytes()
			s.bits.RunOptimize()
			after := s.bits.GetSizeInBytes()
			if before > after+128 {
				budget += int((before - after - 128) / 2)
			}
			if budget >= n {
				return budget
			}
		}
	}
	return budget
}

const (
	projectionLimit = 64 << 20
	denseDivisor    = 16
	arrayCutover    = 128
)

type intersectionPlan struct {
	n, budget int
	mode      intersectionMode
	// Interned bitmaps can share their projection. Collisions cost a rebuild,
	// never a wrong match, since identity is checked before reuse.
	recent [64]*equalitySet
}

func (r *allRule[T]) prepareIntersections(n int, mode intersectionMode) bool {
	if mode == intersectionCurrent || n == 0 {
		return false
	}
	plan := intersectionPlan{n: n, mode: mode, budget: projectionLimit}
	if mode == intersectionAuto {
		if n < 128 {
			return false
		}
		plan.budget = min(projectionLimit, intersectionBudget(r, n))
		if plan.budget == 0 {
			return false
		}
	}
	// Spend the budget on high-density sets before optional sorted copies.
	// No particular field, anchor or operand order is assumed.
	passes := 1
	if mode == intersectionAuto {
		passes = 2
	}
	for pass := range passes {
		for _, child := range r.children {
			if src, ok := child.(groupSource); ok {
				plan.prepareSets(src.groupSets(), pass)
			}
		}
	}
	return mode == intersectionAuto
}

// Skip only an exact identity. Roaring array AND run otherwise constructs
// a new array even if the run covers the entire internal ID space.
func (p *bitmapPool) isFullPosting(posting *roaring.Bitmap) bool {
	return p.fullPostingSize != 0 && posting.GetCardinality() == uint64(p.fullPostingSize)
}

func (p *intersectionPlan) prepareSets(sets []equalitySet, pass int) {
	for i := range sets {
		s := &sets[i]
		if s.bits == nil {
			continue
		}
		if p.mode == intersectionAuto && (s.cardinality() >= uint64((p.n+denseDivisor-1)/denseDivisor)) != (pass == 0) {
			continue
		}
		slot := &p.recent[uint32(s.source)%uint32(len(p.recent))]
		if other := *slot; other != nil && other.bits == s.bits {
			s.capacity, s.data = other.capacity, other.data
			continue
		}
		p.budget = s.prepareProjection(p.mode, p.n, p.budget)
		if s.data != nil {
			*slot = s
		}
	}
}

func (s *equalitySet) prepareProjection(mode intersectionMode, n, budget int) int {
	count := s.cardinality()
	if mode == intersectionAuto {
		switch {
		case count == uint64(n):
			mode = intersectionFull
		case count >= uint64((n+denseDivisor-1)/denseDivisor):
			mode = intersectionAdaptiveDense
		case count <= arrayCutover:
			mode = intersectionAdaptiveArray
		default:
			return budget
		}
	}
	cost := 0
	switch mode {
	case intersectionArray, intersectionAdaptiveArray:
		if count >= uint64(budget/4) {
			return budget
		}
		cost = (int(count) + 1) * 4
	case intersectionDense, intersectionBits, intersectionAdaptiveDense:
		cost = 4 * ((n+31)/32 + 1)
	}
	if cost > budget {
		return budget
	}
	s.project(mode, n)
	return budget - cost
}

const (
	intersectionFull intersectionMode = intersectionAuto + 1 + iota
	intersectionAdaptiveDense
	intersectionAdaptiveArray
)

// Every bit indexes the sorted candidate slice, not a global ID.
// The caller has already accounted for any wildcard matches.
func (s *equalitySet) intersectSlots(ids []uint32, active uint64) uint64 {
	if active == 0 {
		return 0
	}
	if s.bits == nil {
		if s.data != nil && preferMerge(defaultIntersection, len(ids), active) {
			return mergeSlots(ids, active, s.smallIDs())
		}
		return probeSlots(s, ids, active)
	}
	switch intersectionMode(s.capacity) {
	case intersectionFull:
		return active
	case intersectionArray:
		return mergeSlots(ids, active, s.projection())
	case intersectionAnd:
		return roaringSlots(ids, active, s.bits)
	case intersectionBits:
		return denseSlots(ids, active, s.projection())
	case intersectionAdaptiveArray:
		if bits.OnesCount64(active)*16 >= int(*s.data) {
			return mergeSlots(ids, active, s.projection())
		}
	case intersectionAdaptiveDense:
		if contiguousSlots(ids, active) {
			return denseWindow(ids[0], active, s.projection())
		}
		fallthrough
	case intersectionDense:
		return denseProbes(ids, active, s.projection())
	}
	return probeSlots(s, ids, active)
}

func preferMerge(mode intersectionMode, n int, active uint64) bool {
	return mode == intersectionArray || mode == intersectionAuto && n >= 4 && bits.OnesCount64(active) >= 4
}

func probeSlots(s *equalitySet, ids []uint32, active uint64) uint64 {
	result := active
	for active != 0 {
		i := bits.TrailingZeros64(active)
		active &= active - 1
		if !s.contains(ids[i]) {
			result &^= 1 << i
		}
	}
	return result
}

func denseProbes(ids []uint32, active uint64, words []uint32) uint64 {
	result := active
	for active != 0 {
		i := bits.TrailingZeros64(active)
		active &= active - 1
		id := ids[i]
		if words[id/32]&(1<<(id&31)) == 0 {
			result &^= 1 << i
		}
	}
	return result
}

func mergeSlots(ids []uint32, active uint64, sorted []uint32) uint64 {
	var result uint64
	if len(sorted) > 256 {
		return seekSlots(ids, active, sorted)
	}
	for active != 0 && len(sorted) > 0 {
		i := bits.TrailingZeros64(active)
		id := ids[i]
		active &= active - 1
		for len(sorted) > 0 && sorted[0] < id {
			sorted = sorted[1:]
		}
		if len(sorted) > 0 && sorted[0] == id {
			result |= 1 << i
		}
	}
	return result
}

func roaringSlots(ids []uint32, active uint64, posting *roaring.Bitmap) uint64 {
	var scratch roaring.Bitmap
	if active == batchAllBits(min(len(ids), 64)) {
		scratch.AddMany(ids[:min(len(ids), 64)])
	} else {
		for left := active; left != 0; left &= left - 1 {
			scratch.Add(ids[bits.TrailingZeros64(left)])
		}
	}
	scratch.And(posting)
	var matches [64]uint32
	n := 0
	scratch.Iterate(func(id uint32) bool { matches[n] = id; n++; return true })
	return mergeSlots(ids, active, matches[:n])
}

func contiguousSlots(ids []uint32, active uint64) bool {
	last := bits.Len64(active) - 1
	return last >= 7 && ids[last]-ids[0] == uint32(last)
}

// A contiguous candidate run is a bit window, possibly straddling
// three words. For scattered IDs gather one word at a time and restore
// the matching bits to their original slot positions.
func denseSlots(ids []uint32, active uint64, words []uint32) uint64 {
	if contiguousSlots(ids, active) {
		return denseWindow(ids[0], active, words)
	}
	var result uint64
	for active != 0 {
		word := ids[bits.TrailingZeros64(active)] / 32
		var gathered uint32
		var slots uint64
		for active != 0 {
			i := bits.TrailingZeros64(active)
			id := ids[i]
			if id/32 != word {
				break
			}
			gathered |= 1 << (id & 31)
			slots |= 1 << i
			active &= active - 1
		}
		hit := gathered & words[word]
		if hit == gathered {
			result |= slots
			continue
		}
		for ; hit != 0 && slots != 0; slots &= slots - 1 {
			i := bits.TrailingZeros64(slots)
			if hit&(1<<(ids[i]&31)) != 0 {
				result |= 1 << i
			}
		}
	}
	return result
}

func denseWindow(id uint32, active uint64, words []uint32) uint64 {
	base, shift := id/32, id&31
	window := uint64(words[base]) >> shift
	if int(base)+1 < len(words) {
		window |= uint64(words[base+1]) << (32 - shift)
	}
	if shift != 0 && int(base)+2 < len(words) {
		window |= uint64(words[base+2]) << (64 - shift)
	}
	return active & window
}

// Both immutable postings are already bitmaps for a wide prefix. Intersect
// once for the group, then translate increasing IDs into candidate slots.
func intersectPrefix(anchor, other *equalitySet, ids []uint32, out []uint64) bool {
	if other == nil || other.bits == nil || anchor.bits == nil || intersectionMode(other.capacity) != intersectionAnd {
		return false
	}
	clear(out)
	pos := 0
	roaring.And(anchor.bits, other.bits).Iterate(func(id uint32) bool {
		for ids[pos] < id {
			pos++
		}
		out[pos/64] |= 1 << (pos & 63)
		return true
	})
	return true
}

// A wide scatter can skip thousands of right-hand IDs per candidate.
// Seek only when the next small run cannot contain the left ID.
func seekSlots(ids []uint32, active uint64, sorted []uint32) uint64 {
	var result uint64
	for active != 0 && len(sorted) > 0 {
		i := bits.TrailingZeros64(active)
		active &= active - 1
		id := ids[i]
		if len(sorted) > 16 && sorted[15] < id {
			j, _ := slices.BinarySearch(sorted[16:], id)
			sorted = sorted[16+j:]
		} else {
			for len(sorted) > 0 && sorted[0] < id {
				sorted = sorted[1:]
			}
		}
		if len(sorted) > 0 && sorted[0] == id {
			result |= 1 << i
		}
	}
	return result
}
