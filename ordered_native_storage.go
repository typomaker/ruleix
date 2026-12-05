package ruleix

import (
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

// Native blocks retain the bitmap aggregate and a sorted slot-to-value column.
// Leaf descriptors pack count and either the singleton slot or list offset.
// Only disjoint small leaves qualify; repeated IDs in other blocks remain valid.
type orderedNativeIndex struct{ blocks []*orderedNativeBlock }
type orderedNativeBlock struct {
	descriptors []uint64
	slots       []uint32
	ids         []uint32
	positions   []uint8
	prefix      []uint16
	aggregate   *roaring.Bitmap
}

func (i *orderedIndex[V]) nativeBlock(block int) *orderedNativeBlock {
	if i.native == nil {
		return nil
	}
	return i.native.blocks[block]
}
func (n *orderedNativeBlock) leaf(pos int) nativeFragment {
	word := n.descriptors[pos]
	count := uint32(word >> 32)
	offset := uint32(word)
	if count == 1 {
		return nativeFragment{single: offset, one: true, block: n, lo: pos, hi: pos + 1}
	}
	return nativeFragment{ids: n.slots[offset : offset+count], block: n, lo: pos, hi: pos + 1}
}
func (n *orderedNativeBlock) fragment(lo, hi int) nativeFragment {
	first, last := int(n.prefix[lo]), int(n.prefix[hi])
	if n.positions[0] != 0 {
		first, last = len(n.ids)-last, len(n.ids)-first
	}
	return nativeFragment{ids: n.ids[first:last], lo: lo, hi: hi, block: n}
}
func (n *orderedNativeBlock) contains(lo, hi int, id uint32) bool {
	offset, ok := slices.BinarySearch(n.ids, id)
	return ok && int(n.positions[offset]) >= lo && int(n.positions[offset]) < hi
}
func (i *orderedIndex[V]) nativeCardinality(bi, pos int) uint64 {
	if n := i.nativeBlock(bi); n != nil {
		return n.descriptors[pos] >> 32
	}
	return i.blocks[bi].items[pos].bits.GetCardinality()
}

func supportsNativeExecution[T any](r Rule[T]) bool {
	r = unwrapExecutionRule(r)
	if all, ok := r.(*allRule[T]); ok {
		if !all.directIDComplete {
			return false
		}
		for _, child := range all.children {
			if !supportsNativeExecution(child) {
				return false
			}
		}
	}
	return true
}
