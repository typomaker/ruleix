package ruleix

import "github.com/RoaringBitmap/roaring/v2"

const betweenDenseWords = 256

// A wide bounded side otherwise repeatedly merges growing array containers.
// A small temporary bitset unions memberships once; it is never retained in a view
// or context. Large dictionaries and sparse high IDs keep the prepared walk.
func addBetweenDenseUnion[T, V any](side betweenSearchSide[T, V], dst *roaring.Bitmap) bool {
	index := &side.rule.index
	if !side.value.ok || len(index.blocks) == 0 || len(index.blocks) > 16 ||
		len(index.blockPrefix) == 0 || index.blockPrefix[len(index.blocks)] < 2048 {
		return false
	}
	var inline [2*orderedBlockSize + 17]*roaring.Bitmap
	postings := side.rule.appendMatchingBitmaps(side.value, inline[:0])
	if len(postings) < 8 {
		return false
	}
	for _, posting := range postings {
		if !posting.IsEmpty() && posting.Maximum() >= betweenDenseWords*64 {
			return false
		}
	}
	var dense [betweenDenseWords]uint64
	for _, posting := range postings {
		posting.Iterate(func(id uint32) bool {
			dense[id>>6] |= uint64(1) << (id & 63)
			return true
		})
	}
	if dst.IsEmpty() {
		dst.FromDense(dense[:], true)
	} else {
		dst.Or(roaring.FromDense(dense[:], true))
	}
	return true
}
