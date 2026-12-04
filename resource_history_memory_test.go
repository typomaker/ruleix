package ruleix_test

import (
	"fmt"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
)

// Memory-only history control: 128 changed publications of256 IDs, input
// released, three concurrent readers, two collections before/after. Use1x,
// GOMAXPROCS=4/GOGC=100 and RULEIX_RESOURCE_SIZE=5000000. Two balanced
// flatfinal/finaltrial pairs retain307.134/308.051MB after collections;
// observed extra peaks320.280/303.030MB. See docs/atomic-publication-validation.md.
// Heap sampling and forced collections make ns/op unsuitable for latency claims.
func BenchmarkResourceProductionHistoryMemory(b *testing.B) {
	for _, size := range resourceBenchmarkSizes(b) {
		b.Run(fmt.Sprint(size), func(b *testing.B) { benchmarkResourceHistoryMemory(b, size) })
	}
}

func benchmarkResourceHistoryMemory(b *testing.B, size int) {
	if b.N != 1 || size < 256 {
		b.Fatal("history memory control requires -benchtime=1x and at least256 IDs")
	}
	rows, ids := productionBenchmarkDataN(size)
	var probeID productionBenchmarkID
	probeID[0] = 255
	rows, ids = append(rows, productionBenchmarkConstraint{}), append(ids, probeID)
	ix := buildResourceProductionIndex(b, rows, ids)
	patchIDs := slices.Clone(ids[:256])
	patch := make([][]productionBenchmarkConstraint, len(patchIDs))
	for n := range patch {
		patch[n] = []productionBenchmarkConstraint{rows[n]}
	}
	base := rows[0].activity.since
	ranges := [2]productionBenchmarkTimeRange{
		{base.AddDate(4, 0, 0), base.AddDate(4, 0, 2)},
		{base.AddDate(5, 0, 0), base.AddDate(5, 0, 2)},
	}
	query := productionBenchmarkQuery(100)
	query.customerUUID = &[16]byte{255}
	for _, row := range rows[:256] {
		if row.customerUUID == nil || *row.customerUUID == *query.customerUUID {
			b.Fatal("history query overlaps changed IDs")
		}
	}
	expected := [][]productionBenchmarkID{nil}
	ix.Search([]productionBenchmarkConstraint{query}, expected)
	rows, ids = nil, nil
	runtime.GC()
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	active := startResourceProductionReaders(ix, query, expected[0])
	var peak atomic.Uint64
	peak.Store(before.HeapAlloc)
	done, joined := make(chan struct{}), make(chan struct{})
	go sampleSyncPeak(&peak, done, joined)
	b.ResetTimer()
	for n := range 128 {
		for id := range patch {
			patch[id][0].activity = &ranges[n%2]
		}
		if err := ix.Upsert(patchIDs, patch); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	stats, seconds := active.finish(b)
	close(done)
	<-joined
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&after)
	reportContentionReaders(b, "history-search", stats, seconds)
	b.ReportMetric(128, "publications")
	b.ReportMetric(float64(before.HeapAlloc), "before-heap-B")
	b.ReportMetric(float64(after.HeapAlloc), "after-heap-B")
	b.ReportMetric(float64(int64(after.HeapAlloc)-int64(before.HeapAlloc)), "retained-change-B")
	b.ReportMetric(float64(peak.Load()-before.HeapAlloc), "observed-peak-extra-B")
	found := [][]productionBenchmarkID{nil}
	ix.Search([]productionBenchmarkConstraint{query}, found)
	if !slices.Equal(found[0], expected[0]) {
		b.Fatal("history changed unaffected ordered Search results")
	}
	runtime.KeepAlive(ix)
	runtime.KeepAlive(patch)
	runtime.KeepAlive(rows)
	runtime.KeepAlive(ids)
}
