package ruleix

// A single native request never reuses a narrow plan in a later condition.
func (r *allRule[T]) selectSingleSource(pool *bitmapPool, ranked []rankedBitmap) bool {
	if !pool.isSingleQuery() || !r.native || !r.directIDComplete || pool.observeRuntime || r.executionCounters != nil {
		return false
	}
	first := 0
	for i := 1; i < len(ranked); i++ {
		if ranked[i].card < ranked[first].card {
			first = i
		}
	}
	if ranked[first].card > allCandidateScanLimit {
		return false
	}
	source := ranked[first]
	copy(ranked[1:first+1], ranked[:first])
	ranked[0] = source
	ranked[0].flags = rankedDeferredFlag
	return true
}
