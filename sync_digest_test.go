package ruleix_test

import (
	"crypto/sha256"
	"encoding/binary"
	"testing"

	"github.com/typomaker/ruleix"
)

// The same probe runs on the baseline and candidate binaries. Its row lengths
// and ordered IDs distinguish a speedup from missing or reordered matches.
func TestSyncComparisonDigest(t *testing.T) {
	for _, mode := range []string{"equality", "ordered", "between", "composite", "exclusion", "lossy"} {
		values, ids := syncBenchmarkData()
		ix, err := buildSyncBenchmarkIndex(ruleix.New[syncBenchmarkValue, int](syncBenchmarkSchema(mode)), values, ids)
		if err != nil {
			t.Fatal(err)
		}
		queries := make([]syncBenchmarkValue, 100)
		found := make([][]int, 100)
		for i := range queries {
			queries[i] = syncBenchmarkValue{i % 64, 130 + i%32, 250 + i%32}
		}
		ix.Search(queries, found)
		hash := sha256.New()
		var encoded [8]byte
		total := 0
		for _, row := range found {
			total += len(row)
			binary.LittleEndian.PutUint64(encoded[:], uint64(len(row)))
			_, _ = hash.Write(encoded[:])
			for _, id := range row {
				binary.LittleEndian.PutUint64(encoded[:], uint64(id))
				_, _ = hash.Write(encoded[:])
			}
		}
		t.Logf("%s matches=%d digest=%x", mode, total, hash.Sum(nil))
	}
}
