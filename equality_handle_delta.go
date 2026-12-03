package ruleix

// Prepare directory edits from the same journal and packing moves used by the
// native dictionary. No user keys or complete posting directory are copied.
func prepareEqualityHandleDelta[C any, K comparable](m *indexMutation[C], key postingOwnerKey,
	index *equalityIndex[K], precision uint32, plan equalityMutationPlan[K],
) {
	certifyEqualityLayout(m, key, index, precision, plan)
	if m.stableLayouts[key] || m.fingerprints == nil || m.inverse == nil || !m.inverse.valid {
		return
	}
	owner := m.inverse.owners[key]
	if owner == nil || owner.precision != precision || owner.handles.live != uint64(index.sets.Len()) {
		return
	}
	var retiring []postingHandle
	var needed uint64
	for _, entry := range plan.entries {
		if !entry.existed {
			if entry.after.cardinality() != 0 {
				needed++
			}
			continue
		}
		offset, found := owner.handles.position(entry.before.handle)
		if !found || offset != entry.offset || entry.after.handle != entry.before.handle {
			return
		}
		if entry.after.cardinality() == 0 {
			retiring = append(retiring, entry.before.handle)
		}
	}
	type movement struct {
		handle postingHandle
		offset uint32
	}
	moves := make([]movement, 0, len(plan.moves))
	for _, move := range plan.moves {
		handle := index.sets.get(move.from).handle
		offset, found := owner.handles.position(handle)
		if !found || offset != move.from {
			return
		}
		moves = append(moves, movement{handle, move.to})
	}
	if needed > availablePostingHandles(&owner.handles, uint64(len(retiring))) {
		return
	}
	next := uint32(uint64(index.sets.Len()) - uint64(len(retiring)))
	if m.handleDeltas == nil {
		m.handleDeltas = make(map[postingOwnerKey]postingHandleUpdate)
	}
	m.handleDeltas[key] = postingHandleUpdate{key: key, owner: owner, apply: func() {
		for _, handle := range retiring {
			owner.handles.release(handle)
		}
		for _, move := range moves {
			owner.handles.move(move.handle, move.offset)
		}
		for n := uint64(0); n < needed; n++ {
			handle, err := owner.handles.reserve(next + uint32(n))
			if err != nil {
				panic(err)
			} // Capacity was checked before publication.
			index.sets.mutable(next + uint32(n)).handle = handle
		}
	}}
}

func (m *indexMutation[C]) appendHandleDeltas(updates []postingHandleUpdate) []postingHandleUpdate {
	if m.inverse != nil && m.inverse.valid {
		for _, update := range m.handleDeltas {
			updates = append(updates, update)
		}
	}
	return updates
}

// Free-directory compaction is writer-only maintenance, after readers resume.
func (m *indexMutation[C]) finishHandleDeltas(maintenance func()) func() {
	if len(m.handleDeltas) == 0 {
		return maintenance
	}
	return func() {
		for _, update := range m.handleDeltas {
			update.owner.handles.compactFree()
		}
		maintenance()
	}
}
