package ruleix_test

import (
	"runtime"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

// M1 Max Go 1.27.3, GOMAXPROCS=1 GOGC=100, 2 x 10000x, Fresh/mixed/100
// 361,462 ns, p99 1,190,313 ns, 0 B/op and 0 allocs/op. See docs/production-public-benchmark.md.
// Use the same RULEIX_PRODUCTION_DUMP and BenchmarkProductionBatch/Fresh
// cohorts. Each buyer has one stable point for all offers in a request.
func BenchmarkProductionStoreRadius(b *testing.B) {
	rows, ids := loadProductionDumpBenchmark(b)
	f := makeStoreRadiusFixture(rows, ids)
	index, err := ruleix.New[storeRadiusRow, uuid.UUID](storeRadiusSchema()).Build(ruleix.Zip(f.rows, f.ids))
	require.NoError(b, err)
	b.Run("Fresh", func(b *testing.B) {
		for _, mode := range []string{"mixed", "tiny", "medium", "broad", "zero", "storezero", "slotzero", "intersectzero"} {
			b.Run(mode+"/100", func(b *testing.B) {
				bank := productionBatchRequests(b, rows, ids, mode)
				benchmarkProductionStream(b, index, bank, true, productionDumpOffersPerRequest, len(f.rows), f.project)
				b.ReportMetric(float64(len(f.stores)), "stores/index")
			})
		}
	})
}

// M1 Max Go 1.27.3, GOMAXPROCS=1 GOGC=100, two 12x samples.
// Build 2.03 ms, 769,674 B/op, 3,639 allocations/op.
// Run Build and Retained at a fixed 12x, matching the UUID probes.
// Synthetic coordinates, calibration and source grouping are fixture setup.
func BenchmarkProductionStoreRadiusBuild(b *testing.B) {
	rows, ids := loadProductionDumpBenchmark(b)
	f := makeStoreRadiusFixture(rows, ids)
	builder := ruleix.New[storeRadiusRow, uuid.UUID](storeRadiusSchema())
	b.ReportAllocs()
	for b.Loop() {
		index, err := builder.Build(ruleix.Zip(f.rows, f.ids))
		require.NoError(b, err)
		runtime.KeepAlive(index)
	}
}

// Same 12x settings as Build, with all indexes kept live. 198,095 retained B/index.
func BenchmarkProductionStoreRadiusRetained(b *testing.B) {
	rows, ids := loadProductionDumpBenchmark(b)
	f := makeStoreRadiusFixture(rows, ids)
	indexes := make([]*ruleix.Index[storeRadiusRow, uuid.UUID], b.N)
	builder := ruleix.New[storeRadiusRow, uuid.UUID](storeRadiusSchema())
	runtime.GC()
	runtime.GC()
	before := heapAlloc()
	b.ReportAllocs()
	b.ResetTimer()
	for i := range indexes {
		ix, err := builder.Build(ruleix.Zip(f.rows, f.ids))
		require.NoError(b, err)
		indexes[i] = ix
	}
	b.StopTimer()
	runtime.GC()
	runtime.GC()
	after := heapAlloc()
	runtime.KeepAlive(f)
	runtime.KeepAlive(indexes)
	b.ReportMetric(float64(int64(after)-int64(before))/float64(b.N), "retained-B/index")
}
