package ruleix_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

// Diagnostics run separately from the immutable timed binaries. The existing
// strategy bridge is used only here; timed calls use public Index.Search.
func TestBatchRouteDispatchDiagnostics(t *testing.T) {
	path := os.Getenv("RULEIX_BATCH_ROUTE_DIAGNOSTICS")
	if path == "" {
		t.Skip("set RULEIX_BATCH_ROUTE_DIAGNOSTICS for untimed route counters")
	}
	rows, ids := loadProductionDumpBenchmarkTB(t)
	index, err := ruleix.New[productionDumpConstraint, uuid.UUID](productionDumpSchema()).Build(ruleix.Zip(rows, ids))
	require.NoError(t, err)
	oracle := newProductionScanOracle(rows, ids)
	report := make(map[string]map[string]uint64)
	for _, mode := range []string{"mixed", "tiny", "medium", "broad", "unrelated"} {
		bank := productionBatchRequests(t, rows, ids, mode)
		stream := newProductionRequestStream(t, bank, mode != "unrelated")
		query := make([]productionDumpConstraint, productionDumpOffersPerRequest)
		for sample := range 16 {
			stream.fill(t, query)
			want := checkPublicProductionSearch(t, index, oracle, query)
			for _, strategy := range []string{"Local", "Typed"} {
				found := make([][]uuid.UUID, len(query))
				for i := range found {
					if i%2 == 0 {
						found[i] = []uuid.UUID{uuid.MustParse("ffffffff-ffff-ffff-ffff-fffffffffffe")}
					}
				}
				counters := index.SearchBatchExperiment(query, found, strategy)
				require.Equal(t, want, found, "mode %s sample %d strategy %s", mode, sample, strategy)
				key := mode + "/" + strategy
				if report[key] == nil {
					report[key] = make(map[string]uint64)
				}
				for name, value := range counters {
					report[key][name] += value
				}
				if strategy == "Local" {
					require.Equal(t, uint64(len(query)), counters["fallback-offers"])
				}
			}
		}
	}
	require.Positive(t, report["mixed/Typed"]["mask-evaluations"])
	data, err := json.MarshalIndent(report, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, append(data, '\n'), 0o600))
}
