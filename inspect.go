package ruleix

import (
	"fmt"
	"sync/atomic"

	"github.com/RoaringBitmap/roaring/v2"
)

// RuleMode describes whether a compiled rule retains exact matching semantics
// or uses an approximation that may return false positives.
type RuleMode string

const (
	// RuleModeExact reports a representation with no false positives.
	RuleModeExact RuleMode = "exact"
	// RuleModeLossy reports a conservative representation that may include
	// false positives but never excludes an exact match.
	RuleModeLossy RuleMode = "lossy"
)

// Inspector captures immutable views of one rule's compiled representation and
// accumulated runtime metrics. Inspect selects and assigns the implementation
// when it decorates a rule.
type Inspector interface {
	Snapshot() InspectorSnapshot
	inspectionState() *inspectorState
}

// InspectorSnapshot is a coherent view of the build generation selected by
// one Snapshot call and the runtime counters observed during that call.
type InspectorSnapshot struct {
	build   inspectorSnapshot
	runtime inspectorRuntimeSnapshot
}

func (s InspectorSnapshot) buildSnapshot() inspectorSnapshot {
	if s.build == nil {
		return unboundInspector.snapshot
	}
	return s.build
}

// Bound reports whether the snapshot belongs to a successful build.
func (s InspectorSnapshot) Bound() bool { return s.buildSnapshot().bound() }

// Mode reports the compiled representation mode.
func (s InspectorSnapshot) Mode() RuleMode { return s.buildSnapshot().mode() }

// Strategy reports the compiled strategy.
func (s InspectorSnapshot) Strategy() string { return s.buildSnapshot().strategy() }

// EntryCount reports the number of input entries consumed by the build.
func (s InspectorSnapshot) EntryCount() uint64 { return s.buildSnapshot().entryCount() }

// RuleCount reports the number of unique external rule IDs in the build.
func (s InspectorSnapshot) RuleCount() uint64 { return s.buildSnapshot().ruleCount() }

// MemoryUsage reports deterministic accounted representation bytes.
func (s InspectorSnapshot) MemoryUsage() (uint64, bool) {
	d := s.buildSnapshot().details()
	return d.MemoryUsageBytes, d.MemoryUsageAvailable
}

// MemoryLimit reports the effective representation byte limit after applying
// every ancestor policy limit.
func (s InspectorSnapshot) MemoryLimit() (uint64, bool) {
	d := s.buildSnapshot().details()
	return d.MemoryLimitBytes, d.MemoryLimitAvailable
}

// ItemCount reports indexed wildcard and concrete posting items.
func (s InspectorSnapshot) ItemCount() (uint64, bool) {
	d := s.buildSnapshot().details()
	return d.Items, d.ItemsAvailable
}

// DistinctValueCount reports indexed concrete values, excluding wildcards.
func (s InspectorSnapshot) DistinctValueCount() (uint64, bool) {
	d := s.buildSnapshot().details()
	return d.DistinctValues, d.DistinctValuesAvailable
}

// Granularity reports the selected number of quantized key classes.
func (s InspectorSnapshot) Granularity() (uint64, bool) {
	d := s.buildSnapshot().details()
	return d.GranularityValue, d.GranularityAvailable
}

// FalsePositiveRate reports an estimate when one is meaningful.
func (s InspectorSnapshot) FalsePositiveRate() (float64, bool) {
	d := s.buildSnapshot().details()
	return d.EstimatedFalsePositiveRateValue, d.EstimatedFalsePositiveRateAvailable
}

// CacheHit reports observed cache hits.
func (s InspectorSnapshot) CacheHit() uint64 { return s.runtime.cacheHit }

// CacheMiss reports observed cache misses.
func (s InspectorSnapshot) CacheMiss() uint64 { return s.runtime.cacheMiss }

// CacheAdmission reports observed cache admissions.
func (s InspectorSnapshot) CacheAdmission() uint64 { return s.runtime.cacheAdmission }

// CacheEviction reports observed cache evictions. Unbounded Local caches do
// not evict entries, so this compatibility counter remains zero.
func (s InspectorSnapshot) CacheEviction() uint64 { return s.runtime.cacheEviction }

// CacheExpansion reports observed adaptive cache capacity expansions. Local
// caches no longer have fixed capacities, so this compatibility counter remains zero.
func (s InspectorSnapshot) CacheExpansion() uint64 { return s.runtime.cacheExpansion }

// CandidateCheck reports observed direct internal-ID membership checks.
func (s InspectorSnapshot) CandidateCheck() uint64 { return s.runtime.candidateCheck }

// RangePruning reports observed early All exits proved by disjoint bitmap ID ranges.
func (s InspectorSnapshot) RangePruning() uint64 { return s.runtime.rangePruning }

// EmptyResult reports observed empty results.
func (s InspectorSnapshot) EmptyResult() uint64 { return s.runtime.emptyResult }

// ResultCardinality reports the captured result-cardinality histogram.
func (s InspectorSnapshot) ResultCardinality() Histogram {
	return s.runtime.cardinality
}

type inspectorSnapshot interface {
	bound() bool
	mode() RuleMode
	strategy() string
	entryCount() uint64
	ruleCount() uint64
	details() inspectionDetails
}

// inspectionDetails contains optional representation-specific build
// statistics. Availability flags distinguish an unavailable measurement from
// a meaningful zero value.
type inspectionDetails struct {
	MemoryUsageBytes                    uint64
	MemoryUsageAvailable                bool
	MemoryLimitBytes                    uint64
	MemoryLimitAvailable                bool
	Items                               uint64
	ItemsAvailable                      bool
	DistinctValues                      uint64
	DistinctValuesAvailable             bool
	GranularityValue                    uint64
	GranularityAvailable                bool
	EstimatedFalsePositiveRateValue     float64
	EstimatedFalsePositiveRateAvailable bool
}

func representationDetails(memory, items, distinct, granularity uint64, hasGranularity bool) inspectionDetails {
	return inspectionDetails{
		MemoryUsageBytes: memory, MemoryUsageAvailable: true,
		Items: items, ItemsAvailable: true,
		DistinctValues: distinct, DistinctValuesAvailable: true,
		GranularityValue: granularity, GranularityAvailable: hasGranularity,
	}
}

type inspectorSnapshotBox struct{ snapshot inspectorSnapshot }

type inspectorState struct {
	published atomic.Pointer[inspectorSnapshotBox]
	runtime   inspectorRuntime
}

// Inspect decorates rule with an observational handle. It does not change the
// compiled search tree or matching semantics. Inspect panics for a nil
// inspector or rule. Attaching the same inspector more than once in one schema
// makes Build fail.
func Inspect[T any](dst *Inspector, rule Rule[T]) Rule[T] {
	if dst == nil {
		panic("ruleix: nil rule inspector")
	}
	if rule == nil {
		panic("ruleix: nil inspected rule")
	}
	implementation := newInspectorFor(rule)
	*dst = implementation
	return &inspectRule[T]{dst: implementation.inspectionState(), child: rule}
}

// newInspectorFor is the dispatch point for rule-specific Inspector
// implementations. The exact representation currently shares one
// implementation; future strategies may select specialized implementations.
func newInspectorFor[T any](Rule[T]) Inspector { return &inspector{} }

type inspectRule[T any] struct {
	dst            *inspectorState
	child          Rule[T]
	canonicalAlias bool
}

func (*inspectRule[T]) rule() {}
func (r *inspectRule[T]) newState(ids *nodeIDAllocator, hints *buildStatistics) Rule[T] {
	child, reused := canonicalRuleStateReuse(r.child, ids, hints)
	return &inspectRule[T]{dst: r.dst, child: child, canonicalAlias: reused}
}
func (r *inspectRule[T]) validate(v T) error { return r.child.validate(v) }
func (r *inspectRule[T]) insert(v T, id uint32) {
	if !r.canonicalAlias {
		r.child.insert(v, id)
	}
}
func (r *inspectRule[T]) cardinality(v T, pool *bitmapPool) uint64 {
	return r.child.cardinality(v, pool)
}
func (r *inspectRule[T]) search(v T, dst *roaring.Bitmap, pool *bitmapPool) {
	r.child.search(v, dst, pool)
}
func (r *inspectRule[T]) exclude(v T, dst *roaring.Bitmap, pool *bitmapPool) {
	r.child.exclude(v, dst, pool)
}
func (r *inspectRule[T]) collectBuildStatistics(stats []nodeBuildStatistics) {
	r.child.collectBuildStatistics(stats)
}
func (r *inspectRule[T]) optimize(total uint64) Rule[T] {
	return &inspectRule[T]{dst: r.dst, child: optimizeRule(r.child, total)}
}

type pendingInspection struct {
	dst      *inspectorState
	strategy string
	mode     RuleMode
	details  inspectionDetails
	nodes    []nodeID
}

type inspectedRuntimeRule[T any] struct {
	child   Rule[T]
	metrics *inspectorRuntime
	aliases []*inspectorRuntime
}

type inspectedExclusionRule[T any] struct {
	child   exclusionRule[T]
	metrics *inspectorRuntime
}

func (r *inspectedExclusionRule[T]) exclude(v T, dst *roaring.Bitmap, p *bitmapPool) {
	metrics := p.inspectorObserver(r.metrics)
	before := dst.GetCardinality()
	r.child.exclude(v, dst, p)
	metrics.observeCardinality(dst.GetCardinality() - before)
}
func (r *inspectedExclusionRule[T]) isExcluded(v T, id uint32) bool {
	return r.child.isExcluded(v, id)
}
func (r *inspectedExclusionRule[T]) hasExclusions() bool { return r.child.hasExclusions() }
func (r *inspectedExclusionRule[T]) internBitmaps(interner *bitmapInterner) {
	if child, ok := r.child.(bitmapInternable); ok {
		child.internBitmaps(interner)
	}
}
func (r *inspectedExclusionRule[T]) prepareSearch() { r.prepareSearchWith(nil) }
func (r *inspectedExclusionRule[T]) prepareSearchWith(prepared *bitmapSearchPreparation) {
	prepareSearchObject(r.child, prepared)
}

func (*inspectedRuntimeRule[T]) rule() {}
func (r *inspectedRuntimeRule[T]) newState(ids *nodeIDAllocator, hints *buildStatistics) Rule[T] {
	return &inspectedRuntimeRule[T]{child: r.child.newState(ids, hints), metrics: r.metrics}
}
func (r *inspectedRuntimeRule[T]) validate(v T) error    { return r.child.validate(v) }
func (r *inspectedRuntimeRule[T]) insert(v T, id uint32) { r.child.insert(v, id) }
func (r *inspectedRuntimeRule[T]) cardinality(v T, p *bitmapPool) uint64 {
	return measuredCardinality[T](r, v, p)
}
func (r *inspectedRuntimeRule[T]) search(v T, dst *roaring.Bitmap, p *bitmapPool) {
	metrics := p.inspectorObserver(r.metrics)
	before := dst.GetCardinality()
	if all, ok := r.child.(*allRule[T]); ok {
		all.searchObservedAliases(v, dst, p, r.metrics, r.aliases)
	} else {
		r.child.search(v, dst, p)
	}
	n := dst.GetCardinality() - before
	metrics.observeCardinality(n)
	for _, alias := range r.aliases {
		p.inspectorObserver(alias).observeCardinality(n)
	}
}
func (r *inspectedRuntimeRule[T]) exclude(v T, dst *roaring.Bitmap, p *bitmapPool) {
	r.child.exclude(v, dst, p)
}
func (r *inspectedRuntimeRule[T]) collectBuildStatistics(s []nodeBuildStatistics) {
	r.child.collectBuildStatistics(s)
}
func (r *inspectedRuntimeRule[T]) estimateCardinality(v T) uint64 {
	if e, ok := r.child.(cardinalityEstimator[T]); ok {
		return e.estimateCardinality(v)
	}
	return ^uint64(0)
}
func (r *inspectedRuntimeRule[T]) lookupCachedBitmap(v T, p *bitmapPool) (*roaring.Bitmap, bool) {
	provider, ok := r.child.(cachedBitmapProvider[T])
	if !ok || p.local == nil {
		return nil, false
	}
	metrics := p.inspectorObserver(r.metrics)
	bits, found := provider.lookupCachedBitmap(v, p)
	if !found {
		return nil, false
	}
	metrics.observeCardinality(bits.GetCardinality())
	for _, alias := range r.aliases {
		p.inspectorObserver(alias).observeCardinality(bits.GetCardinality())
	}
	return bits, true
}
func (r *inspectedRuntimeRule[T]) isCardinalityZero(v T) bool {
	if c, ok := r.child.(cardinalityZeroChecker[T]); ok {
		return c.isCardinalityZero(v)
	}
	return false
}
func stripInspectors[T any](
	rule Rule[T],
	seen map[*inspectorState]struct{},
	pending *[]pendingInspection,
) (Rule[T], error) {
	switch typed := rule.(type) {
	case *inspectRule[T]:
		if _, exists := seen[typed.dst]; exists {
			return nil, fmt.Errorf("ruleix: one Inspector cannot inspect multiple rules")
		}
		seen[typed.dst] = struct{}{}
		strategy := inspectionStrategyOf(typed.child)
		mode := inspectionModeOf(typed.child)
		details := inspectionDetailsOf(typed.child)
		nodes := collectInspectedNodeIDs(typed.child, nil)
		child, err := stripInspectors(typed.child, seen, pending)
		if err != nil {
			return nil, err
		}
		*pending = append(*pending, pendingInspection{
			dst: typed.dst, strategy: strategy, mode: mode, details: details, nodes: nodes,
		})
		return &inspectedRuntimeRule[T]{child: child, metrics: &typed.dst.runtime}, nil
	case *inspectionDetailsRule[T]:
		return stripInspectors(typed.child, seen, pending)
	case *allRule[T]:
		children := make([]Rule[T], len(typed.children))
		for i, child := range typed.children {
			clean, err := stripInspectors(child, seen, pending)
			if err != nil {
				return nil, err
			}
			children[i] = clean
		}
		return &allRule[T]{children: children}, nil
	default:
		return rule, nil
	}
}

type runtimeNodeRule interface{ runtimeNodeID() nodeID }

func collectInspectedNodeIDs[T any](rule Rule[T], dst []nodeID) []nodeID {
	switch typed := rule.(type) {
	case *inspectRule[T]:
		return collectInspectedNodeIDs(typed.child, dst)
	case *inspectionDetailsRule[T]:
		return collectInspectedNodeIDs(typed.child, dst)
	case *allRule[T]:
		for _, child := range typed.children {
			dst = collectInspectedNodeIDs(child, dst)
		}
		return dst
	case runtimeNodeRule:
		return append(dst, typed.runtimeNodeID())
	default:
		return dst
	}
}

func removeRuntimeInspectors[T any](rule Rule[T]) Rule[T] {
	switch typed := rule.(type) {
	case *inspectedRuntimeRule[T]:
		return removeRuntimeInspectors(typed.child)
	case *allRule[T]:
		children := make([]Rule[T], len(typed.children))
		for i, child := range typed.children {
			children[i] = removeRuntimeInspectors(child)
		}
		return &allRule[T]{children: children}
	default:
		return rule
	}
}

// compileAllPhysicalOperands removes only aliases whose build-time state has
// the same canonical identity. Independently compiled operations
// remain separate even when bitmap interning later gives them equal contents.
// Inspector wrappers are retained as one executable wrapper with fan-out
// destinations for every logical observation site.
func compileAllPhysicalOperands[T any](rule Rule[T]) Rule[T] {
	switch typed := rule.(type) {
	case *inspectedRuntimeRule[T]:
		typed.child = compileAllPhysicalOperands(typed.child)
		return typed
	case *allRule[T]:
		children := make([]Rule[T], 0, len(typed.children))
		owners := make(map[any]int, len(typed.children))
		for _, child := range typed.children {
			child = compileAllPhysicalOperands(child)
			physical := child
			if observed, ok := child.(*inspectedRuntimeRule[T]); ok {
				physical = observed.child
			}
			identity := any(physical)
			if canonical, ok := physical.(canonicalBuildRule); ok {
				identity = canonical.canonicalDescriptor()
			}
			owner, duplicate := owners[identity]
			if !duplicate {
				owners[identity] = len(children)
				children = append(children, child)
				continue
			}
			incoming, incomingObserved := child.(*inspectedRuntimeRule[T])
			if !incomingObserved {
				continue
			}
			existing, existingObserved := children[owner].(*inspectedRuntimeRule[T])
			if !existingObserved {
				existing = &inspectedRuntimeRule[T]{child: physical, metrics: incoming.metrics}
				existing.aliases = append(existing.aliases, incoming.aliases...)
				children[owner] = existing
				continue
			}
			existing.aliases = append(existing.aliases, incoming.metrics)
			existing.aliases = append(existing.aliases, incoming.aliases...)
		}
		typed.children = children
		return typed
	default:
		return rule
	}
}

func removeRuntimeExclusionInspectors[T any](rules []exclusionRule[T]) []exclusionRule[T] {
	plain := make([]exclusionRule[T], len(rules))
	for i, rule := range rules {
		if observed, ok := rule.(*inspectedExclusionRule[T]); ok {
			plain[i] = observed.child
		} else {
			plain[i] = rule
		}
	}
	return plain
}

type inspectionStrategyProvider interface{ inspectionStrategy() string }
type inspectionModeProvider interface{ inspectionMode() RuleMode }
type inspectionDetailsProvider interface{ inspectionDetails() inspectionDetails }

func inspectionDetailsOf[T any](rule Rule[T]) inspectionDetails {
	if details, ok := rule.(inspectionDetailsProvider); ok {
		return details.inspectionDetails()
	}
	return inspectionDetails{}
}

func inspectionModeOf[T any](rule Rule[T]) RuleMode {
	if mode, ok := rule.(inspectionModeProvider); ok {
		return mode.inspectionMode()
	}
	return RuleModeExact
}

func inspectionStrategyOf[T any](rule Rule[T]) string {
	if strategy, ok := rule.(inspectionStrategyProvider); ok {
		return strategy.inspectionStrategy()
	}
	return "custom"
}
