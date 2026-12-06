package ruleix

import (
	"math/bits"
	"unsafe"
)

// A descriptor borrows immutable endpoint values for the admitted union slots.
// Original bit positions preserve caller masks, output order and exclusion IDs.
type unionBetweenBounds[V any] struct {
	from, until [batchAdaptiveGroupLimit]*V
	slots       [batchAdaptiveGroupLimit]uint64
	fromWild    uint64
	untilWild   uint64
	count       int
}

func (r *smallBetweenRule[T, V]) prepareUnionBounds(ids []uint32, active uint64, bounds *unionBetweenBounds[V]) {
	for active != 0 {
		slot := bits.TrailingZeros64(active)
		bit := uint64(1) << slot
		active &= active - 1
		id := ids[slot]
		var pair uint16
		if uint64(id) < uint64(len(r.bounds.keys)) {
			pair = r.bounds.values[r.bounds.keys[id]]
		}
		a, b := uint8(pair), uint8(pair>>8)
		at := bounds.count
		bounds.count++
		bounds.slots[at] = bit
		if a != 0 {
			bounds.from[at] = &r.from.index.blocks[0].items[a-1].value
		}
		if b != 0 {
			bounds.until[at] = &r.until.index.blocks[0].items[b-1].value
		}
		if r.from.wildcard.Contains(id) {
			bounds.fromWild |= bit
		}
		if r.until.wildcard.Contains(id) {
			bounds.untilWild |= bit
		}
	}
}

func (r *smallBetweenRule[T, V]) unionBoundMask(
	bounds *unionBetweenBounds[V], from, until optionalValue[V],
) uint64 {
	var matches uint64
	for slot := 0; slot < bounds.count; slot++ {
		bit := bounds.slots[slot]
		lower, upper := bounds.from[slot], bounds.until[slot]
		if bounds.fromWild&bit == 0 && (!from.ok || lower == nil || r.from.compare(*lower, from.value) > 0) {
			continue
		}
		if bounds.untilWild&bit != 0 || (until.ok && upper != nil && r.until.compare(*upper, until.value) >= 0) {
			matches |= bit
		}
	}
	return matches
}

// Every incoming mask is a subset of this fixed active union. A cached result
// is complete for that union, even if adjacent equal queries have disjoint masks.
func (r *smallBetweenRule[T, V]) applyUnionBatchMasks(
	values []T, rows []int, ids []uint32, masks []uint64, active uint64, work *batchWork,
) {
	var bounds unionBetweenBounds[V]
	r.prepareUnionBounds(ids, active, &bounds)
	var previous betweenLocalQueryKey[V]
	var result uint64
	ready := false
	if work != nil {
		work.peakScratchBytes = max(work.peakScratchBytes,
			uint64(unsafe.Sizeof(batchScratch{})+unsafe.Sizeof(bounds)+unsafe.Sizeof(previous)+unsafe.Sizeof(result)))
	}
	for i, row := range rows {
		if masks[i] == 0 {
			continue
		}
		// Share one by-value condition snapshot between the endpoint getters.
		// Repeating values[row] adds a second slice-to-temporary copy for large T.
		value := values[row]
		from, hasFrom := r.from.get(value)
		until, hasUntil := r.until.get(value)
		same := ready && previous.hasFrom == hasFrom && previous.hasUntil == hasUntil &&
			(!hasFrom || r.from.compare(from, previous.from) == 0) &&
			(!hasUntil || r.until.compare(until, previous.until) == 0)
		if !same {
			result = r.unionBoundMask(&bounds,
				optionalValue[V]{value: from, ok: hasFrom}, optionalValue[V]{value: until, ok: hasUntil})
			previous = betweenLocalQueryKey[V]{from: from, until: until, hasFrom: hasFrom, hasUntil: hasUntil}
			ready = true
			if work != nil {
				work.maskEvaluations++
			}
		}
		masks[i] &= result
	}
}
