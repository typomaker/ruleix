package ruleix_test

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"testing"

	"github.com/typomaker/ruleix"
)

func resourceBenchmarkSizes(b *testing.B) []int {
	b.Helper()
	if raw := os.Getenv("RULEIX_RESOURCE_SIZE"); raw != "" {
		size, err := strconv.Atoi(raw)
		if err != nil || size < 256 {
			b.Fatal("RULEIX_RESOURCE_SIZE must be an integer >=256")
		}
		return []int{size}
	}
	return []int{productionBenchmarkEntries}
}

func buildResourceProductionIndex(b *testing.B, rows []productionBenchmarkConstraint,
	ids []productionBenchmarkID,
) *ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID] {
	b.Helper()
	ix, err := ruleix.New[productionBenchmarkConstraint, productionBenchmarkID](productionBenchmarkSchema()).Build()
	if err != nil {
		b.Fatal(err)
	}
	sets := make([][]productionBenchmarkConstraint, len(rows))
	for i := range sets {
		sets[i] = rows[i : i+1]
	}
	if err := ix.Upsert(ids, sets); err != nil {
		b.Fatal(err)
	}
	if err := ix.Sync(); err != nil {
		b.Fatal(err)
	}
	return ix
}

// Three interleaved samples: 5M IDs, identity directories 304,504,816 B/index
// vs baseline 304,478,936 B. No inverse columns are attached yet. The raw
// uint32 reverse-link payload estimate remains 160,610,032 B.
// Use M1 Max, Go 1.27.3, GOMAXPROCS=4, -benchtime=1x and
// RULEIX_RESOURCE_SIZE=38098/1000000/5000000. See docs/resource-update-implementation.md.
func BenchmarkResourceProductionCensus(b *testing.B) {
	for _, size := range resourceBenchmarkSizes(b) {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			rows, ids := productionBenchmarkDataN(size)
			runtime.GC()
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			b.ResetTimer()
			var ix *ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID]
			for range b.N {
				ix = buildResourceProductionIndex(b, rows, ids)
			}
			b.StopTimer()
			runtime.GC()
			runtime.GC()
			runtime.ReadMemStats(&after)
			stats := ix.TestResourceCensus()
			b.ReportMetric(float64(stats.LiveIDs), "live-IDs")
			b.ReportMetric(float64(stats.Slots), "slots")
			b.ReportMetric(float64(stats.Components), "components")
			b.ReportMetric(float64(stats.Postings), "logical-postings")
			b.ReportMetric(float64(stats.ConcreteMemberships), "concrete-memberships")
			b.ReportMetric(float64(stats.WildcardMemberships), "wildcard-memberships")
			b.ReportMetric(float64(stats.ConcreteMemberships*4), "raw32-membership-B")
			b.ReportMetric(float64(stats.PackedHandleBits)/8, "packed-code-lower-B")
			if after.HeapAlloc >= before.HeapAlloc {
				b.ReportMetric(float64(after.HeapAlloc-before.HeapAlloc), "retained-index-B")
			}
			runtime.KeepAlive(ix)
			runtime.KeepAlive(rows)
			runtime.KeepAlive(ids)
		})
	}
}
