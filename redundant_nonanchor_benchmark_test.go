package ruleix_test

import (
	"fmt"
	"github.com/typomaker/ruleix"
	"testing"
)

// Keep the first query's equality keys present, so the chunk chooses its
// bounded anchor before later queries miss another equality. The first query
// itself fails a range: every result remains empty, including the first one.
func redundantNonanchorFixture(
	t testing.TB, source, width int,
) (*ruleix.Index[redundantMissCondition, int], []redundantMissCondition, [][]int) {
	t.Helper()
	index, query := redundantMissFixture(t, source, width, "hit")
	query[0][2] = -1
	for i := 1; i < len(query); i++ {
		query[i][1] = -1
	}
	out := make([][]int, width)
	for i := range out {
		out[i] = make([]int, 0, source)
	}
	return index, query, out
}

// M1 Max, Go 1.27.3, P1/GOGC100; six 10000-call pairs versus f6e355f:
// 4980.5 -> 5013.5 ns/op (+0.66%).
// This fixture retains exclusions and therefore checks Local fallback.
func BenchmarkRedundantNonanchor(b *testing.B) {
	for _, source := range []int{2, 8, 64, 80} {
		for _, width := range []int{1, 5, 15, 100} {
			b.Run(fmt.Sprintf("Source%d/Width%d", source, width), func(b *testing.B) {
				index, query, out := redundantNonanchorFixture(b, source, width)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					for j := range out {
						out[j] = out[j][:0]
					}
					index.Search(query, out)
				}
			})
		}
	}
}
func TestOrderedAllCaptureScalarRedundantNonanchor(t *testing.T) {
	for _, source := range []int{2, 8, 64, 80} {
		for _, width := range []int{1, 5, 15, 100} {
			index, query, out := redundantNonanchorFixture(t, source, width)
			for range 2 {
				if index.Search(query, out) {
					t.Fatal("no-match request returned true")
				}
				for _, ids := range out {
					if len(ids) != 0 {
						t.Fatal("no-match request appended IDs")
					}
				}
			}
		}
	}
}
