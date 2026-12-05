package ruleix

// boundaryCardinalityZeroChecker proves emptiness without counting postings.
// It is separate from the cheap first-pass interfaces: its getter/comparison
// work is worthwhile after finding a singleton, not on every broad search.
type boundaryCardinalityZeroChecker[T any] interface {
	isBoundaryCardinalityZero(T) bool
}

func (r *orderedRule[T, V]) isBoundaryCardinalityZero(v T) bool {
	if !r.wildcard.IsEmpty() {
		return false
	}
	value, present := r.get(v)
	if !present || len(r.index.blocks) == 0 {
		return true
	}
	block := &r.index.blocks[0]
	boundary := block.items[0].value
	if r.dir == lessThan {
		block = &r.index.blocks[len(r.index.blocks)-1]
		boundary = block.items[len(block.items)-1].value
	}
	order := r.compare(value, boundary)
	if order == 0 {
		return !r.inclusive
	}
	if r.dir == greaterThan {
		return order < 0
	}
	return order > 0
}

func (r *betweenRule[T, V]) isBoundaryCardinalityZero(v T) bool {
	return r.from.isBoundaryCardinalityZero(v) || r.until.isBoundaryCardinalityZero(v)
}

// checkSingletonTail preserves ready empty caches and exact boundary proofs.
// An unsupported representation keeps full ranking, including native cached
// cardinalities that do not have a corresponding cached bitmap.
func (r *allRule[T]) checkSingletonTail(
	v T, pool *bitmapPool, ranked []rankedBitmap,
) (complete, empty bool) {
	for i := range ranked {
		if ranked[i].card != ^uint64(0) {
			continue
		}
		childIdx := ranked[i].childIdx
		checker, ok := unwrapExecutionRule(r.children[childIdx]).(boundaryCardinalityZeroChecker[T])
		if !ok {
			return false, false
		}
		//nolint:nestif // Keep exact cached empty proofs inline without extra ranked-value copies.
		if pool.local != nil {
			if provider := r.childExecution(childIdx).cached; provider != nil {
				if bits, found := provider.lookupCachedBitmap(v, pool); found {
					ranked[i].bits, ranked[i].card = bits, bits.GetCardinality()
					if ranked[i].card == 0 {
						return true, true
					}
					continue
				}
			}
		}
		if checker.isBoundaryCardinalityZero(v) {
			return true, true
		}
	}
	return true, false
}
