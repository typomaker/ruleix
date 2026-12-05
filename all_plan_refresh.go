package ruleix

// acquireRefreshedPlan preserves the warm-plan cache admission path after a
// replan. Immutable postings and their counts are already known from ranking;
// only missing Local facts need acquiring. A newly written order needs no
// second validity, selectivity or cardinality-change check.
func (r *allRule[T]) acquireRefreshedPlan(v T, pool *bitmapPool, ranked []rankedBitmap) bool {
	deferCached := false
	planning := len(r.planningProviders) != 0 || !r.planningPrepared
	for i := range ranked {
		if ranked[i].bits == nil {
			child := ranked[i].childIdx
			ranked[i] = rankedBitmap{card: ^uint64(0), childIdx: child}
			if !deferCached {
				ranked[i] = r.cachedLocalPlanChild(v, pool, child)
			}
		}
		if ranked[i].card == 0 {
			return false
		}
		if i == 0 && planning && ranked[i].bits != nil && ranked[i].card <= allCandidateScanLimit &&
			r.directIDComplete && !pool.observeRuntime && r.executionCounters == nil {
			deferCached = true
		}
	}
	if ranked[0].card == ^uint64(0) {
		if estimate, ok := estimateCardinalityForPlan(r.children[ranked[0].childIdx], v, pool, false); ok {
			ranked[0].card = estimate
			return estimate != 0
		}
	}
	return true
}
