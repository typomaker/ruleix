package ruleix_test

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"hash"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type productionPublicDigest struct {
	Requests    int    `json:"requests"`
	Offers      int    `json:"offers"`
	Matches     int    `json:"matches"`
	EmptyOffers int    `json:"empty_offers"`
	Workload    string `json:"workload_sha256"`
	Results     string `json:"results_sha256"`
}

func appendProductionResultDigest(target hash.Hash, results [][]uuid.UUID) {
	var count [8]byte
	for i, ids := range results {
		binary.LittleEndian.PutUint64(count[:], uint64(len(ids)))
		target.Write(count[:])
		if i%2 == 0 {
			ids = ids[1:]
		} // Sentinel prefixes have already been checked.
		for _, id := range ids {
			target.Write(id[:])
		}
	}
}

func writeProductionPublicDigest(t testing.TB, summaries map[string]productionPublicDigest) {
	t.Helper()
	if path := os.Getenv("RULEIX_PUBLIC_DIGEST"); path != "" {
		data, err := json.MarshalIndent(summaries, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, append(data, '\n'), 0o600))
	}
}

type productionDigestRecorder struct {
	summary  productionPublicDigest
	workload hash.Hash
	results  hash.Hash
}

func newProductionDigestRecorder() *productionDigestRecorder {
	return &productionDigestRecorder{workload: sha256.New(), results: sha256.New()}
}

func (r *productionDigestRecorder) record(request []productionDumpConstraint, found [][]uuid.UUID) {
	key := productionRequestFingerprint(request)
	r.workload.Write(key[:])
	appendProductionResultDigest(r.results, found)
	r.summary.Requests++
	r.summary.Offers += len(request)
	for i, ids := range found {
		count := len(ids)
		if i%2 == 0 {
			count--
		}
		r.summary.Matches += count
		if count == 0 {
			r.summary.EmptyOffers++
		}
	}
}

func (r *productionDigestRecorder) finish() productionPublicDigest {
	r.summary.Workload = hex.EncodeToString(r.workload.Sum(nil))
	r.summary.Results = hex.EncodeToString(r.results.Sum(nil))
	return r.summary
}

func checkProductionStreamDigest(
	t testing.TB, stream *productionRequestStream, request []productionDumpConstraint,
	search func([]productionDumpConstraint) [][]uuid.UUID,
) productionPublicDigest {
	t.Helper()
	recorder := newProductionDigestRecorder()
	for range 128 {
		stream.fill(t, request)
		checkProductionDumpRequest(t, request)
		recorder.record(request, search(request))
	}
	return recorder.finish()
}
