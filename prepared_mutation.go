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
		m.cacheRuleFingerprints(original)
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
}

func cloneOrderedMutationRule[T, V any](rule *orderedRule[T, V]) *orderedRule[T, V] {
	clone := *rule
	clone.build = cloneOrderedRuleBuildState(rule.build)
	return &clone
}

func (r *orderedRule[T, V]) prepareMutation(m *indexMutation[T]) func() Rule[T] {
	clone := cloneOrderedMutationRule(r)
	scratch := &indexMutation[T]{removed: m.removed, added: m.added}
	clone.mutate(scratch)
	m.cacheRuleFingerprints(clone)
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
	clone.mutate(scratch)
	m.cacheRuleFingerprints(&clone)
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
	clone.mutate(scratch)
	m.cacheRuleFingerprints(&clone)
	return func() Rule[T] {
		previous := *r
		*r = clone
		m.undo = append(m.undo, func() { *r = previous })
		return r
	}
}
