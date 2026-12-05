package ruleix_test

import (
	"os"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func productionBatchRequests(
	t testing.TB, rows []productionDumpConstraint, ids []uuid.UUID, mode string,
) [][]productionDumpConstraint {
	t.Helper()
	requests := productionDumpRequests(rows, 64)
	switch mode {
	case "mixed":
	case "identical":
		for _, request := range requests {
			for i := range request {
				request[i] = request[0]
			}
		}
	case "rotate":
		for _, request := range requests {
			original := slices.Clone(request)
			for i := range request {
				request[i] = original[i*37%len(original)]
			}
		}
	case "unrelated", "partial":
		original := make([][]productionDumpConstraint, len(requests))
		for i := range requests {
			original[i] = slices.Clone(requests[i])
		}
		for r, request := range requests {
			for i := range request {
				buyer := (r + i) % len(original)
				if mode == "partial" {
					buyer = (r + i%4) % len(original)
				}
				request[i] = original[buyer][i*37%len(request)]
			}
		}
	default:
		requests = productionBatchCohort(t, rows, ids, requests, mode)
	}
	return requests
}

func loadProductionDumpBenchmarkTB(t testing.TB) ([]productionDumpConstraint, []uuid.UUID) {
	t.Helper()
	input, err := os.Open(os.Getenv("RULEIX_PRODUCTION_DUMP"))
	require.NoError(t, err)
	defer func() { require.NoError(t, input.Close()) }()
	return readProductionDump(t, input)
}
