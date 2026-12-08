package ruleix

import (
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

// equalityBuildBuffers belongs to one Build and is never published in an Index.
// Only replaced arrays enter these bounded bins; surviving postings retain ownership.
// A 32-entry limit captures most row-order reuse without a persistent pool or locks.
const equalityBufferAdmission = 1024

// The bin headers are allocated only after substantial replaced-array traffic.
// Small/singleton builds keep just the lightweight workspace without a 4KB slab.
type equalityBuildBuffers struct {
	bins     *[5][32][]uint32
	counts   [5]uint8
	released uint16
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
		buffer := b.bins[slot][last]
		b.bins[slot][last] = nil
		return buffer[:0]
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
	if b.bins == nil {
		b.released++
		if b.released < equalityBufferAdmission {
			return
		}
		b.bins = new([5][32][]uint32)
	}
	if b.counts[slot] == 32 {
		return
	}
	b.bins[slot][b.counts[slot]] = buffer[:0]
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
	if s.small == nil {
		if s.single == id {
			return
		}
		if s.single < id {
			s.small = buffers.acquire(2)[:2]
			s.small[0], s.small[1] = s.single, id
		} else {
			s.small = buffers.acquire(2)[:2]
			s.small[0], s.small[1] = id, s.single
		}
		return
	}
	if len(s.small) < equalityArrayLimit {
		if id > s.small[len(s.small)-1] {
			s.small = buffers.append(s.small, id)
			return
		}
		pos, found := slices.BinarySearch(s.small, id)
		if found {
			return
		}
		s.small = buffers.append(s.small, 0)
		copy(s.small[pos+1:], s.small[pos:])
		s.small[pos] = id
		return
	}
	if _, found := slices.BinarySearch(s.small, id); found {
		return
	}
	s.bits = roaring.New()
	// AddMany eagerly chooses a dense bitmap container for some sparse batches.
	// Incremental Add preserves Roaring's compact array container here.
	for _, existing := range s.small {
		s.bits.Add(existing)
	}
	s.bits.Add(id)
	buffers.release(s.small)
	s.small = nil
}
