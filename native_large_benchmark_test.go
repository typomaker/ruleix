package ruleix

import (
	"os"
	"runtime"
	"strconv"
	"testing"
)

// M1 Max, Go 1.27.3, GOMAXPROCS=1, 5M distinct EQ values, A-B-B-A, ca9231c/3398ae5:
// retained 980.51/335.51 MB, Build 110.20/114.67 s, allocation 3.304/3.691 GB.
// Search: 1.360/1.072 us, 0/0 allocations, 1M calls. These are packing-checkpoint
// results; later query-cache fixes and production-shaped controls stay separate.
// Exact versions and profiles: docs/native-ordered-search.md.
func BenchmarkNativeLarge(b *testing.B) {
	count := 1_000_000
	if value := os.Getenv("RULEIX_NATIVE_ENTRIES"); value != "" {
		var err error
		count, err = strconv.Atoi(value)
		if err != nil {
			b.Fatal(err)
		}
	}
	rows := make([]orderedSmallFixture, count)
	ids := make([]int, count)
	for i := range rows {
		rows[i] = orderedSmallFixture{value: i, op: OperatorEQ}
		ids[i] = i
	}
	build := func() *Index[orderedSmallFixture, int] {
		ix, err := New[orderedSmallFixture, int](orderedSmallSchema(true)).Build(Zip(rows, ids))
		if err != nil {
			b.Fatal(err)
		}
		return ix
	}
	b.Run("Build", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			runtime.KeepAlive(build())
		}
	})
	b.Run("Retained", func(b *testing.B) {
		indexes := make([]*Index[orderedSmallFixture, int], b.N)
		runtime.GC()
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		b.ResetTimer()
		for i := range indexes {
			indexes[i] = build()
		}
		b.StopTimer()
		runtime.GC()
		runtime.GC()
		runtime.ReadMemStats(&after)
		b.ReportMetric(float64(int64(after.HeapAlloc)-int64(before.HeapAlloc))/float64(b.N), "retained-B/op")
		writeOrderedSmallHeap(b)
		runtime.KeepAlive(indexes)
	})
	b.Run("Search", func(b *testing.B) {
		index := build()
		queries := []orderedSmallFixture{{}}
		found := [][]int{make([]int, 0, 1)}
		runtime.GC()
		runtime.GC()
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			queries[0].value = (i * 7919) % count
			found[0] = found[0][:0]
			index.Search(queries, found)
		}
		runtime.KeepAlive(index)
	})
	runtime.KeepAlive(rows)
	runtime.KeepAlive(ids)
}
