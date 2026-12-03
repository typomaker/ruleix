package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Transaction fingerprints read immutable sources or finalized private payloads.
// Sources may reuse the previous publication's writer-owned live cache.
func (m *indexMutation[C]) cacheFingerprint(bitmap *roaring.Bitmap) {
	if m.fingerprints == nil || bitmap == nil {
		return
	}
	if _, cached := m.fingerprints[bitmap]; cached {
		return
	}
	if source, cached := m.sources[bitmap]; cached {
		m.fingerprints[bitmap] = source.fingerprint()
		return
	}
	cardinality := bitmap.GetCardinality()
	if cardinality < bitmapFingerprintCacheMinCardinality {
		return
	}
	m.fingerprints[bitmap] = bitmapFingerprint{checksum: bitmap.Checksum(), cardinality: cardinality}
}

func (m *indexMutation[C]) cacheRuleFingerprints(rule Rule[C]) {
	if m.fingerprints == nil {
		return
	}
	if source, ok := rule.(interface{ visitMutationBitmaps(func(*roaring.Bitmap)) }); ok {
		source.visitMutationBitmaps(m.cacheFingerprint)
	}
}

func visitEqualityMutationBitmaps[K comparable](index *equalityIndex[K], visit func(*roaring.Bitmap)) {
	index.visitBitmapSets(func(set *equalitySet) { visit(set.bits) })
}

func visitOrderedMutationBitmaps[V any](index *orderedIndex[V], visit func(*roaring.Bitmap)) {
	if index == nil {
		return
	}
	for _, block := range index.blocks {
		visit(block.bits)
		for _, item := range block.items {
			visit(item.bits)
		}
	}
}

func (r *eqRule[T, V, K]) visitMutationBitmaps(visit func(*roaring.Bitmap)) {
	visit(r.wildcard)
	visitEqualityMutationBitmaps(&r.values, visit)
}
func (r *notRule[T, V]) visitMutationBitmaps(visit func(*roaring.Bitmap)) {
	visitEqualityMutationBitmaps(&r.values, visit)
}
func (r *orderedRule[T, V]) visitMutationBitmaps(visit func(*roaring.Bitmap)) {
	visit(r.wildcard)
	visitOrderedMutationBitmaps(&r.index, visit)
}
func (r *betweenRule[T, V]) visitMutationBitmaps(visit func(*roaring.Bitmap)) {
	r.from.visitMutationBitmaps(visit)
	r.until.visitMutationBitmaps(visit)
}
func (r *compareByRule[T, V]) visitMutationBitmaps(visit func(*roaring.Bitmap)) {
	visit(r.wildcard)
	for _, index := range r.indexes {
		visitOrderedMutationBitmaps(index, visit)
	}
}

// Structural ID changes and Inspector-only updates still compile even when
// physical memberships are identical. Their source hashes are also prepared
// before publication; unchanged unobserved batches never need those hashes.
func (m *indexMutation[C]) cacheSourceFingerprints(root Rule[C]) {
	if m.fingerprints == nil {
		return
	}
	_ = visitPostingOwners(root, func(rule Rule[C]) error { m.cacheRuleFingerprints(rule); return nil })
}
