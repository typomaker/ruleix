package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// finishIndex prepares search metadata over the existing postings. Mutable indexes
// retain the unoptimized logical tree so later inserts can revive empty operands.
//
//nolint:gocognit // Search compilation preserves the existing ordered ownership pipeline.
func finishIndex[C any, ID comparable](ix *Index[C, ID], ids *nodeIDAllocator,
	statistics buildStatistics, collectStatistics, hasMemoryLimit bool, accountingErr error,
	options buildOptions,
) (*Index[C, ID], buildStatistics, error) {
	var prepared *bitmapSearchPreparation
	if ix.mutable && !hasMemoryLimit {
		prepared = &bitmapSearchPreparation{done: make(map[*roaring.Bitmap]struct{})}
		prepared.reuse = options.preparedFingerprints != nil
		if prepared.reuse {
			prepared.published = options.preparedSources
		}
	}
	var err error
	ix.root, err = compileLossyRules(ix.root, options.identityLossy)
	if err != nil {
		return nil, buildStatistics{}, err
	}
	ix.root, _, err = refreshStreamingLossyDetails(ix.root)
	if err != nil {
		return nil, buildStatistics{}, err
	}
	if ix.mutable {
		ix.writeRoot = ix.root
	}
	ix.root = unwrapStreamingAdaptiveLeaves(ix.root)
	if collectStatistics {
		statistics.nodes = make([]nodeBuildStatistics, int(ids.next))
		ix.root.collectBuildStatistics(statistics.nodes)
	}
	internalCount := uint64(ix.values.Len())
	ix.root = optimizeRule(ix.root, internalCount)
	if ix.mutable {
		ix.root = replaceMutableUniverse(ix.root, ix.universe())
	}
	var inspections []pendingInspection
	ix.root, err = stripInspectors(ix.root, make(map[*inspectorState]struct{}), &inspections)
	if err != nil {
		return nil, buildStatistics{}, err
	}
	if options.compilePhysicalAliases {
		ix.root = compileAllPhysicalOperands(ix.root)
	}
	// Removing transparent decorators can expose All simplifications that were
	// intentionally hidden while retaining the inspector-to-child association.
	ix.root = optimizeRule(ix.root, internalCount)
	if ix.mutable {
		ix.root = replaceMutableUniverse(ix.root, ix.universe())
	}
	ix.exclusions = collectExclusionRules(ix.root, nil)
	if len(ix.exclusions) != 0 || hasExclusionOperand(ix.root) {
		universe := ix.universe()
		ix.root = removeExclusionRules(ix.root, universe)
		// Keep the specialized All search path even when removing exclusions
		// leaves one positive child. It can test small candidate sets directly
		// without materializing a separate exclusion bitmap.
		_, directAll := ix.root.(*allRule[C])
		if observed, ok := ix.root.(*inspectedRuntimeRule[C]); ok {
			_, directAll = observed.child.(*allRule[C])
		}
		if !directAll {
			ix.root = &allRule[C]{children: []Rule[C]{ix.root}}
		}
	}
	if observed, ok := ix.root.(*inspectedRuntimeRule[C]); ok {
		ix.rootMetrics = observed.metrics
		ix.root = observed.child
	}
	ix.observedRoot, ix.observedExclusions = ix.root, ix.exclusions
	if ix.pool != nil {
		ix.pool.observeRuntime = false
	}
	interner := newBitmapInterner()
	interner.preparation = prepared
	// Published postings are immutable throughout this one preparation pass.
	interner.cacheFingerprints = ix.mutable
	interner.fingerprints = options.preparedFingerprints
	if prepared != nil && prepared.reuse {
		interner.sources = prepared.published
	}
	if prepared != nil {
		registry := options.sourceRegistry
		if !prepared.reuse {
			registry = nil
		}
		interner.useRegistry(registry)
		prepared.registry = interner.registry
	}
	var betweenCompactors []betweenBoundsCompactor
	if !options.disableBetweenCompaction {
		betweenCompactors = prepareBetweenCompaction(ix.observedRoot, ix.values.Len(), interner)
	}
	internRuleWith(interner, ix.observedRoot)
	if options.compilePhysicalAliases {
		compileMutableEqualityClasses(ix.observedRoot, interner.registry)
	}
	for _, exclusion := range ix.observedExclusions {
		if rule, ok := exclusion.(bitmapInternable); ok {
			// Exclude nodes are no longer reachable from the positive tree.
			// Their value postings remain immutable and independently internable.
			rule.internBitmaps(interner)
		}
		prepareSearchObject(exclusion, prepared)
	}
	if len(betweenCompactors) != 0 {
		work := make([]uint32, ix.values.Len())
		for _, compact := range betweenCompactors {
			compact.compactBounds(interner.singletonRefs, work, interner)
		}
	}
	if root, ok := ix.root.(*allRule[C]); ok && !hasMemoryLimit && accountingErr == nil {
		prepareSmallBetweenChildren(root)
	}
	if len(inspections) != 0 {
		ix.root = removeRuntimeInspectors(ix.root)
		ix.exclusions = removeRuntimeExclusionInspectors(ix.exclusions)
	}
	if options.compileStrictAntonyms {
		ix.root = compileStrictEqualityAntonyms(ix.root)
	}
	prepareRuleSearchWith(ix.observedRoot, prepared)
	// An unobserved mutable runtime commonly has the same root in both roles.
	// Distinct observed/stripped trees still need their own metadata binding.
	if prepared == nil || !prepared.reuse || ix.root != ix.observedRoot {
		prepareRuleSearchWith(ix.root, prepared)
	}
	if r, ok := ix.root.(*allRule[C]); ok && !hasMemoryLimit && accountingErr == nil && len(ix.exclusions) == 0 {
		r.prepareNarrowMaskOperands()
	}
	ix.nodes = int(ids.next)
	for _, inspection := range inspections {
		for _, id := range inspection.nodes {
			if ix.localInspectors == nil {
				ix.localInspectors = make([][]*inspectorRuntime, ix.nodes)
			}
			ix.localInspectors[int(id)] = append(ix.localInspectors[int(id)], &inspection.dst.runtime)
		}
		inspection.dst.published.Store(&inspectorSnapshotBox{snapshot: exactInspectorSnapshot{
			strategyName: inspection.strategy,
			modeName:     inspection.mode,
			entries:      uint64(statistics.entries),
			rules:        uint64(statistics.uniqueIDs),
			detail:       inspection.details,
		}})
	}
	if ix.mutable {
		ix.sourceRegistry = interner.finishRegistry()
		releaseMutablePreparation(ix.writeRoot)
		if !hasMemoryLimit {
			prepared.fingerprints = interner.fingerprints
		}
	}
	if options.bitmapPreparation != nil {
		*options.bitmapPreparation = prepared
	}
	if ix.mutable {
		ix.published.Store(ix.captureReadView())
	}
	return ix, statistics, nil
}
