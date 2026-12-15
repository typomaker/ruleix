package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// close releases cached search results and returns the internal context to the
// originating Index for reuse. Empty per-node cache structures remain with that
// recyclable context. All plans and query/result state are reset, so its next
// context lifetime starts cold. A closed context must not be used again.
// Repeated calls to close are safe.
func (local *localContext[C, ID]) close() {
	if local == nil || local.closed || local.index == nil {
		return
	}
	local.requireOpen()
	index := local.index
	local.pool.resetLocal()
	if local.observed {
		index.observedLocals.Put(local.pool)
	} else {
		index.locals.Put(local.pool)
	}
	local.index = nil
	local.pool = nil
	local.closed = true
}

func (local *localContext[C, ID]) requireOpen() {
	if local == nil || local.index == nil || local.closed {
		panic("ruleix: closed context")
	}
}

func (ix *Index[C, ID]) search(value C, dst *[]ID, pool *bitmapPool) bool {
	// Build proves this root needs neither observation nor wrapper dispatch.
	if ix.nativeRootFlags&nativeDirectAllRootFlag != 0 {
		before := len(*dst)
		searchAllMatches(ix.root.(*allRule[C]), ix.values, pool, ix.exclusions, value, dst, nil)
		return len(*dst) != before
	}
	// Native execution avoids result bitmaps; broad ordered batches may instead
	// materialize once per repeated key. Inspector wrappers use the paths below.
	if ix.native && !pool.isNativeBatch() {
		return ix.searchNative(value, dst, pool)
	}
	if ix.native && pool.isNativeBatch() && ix.nativeRootFlags&nativePreparedBatchFlag != 0 {
		root := ix.nativeExecutionRoot()
		if source, ok := root.(nativePreparedBatchSource[C]); ok {
			bits, cached := source.prepareNativeBatch(value, pool)
			if !cached {
				return appendPreparedNativeBatch(ix.values, dst, &pool.partial)
			}
			before := len(*dst)
			*dst = appendBitmapValues(bits, ix.values, *dst)
			return len(*dst) != before
		}
	}
	before := len(*dst)
	root, exclusions := ix.root, ix.exclusions
	if pool.observeRuntime {
		root, exclusions = ix.observedRoot, ix.observedExclusions
	}
	if pool.observeRuntime && ix.rootMetrics != nil {
		if root, ok := root.(*allRule[C]); ok {
			metrics := pool.rootInspectorObserver(ix.rootMetrics)
			searchAllMatches(root, ix.values, pool, exclusions, value, dst, ix.rootMetrics)
			metrics.observeCardinality(uint64(len(*dst) - before))
			return len(*dst) != before
		}
	}
	if all, ok := root.(*allRule[C]); ok {
		searchAllMatches(all, ix.values, pool, exclusions, value, dst, nil)
		return len(*dst) != before
	}
	bits := pool.get()
	defer pool.put(bits)
	root.search(value, bits, pool)
	if len(exclusions) != 0 {
		excluded := pool.get()
		addExclusions(exclusions, value, excluded, pool)
		bits.AndNot(excluded)
		pool.put(excluded)
	}
	*dst = appendBitmapValues(bits, ix.values, *dst)
	if pool.observeRuntime && ix.rootMetrics != nil {
		pool.rootInspectorObserver(ix.rootMetrics).observeCardinality(uint64(len(*dst) - before))
	}
	return len(*dst) != before
}

//nolint:gocognit // The specialized execution branches avoid allocations in hot paths.
func searchAllMatches[C any, ID comparable](
	root *allRule[C],
	values []ID,
	pool *bitmapPool,
	exclusions []exclusionRule[C],
	value C,
	dst *[]ID,
	metrics *inspectorRuntime,
) {
	result := *dst
	// Whole-result reuse is safe only for the same query proof and no exclusions.
	// Candidate-mask reuse separately verifies posting identity on every offer.
	if len(exclusions) == 0 {
		if root.geoLimit != 0 && !pool.observeRuntime && root.executionCounters == nil &&
			appendGeoCandidates(root, value, values, dst) {
			return
		}
		if cached := root.loadLocalQueryResult(pool, value); cached != nil {
			for _, id := range cached.ids {
				result = append(result, values[id])
			}
			*dst = result
			return
		}
	}
	if mask := pool.candidateMask; len(exclusions) == 0 && mask != nil && mask.source != nil && !pool.observeRuntime {
		narrow := mask.count <= allCandidateScanLimit && root.narrowMaskPrepared
		if narrow && appendNarrowCandidateMaskMatches(root, value, mask, &pool.partial, values, dst) {
			return
		}
		if !narrow && appendCandidateMaskMatches(root, value, pool, values, dst) {
			return
		}
	}
	var inline [8]rankedBitmap
	var inlineChecked [1]uint64
	var rankedChildren []rankedBitmap
	var buffer *rankedBitmapBuffer
	if len(root.children) > len(inline) || root.equalityClassCount > 64 {
		buffer = pool.getRanked(len(root.children))
		rankedChildren = buffer.items
	} else {
		rankedChildren = inline[:len(root.children)]
	}
	if mask := pool.candidateMask; mask != nil && pool.allPlans == nil &&
		len(exclusions) == 0 && !pool.observeRuntime && root.executionCounters == nil {
		mask.first = emptyRankInProgress
	}
	ranked := root.rankChildren(value, pool, rankedChildren)
	if m := pool.candidateMask; m != nil && m.first == emptyRankInProgress {
		m.first = 0
	}
	if !ranked || len(rankedChildren) == 0 {
		if buffer != nil {
			pool.putRanked(buffer)
		}
		*dst = result
		return
	}
	if len(exclusions) == 0 && pool.candidateMask != nil &&
		(rankedChildren[0].card > allCandidateScanLimit || root.narrowMaskPrepared) {
		root.rememberCandidateMask(pool, value, rankedChildren[0])
	}
	// Dense identity lookup pays for itself while operands are cold. Once the
	// first ranked Local operand is cached, let the ordinary child caches admit
	// the remaining logical operands; stable warm searches then avoid both the
	// class lookup and physical materialization work.
	useEqualityClasses := root.equalityClassCount != 0 &&
		(pool.local == nil || rankedChildren[0].bits == nil)
	if useEqualityClasses && root.native && pool.local != nil && rankedChildren[0].card <= allCandidateScanLimit {
		// Native leaf-cache hits are as ready as cached bitmap postings. Preserve
		// the existing warm-plan choice to skip redundant equality-class lookups.
		if _, cached := cachedCardinality(root.children[rankedChildren[0].childIdx], value, pool); cached {
			useEqualityClasses = false
		}
	}
	if useEqualityClasses {
		checked := inlineChecked[:]
		if buffer != nil {
			words := int((root.equalityClassCount + 63) / 64)
			if cap(buffer.mask) < words {
				buffer.mask = make([]uint64, words)
			} else {
				buffer.mask = buffer.mask[:words]
				clear(buffer.mask)
			}
			checked = buffer.mask
		}
		rankedChildren = root.deduplicateEqualityClasses(value, rankedChildren, checked)
	}
	//nolint:nestif // Keep kernel dispatch and borrowed-buffer release together.
	if root.native && !pool.observeRuntime && root.executionCounters == nil &&
		rankedChildren[0].card <= allCandidateScanLimit {
		if rankedChildren[0].card > 1 && root.orderedCandidates != 0 &&
			root.orderedCandidatesAfter(rankedChildren[0].childIdx) {
			if captured, ok := appendOrderedNativeAll(root, value, rankedChildren, pool, exclusions, values, result); ok {
				root.releaseRanked(pool, rankedChildren)
				if buffer != nil {
					pool.putRanked(buffer)
				}
				*dst = captured
				return
			}
		}
		// Keep the ordinary kernel's result local to its successful return path.
		// Sharing that result with the deferred branch extends its live range.
		if len(rankedChildren) > 2 && rankedChildren[0].isDeferred() {
			if result, ok := appendNativeLazyRanked(root, value, rankedChildren, pool, exclusions, values, result); ok {
				root.releaseRanked(pool, rankedChildren)
				if buffer != nil {
					pool.putRanked(buffer)
				}
				*dst = result
				return
			}
		} else if result, ok := appendNativeRanked(root, value, rankedChildren, pool, exclusions, values, result); ok {
			root.releaseRanked(pool, rankedChildren)
			if buffer != nil {
				pool.putRanked(buffer)
			}
			*dst = result
			return
		}
	}
	// Small candidates favor direct validation; broad sets favor intersection.
	// Estimates may narrow during materialization, so dispatch is reconsidered.
	initiallyBroad := rankedChildren[0].card > allCandidateScanLimit
	var candidates *roaring.Bitmap
	var cachedResult *localAllResult
	if initiallyBroad {
		cachedResult = root.loadLocalResult(pool, rankedChildren)
		if cachedResult == nil {
			candidates = pool.get()
		}
	}
	if cachedResult == nil && !prepareRankedAllCandidates(root, value, pool, rankedChildren, candidates, metrics) {
		if candidates != nil {
			pool.put(candidates)
		}
		root.releaseRanked(pool, rankedChildren)
		if buffer != nil {
			pool.putRanked(buffer)
		}
		*dst = result
		return
	}
	if candidates != nil && cachedResult == nil {
		root.storeLocalResult(pool, rankedChildren, candidates, value)
	}

	excluded := buildAllExclusions(exclusions, value, rankedChildren[0].card, pool)
	broad := rankedChildren[0].card > allCandidateScanLimit
	//nolint:nestif // Broad result assembly keeps ownership and exclusion handling together.
	if broad {
		if candidates != nil || cachedResult != nil {
			if cachedResult != nil && excluded == nil {
				for _, id := range cachedResult.ids {
					result = append(result, values[id])
				}
			} else {
				if cachedResult != nil {
					candidates = pool.get()
					candidates.Or(cachedResult.bits)
				}
				if excluded != nil {
					candidates.AndNot(excluded)
				}
				result = appendBitmapValues(candidates, values, result)
			}
			if candidates != nil {
				pool.put(candidates)
			}
		} else {
			result = appendBitmapAllMatches(rankedChildren, excluded, values, pool, result)
		}
	} else if rankedChildren[0].card > 1 && root.orderedCandidates != 0 &&
		!pool.observeRuntime && root.executionCounters == nil &&
		root.orderedCandidatesAfter(rankedChildren[0].childIdx) {
		// Keep the original scanned kernel inlineable. Acquisition has already
		// measured the bounded source; a source-only ordered child needs no capture.
		result = appendOrderedScannedAll(root, rankedChildren, exclusions, excluded, value, values, pool, result)
	} else {
		result = appendScannedAllMatches(root, rankedChildren, exclusions, excluded, value, values, pool, result)
	}
	if excluded != nil {
		pool.put(excluded)
	}
	root.releaseRanked(pool, rankedChildren)
	if buffer != nil {
		pool.putRanked(buffer)
	}
	*dst = result
}
