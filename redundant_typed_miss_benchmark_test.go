package ruleix_test

import (
	"fmt"
	"slices"
	"testing"
)

var redundantTypedMissModes = append(append([]string{}, redundantMissModes...),
	"rowfirst", "rowlater", "unionfirst", "unionlater")

// Eight endpoints and no exclusions admit compact Typed execution.
// Source 80 and exclusion-specific cases retain Local fallback.
// M1 Max, Go 1.27.3, P1/GOGC100, six 100000-call confirmation pairs:
// 2845 -> 2750.5 ns/op (-3.32%).
// See docs/production-path-experiments.md for the full width/route matrix.
func BenchmarkRedundantTypedMiss(b *testing.B) {
	for _, source := range []int{2, 8, 64, 80} {
		for _, width := range []int{1, 5, 15, 100} {
			for _, mode := range redundantTypedMissModes {
				b.Run(fmt.Sprintf("Source%d/Width%d/%s", source, width, mode), func(b *testing.B) {
					index, query := redundantMissFixtureMode(b, source, width, mode, true)
					out := make([][]int, width)
					for i := range out {
						out[i] = make([]int, 0, source)
					}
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
}
func TestOrderedAllCaptureScalarRedundantTypedMiss(t *testing.T) {
	for _, source := range []int{2, 8, 64, 80} {
		for _, width := range []int{1, 5, 15, 100} {
			for _, mode := range redundantTypedMissModes {
				checkRedundantTypedMiss(t, source, width, mode)
			}
		}
	}
}
func checkRedundantTypedMiss(t *testing.T, source, width int, mode string) {
	t.Helper()
	index, query := redundantMissFixtureMode(t, source, width, mode, true)
	out := make([][]int, width)
	for i := range out {
		out[i] = []int{-1}
	}
	matched := index.Search(query, out)
	anyMatch := false
	for i, q := range query {
		want := []int{-1}
		for id := 0; id < 128*source; id++ {
			if redundantTypedMissMatches(q, id, source, mode) {
				want = append(want, id)
				anyMatch = true
			}
		}
		if !slices.Equal(want, out[i]) {
			t.Fatalf("source %d width %d %s row %d differs", source, width, mode, i)
		}
	}
	if matched != anyMatch {
		t.Fatal("wrong bool")
	}
}
func redundantTypedMissMatches(q redundantMissCondition, id, source int, mode string) bool {
	a, bound := id/source, id%8
	key := a % 2
	if mode == "rowfirst" || mode == "rowlater" || mode == "unionfirst" || mode == "unionlater" {
		key = id % source
	}
	return q[0] == a && q[1] == key && q[6]&1 == 0 && bound <= q[2] && q[3] <= 100+bound &&
		bound <= q[4] && q[5] <= 100+bound && q[6]&2 == 0
}
