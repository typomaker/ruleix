package ruleix

import (
	"math/bits"

	"github.com/RoaringBitmap/roaring/v2"
)

func appendOrderedNativeAll[C any, ID comparable](
	root *allRule[C], value C, ranked []rankedBitmap, pool *bitmapPool,
	exclusions []exclusionRule[C], values []ID, result []ID,
) ([]ID, bool) {
	var inline [allCandidateScanLimit]uint32
	ids, ok := nativeRankedSlots(root.children[ranked[0].childIdx], value, ranked[0], pool, inline[:0])
	if !ok {
		return result, false
	}
	active := uint64(1)<<len(ids) - 1
	remaining := ranked[1:]
	if len(ranked) > 2 && ranked[0].isDeferred() {
		selectNextNativeOperand(remaining)
		active = root.filterOrderedAllCandidates(value, ids, active, remaining[:1], pool)
		if active == 0 {
			return result, true
		}
		sortNativeOperandTail(remaining[1:])
		remaining = remaining[1:]
	}
	active = root.filterOrderedAllCandidates(value, ids, active, remaining, pool)
	for active != 0 {
		slot := bits.TrailingZeros64(active)
		active &= active - 1
		id := ids[slot]
		if !isExcluded(exclusions, value, id, pool) {
			result = append(result, values[id])
		}
	}
	return result, true
}

func (r *allRule[T]) collectOrderedCandidates(
	value T, source, accepted *roaring.Bitmap, ids []uint32, pool *bitmapPool, remaining []rankedBitmap,
) {
	var inline [2 * allCandidateScanLimit]uint32
	if ids == nil {
		ids = inline[:0]
		source.Iterate(func(id uint32) bool { ids = append(ids, id); return true })
	}
	active := r.filterOrderedAllCandidates(value, ids, uint64(1)<<len(ids)-1, remaining, pool)
	for active != 0 {
		slot := bits.TrailingZeros64(active)
		active &= active - 1
		accepted.Add(ids[slot])
	}
}

func appendOrderedScannedAll[C any, ID comparable](
	root *allRule[C], ranked []rankedBitmap, exclusions []exclusionRule[C], excluded *roaring.Bitmap,
	value C, values []ID, pool *bitmapPool, result []ID,
) []ID {
	var inline [allCandidateScanLimit]uint32
	ids := inline[:0]
	ranked[0].bits.Iterate(func(id uint32) bool {
		if excluded != nil && excluded.Contains(id) || excluded == nil && isExcluded(exclusions, value, id, pool) {
			return true
		}
		ids = append(ids, id)
		return true
	})
	active := root.filterOrderedAllCandidates(value, ids, uint64(1)<<len(ids)-1, ranked[1:], pool)
	for active != 0 {
		slot := bits.TrailingZeros64(active)
		active &= active - 1
		result = append(result, values[ids[slot]])
	}
	return result
}
