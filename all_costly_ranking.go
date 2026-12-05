package ruleix

import "github.com/RoaringBitmap/roaring/v2"

//nolint:gocognit,nestif // Keep acquired cache facts and singleton proofs in the same ranking pass.
func (r *allRule[T]) rankCostlyChildren(v T, pool *bitmapPool, rankedChildren []rankedBitmap) bool {
	for i, child := range r.children {
		if rankedChildren[i].card != ^uint64(0) {
			continue
		}
		var bits *roaring.Bitmap
		var estimate uint64
		known := false
		if pool.local != nil {
			if provider := r.childExecution(i).cached; provider != nil {
				if combined, ok := provider.(planningCardinalityProvider[T]); ok {
					bits, estimate, known = combined.probePlanningCardinality(v, pool)
				} else if cached, found := provider.lookupCachedBitmap(v, pool); found {
					bits, estimate, known = cached, cached.GetCardinality(), true
				}
			}
		}
		if !known {
			estimate, known = estimateCardinalityForPlan(child, v, pool)
		}
		if known {
			rankedChildren[i].bits, rankedChildren[i].card = bits, estimate
			if estimate > 1 {
				continue
			}
			if estimate == 0 {
				return false
			}
			if r.directIDComplete {
				if complete, empty := r.checkSingletonTail(v, pool, rankedChildren[i+1:]); complete {
					if empty {
						return false
					}
					break
				}
			}
		} else if checker, ok := child.(cardinalityZeroChecker[T]); ok && checker.isCardinalityZero(v) {
			return false
		}
	}
	return true
}
