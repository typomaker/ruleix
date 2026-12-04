package ruleix_test

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"testing"

	"github.com/typomaker/ruleix"
)

// Three interleaved flat0997375/adaptiveoffsets pairs, regular retained Index:
// 307,146,712/308,020,712 B (+0.2846%); initial fill10.015/10.116s,
// 5,769,432,392/5,424,825,768 B allocated. Fill includes Build,Upsert and Sync;
// it does not measure empty Build alone. Fill-time cause remains unestablished.
// M1 Max, Go1.27.3, GOMAXPROCS=4, GOGC=100, default GOMEMLIMIT,
// RULEIX_RESOURCE_SIZE=5000000, one regular leaf, -benchtime=1x.
// Input remains alive; two GCs precede each delta. Census runs after heap sampling.
// See docs/paged-storage-census.md for exact controls and structural capacity.
func BenchmarkResourceAttachedIndex(b *testing.B) {
	for _, size := range resourceBenchmarkSizes(b) {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			for _, layout := range []string{"regular", "shuffled"} {
				b.Run(layout, func(b *testing.B) {
					if b.N != 1 {
						b.Fatal("use -benchtime=1x for retained Index comparisons")
					}
					rows, ids := productionBenchmarkDataN(size)
					if layout == "shuffled" {
						rng := rand.New(rand.NewPCG(17, 29))
						rng.Shuffle(len(rows), func(i, j int) { rows[i], rows[j] = rows[j], rows[i]; ids[i], ids[j] = ids[j], ids[i] })
					}
					runtime.GC()
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					b.ResetTimer()
					ix := buildResourceProductionIndex(b, rows, ids)
					b.StopTimer()
					runtime.GC()
					runtime.GC()
					runtime.ReadMemStats(&after)
					if after.HeapAlloc >= before.HeapAlloc {
						b.ReportMetric(float64(after.HeapAlloc-before.HeapAlloc), "retained-index-B")
					}
					reportResourceAttachedStorage(b, ix)
					runtime.KeepAlive(ix)
					runtime.KeepAlive(rows)
					runtime.KeepAlive(ids)
				})
			}
		})
	}
}

func reportResourceAttachedStorage(
	b *testing.B, ix *ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID],
) {
	stats := ix.TestResourceCensus()
	b.ReportMetric(float64(stats.ConcreteMemberships), "concrete-memberships")
	b.ReportMetric(float64(stats.Postings), "logical-postings")
	if census, ok := any(ix).(interface{ TestAttachedMembershipCensus() map[string]uint64 }); ok {
		for metric, value := range census.TestAttachedMembershipCensus() {
			b.ReportMetric(float64(value), metric)
		}
	}
	if census, ok := any(ix).(interface{ TestPagedStorageCensus() map[string]uint64 }); ok {
		for metric, value := range census.TestPagedStorageCensus() {
			b.ReportMetric(float64(value), metric)
		}
	}
}
