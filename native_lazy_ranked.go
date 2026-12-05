package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Filter the whole small ID group by the next smallest operand. If survivors
// remain, sort the tail once and use a plain validation loop. This avoids
// per-ID sorting state while retaining the original cardinality check order.
// Rejection before the tail favors this route; survivors still pay tail sorting.
// Admission is limited to narrow native deferred plans in index_search.go.
//
//nolint:gocognit // Keep bounded filtering and survivor validation in one allocation-free kernel.
func appendNativeLazyRanked[C any, ID comparable](
	root *allRule[C], value C, ranked []rankedBitmap, pool *bitmapPool,
	exclusions []exclusionRule[C], values []ID, result []ID,
) ([]ID, bool) {
	var inline [allCandidateScanLimit]uint32
	ids, ok := nativeRankedSlots(root.children[ranked[0].childIdx], value, ranked[0], pool, inline[:0])
	if !ok {
		return result, false
	}
	selectNextNativeOperand(ranked[1:])
	first := ranked[1]
	var survivors [allCandidateScanLimit]uint32
	passed := survivors[:0]
	//nolint:nestif // Keep ready bitmap and native posting lanes together for bounded filtering.
	if first.bits != nil {
		for _, id := range ids {
			if first.bits.Contains(id) {
				passed = append(passed, id)
			}
		}
	} else {
		posting, wildcard, ready := resolveNativePosting(root.children[first.childIdx], value, pool)
		for _, id := range ids {
			var matched bool
			if ready {
				matched = (wildcard != nil && wildcard.Contains(id)) || posting.contains(id)
			} else {
				matched = root.matchesChildID(first.childIdx, value, id, pool)
			}
			if matched {
				passed = append(passed, id)
			}
		}
	}
	if len(passed) == 0 {
		return result, true
	}
	sortNativeOperandTail(ranked[2:])
	var resolved [8]nativePosting
	var wildcards [8]*roaring.Bitmap
	var checked, ready [8]bool
	for _, id := range passed {
		accepted := true
		for pos, remaining := range ranked[2:] {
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

func selectNextNativeOperand(remaining []rankedBitmap) {
	first := 0
	for i := 1; i < len(remaining); i++ {
		if remaining[i].card < remaining[first].card {
			first = i
		}
	}
	next := remaining[first]
	copy(remaining[1:first+1], remaining[:first])
	remaining[0] = next
}

func sortNativeOperandTail(remaining []rankedBitmap) {
	for i := 1; i < len(remaining); i++ {
		for j := i; j > 0 && remaining[j].card < remaining[j-1].card; j-- {
			remaining[j], remaining[j-1] = remaining[j-1], remaining[j]
		}
	}
}
