package ruleix_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/typomaker/ruleix"
)

func redundantProductionMissBank(
	t testing.TB, rows []productionDumpConstraint, ids []uuid.UUID, mode string,
) [][]productionDumpConstraint {
	t.Helper()
	bank := productionBatchRequests(t, rows, ids, "mixed")
	for _, request := range bank {
		for i := range request {
			q := &request[i]
			switch mode {
			case "activity":
				q.Activity = productionDumpRange{time.Unix(0, 0).UTC(), time.Unix(0, 0).UTC()}
			case "slot":
				q.SlotTime = productionDumpRange{time.Unix(0, 0).UTC(), time.Unix(0, 0).UTC()}
			case "mixed":
				if i%2 == 0 {
					q.SlotTime = productionDumpRange{time.Unix(0, 0).UTC(), time.Unix(0, 0).UTC()}
				}
			}
		}
	}
	return bank
}

// Original 96630-row dump, public production timing/latency harness.
// M1 Max, Go 1.27.3, P1/GOGC100; six 10000-call pairs versus f6e355f:
// 9982 -> 9984 ns/op (+0.02%) (Activity miss).
// 10819 -> 10825 ns/op (+0.06%) (SlotTime miss).
func BenchmarkRedundantProductionMiss(b *testing.B) {
	rows, ids := loadProductionDumpBenchmark(b)
	index, err := ruleix.New[productionDumpConstraint, uuid.UUID](productionDumpSchema()).Build(ruleix.Zip(rows, ids))
	if err != nil {
		b.Fatal(err)
	}
	for _, mode := range []string{"activity", "slot", "mixed"} {
		bank := redundantProductionMissBank(b, rows, ids, mode)
		for _, width := range []int{1, 5, 15, 100} {
			b.Run(fmt.Sprintf("%s/Width%d", mode, width), func(b *testing.B) {
				benchmarkPublicProductionCase(b, index, bank, false, width, len(rows))
			})
		}
	}
}
func TestProductionRedundantRangeMissOracle(t *testing.T) {
	if os.Getenv("RULEIX_PRODUCTION_DUMP") == "" {
		t.Skip("set RULEIX_PRODUCTION_DUMP for the redundant range oracle")
	}
	rows, ids := loadProductionDumpBenchmarkTB(t)
	index, err := ruleix.New[productionDumpConstraint, uuid.UUID](productionDumpSchema()).Build(ruleix.Zip(rows, ids))
	if err != nil {
		t.Fatal(err)
	}
	oracle := newProductionScanOracle(rows, ids)
	for _, mode := range []string{"activity", "slot", "mixed"} {
		bank := redundantProductionMissBank(t, rows, ids, mode)
		for _, request := range bank {
			for _, width := range []int{1, 5, 15, 100} {
				if mode != "mixed" {
					for _, q := range request[:width] {
						if len(oracle.matches(q)) != 0 {
							t.Fatalf("%s must have no scalar matches", mode)
						}
					}
				}
				checkPublicProductionSearch(t, index, oracle, request[:width])
			}
		}
	}
}
