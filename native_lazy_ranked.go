package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Acquire the next smallest operand first. A rejection avoids sorting the
// unreached tail. Once any ID survives that check, sort the tail once instead
// of repeatedly selecting minima. Both paths preserve the original order.
//
//nolint:gocognit // Keep rejection and the one-time tail sort in one allocation-free kernel.
func appendNativeLazyRanked[C any, ID comparable](
	root *allRule[C], value C, ranked []rankedBitmap, pool *bitmapPool,
	exclusions []exclusionRule[C], values []ID, result []ID,
) ([]ID, bool) {
	var inline [allCandidateScanLimit]uint32
	ids, ok := nativeRankedSlots(root.children[ranked[0].childIdx], value, ranked[0], pool, inline[:0])
	if !ok {
		return result, false
	}
	var resolved [8]nativePosting
	var wildcards [8]*roaring.Bitmap
	var checked, ready [8]bool
	selectNextNativeOperand(ranked[1:])
	ordered := false
	for _, id := range ids {
		accepted := true
		for pos := range ranked[1:] {
			if pos > 0 && !ordered {
				sortNativeOperandTail(ranked[2:])
				ordered = true
			}
			remaining := ranked[pos+1]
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
