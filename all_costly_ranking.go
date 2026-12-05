package ruleix

//nolint:gocognit,nestif // Keep acquired cache facts and singleton proofs in the same ranking pass.
func (r *allRule[T]) rankCostlyChildren(v T, pool *bitmapPool, rankedChildren []rankedBitmap) bool {
	for i, child := range r.children {
		if rankedChildren[i].card != ^uint64(0) {
			continue
		}
		bitmapMiss := false
		// Cache-aware ranking avoids copying acquired bitmap facts.
		if pool.local != nil {
			if provider := r.childExecution(i).cached; provider != nil {
				if bits, found := provider.lookupCachedBitmap(v, pool); found {
					rankedChildren[i].bits = bits
					rankedChildren[i].card = bits.GetCardinality()
					if rankedChildren[i].card <= 1 {
						if rankedChildren[i].card == 0 {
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
					}
					continue
				}
				bitmapMiss = true
			}
		}
		if estimate, ok := estimateCardinalityForPlan(child, v, pool, bitmapMiss); ok {
			if estimate > 1 {
				rankedChildren[i].card = estimate
				continue
			}
			if estimate == 0 {
				return false
			}
			rankedChildren[i].card = estimate
			// Preserve cheap boundary/cache empty proofs before skipping
			// counts that cannot improve a singleton source.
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
