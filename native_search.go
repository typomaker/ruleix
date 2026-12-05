package ruleix

func (ix *Index[C, ID]) searchNative(value C, dst *[]ID, pool *bitmapPool) bool {
	before := len(*dst)
	root := unwrapExecutionRule(ix.root)
	if all, ok := root.(*allRule[C]); ok {
		searchAllMatches(all, ix.values, pool, ix.exclusions, value, dst, nil)
		return len(*dst) != before
	}
	// Build keeps exclusions under All, whose kernel applies them.
	//nolint:nestif // Dispatch ready bitmaps, singletons and native lists without constructing a result bitmap.
	if ix.nativeEquality {
		candidate, _ := root.(cachedNativeSource[C]).cachedNativeCandidate(value, pool, true)
		if candidate.wildcard == nil || candidate.wildcard.IsEmpty() {
			if candidate.bits != nil {
				*dst = appendBitmapValues(candidate.bits, ix.values, *dst)
			} else if candidate.one {
				*dst = append(*dst, ix.values[candidate.single])
			} else {
				for _, id := range candidate.ids {
					*dst = append(*dst, ix.values[id])
				}
			}
			return len(*dst) != before
		}
		if candidate.wildcardIDs != nil && candidate.bits == nil {
			*dst = appendNativeWildcard(candidate, ix.values, *dst)
			return len(*dst) != before
		}
		var q nativeQuery
		q.addBitmap(candidate.wildcard, pool)
		q.addBitmap(candidate.bits, pool)
		if candidate.one || len(candidate.ids) != 0 {
			q.addFragment(nativeFragment{ids: candidate.ids, single: candidate.single, one: candidate.one})
		}
		*dst = appendNativeValues(&q, ix.values, *dst)
		q.close(pool)
		return len(*dst) != before
	}
	if estimate, ok := root.(cardinalityEstimator[C]); ok && estimate.estimateCardinality(value) <= allCandidateScanLimit {
		q := root.(nativeQuerySource[C]).buildNativeSmallQuery(value, pool)
		var inline [allCandidateScanLimit]uint32
		for _, id := range q.smallSlots(inline[:0]) {
			*dst = append(*dst, ix.values[id])
		}
		q.close(pool)
		return len(*dst) != before
	}
	q := root.(nativeQuerySource[C]).buildNativeQuery(value, pool)
	*dst = appendNativeValues(&q, ix.values, *dst)
	q.close(pool)
	return len(*dst) != before
}
