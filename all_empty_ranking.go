package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Route proofs, cost thresholds and unfavorable cases are catalogued in
// docs/batch-dispatch-audit.md#ordinary-execution-after-fallback. Cached plans
// are query-dependent; Build can freeze capabilities, not arbitrary estimates.
//
//nolint:gocognit // Ranking intentionally keeps the hot-path decisions in one pass.
func (r *allRule[T]) rankChildren(
	v T,
	pool *bitmapPool,
	rankedChildren []rankedBitmap,
) bool {
	refreshLocalPlan := false
	// Before any group creates a plan, both reuse lookups can only miss.
	if pool.local != nil && pool.allPlans != nil {
		if result, reused := r.reuseLocalPlan(v, pool, rankedChildren); reused {
			return result
		}
		// A rejected Local order may populate slots in another child order.
		clear(rankedChildren)
		refreshLocalPlan = r.localPlan(pool) != nil
	}
	// Rank constant-time equality bounds first. If one is already small enough
	// for direct ID validation, ordered cardinalities cannot improve the chosen
	// execution mode and would only repeat their boundary and posting scans.
	cheapBound := ^uint64(0)
	order := r.emptyOrder
	for position := range r.children {
		i := position
		if order != 0 {
			i = int(order&15) - 1
			order >>= 4
		}
		child := r.children[i]
		estimate := ^uint64(0)
		var planningBits *roaring.Bitmap
		var planningFound bool
		if len(r.planningProviders) != 0 || !r.planningPrepared {
			planningBits, planningFound = r.lookupPlanningBitmap(i, child, v)
		}
		if planningFound {
			bits := planningBits
			estimate = bits.GetCardinality()
			rankedChildren[i].bits = bits
			if estimate == 0 {
				rememberEmptyRank(pool, i)
				return false
			}
			cheapBound = min(cheapBound, estimate)
		} else if cheapEstimate, ok := cheapCardinality(child, v); ok {
			estimate = cheapEstimate
			if estimate == 0 {
				rememberEmptyRank(pool, i)
				return false
			}
			cheapBound = min(cheapBound, estimate)
		} else if cheapCardinalityIsZero(child, v) {
			rememberEmptyRank(pool, i)
			return false
		}
		rankedChildren[i].card = estimate
		rankedChildren[i].childIdx = i
	}
	if cheapBound > allCandidateScanLimit && !r.rankCostlyChildren(v, pool, rankedChildren) {
		return false
	}
	singleNative := pool.local != nil && pool.isSingleQuery() && r.native && r.directIDComplete
	if !singleNative || cheapBound > allCandidateScanLimit || len(rankedChildren) < 8 ||
		pool.observeRuntime || r.executionCounters != nil || !deferNarrowNativeOrdering(rankedChildren) {
		// Filter groups are normally small; insertion sort avoids reflection and a
		// closure allocation while preserving schema order for equal estimates.
		for i := 1; i < len(rankedChildren); i++ {
			for j := i; j > 0 && rankedChildren[j].card < rankedChildren[j-1].card; j-- {
				rankedChildren[j], rankedChildren[j-1] = rankedChildren[j-1], rankedChildren[j]
			}
		}
	}
	// A one-condition native scan cannot reuse a plan before its context closes.
	// Keep broad and non-native paths on their established cache admission path.
	if pool.local != nil && (!singleNative || rankedChildren[0].card > allCandidateScanLimit) {
		r.rememberLocalPlan(pool, rankedChildren)
		if refreshLocalPlan {
			return r.acquireRefreshedPlan(v, pool, rankedChildren)
		}
	}
	return true
}
