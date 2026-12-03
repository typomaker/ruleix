package ruleix

import (
	"maps"
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

var singletonPostingBytes = roaring.BitmapOf(0).GetSerializedSizeInBytes()

func orderedPostingBytes(bits *roaring.Bitmap) uint64 {
	if bits == nil {
		return singletonPostingBytes
	}
	return bitmapBytes(bits)
}
func orderedPostingCardinality(bits *roaring.Bitmap) uint64 {
	if bits == nil {
		return 1
	}
	return bits.GetCardinality()
}

// A compact block is identified by its first item, so deleting/splitting other
// blocks never invalidates its singleton lookup. Slices share the packed arena.
func (i *orderedIndex[V]) hydrateBlock(block *orderedBlock[V]) {
	ids, compact := i.singletons[block.items[0]]
	if !compact {
		return
	}
	delete(i.singletons, block.items[0])
	block.items = slices.Clone(block.items)
	for pos, item := range block.items {
		clone := *item
		clone.bits = roaring.BitmapOf(ids[pos])
		preparePrivatePosting(clone.bits)
		block.items[pos] = &clone
	}
}

// Removing complete IDs can filter packed singleton metadata directly. Only a
// one-item survivor needs a bitmap, because its aggregate aliases that posting.
func (i *orderedIndex[V]) pruneCompactBlock(block *orderedBlock[V], removed *roaring.Bitmap) {
	ids := i.singletons[block.items[0]]
	delete(i.singletons, block.items[0])
	items := make([]*orderedItem[V], 0, len(block.items))
	survivors := make([]uint32, 0, len(ids))
	for pos, id := range ids {
		if !removed.Contains(id) {
			items = append(items, block.items[pos])
			survivors = append(survivors, id)
		}
	}
	block.items = items
	block.bits = snapshotPosting(block.bits)
	block.bits.AndNot(removed)
	preparePrivatePosting(block.bits)
	if len(items) == 1 {
		item := *items[0]
		item.bits = roaring.BitmapOf(survivors[0])
		preparePrivatePosting(item.bits)
		items[0] = &item
		block.bits = item.bits
	} else if len(items) > 1 {
		i.singletons[items[0]] = survivors
	}
}

func (i *orderedIndex[V]) cloneCompactBuild() orderedIndex[V] {
	clone := newOrderedIndex(i.compare)
	clone.blocks = make([]orderedBlock[V], len(i.blocks))
	clone.singletons = make(map[*orderedItem[V]][]uint32, len(i.singletons))
	for bi, block := range i.blocks {
		next := orderedBlock[V]{bits: snapshotPosting(block.bits), items: make([]*orderedItem[V], len(block.items))}
		for pi, item := range block.items {
			copyItem := *item
			if item.bits != nil {
				copyItem.bits = snapshotPosting(item.bits)
			}
			next.items[pi] = &copyItem
		}
		if ids, ok := i.singletons[block.items[0]]; ok {
			clone.singletons[next.items[0]] = ids
		}
		clone.blocks[bi] = next
	}
	return clone
}

func (i *orderedIndex[V]) hydrateMergeBlocks(position int) *orderedIndex[V] {
	left, _ := orderedItemPosition(i, position)
	right, _ := orderedItemPosition(i, position+1)
	_, a := i.singletons[i.blocks[left].items[0]]
	_, b := i.singletons[i.blocks[right].items[0]]
	if !a && !b {
		return i
	}
	clone := *i
	clone.blocks = slices.Clone(i.blocks)
	clone.singletons = maps.Clone(i.singletons)
	clone.hydrateBlock(&clone.blocks[left])
	clone.hydrateBlock(&clone.blocks[right])
	return &clone
}

func compactIntersection[V any](
	left *orderedItem[V], leftID uint32, right *orderedItem[V], rightID uint32,
) uint64 {
	if left.bits == nil {
		if right.bits == nil {
			if leftID == rightID {
				return 1
			}
			return 0
		}
		if right.bits.Contains(leftID) {
			return 1
		}
		return 0
	}
	if right.bits == nil {
		if left.bits.Contains(rightID) {
			return 1
		}
		return 0
	}
	return left.bits.AndCardinality(right.bits)
}
