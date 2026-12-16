package ruleix_test

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

var houseCohorts = []string{
	"mixed", "tiny", "medium", "broad", "zero", "storezero", "slotzero", "intersectzero"}

// Occupancy limits apply within one exact eligibility class.
var houseSizes = [...]int{10, 30, 50, 100, 200}

// M1 Max Go 1.27.3, Fresh/mixed/100, cap 50, equal UUID eligibility.
// Initial 10000x adaptive run 453.95 us, p99 666.00 us, zero allocations.
// See docs/production-public-benchmark.md for repeats and forced plans.
// Same Fresh cohorts, offers and request stream as BenchmarkProductionBatch.
// Run with GOMAXPROCS=1 GOGC=100 -benchtime=10000x -benchmem.
func BenchmarkProductionHouseRadius(b *testing.B) {
	rows, ids := loadProductionDumpBenchmark(b)
	for _, size := range houseSizes {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			f := makeHouseRadiusFixture(rows, ids, size)
			index, err := ruleix.New[houseRadiusRow, uuid.UUID](houseRadiusSchema()).Build(ruleix.Zip(f.rows, f.ids))
			require.NoError(b, err)
			b.Run("Fresh", func(b *testing.B) {
				for _, mode := range houseCohorts {
					b.Run(mode+"/100", func(b *testing.B) {
						bank := productionBatchRequests(b, rows, ids, mode)
						benchmarkProductionStream(b, index, bank, true, productionDumpOffersPerRequest, len(f.rows), f.project)
						b.ReportMetric(float64(len(f.centers)), "houses/index")
					})
				}
			})
		})
	}
}

// M1 Max Go 1.27.3, GOMAXPROCS=1 GOGC=100, cap 50, adaptive.
// 59.03 ms, 14666480 allocated B, 14941 kB peak, 2134 kB retained.
// Run Build and Retained at 12x. Fixture preparation stays outside Build.
// Peak at 1x measures a single cold Build with collection disabled.
func BenchmarkProductionHouseCost(b *testing.B) {
	rows, ids := loadProductionDumpBenchmark(b)
	b.Run("UUID", func(b *testing.B) { houseCost(b, productionDumpSchema(), rows, ids) })
	for _, size := range houseSizes {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			f := makeHouseRadiusFixture(rows, ids, size)
			houseCost(b, houseRadiusSchema(), f.rows, f.ids)
		})
	}
}

func houseCost[T any](b *testing.B, schema ruleix.Rule[T], rows []T, ids []uuid.UUID) {
	b.Run("Build", func(b *testing.B) {
		builder := ruleix.New[T, uuid.UUID](schema)
		b.ReportAllocs()
		for b.Loop() {
			ix, err := builder.Build(ruleix.Zip(rows, ids))
			require.NoError(b, err)
			runtime.KeepAlive(ix)
		}
	})
	b.Run("Retained", func(b *testing.B) {
		indexes := make([]*ruleix.Index[T, uuid.UUID], b.N)
		builder := ruleix.New[T, uuid.UUID](schema)
		runtime.GC()
		runtime.GC()
		before := heapAlloc()
		b.ResetTimer()
		for i := range indexes {
			ix, err := builder.Build(ruleix.Zip(rows, ids))
			require.NoError(b, err)
			indexes[i] = ix
		}
		b.StopTimer()
		runtime.GC()
		runtime.GC()
		after := heapAlloc()
		runtime.KeepAlive(rows)
		runtime.KeepAlive(ids)
		runtime.KeepAlive(indexes)
		b.ReportMetric(float64(int64(after)-int64(before))/float64(b.N), "retained-B/index")
	})
	b.Run("Peak", func(b *testing.B) {
		var peak uint64
		for range b.N {
			runtime.GC()
			runtime.GC()
			old := debug.SetGCPercent(-1)
			before := heapAlloc()
			ix, err := ruleix.New[T, uuid.UUID](schema).Build(ruleix.Zip(rows, ids))
			after := heapAlloc()
			debug.SetGCPercent(old)
			require.NoError(b, err)
			peak = max(peak, after-before)
			runtime.KeepAlive(ix)
		}
		runtime.KeepAlive(rows)
		runtime.KeepAlive(ids)
		b.ReportMetric(float64(peak), "peak-B/index")
	})
}
