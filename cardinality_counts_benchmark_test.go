package ruleix

import (
	"cmp"
	"runtime"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
)

var countBenchmarkSink uint64

// countsPosting exposes immutable postings for the refresh diagnostic.
type countsPosting struct{ bits *roaring.Bitmap }

func (*countsPosting) rule()                                                   {}
func (r *countsPosting) newState(*nodeIDAllocator, *buildStatistics) Rule[int] { return r }
func (*countsPosting) validate(int) error                                      { return nil }
func (*countsPosting) insert(int, uint32)                                      {}
func (r *countsPosting) cardinality(int, *bitmapPool) uint64                   { return r.bits.GetCardinality() }
func (r *countsPosting) lookupPlanningBitmap(int) (*roaring.Bitmap, bool)      { return r.bits, true }
func (r *countsPosting) search(_ int, dst *roaring.Bitmap, _ *bitmapPool)      { dst.Or(r.bits) }
func (*countsPosting) exclude(int, *roaring.Bitmap, *bitmapPool)               {}
func (*countsPosting) collectBuildStatistics([]nodeBuildStatistics)            {}

// M1 Max, Go 1.27.3, GOMAXPROCS=1, GOGC=100; 360933d/8f5b64d, shared da37b20
// fixtures, 500000x and six interleaved samples per binary. Equality/512:
// 529.5 -> 2.2685 ns; native boundary: 104.5 -> 26.535 ns; Between miss:
// 612.85 -> 398.4 ns; refresh: 116.45 -> 92.165 ns. All cases allocate zero.
// Exact commands and scope: docs/experiments/cardinality-counts/README.md.
func BenchmarkCardinalityCounts(b *testing.B) {
	b.Run("Refresh", benchmarkCountRefresh)
	b.Run("EqualityBitmap", benchmarkCountEqualityBitmap)
	b.Run("EqualityBitmapOneContainer", benchmarkCountEqualityOneContainer)
	b.Run("OrderedBitmapBoundary", benchmarkCountBitmapBoundary)
	b.Run("OrderedNativeBoundary", benchmarkCountNativeBoundary)
	b.Run("EqualityWildcard", func(b *testing.B) { benchmarkCountWildcard(b, false) })
	b.Run("OrderedWildcard", func(b *testing.B) { benchmarkCountWildcard(b, true) })
	b.Run("BetweenCacheMiss", benchmarkCountBetweenMiss)
}

func benchmarkCountRefresh(b *testing.B) {
	first := &countsPosting{bits: roaring.BitmapOf(1, 2)}
	second := &countsPosting{bits: roaring.BitmapOf(1, 2, 3)}
	root := &allRule[int]{children: []Rule[int]{first, second}}
	root.prepareSearch()
	pool := newLocalBitmapPool(0)
	root.rememberLocalPlan(pool, []rankedBitmap{{card: 100, childIdx: 0}, {card: 100, childIdx: 1}})
	var ranked [2]rankedBitmap
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		pool.allPlans[root].firstCard = 100
		if !root.rankChildren(0, pool, ranked[:]) {
			b.Fatal("empty")
		}
	}
}

func benchmarkCountEqualityBitmap(b *testing.B) {
	bits := roaring.New()
	for i := uint32(0); i < 512; i++ {
		bits.Add(i << 16)
	}
	set := equalitySet{bits: bits}
	set.internBitmaps(newBitmapInterner())
	set.prepareSearch()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		countBenchmarkSink = set.cardinality()
	}
}

func benchmarkCountEqualityOneContainer(b *testing.B) {
	bits := roaring.New()
	bits.AddRange(0, 4096)
	set := equalitySet{bits: bits}
	set.internBitmaps(newBitmapInterner())
	set.prepareSearch()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		countBenchmarkSink = set.cardinality()
	}
}

func benchmarkCountBitmapBoundary(b *testing.B) {
	index := newOrderedIndex(cmp.Compare[int])
	for key := range 64 {
		for container := range 32 {
			index.insert(key, uint32(container<<16|key))
		}
	}
	index.prepareSearch()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		countBenchmarkSink = index.estimateCardinality(31, true, true)
	}
}

func benchmarkCountNativeBoundary(b *testing.B) {
	index := newOrderedIndex(cmp.Compare[int])
	for key := range 64 {
		for duplicate := range 2 {
			index.insert(key, uint32(key*2+duplicate))
		}
	}
	index.prepareSearch()
	index.packNativeBlock(0, 128, 128, true)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		countBenchmarkSink = index.estimateCardinality(31, true, true)
	}
}

func benchmarkCountBetweenMiss(b *testing.B) {
	rule := Between(
		func(v [2]int) (int, bool) { return v[0], true },
		func(v [2]int) (int, bool) { return v[1], true }, cmp.Compare[int],
	).(*betweenRule[[2]int, int])
	rule = rule.newState(&nodeIDAllocator{}, nil).(*betweenRule[[2]int, int])
	for id := range 128 {
		rule.insert([2]int{id, id + 10}, uint32(id))
	}
	rule.prepareSearch()
	root := &allRule[[2]int]{children: []Rule[[2]int]{rule}}
	root.prepareSearch()
	pool := newLocalBitmapPool(4)
	ranked := []rankedBitmap{{card: ^uint64(0)}}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		ranked[0] = rankedBitmap{card: ^uint64(0)}
		if !root.rankCostlyChildren([2]int{64, 65}, pool, ranked) {
			b.Fatal("empty")
		}
	}
}

func benchmarkCountWildcard(b *testing.B, ordered bool) {
	get := func(int) (int, bool) { return 0, false }
	rule := Include(get)
	if ordered {
		rule = GreaterOrEqual(get, cmp.Compare[int])
	}
	rule = rule.newState(&nodeIDAllocator{}, nil)
	for i := range 512 {
		rule.insert(0, uint32(i)<<16)
	}
	rule.(ruleSearchPreparer).prepareSearch()
	estimator := rule.(cardinalityEstimator[int])
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		countBenchmarkSink = estimator.estimateCardinality(0)
	}
}

// Build and retained bytes are compared independently from search latency.
// Retained runs use 16 live indexes per process and two full GCs.
// Same host/revisions/harness as the count controls. Build: 512x/six samples,
// 817.5525 -> 817.2475 us, 3976 allocations both. Retained: 128x/six samples,
// 104505 -> 104509.5 B/index across two GCs; run variance overlaps.
// Raw byte variation and unchanged layouts: docs/cardinality-build-counts.md.
func BenchmarkCardinalityCountBuild(b *testing.B) {
	rows := make([][2]int, 4096)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = [2]int{i % 64, i % 128}
		ids[i] = i
	}
	schema := func() Rule[[2]int] {
		return All(
			Include(func(v [2]int) (int, bool) { return v[0], true }),
			GreaterOrEqual(func(v [2]int) (int, bool) { return v[1], true }, cmp.Compare[int]),
		)
	}
	b.Run("Build", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			index, err := New[[2]int, int](schema()).Build(Zip(rows, ids))
			if err != nil {
				b.Fatal(err)
			}
			runtime.KeepAlive(index)
		}
	})
	b.Run("Retained", func(b *testing.B) {
		indexes := make([]*Index[[2]int, int], b.N)
		runtime.GC()
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		b.ResetTimer()
		for i := range indexes {
			var err error
			indexes[i], err = New[[2]int, int](schema()).Build(Zip(rows, ids))
			if err != nil {
				b.Fatal(err)
			}
		}
		b.StopTimer()
		runtime.GC()
		runtime.GC()
		runtime.ReadMemStats(&after)
		b.ReportMetric(float64(int64(after.HeapAlloc)-int64(before.HeapAlloc))/float64(b.N), "retained-B/index")
		runtime.KeepAlive(indexes)
	})
}
