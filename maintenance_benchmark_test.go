package ruleix_test

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/typomaker/ruleix"
)

// Separate maintenance controls: unchanged generation sweep, small retirement,
// and retirement with slot compaction. Use one exact leaf, -benchtime=1x,
// GOMAXPROCS=4, GOGC=100, RULEIX_RESOURCE_SIZE=5000000 and paired processes.
// Two balanced flatfinal/finaltrial pairs:5M compaction Search max934.389/27.710ms,
// p99 25.428/3.703ms; isolated Sync1.507/2.013s. Setup and exact samples:
// docs/atomic-maintenance-controls.md. RULEIX_MAINTENANCE_MEMORY=1 samples heap
// separately; memory-diagnostic Search times are not ordinary latency claims.
func BenchmarkResourceSyncMaintenance(b *testing.B) {
	for _, size := range resourceBenchmarkSizes(b) {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			for _, operation := range []string{"no-retirement", "small-retirement", "compaction"} {
				b.Run(operation, func(b *testing.B) {
					for _, readers := range []bool{false, true} {
						name := "isolated"
						if readers {
							name = "readers"
						}
						b.Run(name, func(b *testing.B) { benchmarkResourceSyncMaintenance(b, size, operation, readers) })
					}
				})
			}
		})
	}
}

func benchmarkResourceSyncMaintenance(b *testing.B, size int, operation string, readers bool) {
	if b.N != 1 {
		b.Fatal("maintenance controls require -benchtime=1x")
	}
	rows, ids := productionBenchmarkDataN(size)
	var probeID productionBenchmarkID
	probeID[0] = 255
	rows, ids = append(rows, productionBenchmarkConstraint{}), append(ids, probeID)
	ix := buildResourceProductionIndex(b, rows, ids)
	query := productionBenchmarkQuery(100)
	query.customerUUID = &[16]byte{255}
	expected := [][]productionBenchmarkID{nil}
	ix.Search([]productionBenchmarkConstraint{query}, expected)
	retired := 0
	switch operation {
	case "small-retirement":
		retired = min(256, size/10)
	case "compaction":
		retired = size * 3 / 5
	}
	for _, id := range expected[0] {
		if id != probeID && binary.BigEndian.Uint64(id[8:]) < uint64(retired) {
			b.Fatal("query overlaps retired prefix")
		}
	}
	ix.TestPrepareSyncRetiringPrefix(uint64(retired))
	runtime.GC()
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	memoryControl := startMaintenanceHeapControl()
	var active *resourceProductionReaders
	if readers {
		active = startResourceProductionReaders(ix, query, expected[0])
	}
	b.ResetTimer()
	started := time.Now()
	err := ix.Sync()
	elapsed := time.Since(started)
	b.StopTimer()
	if err != nil {
		b.Fatal(err)
	}
	if active != nil {
		stats, seconds := active.finish(b)
		reportContentionReaders(b, "maintenance-search", stats, seconds)
	}
	memoryControl.finish(b)
	runtime.ReadMemStats(&after)
	b.ReportMetric(float64(elapsed.Nanoseconds())/1000, "sync-us")
	b.ReportMetric(float64(after.NumGC-before.NumGC), "maintenance-gc-cycles")
	stats := ix.TestResourceCensus()
	wantLive := uint64(size + 1 - retired)
	if stats.LiveIDs != wantLive || (operation == "compaction" && stats.Slots != wantLive) {
		b.Fatal("maintenance did not produce the expected live/compacted slots")
	}
	b.ReportMetric(float64(stats.LiveIDs), "live-IDs")
	b.ReportMetric(float64(stats.Slots), "slots")
	found := [][]productionBenchmarkID{nil}
	ix.Search([]productionBenchmarkConstraint{query}, found)
	if !slices.Equal(found[0], expected[0]) {
		b.Fatal("maintenance changed unaffected ordered Search results")
	}
	runtime.KeepAlive(ix)
	runtime.KeepAlive(rows)
	runtime.KeepAlive(ids)
}

// Force and verify a precision change separately from ordinary exact Upsert.
// One fixed 4096-ID index, sixteen IDs receive 512 constraints each. Only exact
// recall is required from Lossy Search; returned IDs must remain sorted/unique.
// Two balanced flatfinal/finaltrial pairs: Search max3203.366/4.271ms,
// p99 430.1/7.679us. Use1x,GOMAXPROCS=4/GOGC=100; sampled memory runs
// are separate. See docs/atomic-maintenance-controls.md for exact controls.
func BenchmarkLossyPrecisionMaintenance(b *testing.B) {
	for _, readers := range []bool{false, true} {
		name := "isolated"
		if readers {
			name = "readers"
		}
		b.Run(name, func(b *testing.B) { benchmarkLossyPrecisionMaintenance(b, readers) })
	}
}

func benchmarkLossyPrecisionMaintenance(b *testing.B, readers bool) {
	if b.N != 1 {
		b.Fatal("precision maintenance requires -benchtime=1x")
	}
	rows, ids := syncBenchmarkData()
	ix, err := buildSyncBenchmarkIndex(ruleix.New[syncBenchmarkValue, int](syncBenchmarkSchema("lossy")), rows, ids)
	if err != nil {
		b.Fatal(err)
	}
	query := syncBenchmarkValue{key: 31, lower: 130, upper: 250}
	var exact []int
	for id, row := range rows {
		if id >= 16 && row.key == query.key && row.lower <= query.lower && row.upper >= query.upper {
			exact = append(exact, id)
		}
	}
	patch := make([][]syncBenchmarkValue, 16)
	for id := range patch {
		patch[id] = make([]syncBenchmarkValue, 512)
		for n := range patch[id] {
			key := 100000 + id*512 + n
			patch[id][n] = syncBenchmarkValue{key: key, lower: key, upper: key + 1000000}
		}
	}
	before := ix.TestPostingPrecisions()
	memoryControl := startMaintenanceHeapControl()
	var active *resourceProductionReaders
	if readers {
		active = startMaintenanceReaders(func() (func(), func() bool) {
			queries := []syncBenchmarkValue{query}
			found := [][]int{make([]int, 0, len(ids))}
			return func() {
				found[0] = found[0][:0]
				ix.Search(queries, found)
			}, func() bool { return validMaintenanceRecall(found[0], exact, len(ids)) }
		})
	}
	b.ResetTimer()
	started := time.Now()
	err = ix.Upsert(ids[:16], patch)
	elapsed := time.Since(started)
	b.StopTimer()
	if active != nil {
		stats, seconds := active.finish(b)
		reportContentionReaders(b, "maintenance-search", stats, seconds)
	}
	memoryControl.finish(b)
	if err != nil {
		b.Fatal(err)
	}
	changed := 0
	for owner, precision := range ix.TestPostingPrecisions() {
		if before[owner] != precision {
			changed++
		}
	}
	if changed == 0 {
		b.Fatal("fixture did not exercise a precision change")
	}
	b.ReportMetric(float64(changed), "changed-precision-components")
	b.ReportMetric(float64(elapsed.Nanoseconds())/1000, "precision-update-us")
	found := make([][]int, 1)
	ix.Search([]syncBenchmarkValue{query}, found)
	if !validMaintenanceRecall(found[0], exact, len(ids)) {
		b.Fatal("precision maintenance lost exact matches")
	}
	runtime.KeepAlive(ix)
}

func validMaintenanceRecall(found, exact []int, size int) bool {
	for n, id := range found {
		if id < 0 || id >= size || (n > 0 && found[n-1] >= id) {
			return false
		}
	}
	for _, id := range exact {
		if _, present := slices.BinarySearch(found, id); !present {
			return false
		}
	}
	return true
}
