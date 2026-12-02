package ruleix

import (
	"cmp"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

type inspectConstraint struct {
	country string
	tier    string
}

type snapshotAPI interface {
	Bound() bool
	Mode() RuleMode
	Strategy() string
	EntryCount() uint64
	RuleCount() uint64
	MemoryUsage() (uint64, bool)
	MemoryLimit() (uint64, bool)
	ItemCount() (uint64, bool)
	DistinctValueCount() (uint64, bool)
	Granularity() (uint64, bool)
	FalsePositiveRate() (float64, bool)
	CacheHit() uint64
	CacheMiss() uint64
	CacheAdmission() uint64
	CacheEviction() uint64
	CacheExpansion() uint64
	CandidateCheck() uint64
	RangePruning() uint64
	EmptyResult() uint64
	ResultCardinality() Histogram
}

var _ snapshotAPI = InspectorSnapshot{}

func TestInspectReportsAllRangePruning(t *testing.T) {
	type constraint struct{ left, right int }
	constraints := make([]constraint, 20)
	ids := make([]int, len(constraints))
	for i := range constraints {
		constraints[i] = constraint{left: 1, right: 0}
		if i >= len(constraints)/2 {
			constraints[i] = constraint{left: 0, right: 1}
		}
		ids[i] = i
	}

	var inspector Inspector
	index, err := buildFixture(New[constraint, int](Inspect(&inspector, All(
		Include(func(v constraint) (int, bool) { return v.left, true }),
		Include(func(v constraint) (int, bool) { return v.right, true }),
	))), zipFixture(constraints, ids))
	require.NoError(t, err)

	var matches []int
	require.False(t, index.search(constraint{left: 1, right: 1}, &matches, newBitmapPool()))
	snapshot := inspector.Snapshot()
	require.Equal(t, uint64(1), snapshot.RangePruning())
	require.Equal(t, uint64(1), snapshot.EmptyResult())
}

func TestInspectReportsAdaptiveEmptyBeforeLaterAllRangePruning(t *testing.T) {
	type constraint struct{ first, second, third int }
	constraints := make([]constraint, 29)
	ids := make([]int, len(constraints))
	for i := range constraints {
		constraints[i] = constraint{
			first:  boolInt(i < 9),
			second: boolInt(i >= 5 && i < 14),
			third:  boolInt(i >= 15),
		}
		ids[i] = i
	}

	var inspector Inspector
	index, err := buildFixture(New[constraint, int](Inspect(&inspector, All(
		Include(func(v constraint) (int, bool) { return v.first, true }),
		Include(func(v constraint) (int, bool) { return v.second, true }),
		Include(func(v constraint) (int, bool) { return v.third, true }),
	))), zipFixture(constraints, ids))
	require.NoError(t, err)

	var matches []int
	require.False(t, index.search(constraint{first: 1, second: 1, third: 1}, &matches, newBitmapPool()))
	snapshot := inspector.Snapshot()
	require.Zero(t, snapshot.RangePruning())
	require.Equal(t, uint64(1), snapshot.EmptyResult())
}

func TestInspectDoesNotEnableLocalRangePruning(t *testing.T) {
	type constraint struct{ first, second int }
	var inspector Inspector
	index, err := buildFixture(New[constraint, int](Inspect(&inspector, All(
		Include(func(v constraint) (int, bool) { return v.first, true }),
		Include(func(v constraint) (int, bool) { return v.second, true }),
	))), zipFixture(
		[]constraint{
			{first: 1, second: 10}, {first: 1, second: 11},
			{first: 2, second: 20}, {first: 2, second: 21},
			{first: 3, second: 30},
		},
		[]int{1, 2, 3, 4, 5},
	))
	require.NoError(t, err)

	index.localTelemetry.Store(63)
	local := index.TestLocal()
	var dst []int
	require.False(t, local.SearchOne(constraint{first: 1, second: 20}, &dst))
	local.Close()

	require.Zero(
		t, inspector.Snapshot().RangePruning(),
		"inspection must report the Local strategy without enabling range pruning",
	)
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestInspectIsTransparentAndReportsCompiledStrategy(t *testing.T) {
	var country Inspector
	inspected := New[inspectConstraint, string](All(
		Inspect(&country, Include(func(v inspectConstraint) (string, bool) { return v.country, v.country != "" })),
		Include(func(v inspectConstraint) (string, bool) { return v.tier, v.tier != "" }),
	))
	plain := New[inspectConstraint, string](All(
		Include(func(v inspectConstraint) (string, bool) { return v.country, v.country != "" }),
		Include(func(v inspectConstraint) (string, bool) { return v.tier, v.tier != "" }),
	))
	constraints := []inspectConstraint{{country: "DE", tier: "gold"}, {country: "DE"}, {tier: "silver"}}
	ids := []string{"first", "second", "third"}

	inspectedIndex, err := buildFixture(inspected, zipFixture(constraints, ids))
	require.NoError(t, err)
	plainIndex, err := buildFixture(plain, zipFixture(constraints, ids))
	require.NoError(t, err)

	for _, query := range []inspectConstraint{{country: "DE", tier: "gold"}, {country: "US", tier: "silver"}, {}} {
		var got, want []string
		inspectedIndex.SearchOne(query, &got)
		plainIndex.SearchOne(query, &want)
		require.Equal(t, want, got)
	}
	snapshot := country.Snapshot()
	require.True(t, snapshot.Bound())
	require.Equal(t, RuleModeExact, snapshot.Mode())
	require.Equal(t, "equality", snapshot.Strategy())
	require.Equal(t, uint64(3), snapshot.EntryCount())
	require.Equal(t, uint64(3), snapshot.RuleCount())
}

func TestInspectReportsCommonEqualityStrategy(t *testing.T) {
	tests := []struct {
		distinct int
		strategy string
	}{
		{distinct: 1, strategy: "equality"},
		{distinct: 2, strategy: "equality"},
		{distinct: 3, strategy: "equality"},
		{distinct: 4, strategy: "equality"},
		{distinct: 5, strategy: "equality"},
	}

	for _, tt := range tests {
		t.Run(tt.strategy, func(t *testing.T) {
			var inspector Inspector
			constraints := make([]inspectConstraint, tt.distinct)
			ids := make([]int, tt.distinct)
			for i := range constraints {
				constraints[i].country = fmt.Sprintf("country-%d", i)
				ids[i] = i
			}

			_, err := buildFixture(New[inspectConstraint, int](Inspect(
				&inspector,
				Include(func(v inspectConstraint) (string, bool) { return v.country, true }),
			)), zipFixture(constraints, ids))
			require.NoError(t, err)
			require.Equal(t, RuleModeExact, inspector.Snapshot().Mode())
			require.Equal(t, tt.strategy, inspector.Snapshot().Strategy())
		})
	}
}

func TestInspectLifecycleTracksLatestSuccessfulBuild(t *testing.T) {
	require.False(t, (InspectorSnapshot{}).Bound(), "the zero snapshot is unbound")

	var inspector Inspector
	builder := New[inspectConstraint, string](Inspect(
		&inspector,
		Include(func(v inspectConstraint) (string, bool) { return v.country, true }),
	))
	require.False(t, inspector.Snapshot().Bound())

	_, err := buildFixture(builder, zipFixture([]inspectConstraint{{country: "DE"}}, []string{"one"}))
	require.NoError(t, err)
	require.True(t, inspector.Snapshot().Bound())
	require.Equal(t, uint64(1), inspector.Snapshot().EntryCount())
	first := inspector.Snapshot()

	_, err = buildFixture(builder, nil)
	require.EqualError(t, err, "ruleix: nil entry sequence")
	require.Equal(t, uint64(1), inspector.Snapshot().EntryCount())

	constraints := []inspectConstraint{{country: "DE"}, {country: "US"}}
	_, err = buildFixture(builder, zipFixture(constraints, []string{"one", "two"}))
	require.NoError(t, err)
	require.Equal(t, uint64(2), inspector.Snapshot().EntryCount())
	require.Equal(t, uint64(1), first.EntryCount(), "a captured snapshot remains on its build generation")
}

func TestInspectReportsCumulativeLocalCacheMetrics(t *testing.T) {
	var inspector Inspector
	index, err := buildFixture(New[inspectConstraint, string](Inspect(
		&inspector,
		Include(func(v inspectConstraint) (string, bool) { return v.country, true }),
	)), zipFixture(
		[]inspectConstraint{{country: "DE"}, {country: "US"}, {country: "FR"}},
		[]string{"one", "two", "three"},
	))
	require.NoError(t, err)
	index.localTelemetry.Store(63)
	local := index.TestLocal()
	var dst []string
	for range 3 {
		dst = dst[:0]
		local.SearchOne(inspectConstraint{country: "DE"}, &dst)
	}
	snapshot := inspector.Snapshot()
	require.Zero(t, snapshot.CacheHit(), "open Local metrics remain buffered")
	require.Zero(t, snapshot.CacheMiss(), "open Local metrics remain buffered")
	local.Close()
	snapshot = inspector.Snapshot()
	require.Equal(t, Histogram{One: 3}, snapshot.ResultCardinality())
	require.Equal(t, uint64(2), snapshot.CacheHit())
	require.Equal(t, uint64(1), snapshot.CacheMiss())
	require.Equal(t, uint64(1), snapshot.CacheAdmission())
	require.Zero(t, snapshot.CacheEviction())

	require.Equal(t, uint64(1), snapshot.CacheAdmission(), "counters remain monotonic")
}

func TestInspectSamplesTelemetryWithoutInstrumentingOrdinarySearches(t *testing.T) {
	var inspector Inspector
	index, err := buildFixture(New[inspectConstraint, string](Inspect(
		&inspector,
		Include(func(v inspectConstraint) (string, bool) { return v.country, true }),
	)), zipFixture([]inspectConstraint{{country: "DE"}}, []string{"one"}))
	require.NoError(t, err)

	var dst []string
	require.True(t, index.SearchOne(inspectConstraint{country: "DE"}, &dst))
	ordinary := index.TestLocal()
	dst = dst[:0]
	require.True(t, ordinary.SearchOne(inspectConstraint{country: "DE"}, &dst))
	ordinary.Close()
	require.Equal(t, Histogram{}, inspector.Snapshot().ResultCardinality())

	for range 62 {
		index.TestLocal().Close()
	}
	selected := index.TestLocal()
	dst = dst[:0]
	require.True(t, selected.SearchOne(inspectConstraint{country: "DE"}, &dst))
	selected.Close()
	require.Equal(t, Histogram{One: 1}, inspector.Snapshot().ResultCardinality())
}

func TestInspectKeepsRetiredCacheExpansionCounterAtZero(t *testing.T) {
	type interval struct{ from, until int }
	var inspector Inspector
	index, err := buildFixture(New[interval, int](Inspect(&inspector, Between(
		func(v interval) (int, bool) { return v.from, true },
		func(v interval) (int, bool) { return v.until, true },
		cmp.Compare[int],
	))), zipFixture(
		[]interval{{from: 0, until: 100}},
		[]int{1},
	))
	require.NoError(t, err)
	queries := [...]interval{
		{from: 10, until: 20},
		{from: 11, until: 21},
		{from: 12, until: 22},
		{from: 13, until: 23},
	}
	warm := func(local *localContext[interval, int]) {
		var dst []int
		for range 6 {
			for _, query := range queries {
				dst = dst[:0]
				local.SearchOne(query, &dst)
			}
		}
	}

	index.localTelemetry.Store(63)
	first := index.TestLocal()
	warm(first)
	snapshot := inspector.Snapshot()
	require.Zero(t, snapshot.CacheExpansion(), "open Local metrics remain buffered")
	first.Close()
	snapshot = inspector.Snapshot()
	require.Zero(t, snapshot.CacheExpansion(), "unbounded caches do not expand between fixed capacities")

	index.localTelemetry.Store(63)
	second := index.TestLocal()
	warm(second)
	snapshot = inspector.Snapshot()
	require.Zero(t, snapshot.CacheExpansion(), "open Local metrics remain buffered")
	second.Close()
	require.Zero(t, inspector.Snapshot().CacheExpansion(), "the compatibility counter remains retired")
}

func TestInspectRejectsOneInspectorOnMultipleRules(t *testing.T) {
	var inspector Inspector
	inspected := Inspect(&inspector, Include(func(v inspectConstraint) (string, bool) { return v.country, true }))
	schema := All(
		inspected,
		inspected,
	)
	_, err := buildFixture(New[inspectConstraint, string](schema), zipFixture([]inspectConstraint{{}}, []string{"one"}))
	require.EqualError(t, err, "ruleix: one Inspector cannot inspect multiple rules")
	require.False(t, inspector.Snapshot().Bound())
}

func TestInspectMethodsAreSafeDuringRepeatedBuilds(t *testing.T) {
	var inspector Inspector
	builder := New[inspectConstraint, string](Inspect(
		&inspector,
		Include(func(v inspectConstraint) (string, bool) { return v.country, true }),
	))

	var readers sync.WaitGroup
	var mixed atomic.Bool
	readers.Add(1)
	done := make(chan struct{})
	go func() {
		defer readers.Done()
		for {
			select {
			case <-done:
				return
			default:
				snapshot := inspector.Snapshot()
				if snapshot.Bound() && snapshot.EntryCount() != 2*snapshot.RuleCount() {
					mixed.Store(true)
				}
			}
		}
	}()
	for size := 1; size <= 10; size++ {
		_, err := buildFixture(builder, func(yield func(inspectConstraint, string) bool) {
			for i := range size {
				yield(inspectConstraint{country: fmt.Sprint(i)}, fmt.Sprint(i))
				yield(inspectConstraint{country: fmt.Sprint(i)}, fmt.Sprint(i))
			}
		})
		require.NoError(t, err)
	}
	close(done)
	readers.Wait()
	require.False(t, mixed.Load(), "one snapshot must not mix build generations")
	require.Equal(t, uint64(10), inspector.Snapshot().RuleCount())
}

func TestInspectReportsLossyRepresentationStatistics(t *testing.T) {
	get := func(v lossyConstraint) (string, bool) { return v.name, v.present }
	constraints := make([]lossyConstraint, 2000)
	ids := make([]int, len(constraints))
	for i := range constraints {
		constraints[i] = lossyConstraint{name: fmt.Sprintf("customer-%d", i), present: true}
		ids[i] = i
	}
	constraints[0].present = false

	var inspector Inspector
	_, err := buildFixture(New[lossyConstraint, int](Inspect(
		&inspector,
		Lossy(Include(get), MemoryLimit(5000)),
	)), zipFixture(constraints, ids))
	require.NoError(t, err)

	snapshot := inspector.Snapshot()
	usage, ok := snapshot.MemoryUsage()
	require.True(t, ok)
	require.LessOrEqual(t, usage, uint64(5000))
	limit, ok := snapshot.MemoryLimit()
	require.True(t, ok)
	require.Equal(t, uint64(5000), limit)
	items, ok := snapshot.ItemCount()
	require.True(t, ok)
	require.Equal(t, uint64(2000), items)
	_, ok = snapshot.DistinctValueCount()
	require.False(t, ok, "mutable lossy state does not retain original exact keys")
	granularity, ok := snapshot.Granularity()
	require.True(t, ok)
	require.NotZero(t, granularity)
	_, ok = snapshot.FalsePositiveRate()
	require.False(t, ok)
}

func TestInspectReportsExactSelectionWithinLossyBudget(t *testing.T) {
	get := func(v inspectConstraint) (string, bool) { return v.country, v.country != "" }
	var inspector Inspector
	_, err := buildFixture(New[inspectConstraint, string](Lossy(
		Inspect(&inspector, Include(get)),
		MemoryLimit(1000),
	)), zipFixture(
		[]inspectConstraint{{country: "DE"}, {country: "US"}, {}},
		[]string{"one", "two", "three"},
	))
	require.NoError(t, err)
	snapshot := inspector.Snapshot()
	require.Equal(t, RuleModeExact, snapshot.Mode())
	require.Equal(t, "equality", snapshot.Strategy())
	usage, ok := snapshot.MemoryUsage()
	require.True(t, ok)
	require.LessOrEqual(t, usage, uint64(1000))
	limit, ok := snapshot.MemoryLimit()
	require.True(t, ok)
	require.Equal(t, uint64(1000), limit)
	items, ok := snapshot.ItemCount()
	require.True(t, ok)
	require.Equal(t, uint64(3), items)
	distinct, ok := snapshot.DistinctValueCount()
	require.True(t, ok)
	require.Equal(t, uint64(2), distinct)
	_, ok = snapshot.Granularity()
	require.False(t, ok)
}

func TestInspectReportsLossyOrderedStatistics(t *testing.T) {
	get := func(v lossyConstraint) (int64, bool) { return v.minimum, v.present }
	constraints := make([]lossyConstraint, 2000)
	ids := make([]int, len(constraints))
	for i := range constraints {
		constraints[i] = lossyConstraint{minimum: int64(i), present: true}
		ids[i] = i
	}
	constraints[0].present = false

	var inspector Inspector
	_, err := buildFixture(New[lossyConstraint, int](Inspect(
		&inspector,
		Lossy(GreaterOrEqual(get, cmp.Compare[int64]), MemoryLimit(5000)),
	)), zipFixture(constraints, ids))
	require.NoError(t, err)
	snapshot := inspector.Snapshot()
	require.Equal(t, RuleModeLossy, snapshot.Mode())
	require.Equal(t, "ordered", snapshot.Strategy())
	usage, ok := snapshot.MemoryUsage()
	require.True(t, ok)
	require.LessOrEqual(t, usage, uint64(5000))
	items, ok := snapshot.ItemCount()
	require.True(t, ok)
	require.Equal(t, uint64(2000), items)
	distinct, ok := snapshot.DistinctValueCount()
	require.True(t, ok)
	granularity, ok := snapshot.Granularity()
	require.True(t, ok)
	require.NotZero(t, granularity)
	require.Equal(t, granularity, distinct)
}
