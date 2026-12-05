package ruleix

import (
	"cmp"
	"fmt"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestAllStopsCostlyRankingAfterNarrowEstimate(t *testing.T) {
	for _, narrow := range []int{0, 1, 2} {
		t.Run(fmt.Sprint(narrow), func(t *testing.T) {
			children := make([]Rule[int], 3)
			probes := make([]*costlyEstimateRule, 3)
			for i := range children {
				ids := []uint32{1, 2, 3, 4, 5, 6, 7, 8, 9}
				if i == narrow {
					ids = []uint32{1}
				}
				probes[i] = &costlyEstimateRule{child: &countingRule{ids: ids}}
				children[i] = probes[i]
			}
			r := &allRule[int]{children: children}
			r.prepareSearch()
			pool := newBitmapPool()
			dst := roaring.New()
			r.search(0, dst, pool)
			require.Equal(t, []uint32{1}, dst.ToArray())
			for i, probe := range probes {
				want := 0
				if i <= narrow {
					want = 1
				}
				require.Equal(t, want, probe.estimateCalls, "operand %d", i)
			}
		})
	}
}

func TestAllStopsCostlyRankingAfterNarrowCachedBitmap(t *testing.T) {
	first := &cachedEstimateRule{
		costlyEstimateRule: &costlyEstimateRule{child: &countingRule{ids: []uint32{1}}},
		bits:               roaring.BitmapOf(1),
	}
	later := &costlyEstimateRule{child: &countingRule{ids: []uint32{1, 2, 3}}}
	r := &allRule[int]{children: []Rule[int]{first, later}}
	r.prepareSearch()
	pool := newLocalBitmapPool(0)
	var ranked [2]rankedBitmap
	require.True(t, r.rankChildren(0, pool, ranked[:]))
	require.Same(t, first.bits, ranked[0].bits)
	require.Zero(t, later.estimateCalls)
	require.Equal(t, ^uint64(0), ranked[1].card)
}

func TestAllKeepsRankingWhenAnotherPositiveBoundCanBeSmaller(t *testing.T) {
	first := &costlyEstimateRule{child: &countingRule{ids: []uint32{0, 1, 2, 3, 4, 5, 6, 7}}}
	second := &costlyEstimateRule{child: &countingRule{ids: []uint32{1}}}
	r := &allRule[int]{children: []Rule[int]{first, second}}
	r.prepareSearch()
	var ranked [2]rankedBitmap
	require.True(t, r.rankChildren(0, newBitmapPool(), ranked[:]))
	require.Equal(t, 1, ranked[0].childIdx)
	require.Equal(t, 1, second.estimateCalls)
}

func TestAllEmptyUnsupportedOperandStopsCandidateChecks(t *testing.T) {
	probe := &countingRule{ids: []uint32{0, 1, 2, 3}}
	empty := &checkerOnlyRule{child: &countingRule{}}
	r := &allRule[int]{children: []Rule[int]{probe, empty}}
	r.prepareSearch()
	r.executionCounters = &allExecutionCounters{}
	pool := newBitmapPool()
	dst := roaring.BitmapOf(0, 1, 2, 3)
	remaining := []rankedBitmap{{childIdx: 0, card: ^uint64(0)}, {childIdx: 1, card: ^uint64(0)}}
	require.False(t, r.validateCandidateBitmap(0, dst, pool, remaining))
	require.True(t, dst.IsEmpty())
	require.Zero(t, probe.matchIDCalls)
	require.Zero(t, r.executionCounters.containsChecks)
	require.Equal(t, 1, empty.child.searchCalls)
	require.True(t, remaining[1].owned)
	r.releaseRanked(pool, remaining)
}

func auditBitmapProvider(kind string, compare Compare[int]) cachedBitmapProvider[int] {
	get := func(v int) (int, bool) { return v, v >= 0 }
	if kind == "Ordered" {
		return newOrderedRule(get, compare, greaterThan, true)
	}
	return &compareByRule[int, int]{value: get, compare: compare}
}

func auditSetCache(kind string, pool *bitmapPool, cache *valueBitmapCache[int]) {
	if kind == "Ordered" {
		pool.local[0].ordered = cache
	} else {
		pool.local[0].compareBy = cache
	}
}

func TestPlanningCacheHitVisitsEachEntryOnce(t *testing.T) {
	for _, kind := range []string{"Ordered", "CompareBy"} {
		t.Run(kind, func(t *testing.T) {
			calls := 0
			provider := auditBitmapProvider(kind, func(a, b int) int { calls++; return cmp.Compare(a, b) })
			pool := newLocalBitmapPool(1)
			cache := newValueBitmapCache[int](pool)
			auditSetCache(kind, pool, cache)
			var metrics inspectorRuntime
			observers := &cacheObservers{}
			observers.push(inspectorRuntimeObserver{shared: &metrics})
			cache.observers = observers
			for key := range 7 {
				cache.replace(optionalValue[int]{value: key, ok: true}, pool).Add(uint32(key))
			}
			for key := range 7 {
				calls = 0
				bits, found := provider.lookupCachedBitmap(key, pool)
				require.True(t, found)
				require.Equal(t, []uint32{uint32(key)}, bits.ToArray())
				require.Equal(t, key+1, calls)
			}
			require.Equal(t, uint64(7), metrics.cacheHits.Load())
			_, found := provider.lookupCachedBitmap(99, pool)
			require.False(t, found)
			require.Zero(t, metrics.cacheMisses.Load(), "speculative misses remain unobserved")
			cache.replace(optionalValue[int]{}, pool).Add(42)
			bits, found := provider.lookupCachedBitmap(-1, pool)
			require.True(t, found)
			require.True(t, bits.Contains(42))
			_, found = provider.lookupCachedBitmap(0, newBitmapPool())
			require.False(t, found)
			_, found = provider.lookupCachedBitmap(0, newLocalBitmapPool(1))
			require.False(t, found)
		})
	}
}

var auditBitmapSink *roaring.Bitmap

// Latest paired results and exact run parameters: docs/cardinality-work-audit.md.
// These controls separate repeated cache traversal from candidate materialization.
func BenchmarkCardinalityWork(b *testing.B) {
	for _, kind := range []string{"Ordered", "CompareBy"} {
		b.Run(kind+"CacheHit", func(b *testing.B) {
			provider := auditBitmapProvider(kind, cmp.Compare[int])
			pool := newLocalBitmapPool(1)
			cache := newValueBitmapCache[int](pool)
			auditSetCache(kind, pool, cache)
			for key := range 7 {
				cache.replace(optionalValue[int]{value: key, ok: true}, pool).Add(uint32(key))
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				auditBitmapSink, _ = provider.lookupCachedBitmap(6, pool)
			}
		})
	}
	b.Run("NarrowOrderedFirst", func(b *testing.B) {
		getA := func(v [2]int) (int, bool) { return v[0], true }
		getB := func(v [2]int) (int, bool) { return v[1], true }
		index, err := New[[2]int, int](All(GreaterOrEqual(getA, cmp.Compare[int]),
			GreaterOrEqual(getB, cmp.Compare[int]))).Build(func(yield func([2]int, int) bool) {
			for id := range 4096 {
				if !yield([2]int{id, id % 16}, id) {
					return
				}
			}
		})
		if err != nil {
			b.Fatal(err)
		}
		query := [2]int{0, 15}
		var found []int
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			found = found[:0]
			index.SearchOne(query, &found)
		}
	})
	b.Run("EmptyUnsupported", func(b *testing.B) {
		probe := &countingRule{ids: []uint32{0, 1, 2, 3, 4, 5, 6, 7}}
		empty := &checkerOnlyRule{child: &countingRule{}}
		r := &allRule[int]{children: []Rule[int]{probe, empty}}
		r.prepareSearch()
		pool := newBitmapPool()
		dst := roaring.New()
		var remaining [2]rankedBitmap
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			dst.AddRange(0, 8)
			remaining = [2]rankedBitmap{{childIdx: 0, card: ^uint64(0)}, {childIdx: 1, card: ^uint64(0)}}
			r.validateCandidateBitmap(0, dst, pool, remaining[:])
			r.releaseRanked(pool, remaining[:])
		}
	})
}
