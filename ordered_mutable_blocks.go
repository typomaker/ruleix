package ruleix

// Coalesce neighboring small blocks after deletions. The hot search block
// layout stays unchanged; packed bounds are joined as IDs, without hydration.
func coalesceMutableBlocks[V any](index *orderedIndex[V]) {
	out := index.blocks[:0]
	for _, block := range index.blocks {
		if len(out) == 0 || len(out[len(out)-1].items)+len(block.items) > orderedBlockSize {
			out = append(out, block)
			continue
		}
		left := &out[len(out)-1]
		leftIDs, leftCompact := index.singletons[left.items[0]]
		rightIDs, rightCompact := index.singletons[block.items[0]]
		if leftCompact && rightCompact {
			delete(index.singletons, left.items[0])
			delete(index.singletons, block.items[0])
			ids := make([]uint32, 0, len(leftIDs)+len(rightIDs))
			ids = append(ids, leftIDs...)
			ids = append(ids, rightIDs...)
			index.singletons[left.items[0]] = ids
		} else {
			index.hydrateBlock(left)
			index.hydrateBlock(&block)
		}
		items := make([]*orderedItem[V], 0, len(left.items)+len(block.items))
		items = append(items, left.items...)
		items = append(items, block.items...)
		bits := snapshotPosting(left.bits)
		bits.Or(block.bits)
		preparePrivatePosting(bits)
		*left = orderedBlock[V]{items: items, bits: bits}
	}
	clear(index.blocks[len(out):])
	index.blocks = out
}
