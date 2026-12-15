package ruleix

import (
	"math/bits"
	"sync"
	"unsafe"
)

// Search appends the matches for conditions[i] to found[i], preserving
// first-insertion ID order and existing destination elements. The outer slices
// must have equal lengths; a mismatch panics before any result is changed.
// Search returns whether this call appended any matches. Existing destination
// contents do not count. Empty batches return false. Each call owns its context.
// Callers must not concurrently mutate inputs
// or destinations, and destination backing arrays must not overlap.
func (ix *Index[C, ID]) Search(conditions []C, found [][]ID) bool {
	return ix.searchBatch(conditions, found, batchTyped, nil)
}

// Production keeps Typed and the ordinary Local fallback as its two modes.
// Historical analysis algorithms and their dispatch exist only in tests.
type batchStrategy uint8

const (
	batchLocal batchStrategy = 0
	batchTyped batchStrategy = 7
)

// Width bounds request scratch; the candidate limit is a hard uint64 capacity,
// not a performance threshold. Each group must independently satisfy it.
const batchWidth = 128
const batchCandidateLimit = 64

type batchWork struct {
	anchorLookups, keyCaptures, keyComparisons uint64
	maskEvaluations, candidateChecks           uint64
	groups, fallbackOffers                     uint64
	peakScratchBytes                           uint64
}

// Scratch is representation-only and shared across index types. Reset drops all
// posting references before recycling, so it cannot retain an originating Index.
type batchScratch struct {
	postings [batchWidth]*equalitySet
	used     [batchWidth]bool
	rows     [batchWidth]int
	ids      [batchCandidateLimit]uint32
	masks    [batchWidth]uint64
}

var batchScratchPool = sync.Pool{New: func() any { return new(batchScratch) }}

type batchPostingSource[T any] interface {
	candidateMaskSource[T]
	batchPostings([]T, []*equalitySet, *batchWork)
}

// Capabilities come from All's existing Build-prepared execution descriptors.
// No batch-specific state is retained in an Index or a recycled Local.
func (ix *Index[C, ID]) searchBatch(conditions []C, found [][]ID, strategy batchStrategy, work *batchWork) bool {
	if len(conditions) != len(found) {
		panic("ruleix: batch destination length differs from conditions")
	}
	if len(conditions) == 0 {
		return false
	}
	context := ix.batchContext(len(conditions))
	local := &context
	// The factory initializes the request strategy; only native batches replace it.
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
		matched = ix.searchBatchChunk(root, local, conditions[start:end], found[start:end], strategy, work) || matched
	}
	return matched
}

func batchLocalSearch[C any, ID comparable](
	local *localContext[C, ID], values []C, found [][]ID, rows []int, work *batchWork,
) bool {
	matched := false
	if rows == nil {
		for i, value := range values {
			matched = local.index.search(value, &found[i], local.pool) || matched
		}
		if work != nil {
			work.fallbackOffers += uint64(len(values))
		}
		return matched
	}
	for _, row := range rows {
		matched = local.index.search(values[row], &found[row], local.pool) || matched
	}
	if work != nil {
		work.fallbackOffers += uint64(len(rows))
	}
	return matched
}

func (ix *Index[C, ID]) searchBatchChunk(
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
	postings := scratch.postings[:len(values)]
	source.batchPostings(values, postings, work)
	if work != nil {
		work.peakScratchBytes = max(work.peakScratchBytes, uint64(unsafe.Sizeof(batchScratch{})))
	}

	// Keep classification independent of condition/ID types and leave the legacy
	// scan/filter loop intact when a bounded probe cannot justify arranging rows.
	// Find the first live posting here so an all-empty chunk needs no helper call.
	firstRow := 0
	var firstPosting *equalitySet
	for firstRow < len(postings) {
		firstPosting = postings[firstRow]
		if firstPosting != nil {
			break
		}
		firstRow++
	}
	if firstRow == len(postings) {
		return false
	}
	groups, firstPosting := batchPreparePostingGroups(postings, firstRow, firstPosting, &scratch.rows, &scratch.used, work)
	if groups >= 0 {
		matched, from := false, 0
		for _, posting := range postings[:groups] {
			end := scratch.rows[from] >> batchGroupRowBits
			scratch.rows[from] &= batchGroupRowMask
			matched = ix.searchBatchGroup(root, local, values, found,
				scratch.rows[from:end], posting, anchor, strategy, scratch, work) || matched
			from = end
		}
		return matched
	}
	// The helper has completed the first group and rewritten every later mark.
	// Consume it once, then retain the original bool-marked loop for other groups.
	matched := ix.searchBatchGroup(root, local, values, found,
		scratch.rows[:-groups], firstPosting, anchor, strategy, scratch, work)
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
		matched = ix.searchBatchGroup(
			root, local, values, found, rows[:n], postings[first], anchor, strategy, scratch, work,
		) || matched
	}
	return matched
}

// Only exact equality without wildcard rows proves that a missing posting is
// empty. The capability is established from immutable Build-prepared rules.
func batchAnchor[T any](root *allRule[T], value T, work *batchWork) (int, batchPostingSource[T], uint64) {
	best, size := -1, ^uint64(0)
	var source batchPostingSource[T]
	for i, child := range root.children {
		proof, ok := child.(emptyKeyOperand[T])
		if !ok || !proof.supportsEmptyKeyCheck() {
			continue
		}
		operand, ok := child.(batchPostingSource[T])
		if !ok {
			continue
		}
		if work != nil {
			work.anchorLookups++
		}
		posting := operand.candidateMaskPosting(value)
		card := uint64(0)
		if posting != nil {
			card = posting.cardinality()
		}
		if card < size {
			best, size, source = i, card, operand
		}
		if card == 0 {
			break
		}
	}
	return best, source, size
}

func batchPostingIDs(posting *equalitySet, dst []uint32) []uint32 {
	if posting.bits != nil {
		posting.bits.Iterate(func(id uint32) bool {
			dst = append(dst, id)
			return true
		})
		return dst
	}
	if posting.data != nil {
		return append(dst, posting.smallIDs()...)
	}
	return append(dst, posting.single)
}

func batchAllBits(count int) uint64 { return ^uint64(0) >> (64 - count) }

func (ix *Index[C, ID]) searchBatchGroup(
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
	// Only the two core policies are valid here. Preserve Local fallback for a
	// non-Typed group; historical algorithms are selected solely by test code.
	switch strategy {
	case batchTyped:
		// The source group is fixed across all operands. Decide once here,
		// keeping tiny dispatch out of the legacy wide operand loop.
		if root.geoDirectGroups && directGeoGroup(len(rows), card) {
			for i, row := range rows {
				masks[i] = root.directGeoMask(values[row], ids, anchor, work)
			}
		} else if card <= 2 {
			batchTypedTinyMasks(root, values, rows, ids, masks, anchor, work)
		} else if root.orderedCandidates != 0 {
			batchTypedAdaptiveGroups(root, values, rows, ids, masks, anchor, work)
		} else {
			batchTypedMasks(root, values, rows, ids, masks, anchor, work)
		}
	default:
		return batchLocalSearch(local, values, found, rows, work)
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

func batchEveryEmpty[T any](root *allRule[T], values []T, rows []int) bool {
	for _, row := range rows {
		if !root.isCardinalityZero(values[row]) {
			return false
		}
	}
	return true
}
