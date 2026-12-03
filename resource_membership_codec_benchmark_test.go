package ruleix_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"testing"

	"github.com/typomaker/ruleix"
)

// Three samples: 5M regular slots 2,536,112 B retained / 1.689s construction;
// deterministic shuffled slots 39,875,136 B / 2.010s. Not attached to Upsert.
// M1 Max, Go1.27.3, GOMAXPROCS=4, RULEIX_RESOURCE_SIZE=5000000, -benchtime=1x.
// RULEIX_RESOURCE_SHUFFLE=1 selects PCG(17,29) paired row/ID shuffle.
// The result retains numeric columns alongside the current index, with input
// alive across both heap samples; see docs/posting-identity-integration.md.
func BenchmarkResourceNativeMembershipCodec(b *testing.B) {
	for _, size := range resourceBenchmarkSizes(b) {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			if b.N != 1 {
				b.Fatal("use -benchtime=1x for the codec retained-space probe")
			}
			rows, ids := productionBenchmarkDataN(size)
			if os.Getenv("RULEIX_RESOURCE_SHUFFLE") == "1" {
				random := rand.New(rand.NewPCG(17, 29))
				random.Shuffle(len(rows), func(i, j int) {
					rows[i], rows[j] = rows[j], rows[i]
					ids[i], ids[j] = ids[j], ids[i]
				})
			}
			ix := buildResourceProductionIndex(b, rows, ids)
			runtime.GC()
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			b.ResetTimer()
			// Use one iteration per process: this is a retained-space probe.
			columns, err := ix.TestPrepareMembershipColumns()
			if err != nil {
				b.Fatal(err)
			}
			b.StopTimer()
			runtime.GC()
			runtime.GC()
			runtime.ReadMemStats(&after)
			if after.HeapAlloc >= before.HeapAlloc {
				b.ReportMetric(float64(after.HeapAlloc-before.HeapAlloc), "codec-retained-B")
			}
			b.ReportMetric(float64(len(columns)), "concrete-components")
			for metric, value := range ruleix.ResourceMembershipColumnCensus(columns) {
				b.ReportMetric(float64(value), metric)
			}
			runtime.KeepAlive(columns)
			runtime.KeepAlive(ix)
			runtime.KeepAlive(rows)
			runtime.KeepAlive(ids)
		})
	}
}
