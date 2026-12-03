package ruleix

// An empty equality dictionary no longer owns any encoded concrete keys. Start
// its next population from the exact representation instead of retaining a
// terminal hash level left by a previous population. Wildcards are preserved.
func (r *eqRule[T, V, K]) resetEmptyPrecision() Rule[T] {
	if r.quantizer.level == 0 || r.values.sets.Len() != 0 {
		return r
	}
	exact := Include(r.get).newState(&nodeIDAllocator{next: r.nodeID, mutable: true}, nil).(*eqRule[T, V, V])
	exact.wildcard = r.wildcard
	return exact
}

func (r *eqRule[T, V, K]) mutablePrecisionLossy() bool   { return r.quantizer.level != 0 }
func (r *orderedRule[T, V]) mutablePrecisionLossy() bool { return r.build != nil && r.build.quantized }
func (r *betweenRule[T, V]) mutablePrecisionLossy() bool {
	return r.from.mutablePrecisionLossy() || r.until.mutablePrecisionLossy()
}
func (r *compareByRule[T, V]) mutablePrecisionLossy() bool {
	if r.build != nil {
		for _, quantized := range r.build.quantized {
			if quantized {
				return true
			}
		}
	}
	return false
}

func resetMutationPrecision[C any](rule Rule[C]) Rule[C] {
	if reset, ok := rule.(interface{ resetEmptyPrecision() Rule[C] }); ok {
		return reset.resetEmptyPrecision()
	}
	return rule
}
