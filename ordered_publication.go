package ruleix

import "slices"

// Header edits detach only when a binding actually changes. An interner can
// return the same pointer; even an identical assignment to a shared header
// would race with a reader of an older version.
func (i *orderedIndex[V]) detachBlockHeaders(private *bool) {
	if !*private {
		i.blocks = slices.Clone(i.blocks)
		i.headersShared = false
		*private = true
	}
}

func (i *orderedIndex[V]) internBitmaps(interner *bitmapInterner) {
	privateBlocks := false
	for bi, previous := range i.blocks {
		aggregate := previous.bits
		interner.intern(&aggregate, i.bitmapsPrepared)
		var items []*orderedItem[V]
		for pos, item := range previous.items {
			if item.bits == nil {
				continue
			}
			bits := item.bits
			interner.intern(&bits, i.bitmapsPrepared)
			if bits == item.bits {
				continue
			}
			if items == nil {
				items = slices.Clone(previous.items)
			}
			clone := *item
			clone.bits = bits
			items[pos] = &clone
		}
		if aggregate == previous.bits && items == nil {
			continue
		}
		i.detachBlockHeaders(&privateBlocks)
		block := &i.blocks[bi]
		block.bits = aggregate
		if items != nil {
			block.items = items
		}
	}
	i.bitmapsPrepared = true
}

// A packed bound retains its ID in the side arena, not in the item bitmap.
// Already packed items keep identity and their existing singleton-map key.
func detachPackedOrderedItem[V any](original, private []*orderedItem[V], offset int) []*orderedItem[V] {
	if original[offset].bits == nil {
		return private
	}
	if private == nil {
		private = slices.Clone(original)
	}
	clone := *original[offset]
	clone.bits = nil
	private[offset] = &clone
	return private
}
