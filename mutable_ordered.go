package ruleix

import (
	"maps"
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
	if unchangedOrdered(index, removed, added, dir, quantized) {
		return func() {}
	}
	old := *index
	index.blocks = slices.Clone(index.blocks)
	index.singletons = maps.Clone(index.singletons)
	index.blockPrefix, index.rangeBlocks = nil, nil
	index.routing = orderedRouting{}
	index.accountingValid = false
	out := index.blocks[:0]
	for _, block := range index.blocks {
		if !block.bits.Intersects(removed) {
			out = append(out, block)
			continue
		}
		if block.bits.AndCardinality(removed) == block.bits.GetCardinality() {
			delete(index.singletons, block.items[0])
			continue
		}
		if _, compact := index.singletons[block.items[0]]; compact {
			index.pruneCompactBlock(&block, removed)
			if len(block.items) != 0 {
				out = append(out, block)
			}
			continue
		}
		items := slices.Clone(block.items)
		next := items[:0]
		changed := false
		for _, item := range items {
			if item.bits.Intersects(removed) {
				changed = true
				copyItem := *item
				copyItem.bits = snapshotPosting(item.bits)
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
			// Every occurrence of a removed ID was pruned above, so the
			// aggregate changes by that same set difference. Avoid unioning
			// all surviving postings merely to recover unchanged members.
			if len(next) == 1 {
				block.bits = next[0].bits
			} else {
				block.bits = snapshotPosting(block.bits)
				block.bits.AndNot(removed)
			}
		}
		out = append(out, block)
	}
	clear(index.blocks[len(out):])
	index.blocks = out
	if cap(index.blocks) > max(16, len(index.blocks)*4) {
		index.blocks = slices.Clone(index.blocks)
	}
	addMutableOrdered(index, &old, added, dir, quantized)
	coalesceMutableBlocks(index)
	if len(index.singletons) == 0 {
		index.singletons = nil
	}
	return func() { *index = old }
}

func addMutableOrdered[V any](
	index, grid *orderedIndex[V], added []orderedAddition[V], dir direction, quantized bool,
) {
	owned := make(map[*roaring.Bitmap]bool)
	own := func(bits *roaring.Bitmap) *roaring.Bitmap {
		if owned[bits] {
			return bits
		}
		copyBits := snapshotPosting(bits)
		owned[copyBits] = true
		return copyBits
	}
	var singleton *roaring.Bitmap
	var singletonID uint32
	for _, entry := range added {
		value := entry.value
		if quantized {
			value = roundedOrderedBoundary(grid, value, dir == lessThan)
		}
		if updateMutableOrdered(index, value, entry.id, owned, own) {
			continue
		}

		// Additions are grouped by ID. Share its immutable singleton across new
		// keys; own() detaches it before a later key receives another ID.
		if singleton == nil || singletonID != entry.id {
			singleton, singletonID = roaring.BitmapOf(entry.id), entry.id
		}
		item := &orderedItem[V]{value: value, bits: singleton}
		index.insertItem(item)
		bi := index.blockFor(value)
		index.blocks[bi].bits.Add(entry.id)
		owned[index.blocks[bi].bits] = true
	}

}

func updateMutableOrdered[V any](index *orderedIndex[V], value V, id uint32,
	owned map[*roaring.Bitmap]bool, own func(*roaring.Bitmap) *roaring.Bitmap,
) bool {
	if len(index.blocks) == 0 {
		return false
	}

	bi := index.blockFor(value)
	block := &index.blocks[bi]
	index.hydrateBlock(block)
	if !owned[block.bits] {
		block.items = slices.Clone(block.items)
		block.bits = own(block.bits)
	}
	pos := index.searchBlock(block, value)
	if pos < len(block.items) && index.compare(block.items[pos].value, value) == 0 {
		if block.items[pos].bits.Contains(id) {
			return true
		}
		item := *block.items[pos]
		item.bits = own(item.bits)
		block.items[pos] = &item
		block.bits = own(block.bits)
		item.bits.Add(id)
		block.bits.Add(id)
		return true
	}
	if len(block.items) == 1 && block.bits == block.items[0].bits {
		block.bits = snapshotPosting(block.bits)
		owned[block.bits] = true
	} else {
		block.bits = own(block.bits)
	}
	return false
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
	state := cloneOrderedRuleBuildState(r.build)
	if r.build != nil && len(r.index.blocks) == 0 {
		r.build.quantized = false
	}
	m.undo = append(m.undo, mutateWildcard(&r.wildcard, m.removed, wild),
		mutateOrdered(&r.index, m.removed, added, r.dir, r.build != nil && r.build.quantized))
	if r.build != nil && len(r.index.blocks) == 0 {
		r.build.quantized = false
	}
	blocks := r.index
	m.undo = append(m.undo, func() { r.build, r.index, r.rebuildBlocks = state, blocks, nil })
}

func (r *betweenRule[T, V]) mutate(m *indexMutation[T]) {
	oldCompact := r.compact
	m.undo = append(m.undo, func() { r.compact = oldCompact })
	r.compact = nil
	r.from.mutate(m)
	r.until.mutate(m)
	from, until := r.from, r.until
	m.undo = append(m.undo, func() { r.from, r.until = from, until })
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
		if r.build != nil && len(index.blocks) == 0 {
			r.build.quantized[op] = false
			if Operator(op) == OperatorEQ {
				r.equalityLookup = exactOrderedEquality[V]
			}
		}
		undos = append(undos, mutateOrdered(index, m.removed, added[op],
			compareByDirection(Operator(op)), r.build != nil && r.build.quantized[op]))
		if r.build != nil && len(index.blocks) == 0 {
			r.build.quantized[op] = false
			if Operator(op) == OperatorEQ {
				r.equalityLookup = exactOrderedEquality[V]
			}
		}
	}
	m.undo = append(m.undo, func() {
		for _, undo := range undos {
			undo()
		}
		r.indexes, r.build, r.equalityLookup = oldIndexes, oldBuild, oldLookup
	})
}
