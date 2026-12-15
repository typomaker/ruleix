package ruleix

import (
	"math/bits"
	"sort"
)

type localCandidateMask struct {
	// The published equality set is immutable. Its identity is checked
	// against every offer before reusing the candidate slots.
	source *equalitySet
	ids    [2 * allCandidateScanLimit]uint32
	// Negative indices record a rejected root operand while source is nil.
	first int
	count uint8
}

type candidateMaskOperand[T any] interface {
	applyCandidateMask(T, []uint32, uint64) uint64
	applyPackedEqualityMask(T, []uint32, uint64, int, *localAllIntersection) uint64
}

// The 8-child ceiling belongs to the Local uint8 operand plan, not uint64
// candidate capacity. Batch admission currently reuses this proof and can
// conservatively reject otherwise suitable 9-child roots; see the dispatch audit.
// Eq, smallBetween and geographic rules implement both capabilities. Build proves both explicitly
// before either public batch route can use an unchecked specialized dispatch.
func (r *allRule[T]) prepareNarrowMaskOperands() {
	r.shortBatchAnchor = 0
	r.geoDirectGroups = false
	if len(r.children) < 2 || len(r.children) > 8 {
		return
	}
	var equality uint8
	for i, child := range r.children {
		if _, ok := child.(candidateMaskOperand[T]); !ok {
			return
		}
		// Reuse existing capability interfaces instead of a new intersection type.
		// This proof is shared by narrow Local and both public batch admissions.
		if _, ok := child.(batchMaskOperand[T]); !ok {
			return
		}
		if _, ok := child.(candidateMaskSource[T]); ok {
			equality |= uint8(1) << i
		} else if _, ok := child.(tinyBatchMaskOperand[T]); !ok {
			// Non-equality operands must also handle tiny groups and sparse rows.
			return
		}
	}
	r.narrowMaskPrepared = equality != 0
	best := uint64(batchCandidateLimit + 1)
	for child, rule := range r.children {
		if source, ok := rule.(batchShortSource[T]); ok {
			if bound := source.batchShortBound(); bound < best {
				best = bound
				r.shortBatchAnchor = uint8(child + 1)
			}
		}
	}

	r.maskEqualityOrder = equality
	// A wildcard or coarsened equality operand can reuse a group-wide mask.
	// Keep it on Typed and reserve direct groups for exact postings.
	r.geoDirectGroups = r.geoLimit != 0 && r.emptyKeys == equality
}

type candidateMaskSource[T any] interface {
	candidateMaskPosting(T) *equalitySet
}

func (r *allRule[T]) rememberCandidateMask(pool *bitmapPool, v T, first rankedBitmap) {
	if pool.observeRuntime || r.executionCounters != nil || first.card > uint64(len(pool.candidateMask.ids)) ||
		(first.card <= allCandidateScanLimit && !r.narrowMaskPrepared) {
		return
	}
	source, ok := r.children[first.childIdx].(candidateMaskSource[T])
	if !ok {
		return
	}
	if !r.narrowMaskPrepared {
		for i, child := range r.children {
			if i == first.childIdx {
				continue
			}
			if _, ok := child.(candidateMaskOperand[T]); !ok {
				return
			}
		}
	}
	posting := source.candidateMaskPosting(v)
	if posting == nil {
		return
	}
	card := posting.cardinality()
	if card == 0 || card > uint64(len(pool.candidateMask.ids)) ||
		(card <= allCandidateScanLimit && !r.narrowMaskPrepared) {
		return
	}
	m := pool.candidateMask
	if pool.partial.projecting {
		pool.partial = localAllIntersection{}
	}
	m.source, m.first, m.count = posting, first.childIdx, uint8(card)
	if posting.bits == nil {
		if posting.data == nil {
			m.ids[0] = posting.single
		} else {
			copy(m.ids[:], posting.smallIDs())
		}
	} else {
		n := 0
		posting.bits.Iterate(func(id uint32) bool {
			m.ids[n] = id
			n++
			return true
		})
	}
}

// After a nonnil source is admitted, immutable eligibility cannot change:
// a later nil posting proves that this operand has no matches for the query.
func (r *eqRule[T, V, K]) candidateMaskPosting(v T) *equalitySet {
	if r.coarsen != nil || !r.wildcard.IsEmpty() {
		return nil
	}
	if value, found := r.get(v); found {
		return r.values.get(r.equalityKey(value))
	}
	return nil
}

func appendCandidateMaskMatches[T any, ID comparable](
	r *allRule[T],
	v T,
	pool *bitmapPool,
	values []ID,
	dst *[]ID,
) bool {
	m := pool.candidateMask
	posting := r.children[m.first].(candidateMaskSource[T]).candidateMaskPosting(v)
	if posting == nil {
		return true
	}
	if posting != m.source {
		m.source = nil
		return false
	}
	ids := m.ids[:m.count]
	mask := (uint64(1) << m.count) - 1
	for i, child := range r.children {
		if i != m.first {
			if r.narrowMaskPrepared && r.maskEqualityOrder&(uint8(1)<<i) == 0 {
				mask = child.(cachedBetweenOperand[T]).applyCachedBetweenMask(v, ids, mask, i, &pool.partial)
			} else {
				mask = child.(candidateMaskOperand[T]).applyCandidateMask(v, ids, mask)
			}
			if mask == 0 {
				return true
			}
		}
	}
	result := *dst
	for mask != 0 {
		slot := bits.TrailingZeros64(mask)
		mask &= mask - 1
		result = append(result, values[ids[slot]])
	}
	*dst = result
	return true
}

func appendNarrowCandidateMaskMatches[T any, ID comparable](
	r *allRule[T],
	v T,
	m *localCandidateMask,
	state *localAllIntersection,
	values []ID,
	dst *[]ID,
) bool {
	posting := r.children[m.first].(candidateMaskSource[T]).candidateMaskPosting(v)
	if posting == nil {
		return true
	}
	if posting != m.source {
		m.source = nil
		return false
	}
	ids := m.ids[:m.count]
	mask := (uint64(1) << m.count) - 1
	active := uint8(1)<<len(r.children) - 1
	active &^= uint8(1) << m.first
	equality := active & r.maskEqualityOrder
	if mask = r.applyPreparedCandidateMask(v, ids, mask, state, equality); mask != 0 {
		mask = r.applyPreparedCandidateMask(v, ids, mask, state, active&^equality)
	}
	result := *dst
	for mask != 0 {
		slot := bits.TrailingZeros64(mask)
		mask &= mask - 1
		result = append(result, values[ids[slot]])
	}
	*dst = result
	return true
}

func (r *allRule[T]) applyPreparedCandidateMask(
	v T,
	ids []uint32,
	mask uint64,
	state *localAllIntersection,
	pending uint8,
) uint64 {
	for pending != 0 && mask != 0 {
		i := bits.TrailingZeros8(pending)
		pending &= pending - 1
		mask = r.children[i].(candidateMaskOperand[T]).applyPackedEqualityMask(v, ids, mask, i, state)
	}
	return mask
}

func (r *eqRule[T, V, K]) applyCandidateMask(v T, ids []uint32, mask uint64) uint64 {
	set, wildcard := r.resolveCandidatePosting(v)
	if set != nil && set.bits != nil && set.capacity != 0 && wildcard.IsEmpty() {
		return set.intersectSlots(ids, mask)
	}
	survivors := uint64(0)
	for mask != 0 {
		slot := bits.TrailingZeros64(mask)
		bit := uint64(1) << slot
		mask &^= bit
		id := ids[slot]
		if wildcard.Contains(id) || (set != nil && set.contains(id)) {
			survivors |= bit
		}
	}
	return survivors
}

func (r *smallBetweenRule[T, V]) applyCandidateMask(v T, ids []uint32, mask uint64) uint64 {
	from, until := r.from, r.until
	// The compiled dictionary uses one-based endpoint positions. Resolve
	// the query's allowed position range once per side for the whole mask.
	var minUpper, maxLower uint16
	if query, ok := from.get(v); ok {
		items := from.index.blocks[0].items
		maxLower = uint16(sort.Search(len(items), func(i int) bool {
			return from.compare(items[i].value, query) > 0
		}))
	}
	if query, ok := until.get(v); ok {
		items := until.index.blocks[0].items
		minUpper = uint16(sort.Search(len(items), func(i int) bool {
			return until.compare(items[i].value, query) >= 0
		}) + 1)
	} else {
		minUpper = 1 << 8
	}
	for active := mask; active != 0; active &= active - 1 {
		slot := bits.TrailingZeros64(active)
		id := ids[slot]
		var pair uint16
		bounds := r.bounds
		if uint64(id) < uint64(len(bounds.keys)) {
			pair = bounds.values[bounds.keys[id]]
		}
		lower, upper := uint16(uint8(pair)), pair>>8
		if ((lower == 0 || lower > maxLower) && !from.wildcard.Contains(id)) ||
			(upper < minUpper && !until.wildcard.Contains(id)) {
			mask &^= uint64(1) << slot
		}
	}
	return mask
}
