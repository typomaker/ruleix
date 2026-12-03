package ruleix

import (
	"fmt"
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

// Tiny sources use packed (slot,handle) pairs; large sources retain one iterator
// each. The merge has no per-membership heap allocation and does not transpose
// the complete index into a raw ID-to-list map before compression.
type membershipStream struct {
	scalars  []uint64
	position int
	cursors  []membershipCursor
	heap     []int
}

type membershipCursor struct {
	handle   postingHandle
	current  uint32
	iterator roaring.IntIterable
	values   []uint32
	position int
}

func (c *membershipCursor) advance() bool {
	if c.iterator != nil {
		if !c.iterator.HasNext() {
			return false
		}
		c.current = c.iterator.Next()
		return true
	}
	if c.position == len(c.values) {
		return false
	}
	c.current = c.values[c.position]
	c.position++
	return true
}

func (s membershipSource) size() uint64 {
	if s.bits != nil {
		return s.bits.GetCardinality()
	}
	if s.small != nil {
		return uint64(len(s.small))
	}
	return 1
}

func (s *membershipStream) add(source membershipSource) error {
	count := source.size()
	if count == 0 {
		return nil
	}
	if source.handle == 0 {
		return fmt.Errorf("ruleix: reverse membership owner is not prepared")
	}
	if count <= 16 {
		if source.bits != nil {
			iterator := source.bits.Iterator()
			for iterator.HasNext() {
				s.scalars = append(s.scalars, membershipPair(iterator.Next(), source.handle))
			}
		} else if source.small != nil {
			for _, id := range source.small {
				s.scalars = append(s.scalars, membershipPair(id, source.handle))
			}
		} else {
			s.scalars = append(s.scalars, membershipPair(source.single, source.handle))
		}
		return nil
	}
	cursor := membershipCursor{handle: source.handle, values: source.small}
	if source.bits != nil {
		cursor.iterator = source.bits.Iterator()
	}
	cursor.advance()
	s.heap = append(s.heap, len(s.cursors))
	s.cursors = append(s.cursors, cursor)
	return nil
}

func membershipPair(slot uint32, handle postingHandle) uint64 {
	return uint64(slot)<<32 | uint64(handle)
}

func (s *membershipStream) less(left, right int) bool {
	a, b := &s.cursors[s.heap[left]], &s.cursors[s.heap[right]]
	return membershipPair(a.current, a.handle) < membershipPair(b.current, b.handle)
}

func (s *membershipStream) down(parent int) {
	for {
		child := parent*2 + 1
		if child >= len(s.heap) {
			return
		}
		if child+1 < len(s.heap) && s.less(child+1, child) {
			child++
		}
		if !s.less(child, parent) {
			return
		}
		s.heap[parent], s.heap[child] = s.heap[child], s.heap[parent]
		parent = child
	}
}

func (s *membershipStream) prepare() {
	slices.Sort(s.scalars)
	for parent := len(s.heap) / 2; parent > 0; parent-- {
		s.down(parent - 1)
	}
}

func (s *membershipStream) next() (uint32, postingHandle, bool) {
	if s.position < len(s.scalars) && (len(s.heap) == 0 || s.scalars[s.position] <=
		membershipPair(s.cursors[s.heap[0]].current, s.cursors[s.heap[0]].handle)) {
		pair := s.scalars[s.position]
		s.position++
		return uint32(pair >> 32), postingHandle(pair), true
	}
	if len(s.heap) == 0 {
		return 0, 0, false
	}
	cursor := &s.cursors[s.heap[0]]
	slot, handle := cursor.current, cursor.handle
	if !cursor.advance() {
		s.heap[0] = s.heap[len(s.heap)-1]
		s.heap = s.heap[:len(s.heap)-1]
	}
	if len(s.heap) != 0 {
		s.down(0)
	}
	return slot, handle, true
}

func (s *membershipStream) reset() {
	s.scalars = s.scalars[:0]
	s.position = 0
	clear(s.cursors)
	s.cursors = s.cursors[:0]
	s.heap = s.heap[:0]
}
