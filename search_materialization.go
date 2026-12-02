package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func prepareRankedAllCandidates[C any](
	root *allRule[C],
	value C,
	pool *bitmapPool,
	rankedChildren []rankedBitmap,
	candidates *roaring.Bitmap,
	metrics *inspectorRuntime,
) bool {
	if rankedChildren[0].card > allCandidateScanLimit {
		first := rankedChildren[0]
		// A small ready posting lets Local validate directly into its result
		// bitmap and retain the ordinary exact-result cache.
		if pool.local != nil && root.directIDComplete && first.bits != nil && first.card <= 2*allCandidateScanLimit {
			var ids []uint32
			if !pool.observeRuntime {
				ids = pool.partial.candidates(first, rankedChildren[1:])
			}
			root.collectValidatedCandidates(value, first.bits, candidates, ids, pool, rankedChildren[1:])
			return !candidates.IsEmpty()
		}
		return root.intersectRankedInOrderObserved(value, candidates, pool, rankedChildren, metrics, nil)
	}
	if rankedChildren[0].bits != nil {
		if root.directIDComplete {
			return true
		}
		return root.materializeUnsupportedRemaining(value, pool, rankedChildren[1:])
	}
	bits := pool.get()
	root.children[rankedChildren[0].childIdx].search(value, bits, pool)
	rankedChildren[0].bits = bits
	rankedChildren[0].card = bits.GetCardinality()
	rankedChildren[0].owned = true
	if rankedChildren[0].card <= allCandidateScanLimit {
		if root.directIDComplete {
			return true
		}
		return root.materializeUnsupportedRemaining(value, pool, rankedChildren[1:])
	}
	return materializeRankedAfterFirst(root, value, pool, rankedChildren, metrics)
}

// collectValidatedCandidates appends accepted candidates to a separate bitmap.
// The source may belong to an immutable posting or to a Local child cache.
func (r *allRule[T]) collectValidatedCandidates(
	v T,
	source, accepted *roaring.Bitmap,
	ids []uint32,
	pool *bitmapPool,
	remaining []rankedBitmap,
) {
	count := source.GetCardinality()
	if ids != nil {
		count = uint64(len(ids))
	}
	// Resolve compact postings only if an ID survives to that operand.
	var resolved [8]candidatePosting
	resolve := pool.local != nil && !pool.observeRuntime && r.executionCounters == nil &&
		count <= 2*allCandidateScanLimit && len(remaining) <= len(resolved)
	r.orderCandidateValidation(count, remaining)
	add := func(id uint32) bool {
		for i, ranked := range remaining {
			var posting *candidatePosting
			if resolve {
				posting = &resolved[i]
			}
			if !r.matchesValidatedCandidate(v, id, pool, ranked, posting) {
				return true
			}
		}
		accepted.Add(id)
		return true
	}
	if ids == nil {
		source.Iterate(add)
	} else {
		for _, id := range ids {
			add(id)
		}
	}
}

func materializeRankedAfterFirst[C any](
	root *allRule[C],
	value C,
	pool *bitmapPool,
	rankedChildren []rankedBitmap,
	metrics *inspectorRuntime,
) bool {
	for i := 1; i < len(rankedChildren); i++ {
		bits := pool.get()
		root.children[rankedChildren[i].childIdx].search(value, bits, pool)
		rankedChildren[i].bits = bits
		rankedChildren[i].card = bits.GetCardinality()
		rankedChildren[i].owned = true
		if bits.IsEmpty() {
			return false
		}
		if i == 1 && shouldPruneBitmapRanges(pool) && bitmapRangesDisjoint(rankedChildren[0].bits, bits) {
			observeRangePruning(metrics, pool)
			return false
		}
	}
	return true
}

func buildAllExclusions[C any](
	rules []exclusionRule[C],
	value C,
	candidates uint64,
	pool *bitmapPool,
) *roaring.Bitmap {
	// Direct exclusion checks only run in appendScannedAllMatches. Bitmap
	// execution always needs an exclusion bitmap, even when the candidate set
	// is below the otherwise profitable direct-lookup limit.
	direct := candidates <= allDirectExclusionScanLimit && candidates <= allCandidateScanLimit
	if len(rules) == 0 || direct {
		return nil
	}
	excluded := pool.get()
	addExclusions(rules, value, excluded, pool)
	return excluded
}

func appendBitmapAllMatches[ID comparable](
	rankedChildren []rankedBitmap,
	excluded *roaring.Bitmap,
	values []ID,
	pool *bitmapPool,
	result []ID,
) []ID {
	// FastAnd can return the final result directly here. The generic All search
	// cannot use it efficiently because it must copy that result into dst.
	var inline [8]*roaring.Bitmap
	if len(rankedChildren) > len(inline) {
		bits := pool.get()
		bits.Or(rankedChildren[0].bits)
		for _, child := range rankedChildren[1:] {
			if bits.IsEmpty() {
				break
			}
			bits.And(child.bits)
		}
		if excluded != nil {
			bits.AndNot(excluded)
		}
		result = appendBitmapValues(bits, values, result)
		pool.put(bits)
		return result
	}
	postings := inline[:len(rankedChildren)]
	for i := range rankedChildren {
		postings[i] = rankedChildren[i].bits
	}
	bits := roaring.FastAnd(postings...)
	if excluded != nil {
		bits.AndNot(excluded)
	}
	result = appendBitmapValues(bits, values, result)
	return result
}

// Below this size Iterate avoids an iterator allocation and its callback cost
// is lower than the batch setup. Wide results benefit substantially from
// decoding IDs in batches.
const manyIteratorCardinalityThreshold = 4 << 10

func appendBitmapValues[ID comparable](bits *roaring.Bitmap, values []ID, result []ID) []ID {
	cardinality := bits.GetCardinality()
	if cardinality < manyIteratorCardinalityThreshold {
		if cardinality <= uint64(cap(result)-len(result)) {
			start := len(result)
			result = result[:start+int(cardinality)]
			chunk, offset := result[start:], 0
			bits.Iterate(func(id uint32) bool {
				chunk[offset] = values[id]
				offset++
				return true
			})
			return result
		}
		bits.Iterate(func(id uint32) bool {
			result = append(result, values[id])
			return true
		})
		return result
	}

	iterator := bits.ManyIterator()
	var ids [256]uint32
	for count := iterator.NextMany(ids[:]); count != 0; count = iterator.NextMany(ids[:]) {
		// Reused destinations already have room. Extend once per decoded chunk
		// instead of checking append capacity for every matching ID.
		if cap(result)-len(result) >= count {
			start := len(result)
			result = result[:start+count]
			chunk := result[start:]
			for j, id := range ids[:count] {
				chunk[j] = values[id]
			}
			continue
		}
		for _, id := range ids[:count] {
			result = append(result, values[id])
		}
	}
	return result
}

func appendScannedAllMatches[C any, ID comparable](
	root *allRule[C],
	rankedChildren []rankedBitmap,
	exclusions []exclusionRule[C],
	excluded *roaring.Bitmap,
	value C,
	values []ID,
	pool *bitmapPool,
	result []ID,
) []ID {
	rankedChildren[0].bits.Iterate(func(id uint32) bool {
		if excluded != nil && excluded.Contains(id) || excluded == nil && isExcluded(exclusions, value, id, pool) {
			return true
		}
		matches := true
		for _, child := range rankedChildren[1:] {
			if child.bits != nil {
				if !child.bits.Contains(id) {
					matches = false
					break
				}
				continue
			}
			if !root.matchesChildID(child.childIdx, value, id, pool) {
				matches = false
				break
			}
		}
		if matches {
			result = append(result, values[id])
		}
		return true
	})
	return result
}

func addExclusions[C any](rules []exclusionRule[C], value C, dst *roaring.Bitmap, pool *bitmapPool) {
	for _, rule := range rules {
		rule.exclude(value, dst, pool)
	}
}

func isExcluded[C any](rules []exclusionRule[C], value C, id uint32, pool *bitmapPool) bool {
	for _, rule := range rules {
		if observed, ok := rule.(*inspectedExclusionRule[C]); ok {
			pool.inspectorObserver(observed.metrics).candidateCheck()
			rule = observed.child
		}
		if rule.isExcluded(value, id) {
			return true
		}
	}
	return false
}

type candidatePosting struct {
	set      *equalitySet
	wildcard *roaring.Bitmap
	checked  bool
}

type candidatePostingResolver[T any] interface {
	resolveCandidatePosting(T) (*equalitySet, *roaring.Bitmap)
}

func (r *allRule[T]) matchesValidatedCandidate(
	v T, id uint32, pool *bitmapPool, ranked rankedBitmap, posting *candidatePosting,
) bool {
	if ranked.bits != nil {
		if r.executionCounters != nil {
			r.executionCounters.containsChecks++
		}
		observeCandidateCheck(r.children[ranked.childIdx], pool)
		return ranked.bits.Contains(id)
	}
	if posting != nil && !posting.checked {
		posting.checked = true
		if equality, ok := r.childExecution(ranked.childIdx).directID.(candidatePostingResolver[T]); ok {
			posting.set, posting.wildcard = equality.resolveCandidatePosting(v)
		}
	}
	if posting != nil && posting.wildcard != nil {
		return posting.wildcard.Contains(id) || posting.set != nil && posting.set.contains(id)
	}
	return r.matchesChildID(ranked.childIdx, v, id, pool)
}
