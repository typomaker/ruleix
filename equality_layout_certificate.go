package ruleix

// A valid inverse cache certifies the untouched dictionary. Check each touched
// offset before reusing its handle layout; insertion, erasure and fitting keep
// the complete preflight path. Certificates live only for this writer call.
func certifyEqualityLayout[C any, K comparable](m *indexMutation[C], key postingOwnerKey,
	index *equalityIndex[K], precision uint32, plan equalityMutationPlan[K],
) {
	if m.fingerprints == nil || m.inverse == nil || !m.inverse.valid {
		return
	}
	owner := m.inverse.owners[key]
	if owner == nil || owner.precision != precision || owner.handles.live != uint64(index.sets.Len()) {
		return
	}
	for _, entry := range plan.entries {
		if !entry.existed || entry.after.cardinality() == 0 || entry.before.handle == 0 {
			return
		}
		offset, found := owner.handles.position(entry.before.handle)
		if !found || offset != entry.offset || entry.after.handle != entry.before.handle {
			return
		}
	}
	if m.stableLayouts == nil {
		m.stableLayouts = make(map[postingOwnerKey]bool)
	}
	m.stableLayouts[key] = true
}

func (m *indexMutation[C]) stablePostingLayouts() map[postingOwnerKey]bool {
	// Another leaf may have invalidated the shared inverse cache later during
	// preparation. Never use any certificates in that case.
	if m.inverse == nil || !m.inverse.valid {
		return nil
	}
	if len(m.handleDeltas) == 0 {
		return m.stableLayouts
	}
	prepared := make(map[postingOwnerKey]bool, len(m.stableLayouts)+len(m.handleDeltas))
	for key := range m.stableLayouts {
		prepared[key] = true
	}
	for key := range m.handleDeltas {
		prepared[key] = true
	}
	return prepared
}

func (r *eqRule[T, V, K]) equalityPostingOwner() postingOwnerKey {
	return postingOwnerKey{node: r.nodeID}
}

func (r *notRule[T, V]) equalityPostingOwner() postingOwnerKey {
	return postingOwnerKey{node: r.nodeID}
}
