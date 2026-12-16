package ruleix_test

import (
	"fmt"
	"testing"

	"github.com/typomaker/ruleix"
)

// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, 10000x, Fresh mixed/100.
// Hinted cold UUID/house-50 uniform allocated 6.40/5.05 MB in 157/50.6 ms.
// Mean Search was 11.79/12.65 us per 100 with zero allocations.
func BenchmarkSizingHouse(b *testing.B) {
	rows, ids := loadProductionDumpBenchmark(b)
	stream := newProductionRequestStream(b, productionBatchRequests(b, rows, ids, "mixed"), true)
	raw := make([][]productionDumpConstraint, 10000)
	for i := range raw {
		raw[i] = make([]productionDumpConstraint, 100)
		stream.fill(b, raw[i])
	}
	b.Run("uuid", func(b *testing.B) { ruleix.SizeBenchForTest(b, productionDumpSchema(), rows, ids, raw) })
	for _, size := range houseSizes {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			f := makeHouseRadiusFixture(rows, ids, size)
			bank := make([][]houseRadiusRow, len(raw))
			for i := range bank {
				bank[i] = make([]houseRadiusRow, 100)
				f.project(bank[i], raw[i])
			}
			profiles := []string{"uniform"}
			if size == 50 {
				profiles = levelProfiles
			}
			for _, profile := range profiles {
				b.Run(profile, func(b *testing.B) {
					ruleix.SizeBenchForTest(b, houseRadiusSchema(), levelRows(f, profile, 11), f.ids, bank)
				})
			}
		})
	}
}
