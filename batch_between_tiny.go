package ruleix

import "unsafe"

// Build proves the small-range kernel bundle before Typed admits this child.
// The adaptive union kernel shares the same immutable endpoint proof.
// Equality operands retain their posting-identity masks at every group size.
type tinyBatchMaskOperand[T any] interface {
	applyRowBatchMasks([]T, []int, []uint32, []uint64, *batchWork)
	applyTinyBatchMasks([]T, []int, []uint32, []uint64, *batchWork)
	applyUnionBatchMasks([]T, []int, []uint32, []uint64, uint64, *batchWork)
}

// Tiny groups amortize no global dictionary search: two direct endpoint checks
// suffice for each source ID. Larger groups retain boundary-class reuse, which
// is valuable when different raw values select the same global boundary pair.
// Borrow immutable stored values so large V does not enlarge the batch frame.
type tinyBetweenBounds[V any] struct {
	from, until         [2]*V
	fromWild, untilWild uint64
}

func (r *smallBetweenRule[T, V]) tinyBounds(ids []uint32) tinyBetweenBounds[V] {
	var bounds tinyBetweenBounds[V]
	for slot, id := range ids {
		var pair uint16
		if uint64(id) < uint64(len(r.bounds.keys)) {
			pair = r.bounds.values[r.bounds.keys[id]]
		}
		a, b := uint8(pair), uint8(pair>>8)
		if a != 0 {
			bounds.from[slot] = &r.from.index.blocks[0].items[a-1].value
		}
		if b != 0 {
			bounds.until[slot] = &r.until.index.blocks[0].items[b-1].value
		}
		if r.from.wildcard.Contains(id) {
			bounds.fromWild |= uint64(1) << slot
		}
		if r.until.wildcard.Contains(id) {
			bounds.untilWild |= uint64(1) << slot
		}
	}
	return bounds
}

func (r *smallBetweenRule[T, V]) tinyBoundMask(
	bounds *tinyBetweenBounds[V], count int, from, until optionalValue[V],
) uint64 {
	var matches uint64
	for slot := 0; slot < count; slot++ {
		bit := uint64(1) << slot
		lower := bounds.from[slot]
		upper := bounds.until[slot]
		if bounds.fromWild&bit == 0 && (!from.ok || lower == nil || r.from.compare(*lower, from.value) > 0) {
			continue
		}
		if bounds.untilWild&bit != 0 || (until.ok && upper != nil && r.until.compare(*upper, until.value) >= 0) {
			matches |= bit
		}
	}
	return matches
}

// Adjacent equal raw queries reuse the full source-group mask. Intersecting
// that mask with each incoming survivor mask avoids reintroducing rejected IDs.
// Typed values live only in this call; nothing is boxed or retained in the index.
func (r *smallBetweenRule[T, V]) applyTinyBatchMasks(
	values []T, rows []int, ids []uint32, masks []uint64, work *batchWork,
) {
	bounds := r.tinyBounds(ids)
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
		from, hasFrom := r.from.get(values[row])
		until, hasUntil := r.until.get(values[row])
		same := ready && previous.hasFrom == hasFrom && previous.hasUntil == hasUntil &&
			(!hasFrom || r.from.compare(from, previous.from) == 0) &&
			(!hasUntil || r.until.compare(until, previous.until) == 0)
		if !same {
			result = r.tinyBoundMask(&bounds, len(ids),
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
