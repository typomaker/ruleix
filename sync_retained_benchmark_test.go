package ruleix_test

import (
	"github.com/typomaker/ruleix"
	"runtime"
	"testing"
)

// Latest local results and run parameters are in docs/incremental-sync.md.
// Retained heap is measured after two GCs with all completed indexes kept alive.
func BenchmarkSyncRetained(b *testing.B) {
	values, ids := syncBenchmarkData()
	builder := ruleix.New[syncBenchmarkValue, int](syncBenchmarkSchema("composite"))
	indexes := make([]*ruleix.Index[syncBenchmarkValue, int], b.N)
	runtime.GC()
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	b.ResetTimer()
	for n := range b.N {
		ix, err := buildFixture(builder, zipFixture(values, ids))
		if err != nil {
			b.Fatal(err)
		}
		indexes[n] = ix
	}
	b.StopTimer()
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(indexes)
	runtime.KeepAlive(values)
	runtime.KeepAlive(ids)
	runtime.KeepAlive(builder)
	if after.HeapAlloc > before.HeapAlloc {
		b.ReportMetric(float64(after.HeapAlloc-before.HeapAlloc)/float64(b.N), "retained-B/index")
	}
}
