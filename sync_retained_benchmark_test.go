package ruleix_test

import (
	"github.com/typomaker/ruleix"
	"runtime"
	"testing"
)

// Apple M1 Max, Go 1.27.3, GOMAXPROCS=1, three interleaved 5x runs:
// 6dcd734/ae3c196: retained heap 262712/262722 B/index (overlapping ranges).
// See docs/prepared-payload-evidence.md; numeric inverse columns are not attached.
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
		ix, err := buildSyncBenchmarkIndex(builder, values, ids)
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
