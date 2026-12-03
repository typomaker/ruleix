package ruleix_test

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"testing"
)

// Three pairs be8ddaf/0842cdc: regular Index 304.505/307.041MB, shuffled
// 314.361/354.231MB; initial fill 8.542/10.184s and 11.377/15.650s.
// M1 Max, Go1.27.3, GOMAXPROCS=4, RULEIX_RESOURCE_SIZE=5000000, -benchtime=1x.
// See docs/inverse-column-evidence.md for exact bytes and open Search gates.
// This measures the complete Index, unlike the independent codec delta probe.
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
					stats := ix.TestResourceCensus()
					b.ReportMetric(float64(stats.ConcreteMemberships), "concrete-memberships")
					b.ReportMetric(float64(stats.Postings), "logical-postings")
					if census, ok := any(ix).(interface{ TestAttachedMembershipCensus() map[string]uint64 }); ok {
						for metric, value := range census.TestAttachedMembershipCensus() {
							b.ReportMetric(float64(value), metric)
						}
					}
					runtime.KeepAlive(ix)
					runtime.KeepAlive(rows)
					runtime.KeepAlive(ids)
				})
			}
		})
	}
}
