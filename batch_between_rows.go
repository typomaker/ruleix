package ruleix

import (
	"math/bits"
	"unsafe"
)

// A singleton raw query evaluates only its surviving slots. A repeated raw
// query uses a complete source mask before the first row is evaluated, so
// disjoint incoming masks do not cause repeated endpoint comparisons.
// Two typed query slots are call-local; each nonempty input row is captured once.
//
//nolint:gocognit,nestif // Consume captured runs here without replaying getters or query comparisons.
func (r *smallBetweenRule[T, V]) applyRowBatchMasks(
	values []T, rows []int, ids []uint32, masks []uint64, work *batchWork,
) {
	var pairs [batchCandidateLimit]uint16
	var fromWild, untilWild uint64
	for slot, id := range ids {
		if uint64(id) < uint64(len(r.bounds.keys)) {
			pairs[slot] = r.bounds.values[r.bounds.keys[id]]
		}
		if r.from.wildcard.Contains(id) {
			fromWild |= uint64(1) << slot
		}
		if r.until.wildcard.Contains(id) {
			untilWild |= uint64(1) << slot
		}
	}
	var keys [batchWidth]uint32
	var results [batchWidth]uint64
	var from, until [2]V
	var hasFrom, hasUntil [2]bool
	if work != nil {
		work.peakScratchBytes = max(work.peakScratchBytes,
			uint64(unsafe.Sizeof(batchScratch{})+unsafe.Sizeof(pairs)+unsafe.Sizeof(keys)+unsafe.Sizeof(results)+
				unsafe.Sizeof(from)+unsafe.Sizeof(until)+unsafe.Sizeof(hasFrom)+unsafe.Sizeof(hasUntil)))
	}
	count, slot, currentAt := 0, 0, 0
	var currentMask uint64
	haveCurrent := false
	for cursor := 0; cursor <= len(rows); cursor++ {
		end := cursor == len(rows)
		nextSlot := (slot + 1) & 1
		nextReady := false
		var nextMask uint64
		if !end {
			nextMask = masks[cursor]
			if nextMask == 0 {
				continue
			}
			value := values[rows[cursor]]
			from[nextSlot], hasFrom[nextSlot] = r.from.get(value)
			until[nextSlot], hasUntil[nextSlot] = r.until.get(value)
			// Missing endpoints require stored wildcards. Constant or empty
			// rows finish here and form a barrier between raw-query runs.
			if !hasFrom[nextSlot] {
				nextMask &= fromWild
			}
			if !hasUntil[nextSlot] {
				nextMask &= untilWild
			}
			if nextMask == 0 || (!hasFrom[nextSlot] && !hasUntil[nextSlot]) {
				masks[cursor] = nextMask
			} else {
				nextReady = true
			}
		}
		if !haveCurrent {
			if end {
				return
			}
			if nextReady {
				haveCurrent = true
				slot, currentAt, currentMask = nextSlot, cursor, nextMask
			}
			continue
		}
		currentSlot := slot & 1
		sameNext := nextReady && hasFrom[nextSlot] == hasFrom[currentSlot] && hasUntil[nextSlot] == hasUntil[currentSlot] &&
			(!hasFrom[nextSlot] || r.from.compare(from[nextSlot], from[currentSlot]) == 0) &&
			(!hasUntil[nextSlot] || r.until.compare(until[nextSlot], until[currentSlot]) == 0)
		var result uint64
		if sameNext || bits.OnesCount64(currentMask) > batchAdaptiveGroupLimit {
			key := r.batchBoundaryKey(from[currentSlot], until[currentSlot], hasFrom[currentSlot], hasUntil[currentSlot])
			result = batchSharedBoundMask(pairs[:len(ids)], key, fromWild, untilWild, keys[:], results[:], &count, work)
		} else {
			result = r.rowBoundMask(pairs[:len(ids)], currentMask, fromWild, untilWild,
				&from[currentSlot], &until[currentSlot], hasFrom[currentSlot], hasUntil[currentSlot])
			if work != nil {
				work.maskEvaluations++
			}
		}
		masks[currentAt] = currentMask & result
		if sameNext {
			// The lookahead is already captured. Consume equal values against
			// this complete mask; no row repeats getters or boundary searches.
			masks[cursor] = nextMask & result
			haveCurrent = false
			baseFrom, baseUntil := from[currentSlot], until[currentSlot]
			baseHasFrom, baseHasUntil := hasFrom[currentSlot], hasUntil[currentSlot]
			fromCompare, untilCompare := r.from.compare, r.until.compare
			for cursor++; cursor < len(rows); cursor++ {
				active := masks[cursor]
				if active == 0 {
					continue
				}
				value := values[rows[cursor]]
				queryFrom, queryHasFrom := r.from.get(value)
				queryUntil, queryHasUntil := r.until.get(value)
				same := queryHasFrom == baseHasFrom && queryHasUntil == baseHasUntil &&
					(!queryHasFrom || fromCompare(queryFrom, baseFrom) == 0) &&
					(!queryHasUntil || untilCompare(queryUntil, baseUntil) == 0)
				if same {
					masks[cursor] = active & result
					continue
				}
				if !queryHasFrom {
					active &= fromWild
				}
				if !queryHasUntil {
					active &= untilWild
				}
				if active == 0 || (!queryHasFrom && !queryHasUntil) {
					masks[cursor] = active
				} else {
					from[nextSlot], until[nextSlot] = queryFrom, queryUntil
					hasFrom[nextSlot], hasUntil[nextSlot] = queryHasFrom, queryHasUntil
					haveCurrent = true
					slot, currentAt, currentMask = nextSlot, cursor, active
				}
				break
			}
			if cursor == len(rows) {
				return
			}
			continue
		}
		if end {
			return
		}
		if !nextReady {
			haveCurrent = false
			continue
		}
		haveCurrent = true
		slot, currentAt, currentMask = nextSlot, cursor, nextMask
	}
}

func (r *smallBetweenRule[T, V]) rowBoundMask(
	pairs []uint16, active, fromWild, untilWild uint64, from, until *V, hasFrom, hasUntil bool,
) uint64 {
	// Small-bound Build proof guarantees one nonempty block on each side.
	// Borrow the immutable dictionaries and comparators once for this row.
	fromItems, untilItems := r.from.index.blocks[0].items, r.until.index.blocks[0].items
	fromCompare, untilCompare := r.from.compare, r.until.compare
	var matches uint64
	for active != 0 {
		slot := bits.TrailingZeros64(active)
		bit := uint64(1) << slot
		active &= active - 1
		pair := pairs[slot]
		a, b := uint8(pair), uint8(pair>>8)
		if fromWild&bit == 0 && (!hasFrom || a == 0 ||
			fromCompare(fromItems[a-1].value, *from) > 0) {
			continue
		}
		if untilWild&bit != 0 || (hasUntil && b != 0 &&
			untilCompare(untilItems[b-1].value, *until) >= 0) {
			matches |= bit
		}
	}
	return matches
}

// Every published class result covers the complete original source group.
func batchSharedBoundMask(
	pairs []uint16, key uint32, fromWild, untilWild uint64,
	keys []uint32, results []uint64, count *int, work *batchWork,
) uint64 {
	for class := *count - 1; class >= 0; class-- {
		if keys[class] == key {
			return results[class]
		}
	}
	result := batchBoundMask(pairs, key, fromWild, untilWild)
	class := *count
	keys[class], results[class] = key, result
	*count = class + 1
	if work != nil {
		work.maskEvaluations++
	}
	return result
}
