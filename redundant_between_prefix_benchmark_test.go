package ruleix_test

import (
	"slices"
	"testing"

	"github.com/typomaker/ruleix"
)

func redundantBetweenPrefixFixture(t testing.TB, mode string) (*ruleix.Index[[4]int, int], [][4]int) {
	t.Helper()
	rows, ids := adaptivePrefixRows(16)
	index, err := ruleix.New[[4]int, int](adaptivePrefixSchema()).Build(ruleix.Zip(rows, ids))
	if err != nil {
		t.Fatal(err)
	}
	query := make([][4]int, 100)
	for i := range query {
		q := [4]int{0, 0, 128, 1000}
		switch mode {
		case "oldclass-repeat":
			if i < 8 {
				q[2], q[3] = i*4, 1000+i*4
			} else {
				q[2], q[3] = 0, 1000
			}
		case "distinct":
			q[2], q[3] = i, 1000+i
		case "same-boundary":
			q[2], q[3] = 16+i%3, 1001+i%3
		case "empty":
			q[3] = 2000
		case "mixed":
			if i%2 == 0 {
				q[3] = 2000
			}
		}
		query[i] = q
	}
	return index, query
}

// M1 Max, Go 1.27.3, P1/GOGC100; twelve 100000-call samples per variant versus 173fb637:
// 15811 -> 15612.5 ns/op (-1.26%).
// Distinct and no-match controls: docs/production-path-experiments.md.
func BenchmarkRedundantBetweenPrefix(b *testing.B) {
	for _, mode := range []string{"repeat", "oldclass-repeat", "distinct", "same-boundary", "empty", "mixed"} {
		b.Run(mode, func(b *testing.B) {
			index, query := redundantBetweenPrefixFixture(b, mode)
			out := make([][]int, len(query))
			for i := range out {
				out[i] = make([]int, 0, 16)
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
func TestOrderedAllCaptureScalarRedundantBetweenPrefix(t *testing.T) {
	for _, mode := range []string{"repeat", "oldclass-repeat", "distinct", "same-boundary", "empty", "mixed"} {
		index, query := redundantBetweenPrefixFixture(t, mode)
		out := make([][]int, len(query))
		for i := range out {
			out[i] = []int{-1}
		}
		matched := index.Search(query, out)
		anyMatch := false
		for i, q := range query {
			want := []int{-1}
			for id := 0; id < 16; id++ {
				if 4*(id%8) <= q[2] && q[3] <= 1000+4*(id%8) {
					want = append(want, id)
					anyMatch = true
				}
			}
			if !slices.Equal(want, out[i]) {
				t.Fatalf("prefix %s row %d differs", mode, i)
			}
		}
		if matched != anyMatch {
			t.Fatal("wrong bool")
		}
	}
}
