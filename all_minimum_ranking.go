package ruleix

// The caller proves a fresh, narrow, unobserved one-condition native group.
// Sorted groups need no marker or record copies. A rejected deferred path never
// makes a broad group pay for an additional full minimum scan.
func deferNarrowNativeOrdering(ranked []rankedBitmap) bool {
	position := 1
	for position < len(ranked) && ranked[position].card >= ranked[position-1].card {
		position++
	}
	if position == len(ranked) {
		return ranked[0].card <= allCandidateScanLimit
	}
	first := 0
	for i := position; i < len(ranked); i++ {
		if ranked[i].card < ranked[first].card {
			first = i
		}
	}
	if ranked[first].card > allCandidateScanLimit {
		return false
	}
	if first != 0 {
		source := ranked[first]
		copy(ranked[1:first+1], ranked[:first])
		ranked[0] = source
	}
	ranked[0].flags = rankedDeferredFlag
	return true
}
