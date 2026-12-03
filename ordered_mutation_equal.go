package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Compare only memberships owned by this batch. Replacing the same projected
// data must not discard a lossy boundary grid and quantize it a second time.
func unchangedOrdered[V any](
	index *orderedIndex[V], removed *roaring.Bitmap, added []orderedAddition[V], dir direction, quantized bool,
) bool {
	return unchangedSelectedOrdered(index, removed, added, dir, quantized, nil)
}

func unchangedSelectedOrdered[V any](
	index *orderedIndex[V], removed *roaring.Bitmap, added []orderedAddition[V], dir direction, quantized bool,
	selected *orderedMutationSelection,
) bool {
	if removed.IsEmpty() {
		return len(added) == 0
	}
	if len(added) == 0 {
		if selected != nil {
			return selected.memberships == 0
		}
		for _, block := range index.blocks {
			if block.bits.Intersects(removed) {
				return false
			}
		}
		return true
	}
	type membership struct {
		item *orderedItem[V]
		id   uint32
	}
	pairs := make(map[membership]struct{}, len(added))
	for _, entry := range added {
		if !removed.Contains(entry.id) || len(index.blocks) == 0 {
			return false
		}
		value := entry.value
		if quantized {
			value = roundedOrderedBoundary(index, value, dir == lessThan)
		}
		bi := index.blockFor(value)
		block := &index.blocks[bi]
		pos := index.searchBlock(block, value)
		if pos == len(block.items) || index.compare(block.items[pos].value, value) != 0 {
			return false
		}
		item := block.items[pos]
		if item.bits == nil {
			if index.singletons[block.items[0]][pos] != entry.id {
				return false
			}
		} else if !item.bits.Contains(entry.id) {
			return false
		}
		pairs[membership{item, entry.id}] = struct{}{}
	}
	if selected != nil {
		return selected.memberships == uint64(len(pairs))
	}
	return countOrderedMemberships(index, removed) == uint64(len(pairs))
}

func countOrderedMemberships[V any](index *orderedIndex[V], removed *roaring.Bitmap) uint64 {
	var count uint64
	for _, block := range index.blocks {
		if !block.bits.Intersects(removed) {
			continue
		}
		ids := index.singletons[block.items[0]]
		for pos, item := range block.items {
			if item.bits == nil {
				if removed.Contains(ids[pos]) {
					count++
				}
			} else {
				count += item.bits.AndCardinality(removed)
			}
		}
	}
	return count
}
