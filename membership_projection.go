package ruleix

import "fmt"

type membershipProjection map[postingOwnerKey]map[uint32][]postingHandle

// Projection resolves new memberships by dictionary lookup, not by walking
// postings or live IDs. It is transaction-local and retains no source values.
// Initial population and precision/slot-rename maintenance use the native builder.
func projectMembershipChanges[C any](root Rule[C], owners map[postingOwnerKey]*postingComponent,
	slots []uint32, added []mutationEntry[C],
) (membershipProjection, error) {
	projection := make(membershipProjection)
	err := visitPostingOwners(root, func(rule Rule[C]) error {
		if leaf, ok := rule.(interface {
			projectMemberships(map[postingOwnerKey]*postingComponent, []uint32, []mutationEntry[C], membershipProjection) error
		}); ok {
			return leaf.projectMemberships(owners, slots, added, projection)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return projection, nil
}

func projectMembershipComponent[C any](key postingOwnerKey, slots []uint32, added []mutationEntry[C],
	projection membershipProjection, resolve func(C) (postingHandle, error),
) error {
	changes := make(map[uint32][]postingHandle, len(slots))
	for _, slot := range slots {
		changes[slot] = nil
	}
	for _, entry := range added {
		handle, err := resolve(entry.value)
		if err != nil {
			return err
		}
		if handle != 0 {
			changes[entry.id] = append(changes[entry.id], handle)
		}
	}
	projection[key] = changes
	return nil
}

func equalityMembershipHandle[K comparable](index *equalityIndex[K], key K) (postingHandle, error) {
	set := index.get(key)
	if set == nil || set.handle == 0 {
		return 0, fmt.Errorf("ruleix: projected equality membership is not prepared")
	}
	return set.handle, nil
}

func orderedMembershipHandle[V any](index *orderedIndex[V], owner *postingComponent,
	value V, dir direction, quantized bool,
) (postingHandle, error) {
	if index == nil || len(index.blocks) == 0 || owner == nil {
		return 0, fmt.Errorf("ruleix: projected ordered membership is not prepared")
	}
	if quantized {
		value = roundedOrderedBoundary(index, value, dir == lessThan)
	}
	block := index.blockFor(value)
	position := index.searchBlock(&index.blocks[block], value)
	if position == len(index.blocks[block].items) || index.compare(index.blocks[block].items[position].value, value) != 0 {
		return 0, fmt.Errorf("ruleix: projected ordered key is absent")
	}
	if block >= len(owner.blockStarts) {
		return 0, fmt.Errorf("ruleix: projected ordered directory is not prepared")
	}
	offset := uint64(owner.blockStarts[block]) + uint64(position)
	if offset >= uint64(len(owner.ordered)) || owner.ordered[offset] == 0 {
		return 0, fmt.Errorf("ruleix: projected ordered handle is not prepared")
	}
	return owner.ordered[offset], nil
}

func (r *eqRule[T, V, K]) projectMemberships(_ map[postingOwnerKey]*postingComponent,
	slots []uint32, added []mutationEntry[T], projection membershipProjection,
) error {
	return projectMembershipComponent(postingOwnerKey{node: r.nodeID}, slots, added, projection,
		func(value T) (postingHandle, error) {
			key, ok := r.get(value)
			if !ok {
				return 0, nil
			}
			return equalityMembershipHandle(&r.values, r.equalityKey(key))
		})
}

func (r *notRule[T, V]) projectMemberships(_ map[postingOwnerKey]*postingComponent,
	slots []uint32, added []mutationEntry[T], projection membershipProjection,
) error {
	return projectMembershipComponent(postingOwnerKey{node: r.nodeID}, slots, added, projection,
		func(value T) (postingHandle, error) {
			key, ok := r.get(value)
			if !ok {
				return 0, nil
			}
			return equalityMembershipHandle(&r.values, key)
		})
}
