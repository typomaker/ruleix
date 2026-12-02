package ruleix

import (
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

type orderedAddition[V any] struct {
	value V
	id    uint32
}

// Mutation copies routing/block pointer metadata, not the complete postings.
// A posting is detached only when this operation changes its contents.
func mutateOrdered[V any](
	index *orderedIndex[V], removed *roaring.Bitmap, added []orderedAddition[V],
	dir direction, quantized bool,
) func() {
	old := *index
	index.blocks = slices.Clone(index.blocks)
	index.blockPrefix, index.rangeBlocks = nil, nil
	index.routing = orderedRouting{}
	index.accountingValid = false
	out := index.blocks[:0]
	for _, block := range index.blocks {
		if !block.bits.Intersects(removed) {
			out = append(out, block)
			continue
		}
		items := slices.Clone(block.items)
		next := items[:0]
		changed := false
		for _, item := range items {
			if item.bits.Intersects(removed) {
				changed = true
				copyItem := *item
				copyItem.bits = item.bits.Clone()
				copyItem.bits.AndNot(removed)
				item = &copyItem
			}
			if !item.bits.IsEmpty() {
				next = append(next, item)
			}
		}
		clear(items[len(next):])
		if len(next) == 0 {
			continue
		}
		block.items = next
		if changed {
			block.bits = aggregateOrderedItems(next)
		}
		out = append(out, block)
	}
	clear(index.blocks[len(out):])
	index.blocks = out
	if cap(index.blocks) > max(16, len(index.blocks)*4) {
		index.blocks = slices.Clone(index.blocks)
	}
	addMutableOrdered(index, added, dir, quantized)
	return func() { *index = old }
}

func addMutableOrdered[V any](
	index *orderedIndex[V], added []orderedAddition[V], dir direction, quantized bool,
) {
	owned := make(map[*roaring.Bitmap]bool)
	own := func(bits *roaring.Bitmap) *roaring.Bitmap {
		if owned[bits] {
			return bits
		}
		copyBits := bits.Clone()
		owned[copyBits] = true
		return copyBits
	}
	for _, entry := range added {
		value := entry.value
		if quantized {
			value = roundedOrderedBoundary(index, value, dir == lessThan)
		}
		if len(index.blocks) != 0 {
			bi := index.blockFor(value)
			block := &index.blocks[bi]
			if !owned[block.bits] {
				block.items = slices.Clone(block.items)
				block.bits = own(block.bits)
			}
			pos := index.searchBlock(block, value)
			if pos < len(block.items) && index.compare(block.items[pos].value, value) == 0 {
				item := *block.items[pos]
				item.bits = own(item.bits)
				block.items[pos] = &item
				block.bits = own(block.bits)
				item.bits.Add(entry.id)
				block.bits.Add(entry.id)
				continue
			}
			if len(block.items) == 1 && block.bits == block.items[0].bits {
				block.bits = block.bits.Clone()
				owned[block.bits] = true
			} else {
				block.bits = own(block.bits)
			}
		}
		item := &orderedItem[V]{value: value, bits: roaring.BitmapOf(entry.id)}
		owned[item.bits] = true
		index.insertItem(item)
		bi := index.blockFor(value)
		index.blocks[bi].bits.Add(entry.id)
		owned[index.blocks[bi].bits] = true
	}

}

func (r *orderedRule[T, V]) mutate(m *indexMutation[T]) {
	added := make([]orderedAddition[V], 0, len(m.added))
	var wild []uint32
	for _, entry := range m.added {
		if value, ok := r.get(entry.value); ok {
			added = append(added, orderedAddition[V]{value, entry.id})
		} else {
			wild = append(wild, entry.id)
		}
	}
	m.undo = append(m.undo, mutateWildcard(&r.wildcard, m.removed, wild),
		mutateOrdered(&r.index, m.removed, added, r.dir, r.build != nil && r.build.quantized))
	state, blocks := cloneOrderedRuleBuildState(r.build), r.index
	m.undo = append(m.undo, func() { r.build, r.index, r.rebuildBlocks = state, blocks, nil })
}

func (r *betweenRule[T, V]) mutate(m *indexMutation[T]) {
	// Compact singleton postings are restored individually before mutation.
	oldCompact := r.compact
	if oldCompact != nil {
		m.undo = append(m.undo, func() { r.restoreCompactSnapshot(oldCompact) })
	}
	r.restoreMutableBounds()
	r.from.mutate(m)
	r.until.mutate(m)
	from, until := r.from, r.until
	m.undo = append(m.undo, func() { r.from, r.until = from, until })
}

func (r *betweenRule[T, V]) restoreMutableBounds() {
	if r.compact == nil {
		return
	}
	for sideNumber, side := range []*orderedRule[T, V]{r.from, r.until} {
		compact := r.compact.from
		if sideNumber == 1 {
			compact = r.compact.until
		}
		for bi, block := range side.index.blocks {
			for pi, item := range block.items {
				if item.bits == nil {
					item.bits = roaring.BitmapOf(compact.singles[bi*betweenCompactBlockSize+pi])
				}
			}
		}
	}
	r.compact = nil
}

func (r *compareByRule[T, V]) mutate(m *indexMutation[T]) {
	var added [5][]orderedAddition[V]
	var wild []uint32
	for _, entry := range m.added {
		value, ok := r.value(entry.value)
		if !ok {
			wild = append(wild, entry.id)
			continue
		}
		operator, _ := r.operator(entry.value)
		added[operator] = append(added[operator], orderedAddition[V]{value, entry.id})
	}
	m.undo = append(m.undo, mutateWildcard(&r.wildcard, m.removed, wild))
	oldIndexes, oldLookup := r.indexes, r.equalityLookup
	var oldBuild *compareByBuildState
	if r.build != nil {
		copyState := *r.build
		oldBuild = &copyState
	}
	// Restore index pointers after fitting before restoring their contents.
	var undos []func()
	for op := range r.indexes {
		index := r.indexes[op]
		if index == nil && len(added[op]) == 0 {
			continue
		}
		if index == nil {
			created := newOrderedIndex(r.compare)
			index = &created
			r.indexes[op] = index
		}
		undos = append(undos, mutateOrdered(index, m.removed, added[op],
			compareByDirection(Operator(op)), r.build != nil && r.build.quantized[op]))
	}
	m.undo = append(m.undo, func() {
		for _, undo := range undos {
			undo()
		}
		r.indexes, r.build, r.equalityLookup = oldIndexes, oldBuild, oldLookup
	})
}

func (r *betweenRule[T, V]) restoreCompactSnapshot(compact *betweenCompact) {
	r.compact = compact
	for sideNumber, side := range []*orderedRule[T, V]{r.from, r.until} {
		data := compact.from
		if sideNumber == 1 {
			data = compact.until
		}
		for bi, block := range side.index.blocks {
			if data.flags[bi]&betweenExclusiveBlock == 0 {
				continue
			}
			for _, item := range block.items {
				item.bits = nil
			}
		}
	}
}
