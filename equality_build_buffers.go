package ruleix

import (
	"slices"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
)

// equalityBuildBuffers belongs to one Build and is never published in an Index.
// Only replaced arrays enter these bounded bins; surviving postings retain ownership.
// A 32-entry limit captures most row-order reuse without a persistent pool or locks.
const equalityBufferAdmission = 1024

// Allocate the slab only for substantial replacement traffic or prefix tracking.
// Small/singleton builds keep just the lightweight workspace without a pointer slab.
type equalityBuildBuffers struct {
	bins       *equalityBins
	sampleRows int
	counts     [5]uint8
	large      bool
	released   uint16
}

type equalityBins struct {
	small    [5][32]*uint32
	overflow rebuildBins
	prefixes *wildcardPrefix
}

func (b *equalityBuildBuffers) storage() *equalityBins {
	if b.bins == nil {
		b.bins = new(equalityBins)
	}
	return b.bins
}

func (b *equalityBuildBuffers) prefixes() *wildcardPrefix {
	if b == nil || b.bins == nil {
		return nil
	}
	return b.bins.prefixes
}

func equalityBufferSlot(capacity int) int {
	switch capacity {
	case 2:
		return 0
	case 4:
		return 1
	case 8:
		return 2
	case 16:
		return 3
	case 32:
		return 4
	default:
		return -1
	}
}

func (b *equalityBuildBuffers) acquire(capacity int) []uint32 {
	slot := equalityBufferSlot(capacity)
	if b != nil && slot >= 0 && b.counts[slot] != 0 {
		b.counts[slot]--
		last := b.counts[slot]
		buffer := b.bins.small[slot][last]
		b.bins.small[slot][last] = nil
		return unsafe.Slice(buffer, capacity)[:0]
	}
	if b != nil && b.large && b.bins != nil && slot >= 0 {
		if id := b.bins.overflow.pop(slot); id != nil {
			return unsafe.Slice(id, capacity)[:0]
		}
	}
	return make([]uint32, 0, capacity)
}

func (b *equalityBuildBuffers) release(buffer []uint32) {
	if b == nil {
		return
	}
	slot := equalityBufferSlot(cap(buffer))
	if slot < 0 {
		return
	}
	if b.released < equalityBufferAdmission {
		b.released++
		if b.released < equalityBufferAdmission {
			return
		}
		b.storage()
	}
	if b.counts[slot] == 32 {
		if b.large {
			b.bins.overflow.push(slot, unsafe.SliceData(buffer))
		}
		return
	}
	b.bins.small[slot][b.counts[slot]] = unsafe.SliceData(buffer)
	b.counts[slot]++
}

func (b *equalityBuildBuffers) append(buffer []uint32, id uint32) []uint32 {
	if b == nil || len(buffer) < cap(buffer) {
		return append(buffer, id)
	}
	grown := b.acquire(2 * cap(buffer))
	grown = append(grown, buffer...)
	grown = append(grown, id)
	// Copy completes before the old backing array becomes available to another posting.
	b.release(buffer)
	return grown
}

// The mutable wrapper carries Build scratch without adding fields to eqRule.
// Promoted inspection/streaming methods observe the same underlying state.
// optimize returns the underlying rule (or MatchAll), dropping all pool ownership.
type equalityBuildRule[T any, V comparable, K comparable] struct {
	*eqRule[T, V, K]
	buffers *equalityBuildBuffers
}

func (r *equalityBuildRule[T, V, K]) insert(v T, id uint32) {
	value, ok := r.get(v)
	if !ok {
		r.wildcardCount = 0
		r.wildcard.Add(id)
		return
	}
	r.values.addWithBuffers(r.equalityKey(value), id, r.buffers)
}

func (s *equalitySet) add(id uint32) { s.addWithBuffers(id, nil) }

func (s *equalitySet) addWithBuffers(id uint32, buffers *equalityBuildBuffers) {
	if s.bits != nil {
		if s.source != 0 {
			s.source, s.class = 0, 0
		}
		s.bits.Add(id)
		return
	}
	if s.data == nil {
		if s.single == id {
			return
		}
		small := buffers.acquire(2)[:2]
		s.setSmall(small)
		if s.single < id {
			small[0], small[1] = s.single, id
		} else {
			small[0], small[1] = id, s.single
		}
		return
	}
	if s.capacity == 0 {
		s.extendShared(id, buffers)
		return
	}
	small := unsafe.Slice(s.data, s.capacity)[:s.size]
	if len(small) < equalityArrayLimit {
		if id > small[len(small)-1] {
			s.setSmall(buffers.append(small, id))
			return
		}
		pos, found := slices.BinarySearch(small, id)
		if found {
			return
		}
		small = buffers.append(small, 0)
		s.setSmall(small)
		copy(small[pos+1:], small[pos:])
		small[pos] = id
		return
	}
	if _, found := slices.BinarySearch(small, id); found {
		return
	}
	s.bits = roaring.New()
	// AddMany eagerly chooses a dense bitmap container for some sparse batches.
	// Incremental Add preserves Roaring's compact array container here.
	for _, existing := range small {
		s.bits.Add(existing)
	}
	s.bits.Add(id)
	buffers.release(small)
	s.setSmall(nil)
}
