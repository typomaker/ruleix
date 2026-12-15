package ruleix

import "math/bits"

// Keep source slots unchanged. Each row has its own survivors even when the
// equality posting or the point is shared with another row.
func (r *geoRule[T]) applyCandidateMask(v T, ids []uint32, active uint64) uint64 {
	if active == 0 {
		return 0
	}
	probe := r.prepareGeoProbe(v)
	matched := active
	for active != 0 {
		slot := bits.TrailingZeros64(active)
		active &= active - 1
		if !probe.matches(ids[slot]) {
			matched &^= uint64(1) << slot
		}
	}
	return matched
}

// Local's projection scratch stores equality and interval information only.
// Geographic probes are condition-local and never alias that storage.
func (r *geoRule[T]) applyPackedEqualityMask(v T, ids []uint32, active uint64, _ int, _ *localAllIntersection) uint64 {
	return r.applyCandidateMask(v, ids, active)
}

func (r *geoRule[T]) applyCachedBetweenMask(v T, ids []uint32, active uint64, _ int, _ *localAllIntersection) uint64 {
	return r.applyCandidateMask(v, ids, active)
}

func (r *geoRule[T]) applyBatchMasks(values []T, rows []int, ids []uint32, masks []uint64, work *batchWork) {
	for i, row := range rows {
		active := masks[i]
		if active == 0 {
			continue
		}
		masks[i] = r.applyCandidateMask(values[row], ids, active)
		if work != nil {
			work.maskEvaluations++
			work.candidateChecks += uint64(bits.OnesCount64(active))
		}
	}
}

// Unlike interval endpoints, a point has no dictionary to prepare. Iterating
// just the row's set bits also bounds the work for tiny and sparse unions.
func (r *geoRule[T]) applyTinyBatchMasks(values []T, rows []int, ids []uint32, masks []uint64, work *batchWork) {
	r.applyBatchMasks(values, rows, ids, masks, work)
}

func (r *geoRule[T]) applyRowBatchMasks(values []T, rows []int, ids []uint32, masks []uint64, work *batchWork) {
	r.applyBatchMasks(values, rows, ids, masks, work)
}

func (r *geoRule[T]) applyUnionBatchMasks(
	values []T, rows []int, ids []uint32, masks []uint64, _ uint64, work *batchWork,
) {
	r.applyBatchMasks(values, rows, ids, masks, work)
}
