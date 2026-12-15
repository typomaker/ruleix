package ruleix

import "math/bits"

// Singletons cannot share a mask. With two rows setup still dominates for
// at most four candidates. See the crossover sweep in docs/geo-radius.md.
func directGeoGroup(rows int, count uint64) bool {
	return rows == 1 || rows == 2 && count <= 4
}

// Visit only the surviving slots of the already decoded anchor.
// No query getters or filters from the grouping phase need to be replayed.
func (r *allRule[T]) directGeoMask(v T, ids []uint32, anchor int, work *batchWork) uint64 {
	active := batchAllBits(len(ids))
	remaining := uint8(1<<len(r.children)-1) &^ (1 << anchor)
	for _, pending := range [2]uint8{remaining & r.maskEqualityOrder, remaining &^ r.maskEqualityOrder} {
		for pending != 0 {
			child := bits.TrailingZeros8(pending)
			pending &= pending - 1
			if work != nil {
				work.maskEvaluations++
				work.candidateChecks += uint64(bits.OnesCount64(active))
			}
			// Build proved every equality is exact and has no wildcards.
			// The full posting loop is cheaper until the first rejection.
			if r.maskEqualityOrder&(1<<child) != 0 && active == batchAllBits(len(ids)) {
				posting := r.children[child].(candidateMaskSource[T]).candidateMaskPosting(v)
				active = batchEqualityMask(posting, ids, 0)
			} else {
				active = r.children[child].(candidateMaskOperand[T]).applyCandidateMask(v, ids, active)
			}
			if active == 0 {
				return 0
			}
		}
	}
	return active
}
