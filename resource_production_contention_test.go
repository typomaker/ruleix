package ruleix_test

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"testing"
	"time"

	"github.com/typomaker/ruleix"
)

type resourcePublicationProbe interface {
	TestPublicationDurations() (time.Duration, time.Duration)
}

// Unchanged 6b66d1f/6cf60f1, patch16: isolated Upsert p50 51.380/0.07373ms;
// public Search p99 28.312/6.160ms. All three patches: docs/unchanged-upsert-evidence.md.
// Three pairs, normalized 4ef75ab vs fc53938, 5M rows, patch16 changed:
// diagnostic hold p50 51.380/2.228ms; public Search p99 58.720/24.642ms.
// Isolated Upsert p50 61.866/62.915ms, 10,093,698/10,094,226 B/op.
// M1 Max, Go1.27.3, GOMAXPROCS=4, -benchtime=20x, 25ms reader-load cadence.
// Select exactly one leaf and RULEIX_RESOURCE_SIZE=38098/1000000/5000000.
// Diagnostic lock overlays and public Search are separate experiments. The
// full short-publication goal stays active; see docs/fingerprint-preparation-evidence.md.
// Live hash cache, 3 pairs/100 writes, patch16: isolated p50 61.866/13.369ms;
// busy Search p99 30.409/30.933ms at different achieved rates (14.35/40.10Hz).
// See docs/live-fingerprint-cache.md; equal-cadence acceptance remains open.
// Readiness reuse vs 655165a, M1 Max/Go1.27.3/GOMAXPROCS=4, 5M/patch16:
// 3 pairs/100 isolated writes: p50 13.107/12.583ms, 10.46/6.29MB per write.
// Cumulative diagnostic hold at 100ms cadence: p50 2.228/1.376ms.
// 3 pairs/1000 writes at 25ms: public Search p99 29.360/28.836ms;
// p999 59.769/61.866ms. Wider acceptance stays open; docs/bitmap-preparation-reuse.md.
// Ordered aggregate delta vs cbe3a52, same environment, 3 pairs: 100 isolated
// writes p50 12.845/3.342ms, 6,286,666/820,739 B/op. At 1000 writes and
// 25ms arrival spacing, Search p99 28.836/25.690ms, p999 65.012/55.575ms.
// This reduces detached preparation; see docs/ordered-aggregate-deltas.md.
// Writer handoff, same 5M/patch16 setup, 3 pairs/1000 writes: Search p99
// 29.360/18.350ms, p999 55.575/34.603ms; achieved 40.03/39.78 writes/s.
// External CPU load and open p50/extreme-tail controls are preserved in
// docs/search-writer-delay-trace.md; this is not whole-goal acceptance.
// Ordered derived metadata vs ce31e2d, same fixture/env, 3 pairs: 100-write
// diagnostic hold at 100ms p50 1.343/1.376ms, total Upsert p50 7.471/5.767ms.
// Public 1000 writes/25ms: Search p50 5.767/5.767ms, p99 21.496/16.515ms,
// p999 30.933/31.982ms. Tail/hold differences remain under investigation;
// see docs/ordered-derived-metadata.md. This is not whole-goal acceptance.
// Incremental equality universe, same setup: diagnostic hold p50 1.343/0.9994ms,
// p99 1.638/1.180ms. Public p50 5.767/5.767ms, p99 21.496/23.593ms,
// p999 30.409/32.506ms; repeat/profiles remain required. Isolated Upsert p50
// 3.473/1.311ms, 804,779/803,179 B/op. These are open checkpoint measurements.
// Tail layout preserves hot-field offsets: hold p50 1.376/0.9994ms, p99
// 1.606/1.245ms. Search p99 20.447/24.117ms remains open; matched nested
// traces localize remaining ~0.70ms publication work to interning.
// Source identity vs c832776, same fixture/env and paired counts: hold p50
// 0.983/0.426ms, p99 1.180/0.5734ms; public p50 5.898/5.898ms, p99
// 23.069/21.496ms, p999 32.506/31.457ms. Idle extreme/throughput controls
// remain open; see docs/interner-source-identity.md.
// RULEIX_RESOURCE_INTERVAL overrides the default 25ms arrival spacing.
// FP delta overlay vs 3ce0ad1, 3 paired 5M/patch16 controls, M1 Max/Go1.27.3/GOMAXPROCS=4:
// isolated 0.8894/0.8002ms, 796323/685589 B/op, 1984/1940 allocs; hold 0.3768/0.3686ms.
// Normal 1000x/25ms Search p99 22.020/23.069ms, p999 32.506ms equal; adverse gates remain open.
// The later source registry is excluded; see docs/fingerprint-delta-overlay.md.
func BenchmarkResourceProductionContention(b *testing.B) { benchmarkResourceProductionMatrix(b, false) }

// Bounded no-GC 4ef75ab/fc53938: Search p99 59.769/9.699ms, max 61.144/12.666ms.
// This diagnostic separates collector effects from publication waits.
// Use one exact leaf and -benchtime=20x; this is not a production recommendation.
func BenchmarkResourceProductionNoGCContention(b *testing.B) {
	benchmarkResourceProductionMatrix(b, true)
}

func benchmarkResourceProductionMatrix(b *testing.B, disableGC bool) {
	for _, size := range resourceBenchmarkSizes(b) {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			rows, ids := productionBenchmarkDataN(size)
			// A separate all-wildcard ID guarantees a successful probe search.
			var probeID productionBenchmarkID
			probeID[0] = 255
			rows = append(rows, productionBenchmarkConstraint{})
			ids = append(ids, probeID)
			ix := buildResourceProductionIndex(b, rows, ids)
			releaseResourceProductionInput(&rows, &ids)
			if disableGC {
				runtime.GC()
				runtime.GC()
				previous := debug.SetGCPercent(-1)
				defer debug.SetGCPercent(previous)
			}
			for _, batch := range []int{1, 16, 256} {
				for _, operation := range []string{"changed", "unchanged", "delete-cycle"} {
					for _, readers := range []bool{false, true} {
						load := "isolated"
						if readers {
							load = "readers"
						}
						b.Run(fmt.Sprintf("%d/%s/%s", batch, operation, load), func(b *testing.B) {
							if disableGC && b.N > 100 {
								b.Fatal("no-GC control requires bounded iterations, at most 100")
							}
							benchmarkResourceProductionUpdate(b, ix, rows, ids, batch, operation, readers)
						})
					}
				}
			}
			runtime.KeepAlive(rows)
			runtime.KeepAlive(ids)
		})
	}
}

func benchmarkResourceProductionUpdate(b *testing.B,
	ix *ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID],
	rows []productionBenchmarkConstraint, ids []productionBenchmarkID,
	batch int, operation string, readers bool,
) {
	b.Helper()
	var fixtureMemory runtime.MemStats
	runtime.ReadMemStats(&fixtureMemory)
	reset := make([][]productionBenchmarkConstraint, 256)
	for i := range reset {
		reset[i] = rows[i : i+1]
	}
	if err := ix.Upsert(ids[:256], reset); err != nil {
		b.Fatal(err)
	}
	query := productionBenchmarkQuery(100)
	query.customerUUID = &[16]byte{255}
	// All mutable IDs have concrete customer keys distinct from the probe key.
	for _, row := range rows[:256] {
		if row.customerUUID == nil || *row.customerUUID == *query.customerUUID {
			b.Fatal("probe overlaps update IDs")
		}
	}
	expected := [][]productionBenchmarkID{nil}
	ix.Search([]productionBenchmarkConstraint{query}, expected)
	if !slices.Contains(expected[0], ids[len(ids)-1]) {
		b.Fatal("missing wildcard probe ID")
	}
	idle := startResourceProductionReaders(ix, query, expected[0])
	time.Sleep(100 * time.Millisecond)
	// Save idle metrics after ResetTimer, which clears prior reported metrics.
	idleStats, idleSeconds := idle.finish(b)
	patch := make([][]productionBenchmarkConstraint, batch)
	for i := range patch {
		patch[i] = make([]productionBenchmarkConstraint, 1)
	}
	base := rows[0].activity.since
	ranges := [2]productionBenchmarkTimeRange{
		{base.AddDate(4, 0, 0), base.AddDate(4, 0, 2)},
		{base.AddDate(5, 0, 0), base.AddDate(5, 0, 2)},
	}
	probe, hasProbe := any(ix).(resourcePublicationProbe)
	if os.Getenv("RULEIX_RESOURCE_REQUIRE_PROBE") == "1" && !hasProbe {
		b.Fatal("missing diagnostic publication overlay")
	}
	var beforeMemory, afterMemory runtime.MemStats
	runtime.ReadMemStats(&beforeMemory)
	var active *resourceProductionReaders
	if readers {
		active = startResourceProductionReaders(ix, query, expected[0])
	}
	updates, waits, holds, seconds := runResourceProductionUpdates(
		b, ix, rows, ids[:batch], patch, ranges, operation, readers, probe)
	if active != nil {
		stats, elapsed := active.finish(b)
		reportContentionReaders(b, "busy-search", stats, elapsed)
	}
	runtime.ReadMemStats(&afterMemory)
	b.ReportMetric(float64(afterMemory.NumGC-beforeMemory.NumGC), "busy-gc-cycles")
	b.ReportMetric(float64(fixtureMemory.HeapAlloc), "fixture-live-heap-B")
	b.ReportMetric(float64(afterMemory.PauseTotalNs-beforeMemory.PauseTotalNs)/1000, "busy-gc-stop-total-us")
	reportContentionReaders(b, "idle-search", idleStats, idleSeconds)
	metrics := map[string]*contentionHistogram{"upsert": &updates, "write-wait": &waits, "write-hold": &holds}
	for name, histogram := range metrics {
		if histogram.count == 0 {
			continue
		}
		b.ReportMetric(histogram.percentile(.5)/1000, name+"-p50-us")
		b.ReportMetric(histogram.percentile(.99)/1000, name+"-p99-us")
		b.ReportMetric(float64(histogram.maximum)/1000, name+"-max-us")
	}
	b.ReportMetric(float64(b.N)/seconds, "updates/s")
	if operation != "delete-cycle" || b.N%2 == 0 {
		check := [][]productionBenchmarkID{nil}
		ix.Search(patch[0], check)
		if !slices.Contains(check[0], ids[0]) {
			b.Fatal("updated ID cannot match its own complete constraint")
		}
	}
	runtime.KeepAlive(ix)
}

func runResourceProductionUpdates(b *testing.B,
	ix *ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID],
	rows []productionBenchmarkConstraint, ids []productionBenchmarkID,
	patch [][]productionBenchmarkConstraint, ranges [2]productionBenchmarkTimeRange,
	operation string, readers bool, probe resourcePublicationProbe,
) (contentionHistogram, contentionHistogram, contentionHistogram, float64) {
	interval := resourceProductionInterval(b)
	var updates, waits, holds contentionHistogram
	b.ResetTimer()
	started := time.Now()
	for n := range b.N {
		if readers {
			if delay := time.Until(started.Add(time.Duration(n) * interval)); delay > 0 {
				time.Sleep(delay)
			}
		}
		for i := range patch {
			patch[i] = patch[i][:1]
			patch[i][0] = rows[i]
			if operation == "changed" {
				patch[i][0].activity = &ranges[n%2]
			}
			if operation == "delete-cycle" && n%2 == 0 {
				patch[i] = patch[i][:0]
			}
		}
		var priorWait, priorHold time.Duration
		if probe != nil {
			priorWait, priorHold = probe.TestPublicationDurations()
		}
		before := time.Now()
		err := ix.Upsert(ids, patch)
		updates.add(time.Since(before))
		if err != nil {
			b.Fatal(err)
		}
		if probe != nil {
			wait, hold := probe.TestPublicationDurations()
			waits.add(wait - priorWait)
			holds.add(hold - priorHold)
		}
	}
	seconds := time.Since(started).Seconds()
	b.StopTimer()
	return updates, waits, holds, seconds
}
