package ruleix

import (
	"github.com/RoaringBitmap/roaring/v2"
	"slices"
)

// A heavily reduced population can make position arrays more expensive than
// shared singleton bitmaps. Restore by distinct ID, reusing the global interner,
// rather than allocating one bitmap for every bound.
func (r *betweenRule[T, V]) materializePackedBounds(interners ...*bitmapInterner) {
	cache := make(map[uint32]*roaring.Bitmap)
	for _, side := range []*orderedRule[T, V]{r.from, r.until} {
		privateBlocks := false
		for bi, block := range side.index.blocks {
			var items []*orderedItem[V]
			ids := side.index.singletons[block.items[0]]
			for pos, item := range block.items {
				if item.bits != nil {
					continue
				}
				id := ids[pos]
				bits := cache[id]
				if bits == nil {
					bits = roaring.BitmapOf(id)
					preparePrivatePosting(bits)
					if len(interners) != 0 {
						interners[0].intern(&bits, true)
					}
					cache[id] = bits
				} else if len(interners) != 0 {
					interners[0].intern(&bits, true)
				}
				if items == nil {
					items = slices.Clone(block.items)
				}
				clone := *item
				clone.bits = bits
				items[pos] = &clone
			}
			if items != nil {
				side.index.detachBlockHeaders(&privateBlocks)
				side.index.blocks[bi].items = items
			}
		}
		side.index.singletons = nil
	}
	r.compact = nil
}
