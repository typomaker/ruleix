package ruleix_test

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/typomaker/ruleix"
)

type resourcePublicationProbe interface {
	TestPublicationDurations() (time.Duration, time.Duration)
}

// Three interleaved pairs, 6dcd734 vs normalized ae3c196, 5M rows, patch16:
// isolated Upsert p50 61.866/60.817ms, 10,519,007/10,093,696 B/op.
// Earlier diagnostic 6dcd734/8889 hold p50 60.817/51.380ms; do not mix sources.
// M1 Max, Go1.27.3, GOMAXPROCS=4, -benchtime=20x, 25ms reader-load cadence.
// Select exactly one leaf and RULEIX_RESOURCE_SIZE=38098/1000000/5000000.
// Diagnostic lock overlays and public Search are separate experiments. The
// full short-publication goal stays active; see docs/prepared-payload-evidence.md.
func BenchmarkResourceProductionContention(b *testing.B) {
	for _, size := range resourceBenchmarkSizes(b) {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			rows, ids := productionBenchmarkDataN(size)
			// A separate all-wildcard ID guarantees a successful probe search.
			var probeID productionBenchmarkID
			probeID[0] = 255
			rows = append(rows, productionBenchmarkConstraint{})
			ids = append(ids, probeID)
			ix := buildResourceProductionIndex(b, rows, ids)
			for _, batch := range []int{1, 16, 256} {
				for _, operation := range []string{"changed", "unchanged", "delete-cycle"} {
					for _, readers := range []bool{false, true} {
						load := "isolated"
						if readers {
							load = "readers"
						}
						b.Run(fmt.Sprintf("%d/%s/%s", batch, operation, load), func(b *testing.B) {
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
	var updates, waits, holds contentionHistogram
	b.ResetTimer()
	started := time.Now()
	for n := range b.N {
		if readers {
			if delay := time.Until(started.Add(time.Duration(n) * 25 * time.Millisecond)); delay > 0 {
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
