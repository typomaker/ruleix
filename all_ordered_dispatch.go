package ruleix

// A single ordered child's one-based ordinal fits existing All padding. 255
// denotes multiple children or an ordinal beyond this byte's exact capacity;
// those rare cases inspect immutable execution descriptors instead of wrapping.
const multipleOrderedCandidates = ^uint8(0)

func (r *allRule[T]) orderedCandidatesAfter(source int) bool {
	if r.orderedCandidates != multipleOrderedCandidates {
		return r.orderedCandidates != 0 && int(r.orderedCandidates) != source+1
	}
	return r.otherOrderedCandidate(source)
}

func (r *allRule[T]) otherOrderedCandidate(source int) bool {
	for i := range r.children {
		if i == source {
			continue
		}
		if _, ok := r.childExecution(i).directID.(orderedCandidateOperand[T]); ok {
			return true
		}
	}
	return false
}

func (r *allRule[T]) orderedCandidatesIn(remaining []rankedBitmap) bool {
	if r.orderedCandidates == multipleOrderedCandidates {
		return r.anyOrderedCandidate(remaining)
	}
	for _, child := range remaining {
		if r.orderedCandidates != 0 && child.childIdx+1 == int(r.orderedCandidates) {
			return true
		}
	}
	return false
}

func (r *allRule[T]) anyOrderedCandidate(remaining []rankedBitmap) bool {
	for _, child := range remaining {
		if _, ok := r.childExecution(child.childIdx).directID.(orderedCandidateOperand[T]); ok {
			return true
		}
	}
	return false
}
