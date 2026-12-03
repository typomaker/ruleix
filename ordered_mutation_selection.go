package ruleix

import "sort"

// A block contains at most twice orderedBlockSize items. These masks address
// the old native layout only during one writer's detached preparation.
type orderedMutationBlock [(orderedBlockSize*2 + 63) / 64]uint64

type orderedMutationSelection struct {
	blocks      map[int]orderedMutationBlock
	memberships uint64
}

func (s *orderedMutationSelection) includes(block, item int) bool {
	return s.blocks[block][item/64]&(uint64(1)<<uint(item%64)) != 0
}

// Missing or inconsistent acceleration data falls back to native traversal.
// Fitting roots keep their explicit coarse path until precision deltas exist.
func selectOrderedMemberships[C, V any](m *indexMutation[C], key postingOwnerKey,
	index *orderedIndex[V],
) *orderedMutationSelection {
	source := m.inverse
	if source == nil || !source.valid || m.fingerprints == nil {
		return nil
	}
	if index == nil {
		return &orderedMutationSelection{}
	}
	column, found := source.columns[key]
	owner := source.owners[key]
	if !found || !orderedSelectionDirectoryValid(index, owner) {
		source.valid = false
		return nil
	}
	selection := &orderedMutationSelection{blocks: make(map[int]orderedMutationBlock)}
	var handles []postingHandle
	m.removed.Iterate(func(slot uint32) bool {
		handles = column.appendSlot(handles[:0], slot)
		for _, handle := range handles {
			block, item, ok := selectedOrderedPosition(index, owner, handle, slot)
			if !ok {
				source.valid = false
				return false
			}
			mask := selection.blocks[block]
			mask[item/64] |= uint64(1) << uint(item%64)
			selection.blocks[block] = mask
			selection.memberships++
		}
		return true
	})
	if !source.valid {
		return nil
	}
	return selection
}

func orderedSelectionDirectoryValid[V any](index *orderedIndex[V], owner *postingComponent) bool {
	if owner == nil {
		return false
	}
	if len(index.blocks) == 0 {
		return len(owner.ordered) == 0 && len(owner.blockStarts) == 0
	}
	return len(owner.blockStarts) == len(index.blocks)+1 &&
		owner.blockStarts[0] == 0 && uint64(owner.blockStarts[len(index.blocks)]) == uint64(len(owner.ordered))
}

func selectedOrderedPosition[V any](index *orderedIndex[V], owner *postingComponent,
	handle postingHandle, slot uint32,
) (int, int, bool) {
	offset, live := owner.handles.position(handle)
	if !live || uint64(offset) >= uint64(len(owner.ordered)) || owner.ordered[offset] != handle {
		return 0, 0, false
	}
	block := sort.Search(len(owner.blockStarts), func(i int) bool { return owner.blockStarts[i] > offset }) - 1
	if block < 0 || block >= len(index.blocks) {
		return 0, 0, false
	}
	items := index.blocks[block].items
	start, end := owner.blockStarts[block], owner.blockStarts[block+1]
	local := uint64(offset - start)
	if len(items) > orderedBlockSize*2 || end < start ||
		uint64(end-start) != uint64(len(items)) || local >= uint64(len(items)) {
		return 0, 0, false
	}
	item := int(local)
	posting := items[item].bits
	if posting != nil {
		return block, item, posting.Contains(slot)
	}
	ids := index.singletons[items[0]]
	return block, item, item < len(ids) && ids[item] == slot
}
