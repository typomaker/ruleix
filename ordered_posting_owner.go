package ruleix

func snapshotOrderedHandleIndex[V any](index *orderedIndex[V]) *orderedIndex[V] {
	if index == nil {
		return nil
	}
	snapshot := *index
	return &snapshot
}

func (r *orderedRule[T, V]) capturePostingHandles(snapshots map[postingOwnerKey]any) {
	snapshots[postingOwnerKey{node: r.nodeID}] = snapshotOrderedHandleIndex(&r.index)
}

func (r *orderedRule[T, V]) planPostingHandles(owners map[postingOwnerKey]*postingComponent,
	snapshots map[postingOwnerKey]any,
) ([]postingHandleUpdate, error) {
	update, err := planOrderedHandles(&r.index, postingOwnerKey{node: r.nodeID}, owners, snapshots)
	return []postingHandleUpdate{update}, err
}

func (r *betweenRule[T, V]) capturePostingHandles(snapshots map[postingOwnerKey]any) {
	snapshots[postingOwnerKey{node: r.nodeID}] = snapshotOrderedHandleIndex(&r.from.index)
	snapshots[postingOwnerKey{node: r.nodeID, part: 1}] = snapshotOrderedHandleIndex(&r.until.index)
}

func (r *betweenRule[T, V]) planPostingHandles(owners map[postingOwnerKey]*postingComponent,
	snapshots map[postingOwnerKey]any,
) ([]postingHandleUpdate, error) {
	from, err := planOrderedHandles(&r.from.index, postingOwnerKey{node: r.nodeID}, owners, snapshots)
	if err != nil {
		return nil, err
	}
	until, err := planOrderedHandles(&r.until.index, postingOwnerKey{node: r.nodeID, part: 1}, owners, snapshots)
	return []postingHandleUpdate{from, until}, err
}

func (r *compareByRule[T, V]) capturePostingHandles(snapshots map[postingOwnerKey]any) {
	for op, index := range r.indexes {
		snapshots[postingOwnerKey{node: r.nodeID, part: uint8(op)}] = snapshotOrderedHandleIndex(index)
	}
}

func (r *compareByRule[T, V]) planPostingHandles(owners map[postingOwnerKey]*postingComponent,
	snapshots map[postingOwnerKey]any,
) ([]postingHandleUpdate, error) {
	updates := make([]postingHandleUpdate, 0, len(r.indexes))
	for op, index := range r.indexes {
		update, err := planOrderedHandles(index, postingOwnerKey{node: r.nodeID, part: uint8(op)}, owners, snapshots)
		if err != nil {
			return nil, err
		}
		updates = append(updates, update)
	}
	return updates, nil
}
