package ruleix

import "slices"

// Header edits detach only when a binding actually changes. An interner can
// return the same pointer; even an identical assignment to a shared header
// would race with a reader of an older version.
func (i *orderedIndex[V]) detachBlockHeaders(private *bool) {
	if !*private {
		i.blocks = slices.Clone(i.blocks)
		*private = true
	}
}

func (i *orderedIndex[V]) internBitmaps(interner *bitmapInterner) {
	privateBlocks := false
	for bi, previous := range i.blocks {
		aggregate := previous.bits
		interner.intern(&aggregate)
		var items []*orderedItem[V]
		for pos, item := range previous.items {
			if item.bits == nil {
				continue
			}
			bits := item.bits
			interner.intern(&bits)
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
}
