package ruleix

import "github.com/RoaringBitmap/roaring/v2"

//nolint:gocognit // Keep native posting resolution and rejection in one allocation-free kernel.
func appendNativeRanked[C any, ID comparable](
	root *allRule[C], value C, ranked []rankedBitmap, pool *bitmapPool,
	exclusions []exclusionRule[C], values []ID, result []ID,
) ([]ID, bool) {
	if len(ranked) > 2 && ranked[0].lazy {
		return appendNativeLazyRanked(root, value, ranked, pool, exclusions, values, result)
	}
	var inline [allCandidateScanLimit]uint32
	ids, ok := nativeRankedSlots(root.children[ranked[0].childIdx], value, ranked[0], pool, inline[:0])
	if !ok {
		return result, false
	}
	var resolved [8]nativePosting
	var wildcards [8]*roaring.Bitmap
	var checked, ready [8]bool
	for _, id := range ids {
		accepted := true
		for pos, remaining := range ranked[1:] {
			if remaining.bits != nil {
				if !remaining.bits.Contains(id) {
					accepted = false
					break
				}
				continue
			}
			if pos < len(resolved) && !checked[pos] {
				resolved[pos], wildcards[pos], ready[pos] = resolveNativePosting(root.children[remaining.childIdx], value, pool)
				checked[pos] = true
			}
			if pos < len(resolved) && ready[pos] {
				if (wildcards[pos] == nil || !wildcards[pos].Contains(id)) && !resolved[pos].contains(id) {
					accepted = false
					break
				}
			} else if !root.matchesChildID(remaining.childIdx, value, id, pool) {
				accepted = false
				break
			}
		}
		if accepted && !isExcluded(exclusions, value, id, pool) {
			result = append(result, values[id])
		}
	}
	return result, true
}
func nativeRankedSlots[C any](
	r Rule[C], value C, ranked rankedBitmap, pool *bitmapPool, slots []uint32,
) ([]uint32, bool) {
	if ranked.bits != nil {
		ranked.bits.Iterate(func(id uint32) bool { slots = append(slots, id); return true })
		return slots, true
	}
	candidate, wildcard, ok := resolveNativePosting(r, value, pool)
	if ok && (wildcard == nil || wildcard.IsEmpty()) {
		if candidate.bits != nil {
			candidate.bits.Iterate(func(id uint32) bool { slots = append(slots, id); return true })
			return slots, true
		}
		if candidate.one {
			return append(slots, candidate.single), true
		}
		return candidate.ids, true
	}
	source, ok := unwrapExecutionRule(r).(nativeQuerySource[C])
	if !ok {
		return slots, false
	}
	q := source.buildNativeSmallQuery(value, pool)
	slots = q.smallSlots(slots)
	q.close(pool)
	return slots, true
}
