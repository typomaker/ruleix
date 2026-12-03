package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Writers serialize preparation. Search may read the original leaves while
// this builds touched posting payloads and private ordered block metadata.
// Equality dictionaries are patched only when the Search write lock is held.
func (m *indexMutation[C]) prepare(root Rule[C]) {
	m.prepared = make(map[Rule[C]]func() Rule[C])
	m.fingerprints = nil
	// Policy fitting may change prepared contents. Until its revision events
	// are integrated, leave policy roots on the explicit coarse path.
	if !hasMutableMemoryLimit(root) {
		m.fingerprints = make(map[*roaring.Bitmap]bitmapFingerprint)
	}
	_ = visitPostingOwners(root, func(original Rule[C]) error {
		rule := resetMutationPrecision(original)
		preparer, ok := rule.(interface {
			prepareMutation(*indexMutation[C]) func() Rule[C]
		})
		if !ok {
			panic("ruleix: unsupported mutation preparation")
		}
		m.prepared[original] = preparer.prepareMutation(m)
		return nil
	})
	if m.changed {
		m.cacheSourceFingerprints(root)
	}
}

func cloneOrderedMutationRule[T, V any](rule *orderedRule[T, V]) *orderedRule[T, V] {
	clone := *rule
	clone.build = cloneOrderedRuleBuildState(rule.build)
	return &clone
}

func (r *orderedRule[T, V]) prepareMutation(m *indexMutation[T]) func() Rule[T] {
	clone := cloneOrderedMutationRule(r)
	scratch := &indexMutation[T]{removed: m.removed, added: m.added}
	clone.mutateSelected(scratch, selectOrderedMemberships(m, postingOwnerKey{node: r.nodeID}, &r.index))
	if m.fingerprints != nil && !m.allWildcard(clone.wildcard) {
		prepareOrderedMutationMetadata(&r.index, &clone.index, false)
	}
	if orderedPayloadChanged(r, clone) {
		m.changed = true
		m.cacheRuleFingerprints(clone)
	}
	return func() Rule[T] {
		previous := *r
		*r = *clone
		m.undo = append(m.undo, func() { *r = previous })
		return r
	}
}

func (r *betweenRule[T, V]) prepareMutation(m *indexMutation[T]) func() Rule[T] {
	clone := *r
	clone.from, clone.until = cloneOrderedMutationRule(r.from), cloneOrderedMutationRule(r.until)
	scratch := &indexMutation[T]{removed: m.removed, added: m.added}
	clone.mutateSelected(scratch,
		selectOrderedMemberships(m, postingOwnerKey{node: r.nodeID}, &r.from.index),
		selectOrderedMemberships(m, postingOwnerKey{node: r.nodeID, part: 1}, &r.until.index))
	if m.fingerprints != nil && (!m.allWildcard(clone.from.wildcard) || !m.allWildcard(clone.until.wildcard)) {
		prepareOrderedMutationMetadata(&r.from.index, &clone.from.index, false)
		prepareOrderedMutationMetadata(&r.until.index, &clone.until.index, false)
	}
	if orderedPayloadChanged(r.from, clone.from) || orderedPayloadChanged(r.until, clone.until) {
		m.changed = true
		m.cacheRuleFingerprints(&clone)
	}
	return func() Rule[T] {
		previous := *r
		*r = clone
		m.undo = append(m.undo, func() { *r = previous })
		return r
	}
}

func (r *compareByRule[T, V]) prepareMutation(m *indexMutation[T]) func() Rule[T] {
	clone := *r
	if r.build != nil {
		build := *r.build
		clone.build = &build
	}
	for operator, index := range r.indexes {
		if index != nil {
			copyIndex := *index
			clone.indexes[operator] = &copyIndex
		}
	}
	scratch := &indexMutation[T]{removed: m.removed, added: m.added}
	var selected [5]*orderedMutationSelection
	for operator, index := range r.indexes {
		selected[operator] = selectOrderedMemberships(m, postingOwnerKey{node: r.nodeID, part: uint8(operator)}, index)
	}
	clone.mutateSelected(scratch, selected)
	if m.fingerprints != nil && !m.allWildcard(clone.wildcard) {
		for op, index := range clone.indexes {
			if index != nil {
				prepareOrderedMutationMetadata(r.indexes[op], index, true)
			}
		}
	}
	changed := r.wildcard != clone.wildcard
	for operator, before := range r.indexes {
		changed = changed || orderedIndexChanged(before, clone.indexes[operator])
	}
	if changed {
		m.changed = true
		m.cacheRuleFingerprints(&clone)
	}
	return func() Rule[T] {
		previous := *r
		*r = clone
		m.undo = append(m.undo, func() { *r = previous })
		return r
	}
}

func (m *indexMutation[C]) allWildcard(wildcard *roaring.Bitmap) bool {
	return m.slotsKnown && wildcard.GetCardinality() == m.slots
}
