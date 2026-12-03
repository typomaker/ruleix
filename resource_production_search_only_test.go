package ruleix_test

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"slices"
	"testing"
	"time"
)

// Three pairs at 5M: default p99 9.437/10.486ms; nogc 6.947/6.685ms;
// released input 7.471/7.340ms, live heap 304.845MB vs 1714.194MB kept.
// Compare 4ef75ab/fc53938; see docs/fingerprint-preparation-evidence.md.
// M1 Max, Go1.27.3, GOMAXPROCS=4, RULEIX_RESOURCE_SIZE=5000000, -benchtime=1x.
// Select one exact default/nogc/released leaf per process; each lasts two seconds.
// nogc is a bounded diagnostic, not a production recommendation or memory gate.
// released keeps normal GC and drops fixture input after index construction.
func BenchmarkResourceProductionSearchOnly(b *testing.B) {
	for _, size := range resourceBenchmarkSizes(b) {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			for _, mode := range []string{"default", "nogc", "released"} {
				b.Run(mode, func(b *testing.B) {
					if b.N != 1 {
						b.Fatal("reader-only control requires -benchtime=1x")
					}
					rows, ids := productionBenchmarkDataN(size)
					var probeID productionBenchmarkID
					probeID[0] = 255
					rows = append(rows, productionBenchmarkConstraint{})
					ids = append(ids, probeID)
					ix := buildResourceProductionIndex(b, rows, ids)
					query := productionBenchmarkQuery(100)
					query.customerUUID = &[16]byte{255}
					expected := [][]productionBenchmarkID{nil}
					ix.Search([]productionBenchmarkConstraint{query}, expected)
					if !slices.Contains(expected[0], probeID) {
						b.Fatal("missing wildcard probe ID")
					}
					if mode == "released" {
						rows, ids = nil, nil
					}
					runtime.GC()
					runtime.GC()
					if mode == "nogc" {
						previous := debug.SetGCPercent(-1)
						defer debug.SetGCPercent(previous)
					}
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					b.ResetTimer()
					readers := startResourceProductionReaders(ix, query, expected[0])
					time.Sleep(2 * time.Second)
					stats, elapsed := readers.finish(b)
					b.StopTimer()
					runtime.ReadMemStats(&after)
					reportContentionReaders(b, "search", stats, elapsed)
					b.ReportMetric(float64(before.HeapAlloc), "live-heap-B")
					b.ReportMetric(float64(after.NumGC-before.NumGC), "gc-cycles")
					b.ReportMetric(float64(after.PauseTotalNs-before.PauseTotalNs)/1000, "gc-stop-total-us")
					if stats.count != 0 {
						b.ReportMetric(float64(after.TotalAlloc-before.TotalAlloc)/float64(stats.count), "reader-B/call")
					}
					runtime.KeepAlive(ix)
					runtime.KeepAlive(rows)
					runtime.KeepAlive(ids)
				})
			}
		})
	}
}
