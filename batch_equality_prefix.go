package ruleix

// Keep typed query values and prefix admission outside the ordinary class loop.
// A mismatch is consumed once and then returns to the established lookup path;
// distinct groups pay at most one raw equality comparison, not one per row.
func applyEqualityPrefix[T any, V comparable, K comparable](
	r *eqRule[T, V, K], values []T, rows []int, ids []uint32, masks []uint64, wildcard uint64,
	postings []*equalitySet, results []uint64, work *batchWork,
) (int, int) {
	var previous V
	var previousPresent bool
	ready := false
	for i, row := range rows {
		if masks[i] == 0 {
			continue
		}
		value, present := r.get(values[row])
		if ready && present == previousPresent && (!present || value == previous) {
			masks[i] &= results[0]
			continue
		}
		var posting *equalitySet
		if present {
			posting = r.values.get(r.equalityKey(value))
		}
		class := 0
		if ready && posting != postings[0] {
			class = 1
		}
		if !ready || class == 1 {
			postings[class] = posting
			results[class] = batchEqualityMask(posting, ids, wildcard)
			if work != nil {
				work.maskEvaluations++
			}
		}
		masks[i] &= results[class]
		if ready {
			return i + 1, class + 1
		}
		previous, previousPresent, ready = value, present, true
	}
	if ready {
		return len(rows), 1
	}
	return len(rows), 0
}
