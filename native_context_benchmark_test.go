package ruleix

import (
	"fmt"
	"runtime"
	"testing"
)

// Private context diagnostic: pools remain strongly held across two GCs.
// Latest M1 Max, Go 1.27.3, GOMAXPROCS=1, GOGC=100, 128 contexts x3,
// fe3e041 versus shared-byte source, seven keys: both 1,641 B/13 allocations,
// 976 open retained B/context and 455 closed retained B/context.
// -run '^$' -bench '^BenchmarkNativeContextRetained$/^Distinct=7$' -benchtime=128x -cpu=1 -benchmem
// Public request latency is measured separately; see docs/production-public-benchmark.md.
func BenchmarkNativeContextRetained(b *testing.B) {
	for _, distinct := range []int{1, 2, 3, 4, 7, 8, 100} {
		b.Run(fmt.Sprintf("Distinct=%d", distinct), func(b *testing.B) {
			rows, ids := nativeConsumerData("EQ", 8)
			index, err := New[nativeConsumerFixture, int](nativeConsumerSchema("EQ")).Build(Zip(rows, ids))
			if err != nil {
				b.Fatal(err)
			}
			contexts := make([]localContext[nativeConsumerFixture, int], b.N)
			pools := make([]*bitmapPool, b.N)
			runtime.GC()
			runtime.GC()
			var before, open, closed runtime.MemStats
			runtime.ReadMemStats(&before)
			b.ResetTimer()
			for i := range contexts {
				contexts[i] = index.batchContext(0)
				pools[i] = contexts[i].pool
				found := []int{}
				for query := 0; query < distinct; query++ {
					found = found[:0]
					index.search(nativeConsumerFixture{a: query}, &found, pools[i])
				}
			}
			b.StopTimer()
			runtime.GC()
			runtime.GC()
			runtime.ReadMemStats(&open)
			for i := range contexts {
				contexts[i].close()
			}
			runtime.GC()
			runtime.GC()
			runtime.ReadMemStats(&closed)
			b.ReportMetric(float64(int64(open.HeapAlloc)-int64(before.HeapAlloc))/float64(b.N), "open-B/context")
			b.ReportMetric(float64(int64(closed.HeapAlloc)-int64(before.HeapAlloc))/float64(b.N), "closed-B/context")
			runtime.KeepAlive(pools)
			runtime.KeepAlive(index)
		})
	}
}
