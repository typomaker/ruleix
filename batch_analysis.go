package ruleix

func batchMask[T any](root *allRule[T], child int, value T, ids []uint32, active uint64, work *batchWork) uint64 {
	if work != nil {
		work.maskEvaluations++
	}
	if operand, ok := root.children[child].(candidateMaskOperand[T]); ok {
		return operand.applyCandidateMask(value, ids, active)
	}
	matcher := root.execution[child].directID
	var matches uint64
	for i, id := range ids {
		bit := uint64(1) << i
		if active&bit == 0 {
			continue
		}
		if work != nil {
			work.candidateChecks++
		}
		if matcher.matchesID(value, id) {
			matches |= bit
		}
	}
	return matches
}
