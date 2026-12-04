package ruleix_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"testing"
	"time"
)

// Two balanced flat0997375/finaltrial pairs,5M rows,three readers,two seconds:
// regular released p99 7.209/2.163ms; shuffled9.700/4.391ms;
// regular kept10.355/1.934ms; shuffled29.229/3.441ms. GOGC=100,
// GOMAXPROCS=4, M1 Max, Go1.27.3, RULEIX_RESOURCE_SIZE=5000000,1x.
// Exact sources/commands and allocation results: docs/atomic-publication-validation.md.
// RULEIX_RESOURCE_SHUFFLE=1 enables paired PCG(17,29) input shuffling.
// Select exact default/nogc/released leaves; each reader window lasts two seconds.
// nogc is a bounded diagnostic, not a production recommendation or memory gate.
// released keeps normal GC and drops fixture input after index construction.
// RULEIX_RESOURCE_PRIME_UPDATES=1 publishes32 patch16 replacements before
// measurement; the latest controls above leave this disabled.
// RULEIX_UPSERT_PROFILE optionally profiles only the reader window; use
// -memprofilerate=16384 and subtract alloc-before from alloc-after.
func BenchmarkResourceProductionSearchOnly(b *testing.B) {
	for _, size := range resourceBenchmarkSizes(b) {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			for _, mode := range []string{"default", "nogc", "released"} {
				b.Run(mode, func(b *testing.B) {
					if b.N != 1 {
						b.Fatal("reader-only control requires -benchtime=1x")
					}
					rows, ids := productionBenchmarkDataN(size)
					shuffleResourceProductionInput(rows, ids)
					var probeID productionBenchmarkID
					probeID[0] = 255
					rows = append(rows, productionBenchmarkConstraint{})
					ids = append(ids, probeID)
					ix := buildResourceProductionIndex(b, rows, ids)
					primeResourceProductionSearch(b, ix, rows, ids)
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
					stopProfile := startContentionProfile(b)
					b.ResetTimer()
					readers := startResourceProductionReaders(ix, query, expected[0])
					time.Sleep(2 * time.Second)
					stats, elapsed := readers.finish(b)
					b.StopTimer()
					runtime.ReadMemStats(&after)
					stopProfile()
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

func shuffleResourceProductionInput(rows []productionBenchmarkConstraint, ids []productionBenchmarkID) {
	if os.Getenv("RULEIX_RESOURCE_SHUFFLE") != "1" {
		return
	}
	rng := rand.New(rand.NewPCG(17, 29))
	rng.Shuffle(len(rows), func(i, j int) { rows[i], rows[j] = rows[j], rows[i]; ids[i], ids[j] = ids[j], ids[i] })
}
