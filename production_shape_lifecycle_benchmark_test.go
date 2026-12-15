//nolint:lll // Production-shaped getters stay inline for benchmark fidelity.
package ruleix_test

import (
	"testing"

	"github.com/typomaker/ruleix"
)

// BenchmarkProductionShapeLossySearch uses public Search at a 50% retained
// memory budget. The synthetic rows and two rotating queries match the exact
// control. Build and input preparation are outside timing.
// M1 Max, Go 1.27.3, GOMAXPROCS=1, GOGC=100, 500ms x3, fe3e041 production:
// Batch=1: 75,225 ns/op, 41,541 B/op, 32 allocations;
// Batch=100: 231,355 ns/op, 127,062 B/op, 119 allocations; budget 320,895 bytes.
// go test -run '^$' -bench '^BenchmarkProductionShapeLossySearch$/' -benchtime=500ms -count=3 -cpu=1 -benchmem
// These public lifetime measurements are not comparable to historical Local
// loops. See docs/production-public-benchmark.md for protocol and raw evidence.
func BenchmarkProductionShapeLossySearch(b *testing.B) {
	constraints, ids := productionBenchmarkData()
	var inspector ruleix.Inspector
	_, err := ruleix.New[productionBenchmarkConstraint, productionBenchmarkID](ruleix.Inspect(
		&inspector,
		ruleix.Lossy(productionBenchmarkSchema(), ruleix.MemoryLimit(^uint64(0))),
	)).Build(ruleix.Zip(constraints, ids))
	if err != nil {
		b.Fatal(err)
	}
	exactBytes, ok := inspector.Snapshot().MemoryUsage()
	if !ok {
		b.Fatal("exact production memory usage is unavailable")
	}
	budget := exactBytes / 2
	index, err := ruleix.New[productionBenchmarkConstraint, productionBenchmarkID](
		ruleix.Lossy(productionBenchmarkSchema(), ruleix.MemoryLimit(budget)),
	).Build(ruleix.Zip(constraints, ids))
	if err != nil {
		b.Fatal(err)
	}
	queries := [...]productionBenchmarkConstraint{
		productionBenchmarkQuery(100),
		productionBenchmarkQuery(101),
	}
	benchmarkPublicProductionShape(b, index, queries[:], len(constraints), budget)
}
