package ruleix

import (
	"fmt"
	"runtime"
	"testing"
)

// Context controls hold recycled pools strongly across two GCs. Weak sync.Pool
// storage may be collected; no source or query reference may remain pinned.
// M1 Max, Go 1.27.3, GOMAXPROCS=1, 128 contexts x3, ca9231c/0ad967a:
// seven keys allocate 1945/1641 B; open 1520/976 B, closed 519/455 B per context.
// Matched results and command parameters: docs/native-ordered-search.md.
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
				contexts[i] = index.batchContext()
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
