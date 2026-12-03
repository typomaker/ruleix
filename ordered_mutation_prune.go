package ruleix

import (
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

func pruneOrderedMutationBlock[V any](index *orderedIndex[V], block *orderedBlock[V],
	removed *roaring.Bitmap, selected *orderedMutationSelection, bi int,
) bool {
	if selected != nil && selected.blocks[bi] == (orderedMutationBlock{}) ||
		selected == nil && !block.bits.Intersects(removed) {
		return true
	}
	if block.bits.AndCardinality(removed) == block.bits.GetCardinality() {
		delete(index.singletons, block.items[0])
		return false
	}
	if _, compact := index.singletons[block.items[0]]; compact {
		index.pruneCompactBlock(block, removed)
		return len(block.items) != 0
	}
	items := slices.Clone(block.items)
	next := items[:0]
	changed := false
	for pos, item := range items {
		if selected != nil && selected.includes(bi, pos) || selected == nil && item.bits.Intersects(removed) {
			changed = true
			copyItem := *item
			copyItem.bits = snapshotPosting(item.bits)
			copyItem.bits.AndNot(removed)
			preparePrivatePosting(copyItem.bits)
			item = &copyItem
		}
		if !item.bits.IsEmpty() {
			next = append(next, item)
		}
	}
	clear(items[len(next):])
	if len(next) == 0 {
		return false
	}
	block.items = next
	if changed {
		// Complete ID removal changes the aggregate by the same set difference.
		if len(next) == 1 {
			block.bits = next[0].bits
		} else {
			block.bits = snapshotPosting(block.bits)
			block.bits.AndNot(removed)
			preparePrivatePosting(block.bits)
		}
	}
	return true
}
