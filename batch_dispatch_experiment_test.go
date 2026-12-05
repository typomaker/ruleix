package ruleix

import (
	"math/bits"
	"unsafe"
)

// Historical strategy orchestration lives only in tests. Typed delegates to the
// production kernel; other strategies preserve their own eligibility and counters.
func (ix *Index[C, ID]) searchBatchExperiment(
	conditions []C, found [][]ID, strategy batchStrategy, work *batchWork,
) bool {
	if strategy == batchTyped {
		return ix.searchBatch(conditions, found, batchTyped, work)
	}
	if strategy == batchLocal {
		return ix.searchBatch(conditions, found, batchLocal, work)
	}
	if len(conditions) != len(found) {
		panic("ruleix: batch destination length differs from conditions")
	}
	if len(conditions) == 0 {
		return false
	}
	context := ix.batchContext(len(conditions))
	local := &context
	// The factory initializes the request mode; only native batches replace it.
	// Broad standalone native queries can reuse request-local bitmap results.
	// Small or mostly unique keys can pay extra estimation/cache work instead.
	if len(conditions) >= 16 && ix.native && !ix.nativeBounded && !ix.nativeEquality {
		local.pool.searchFlags = nativeBatchFlag
	}
	defer local.close()
	// Build-proved sources avoid speculative planning for 5–15 conditions.
	// Other short shapes keep the established kernel; context and destinations
	// are already valid for the complete request.
	// Floors 5 and 16 are cost heuristics, not semantic requirements. The short
	// path needs a Build-proved globally bounded anchor; see audit short controls.
	if len(conditions) < 16 {
		if len(conditions) >= 5 && strategy == batchTyped {
			if root, ok := ix.root.(*allRule[C]); ok && root.shortBatchAnchor != 0 && !local.observed {
				return ix.searchShortBatch(root, local, conditions, found, work)
			}
		}

		return batchLocalSearch(local, conditions, found, nil, work)
	}
	root, supported := ix.root.(*allRule[C])
	// Incomplete direct matching needs bitmap execution; observed calls must
	// visit instrumented kernels. Neither guard is a speed-only preference.
	if strategy == batchLocal || !supported || !root.directIDComplete || local.observed {
		return batchLocalSearch(local, conditions, found, nil, work)
	}
	// Build's mask capability proves bounded native mask operations for every
	// child. Ordinary ordered/Between ID matchers can be much more expensive
	// than materializing once and reusing Local caches (notably at 32 IDs).
	if strategy == batchTyped && !root.narrowMaskPrepared {
		return batchLocalSearch(local, conditions, found, nil, work)
	}
	matched := false
	for start := 0; start < len(conditions); start += batchWidth {
		end := min(start+batchWidth, len(conditions))
		matched = ix.searchBatchExperimentChunk(
			root, local, conditions[start:end], found[start:end], strategy, work,
		) || matched
	}
	return matched
}

func (ix *Index[C, ID]) searchBatchExperimentChunk(
	root *allRule[C], local *localContext[C, ID], values []C, found [][]ID, strategy batchStrategy, work *batchWork,
) bool {
	anchor, source, card := batchAnchor(root, values[0], work)
	// This first-offer check saves setup; it cannot bound other postings.
	// Wildcards/Lossy anchors cannot supply the exact missing-key proof.
	if anchor < 0 || card > batchCandidateLimit {
		return batchLocalSearch(local, values, found, nil, work)
	}
	scratch := batchScratchPool.Get().(*batchScratch)
	defer func() {
		clear(scratch.postings[:])
		batchScratchPool.Put(scratch)
	}()
	clear(scratch.used[:])
	postings := scratch.postings[:len(values)]
	source.batchPostings(values, postings, work)
	if work != nil {
		work.peakScratchBytes = max(work.peakScratchBytes, uint64(unsafe.Sizeof(batchScratch{})))
	}
	// Legacy experiments require one common posting; Typed groups by exact
	// identity instead. This switch is not reached via another public strategy.
	if strategy != batchSubgroups && strategy != batchCandidates && strategy != batchTyped {
		for _, posting := range postings[1:len(values)] {
			if posting != postings[0] {
				return batchLocalSearch(local, values, found, nil, work)
			}
		}
	}
	matched := false
	used, rows := scratch.used[:], scratch.rows[:]
	for first := range values {
		if used[first] || postings[first] == nil {
			continue
		}
		n := 0
		for i := first; i < len(values); i++ {
			if !used[i] && postings[i] == postings[first] {
				used[i], rows[n] = true, i
				n++
			}
		}
		matched = ix.searchBatchExperimentGroup(
			root, local, values, found, rows[:n], postings[first], anchor, strategy, scratch, work,
		) || matched
	}
	return matched
}

func (ix *Index[C, ID]) searchBatchExperimentGroup(
	root *allRule[C], local *localContext[C, ID], values []C, found [][]ID, rows []int,
	posting *equalitySet, anchor int, strategy batchStrategy, scratch *batchScratch, work *batchWork,
) bool {
	card := posting.cardinality()
	// Required even after the chunk check: a later query can have 65+ IDs.
	if card > batchCandidateLimit {
		return batchLocalSearch(local, values, found, rows, work)
	}
	// For a short group, a global empty proof can cost less than decoding a
	// wide candidate posting and preparing its bound/wildcard masks.
	if strategy == batchTyped && card > 2*allCandidateScanLimit && len(rows) <= 4 &&
		batchEveryEmpty(root, values, rows) {
		return false
	}
	ids := batchPostingIDs(posting, scratch.ids[:0])
	if work != nil {
		work.groups++
	}
	masks := scratch.masks[:len(rows)]
	for i := range len(rows) {
		masks[i] = batchAllBits(len(ids))
	}
	// Only the Typed arm is selected by public Search; other arms retain
	// controlled test comparisons. They are cleanup candidates, not fallbacks.
	switch strategy {
	case batchTyped:
		batchTypedMasks(root, values, rows, ids, masks, anchor, work)
	case batchCandidates:
		batchCandidateMasks(root, values, rows, ids, masks, anchor, work)
	default:
		batchOperandMasks(root, values, rows, ids, masks, anchor, strategy, work)
	}
	// Keep exclusions at the output edge and append in internal insertion order.
	// Empty exclusion lists need no helper call or condition-value transfer.
	matched := false
	for i, row := range rows {
		for mask := masks[i]; mask != 0; mask &= mask - 1 {
			id := ids[bits.TrailingZeros64(mask)]
			if len(ix.exclusions) == 0 || !isExcluded(ix.exclusions, values[row], id, local.pool) {
				found[row] = append(found[row], ix.values[id])
				matched = true
			}
		}
	}
	return matched
}
