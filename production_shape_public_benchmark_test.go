package ruleix_test

import (
	"fmt"
	"testing"

	"github.com/typomaker/ruleix"
)

// Synthetic fixed-query controls, separate from the dump-derived Fresh stream.
// This helper invokes only public Search and times its complete context lifetime.
func benchmarkPublicProductionShape(
	b *testing.B, index *ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID],
	queries []productionBenchmarkConstraint, capacity int, budget uint64,
) {
	for _, length := range []int{1, 100} {
		b.Run(fmt.Sprintf("Repeated/Batch=%d", length), func(b *testing.B) {
			conditions := make([][]productionBenchmarkConstraint, len(queries))
			for turn := range conditions {
				conditions[turn] = make([]productionBenchmarkConstraint, length)
				for i := range conditions[turn] {
					conditions[turn][i] = queries[(i+turn)%len(queries)]
				}
			}
			found := make([][]productionBenchmarkID, length)
			for i := range found {
				found[i] = make([]productionBenchmarkID, 0, capacity)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for turn := range b.N {
				for i := range found {
					found[i] = found[i][:0]
				}
				index.Search(conditions[turn%len(conditions)], found)
			}
			b.StopTimer()
			if budget != 0 {
				b.ReportMetric(float64(budget), "budget-bytes")
			}
		})
	}
}
