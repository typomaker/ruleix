package ruleix

import (
	"fmt"
	"iter"
	"sync"
	"sync/atomic"

	"github.com/RoaringBitmap/roaring/v2"
)

// Schema reuses a rule tree and sizing hints across independent builds.
// Serialize calls to Build, NewBuilder and the resulting builders' Build
// methods. Published indexes are independent and safe for concurrent use.
type Schema[C any, ID comparable] struct {
	schema Rule[C]
	hints  buildStatistics
}

// Index maps query values to the unique IDs of all matching stored constraints.
// It is immutable after Build and safe for concurrent calls to Search.
type Index[C any, ID comparable] struct {
	cellPlan[C]
	root               Rule[C]
	observedRoot       Rule[C]
	rootMetrics        *inspectorRuntime
	values             []ID
	native             bool
	nativeBounded      bool
	nativeEquality     bool
	nativeRootFlags    uint8
	pool               *bitmapPool
	nodes              int
	exclusions         []exclusionRule[C]
	observedExclusions []exclusionRule[C]
	locals             sync.Pool
	observedLocals     sync.Pool
	localTelemetry     atomic.Uint64
	localInspectors    [][]*inspectorRuntime
	prepared           *preparedPlan[C]
}

// localContext keeps per-node cached results for one batch.
// It must not be used concurrently by multiple goroutines.
type localContext[C any, ID comparable] struct {
	index    *Index[C, ID]
	pool     *bitmapPool
	closed   bool
	observed bool
}

// New constructs a Schema from a strongly typed rule schema. New panics when
// schema is nil.
func New[C any, ID comparable](schema Rule[C]) *Schema[C, ID] {
	if schema == nil {
		panic("ruleix: nil schema")
	}
	return &Schema[C, ID]{schema: schema}
}

// Build consumes entries in one pass. Constraints sharing an external ID
// are combined and a search returns that ID at most once.
func (s *Schema[C, ID]) Build(entries iter.Seq2[C, ID]) (*Index[C, ID], error) {
	if entries == nil {
		return nil, fmt.Errorf("ruleix: nil entry sequence")
	}
	b := s.NewBuilder()
	b.consume(entries)
	return b.Build()
}

func defaultBuildOptions() buildOptions {
	return buildOptions{
		compilePhysicalAliases: true,
		compileStrictAntonyms:  true,
		// Lossy policies must bound their build state while consuming the one-pass
		// iterator. Compiled leaves accept later values directly, so this does not
		// add a wrapper or another operation to the published search path.
		enableStreaming: true,
		groups:          adaptiveGroup,
		grid:            defaultGrid,
		geo:             defaultGeoFeatures,
		cover:           defaultCover,
	}
}

func buildIndex[C any, ID comparable](
	schema Rule[C],
	entries iter.Seq2[C, ID],
	collectStatistics bool,
	hints *buildStatistics,
) (*Index[C, ID], buildStatistics, error) {
	return buildIndexPhysicalAliases(schema, entries, collectStatistics, hints, defaultBuildOptions())
}

// buildOptions is intentionally internal. It lets correctness and benchmark
// fixtures compare the one-pass streaming policy with exact-first planning
// without expanding the public build contract.
type buildOptions struct {
	expected               int
	fallback               func(*geoTree)
	compilePhysicalAliases bool
	compileStrictAntonyms  bool
	enableStreaming        bool
	// identityLossy selects the exact-key head of every Lossy representation
	// ladder after normal policy analysis. It is a test/benchmark control, not
	// a public memory-limit mode.
	identityLossy            bool
	observeWorkingUsage      func(usage, target uint64)
	disableBetweenCompaction bool
	groups                   groupFeatures
	grid                     gridMode
	geo                      geoFeatures
	levels                   *levelPolicy
	cover                    coverPolicy
}

func buildIndexPhysicalAliases[C any, ID comparable](
	schema Rule[C],
	entries iter.Seq2[C, ID],
	collectStatistics bool,
	hints *buildStatistics,
	options buildOptions,
) (*Index[C, ID], buildStatistics, error) {
	if entries == nil {
		return nil, buildStatistics{}, fmt.Errorf("ruleix: nil entry sequence")
	}
	b := newBuilder[C, ID](schema, hints, options)
	b.consume(entries)
	if b.err != nil {
		return nil, buildStatistics{}, b.err
	}
	return b.finish(collectStatistics)
}

//nolint:gocognit // Finalize all physical plans before publishing inspector snapshots.
func (b *Builder[C, ID]) finish(collectStatistics bool) (*Index[C, ID], buildStatistics, error) {
	// Only the ordered ID slice is needed during compilation.
	b.table, b.internalIDs = nil, nil
	ids, state, options := b.ids, b.state, b.options
	ids.finishCircles()
	b.values = trimExcess(b.values)
	hasMemoryLimit, accountingErr := b.hasMemoryLimit, b.accountingErr
	for p := ids.equalityBuffers.prefixes(); p != nil; p = p.next {
		p.finish()
	}
	if !b.streaming && options.observeWorkingUsage != nil {
		usage, target, hasTarget, pressureErr := lossyBuildPressure(state)
		if pressureErr != nil {
			return nil, buildStatistics{}, pressureErr
		}
		if hasTarget {
			options.observeWorkingUsage(usage, target)
		}
	}
	ix := &Index[C, ID]{root: state, values: b.values, pool: newBitmapPool()}
	var err error
	ix.root, err = compileLossyRules(ix.root, options.identityLossy)
	if err != nil {
		return nil, buildStatistics{}, err
	}
	ix.root, _, err = refreshStreamingLossyDetails(ix.root)
	if err != nil {
		return nil, buildStatistics{}, err
	}
	ix.root = unwrapStreamingAdaptiveLeaves(ix.root)
	statistics := buildStatistics{entries: b.entries, uniqueIDs: len(ix.values)}
	if collectStatistics {
		statistics.nodes = make([]nodeBuildStatistics, int(ids.next))
		ix.root.collectBuildStatistics(statistics.nodes)
	}
	internalCount := uint64(len(ix.values))
	ix.root = optimizeRule(ix.root, internalCount)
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
	ix.exclusions = collectExclusionRules(ix.root, nil)
	if len(ix.exclusions) != 0 {
		universe := roaring.New()
		universe.AddRange(0, uint64(len(ix.values)))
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
	if root, ok := ix.root.(*allRule[C]); ok && !hasMemoryLimit && accountingErr == nil {
		prepareSmallBetweenChildren(root)
	}
	if err := ix.compileCells(&options, hasMemoryLimit || accountingErr != nil || len(inspections) != 0); err != nil {
		return nil, buildStatistics{}, err
	}
	ix.observedRoot, ix.observedExclusions = ix.root, ix.exclusions
	if len(inspections) != 0 {
		ix.root = removeRuntimeInspectors(ix.root)
		ix.exclusions = removeRuntimeExclusionInspectors(ix.exclusions)
	}
	ix.pool.observeRuntime = false
	interner := newBitmapInterner()
	var betweenCompactors []betweenBoundsCompactor
	if !options.disableBetweenCompaction {
		betweenCompactors = prepareBetweenCompaction(ix.observedRoot, len(ix.values), interner)
	}
	internRuleWith(interner, ix.observedRoot)
	if options.compilePhysicalAliases {
		compileAllEqualityClasses(ix.observedRoot)
	}
	if options.compileStrictAntonyms {
		ix.root = compileStrictEqualityAntonyms(ix.root)
	}
	for _, exclusion := range ix.observedExclusions {
		if rule, ok := exclusion.(bitmapInternable); ok {
			// Exclude nodes are no longer reachable from the positive tree.
			// Their value postings remain immutable and independently internable.
			rule.internBitmaps(interner)
		}
		if preparer, ok := exclusion.(ruleSearchPreparer); ok {
			preparer.prepareSearch()
		}
	}
	if len(betweenCompactors) != 0 {
		work := make([]uint32, len(ix.values))
		for _, compact := range betweenCompactors {
			compact.compactBounds(interner.singletonRefs, work)
		}
	}
	if !hasMemoryLimit && accountingErr == nil {
		if options.grid == gridAuto && len(inspections) == 0 && len(ix.exclusions) == 0 && !ix.hasCells() {
			ix.planGeoPostings(options.geo, options.levels)
		}
		planGeoIndexes(ix.root, options.grid)
	}
	if root, ok := ix.root.(*allRule[C]); ok && !hasMemoryLimit && accountingErr == nil &&
		len(inspections) == 0 && len(ix.exclusions) == 0 && !ix.hasCells() {
		if root.prepareIntersections(len(ix.values), defaultIntersection) {
			ix.pool.fullPostingSize = uint32(len(ix.values))
		}
	}
	if (options.fallback != nil || options.cover != 0 && options.grid == gridAuto) &&
		accountingErr == nil && !ix.hasCells() {
		policy := options.cover
		if options.grid != gridAuto {
			policy = 0
		}
		if len(inspections) != 0 || len(ix.exclusions) != 0 {
			policy &^= coverAnchor
		}
		planCovers(ix.root, policy, hasMemoryLimit, false, options.fallback)
	}
	prepareRuleSearch(ix.observedRoot)
	prepareRuleSearch(ix.root)
	if r, ok := ix.root.(*allRule[C]); ok && !hasMemoryLimit && accountingErr == nil && len(ix.exclusions) == 0 {
		r.prepareNarrowMaskOperands()
		ix.prepared = r.prepareFundedGroups(options.groups, options.cover&coverGroups != 0)
		r.prepareOrder(defaultOrder)
		r.partitionPoints(len(ix.values))
	}
	//nolint:nestif // Native publication remains in one ownership phase after bitmap preparation.
	if len(inspections) == 0 && supportsNativeExecution(ix.root) {
		ix.native = compactNativeRules(ix.root, interner)
		if ix.native {
			ix.nativeBounded = prepareNativeRules(ix.root)
			if all, ok := unwrapExecutionRule(ix.root).(*allRule[C]); ok {
				all.native = true
			}
			if source, ok := unwrapExecutionRule(ix.root).(interface{ nativeEqualityOnly() bool }); ok {
				ix.nativeEquality = source.nativeEqualityOnly()
			}
			ix.prepareNativeRootDispatch()
		}
	}
	ix.nodes = int(ids.next)
	ix.finishCells()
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
	return ix, statistics, nil
}

func shouldCheckBuildPressure(options buildOptions, entryIndex int) bool {
	return options.enableStreaming &&
		!options.identityLossy &&
		entryIndex%lossyBuildPressureInterval == 0
}

func applyBuildPressure[C any](
	state Rule[C], streaming bool, observe func(usage, target uint64),
) (Rule[C], bool, error) {
	var usage, target uint64
	var hasTarget bool
	if streaming {
		usage, target, hasTarget = lossyStreamingBuildPressure(state)
	} else {
		var err error
		usage, target, hasTarget, err = lossyBuildPressure(state)
		if err != nil {
			return state, streaming, err
		}
	}
	if hasTarget && observe != nil {
		observe(usage, target)
	}
	if !hasTarget || usage <= target {
		return state, streaming, nil
	}
	if streaming {
		fitStreamingPolicies(state)
		return state, true, nil
	}
	compiled, err := compileLossyRules(state, false)
	if err != nil {
		return state, false, err
	}
	return wrapStreamingLossyLeaves(compiled), true, nil
}

// Zip pairs equally sized constraint and ID slices into a sequence accepted by
// Schema.Build. It panics when the slice lengths differ. The slices are read
// when the returned sequence is consumed, not when Zip is called.
func Zip[C any, ID any](constraints []C, ids []ID) iter.Seq2[C, ID] {
	if len(constraints) != len(ids) {
		panic(fmt.Sprintf("ruleix: cannot zip %d constraints with %d IDs", len(constraints), len(ids)))
	}
	return func(yield func(C, ID) bool) {
		for i := range constraints {
			if !yield(constraints[i], ids[i]) {
				return
			}
		}
	}
}
