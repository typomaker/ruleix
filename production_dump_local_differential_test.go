package ruleix_test

import (
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

func TestProductionDumpPublicSearchMatchesScan(t *testing.T) {
	if os.Getenv("RULEIX_PRODUCTION_DUMP") == "" {
		t.Skip("set RULEIX_PRODUCTION_DUMP for the full production oracle")
	}
	rows, ids := loadProductionDumpBenchmarkTB(t)
	index, err := ruleix.New[productionDumpConstraint, uuid.UUID](productionDumpSchema()).Build(ruleix.Zip(rows, ids))
	require.NoError(t, err)
	oracle := newProductionScanOracle(rows, ids)
	summaries := make(map[string]productionPublicDigest)
	for _, mode := range []string{"mixed", "tiny", "medium", "broad", "zero", "storezero", "slotzero", "intersectzero"} {
		t.Run(mode, func(t *testing.T) {
			bank := productionBatchRequests(t, rows, ids, mode)
			stream := newProductionRequestStream(t, bank, true)
			request := make([]productionDumpConstraint, productionDumpOffersPerRequest)
			search := func(query []productionDumpConstraint) [][]uuid.UUID {
				return checkPublicProductionSearch(t, index, oracle, query)
			}
			summaries["Fresh/"+mode] = checkProductionStreamDigest(t, stream, request, search)
		})
	}
	for _, mode := range []string{
		"mixed", "tiny", "medium", "broad", "zero", "storezero", "slotzero", "intersectzero",
		"rotate", "identical", "unrelated", "partial", "alternating",
	} {
		t.Run("Repeated/"+mode, func(t *testing.T) {
			recorder := newProductionDigestRecorder()
			for _, request := range productionBatchRequests(t, rows, ids, mode) {
				for _, length := range []int{0, 1, 5, 15, 100} {
					query := request[:length]
					recorder.record(query, checkPublicProductionSearch(t, index, oracle, query))
				}
			}
			summaries["Repeated/"+mode] = recorder.finish()
		})
	}
	writeProductionPublicDigest(t, summaries)
}
