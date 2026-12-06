package ruleix

import "math/bits"

// Between participates in the same bounded All mask protocol as ordered leaves.
// A side is reached only by survivors of the preceding side; its getter and
// boundary remain lazy for wildcard-only inputs and early rejection.
func (r *betweenRule[T, V]) filterOrderedCandidates(
	v T, ids [2 * allCandidateScanLimit]uint32, active uint64,
) uint64 {
	if active != 0 && active&(active-1) == 0 {
		if r.matchesID(v, ids[bits.TrailingZeros64(active)]) {
			return active
		}
		return 0
	}
	if r.compact == nil {
		active = r.from.filterOrderedCandidates(v, ids, active)
		return r.until.filterOrderedCandidates(v, ids, active)
	}
	active = r.filterCompactSide(r.from, r.compact.from.positions, v, ids, active)
	return r.filterCompactSide(r.until, r.compact.until.positions, v, ids, active)
}

func (*betweenRule[T, V]) filterCompactSide(
	side *orderedRule[T, V], positions []uint32, v T, ids [2 * allCandidateScanLimit]uint32, active uint64,
) uint64 {
	var captured bool
	var value optionalValue[V]
	for pending := active; pending != 0; pending &= pending - 1 {
		slot := bits.TrailingZeros64(pending)
		id := ids[slot]
		if side.wildcard.Contains(id) {
			continue
		}
		if !captured {
			value = getOptional(side.get, v)
			captured = true
		}
		if !matchesCapturedCompact(side, positions, value, id) {
			active &^= uint64(1) << slot
		}
	}
	return active
}

func matchesCapturedCompact[T, V any](
	side *orderedRule[T, V], positions []uint32, value optionalValue[V], id uint32,
) bool {
	if !value.ok || uint64(id) >= uint64(len(positions)) || positions[id] == 0 {
		return false
	}
	position := positions[id] - 1
	stored := side.index.blocks[position>>8].items[position&255].value
	order := side.compare(stored, value.value)
	if side.dir == greaterThan {
		return order <= 0
	}
	return order >= 0
}

//nolint:gocognit // Preserve per-ID short circuiting while capturing each reached bound once.
func (r *smallBetweenRule[T, V]) filterOrderedCandidates(
	v T, ids [2 * allCandidateScanLimit]uint32, active uint64,
) uint64 {
	if active != 0 && active&(active-1) == 0 {
		if r.matchesID(v, ids[bits.TrailingZeros64(active)]) {
			return active
		}
		return 0
	}
	var lower, upper optionalValue[V]
	var gotLower, gotUpper bool
	for pending := active; pending != 0; pending &= pending - 1 {
		slot := bits.TrailingZeros64(pending)
		id := ids[slot]
		var pair uint16
		if uint64(id) < uint64(len(r.bounds.keys)) {
			pair = r.bounds.values[r.bounds.keys[id]]
		}
		if !r.from.wildcard.Contains(id) {
			if !gotLower {
				lower = getOptional(r.from.get, v)
				gotLower = true
			}
			if !lower.ok || uint8(pair) == 0 ||
				r.from.compare(r.from.index.blocks[0].items[uint8(pair)-1].value, lower.value) > 0 {
				active &^= uint64(1) << slot
				continue
			}
		}
		if !r.until.wildcard.Contains(id) {
			if !gotUpper {
				upper = getOptional(r.until.get, v)
				gotUpper = true
			}
			if !upper.ok || uint8(pair>>8) == 0 ||
				r.until.compare(r.until.index.blocks[0].items[uint8(pair>>8)-1].value, upper.value) < 0 {
				active &^= uint64(1) << slot
			}
		}
	}
	return active
}

// Ordinary Between has already captured this side for ranking. Reuse it for
// every selected ID, preparing an ordered boundary only if a concrete ID needs it.
func (r *betweenRule[T, V]) matchesCapturedSide(
	side betweenSearchSide[T, V], id uint32, query *orderedCandidateRange, prepared *bool,
) bool {
	if side.rule.wildcard.Contains(id) {
		return true
	}
	if r.compact != nil {
		return matchesCapturedCompact(side.rule, r.compactSide(side.rule).positions, side.value, id)
	}
	if !*prepared {
		*prepared = true
		if side.value.ok {
			*query = side.rule.index.prepareCandidateRange(side.value.value, side.rule.dir == lessThan, true)
		}
	}
	return side.rule.index.matchesCandidateRange(*query, id)
}
