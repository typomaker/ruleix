package ruleix_test

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"

	"github.com/typomaker/ruleix"
)

// First baseline: 5M rows, patch 16 observed extra peak 9,362,392 B;
// patch 256: 24,336,408 B. Single samples, not peak bounds. Use GOMAXPROCS=4,
// RULEIX_RESOURCE_SIZE=5000000, one exact batch and -benchtime=1x.
// Heap sampling is a separate memory diagnostic, never a latency comparison.
// Protocol and results: docs/resource-update-implementation.md.
func BenchmarkResourceProductionRefreshPeak(b *testing.B) {
	for _, size := range resourceBenchmarkSizes(b) {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			rows, ids := productionBenchmarkDataN(size)
			ix := buildResourceProductionIndex(b, rows, ids)
			for _, batch := range []int{1, 16, 256} {
				b.Run(fmt.Sprint(batch), func(b *testing.B) {
					benchmarkResourceProductionPeak(b, ix, rows, ids[:batch])
				})
			}
			runtime.KeepAlive(rows)
			runtime.KeepAlive(ids)
		})
	}
}

func benchmarkResourceProductionPeak(b *testing.B,
	ix *ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID],
	rows []productionBenchmarkConstraint, ids []productionBenchmarkID,
) {
	patch := make([][]productionBenchmarkConstraint, len(ids))
	for i := range patch {
		patch[i] = []productionBenchmarkConstraint{rows[i]}
	}
	base := rows[0].activity.since
	ranges := [2]productionBenchmarkTimeRange{
		{base.AddDate(4, 0, 0), base.AddDate(4, 0, 2)},
		{base.AddDate(5, 0, 0), base.AddDate(5, 0, 2)},
	}
	var observed uint64
	for n := range b.N {
		for i := range patch {
			patch[i][0].activity = &ranges[n%2]
		}
		runtime.GC()
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		var peak atomic.Uint64
		peak.Store(before.HeapAlloc)
		done, joined := make(chan struct{}), make(chan struct{})
		go sampleSyncPeak(&peak, done, joined)
		err := ix.Upsert(ids, patch)
		runtime.ReadMemStats(&after)
		close(done)
		<-joined
		if err != nil {
			b.Fatal(err)
		}
		maximum := max(peak.Load(), after.HeapAlloc)
		if maximum > before.HeapAlloc {
			observed = max(observed, maximum-before.HeapAlloc)
		}
	}
	b.ReportMetric(float64(observed), "observed-peak-extra-B")
	runtime.KeepAlive(ix)
	runtime.KeepAlive(rows)
}
