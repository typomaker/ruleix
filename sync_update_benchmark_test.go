package ruleix_test

import (
	"testing"

	"github.com/typomaker/ruleix"
)

// Latest local results and run parameters are in docs/incremental-sync.md.
// Setup fills one index; timed operations replace sixteen IDs in that index.
func BenchmarkSyncUpsert(b *testing.B) {
	for _, mode := range []string{"equality", "composite", "lossy"} {
		b.Run(mode, func(b *testing.B) {
			values, ids := syncBenchmarkData()
			ix, err := buildFixture(ruleix.New[syncBenchmarkValue, int](syncBenchmarkSchema(mode)), zipFixture(values, ids))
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
