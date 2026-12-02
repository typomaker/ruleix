package ruleix_test

import (
	"cmp"
	"testing"

	"github.com/typomaker/ruleix"
)

// Apple M1 Max, Go 1.27.3, GOMAXPROCS=1, three interleaved 300ms runs:
// one: 887.0 -> 867.6 ns; eight: 1356 -> 1352 ns, unchanged allocations.
// 32,768 unique intervals; full evidence: docs/incremental-sync-evidence.md.
func BenchmarkSyncCompactPublicSearch(b *testing.B) {
	const size = 32768
	for _, shape := range []struct {
		name       string
		candidates int
		shuffled   bool
	}{
		{"one", 1, false}, {"eight", 8, false}, {"broad", 8192, false}, {"shuffled", 8192, true},
	} {
		b.Run(shape.name, func(b *testing.B) {
			values, ids := make([]syncBenchmarkValue, size), make([]int, size)
			for i := range values {
				bound := i
				if shape.shuffled {
					bound = i * 8191 % size
				}
				values[i] = syncBenchmarkValue{key: i % (size / shape.candidates), lower: bound, upper: size + bound}
				ids[i] = i
			}
			schema := ruleix.All(ruleix.Include(syncBenchmarkKey),
				ruleix.Between(syncBenchmarkLower, syncBenchmarkUpper, cmp.Compare[int]))
			ix, err := buildSyncBenchmarkIndex(ruleix.New[syncBenchmarkValue, int](schema), values, ids)
			if err != nil {
				b.Fatal(err)
			}
			queries, found := make([]syncBenchmarkValue, 1), make([][]int, 1)
			queries[0] = syncBenchmarkValue{key: 0, lower: 3 * size / 4, upper: 5 * size / 4}
			ix.Search(queries, found)
			b.ReportAllocs()
			n := 0
			for b.Loop() {
				queries[0] = syncBenchmarkValue{key: n % min(size/shape.candidates, 1024),
					lower: 3*size/4 + n%61, upper: 5*size/4 + n%59}
				found[0] = found[0][:0]
				ix.Search(queries, found)
				n++
			}
		})
	}
}
