package ruleix_test

import (
	"testing"

	"github.com/typomaker/ruleix"
)

// Apple M1 Max, Go 1.27.3, GOMAXPROCS=1, 1s: equality 79us, composite 322us,
// Lossy 236us per sixteen-ID replacement; see docs/incremental-sync-evidence.md.
// Setup fills one index; timed operations replace sixteen IDs in that index.
func BenchmarkSyncUpsert(b *testing.B) {
	for _, mode := range []string{"equality", "composite", "lossy"} {
		b.Run(mode, func(b *testing.B) {
			values, ids := syncBenchmarkData()
			ix, err := buildSyncBenchmarkIndex(ruleix.New[syncBenchmarkValue, int](syncBenchmarkSchema(mode)), values, ids)
			if err != nil {
				b.Fatal(err)
			}
			batch := make([][]syncBenchmarkValue, 16)
			for i := range batch {
				batch[i] = []syncBenchmarkValue{values[i]}
			}
			b.ReportAllocs()
			for b.Loop() {
				if err := ix.Upsert(ids[:16], batch); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
