package ruleix_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/typomaker/ruleix"
)

func redundantBetweenFixture(t testing.TB, mode string) (*ruleix.Index[[4]int, int], [][4]int) {
	t.Helper()
	rows := make([][4]int, 1024)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = [4]int{i / 32, 0, 4 * (i % 32), 1000 + 4*(i%32)}
		ids[i] = i
	}
	index, err := ruleix.New[[4]int, int](adaptiveSmallSchema()).Build(ruleix.Zip(rows, ids))
	if err != nil {
		t.Fatal(err)
	}
	query := make([][4]int, 100)
	for i := range query {
		q := [4]int{0, 0, 128, 1000}
		switch mode {
		case "oldclass-repeat":
			if i < 16 {
				q[2], q[3] = i*4, 1000+i*4
			} else {
				q[2], q[3] = 0, 1000
			}
		case "distinct":
			q[2], q[3] = i, 1000+i
		case "same-boundary":
			q[2], q[3] = 64+i%3, 1001+i%3
		case "empty":
			q[2] = -1
		case "mixed":
			if i%2 == 0 {
				q[2] = -1
			}
		}
		query[i] = q
	}
	return index, query
}

// M1 Max, Go 1.27.3, P1/GOGC100; twelve 100000-call samples per variant versus 173fb637:
// 4457 -> 4117.5 ns/op (-7.62%).
// Distinct and no-match controls: docs/production-path-experiments.md.
func BenchmarkRedundantBetween(b *testing.B) {
	for _, mode := range []string{"repeat", "oldclass-repeat", "distinct", "same-boundary", "empty", "mixed"} {
		b.Run(fmt.Sprint(mode), func(b *testing.B) {
			index, query := redundantBetweenFixture(b, mode)
			out := make([][]int, len(query))
			for i := range out {
				out[i] = make([]int, 0, 32)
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
func TestOrderedAllCaptureScalarRedundantBetween(t *testing.T) {
	for _, mode := range []string{"repeat", "oldclass-repeat", "distinct", "same-boundary", "empty", "mixed"} {
		index, query := redundantBetweenFixture(t, mode)
		out := make([][]int, len(query))
		for i := range out {
			out[i] = []int{-1}
		}
		matched := index.Search(query, out)
		anyMatch := false
		for i, q := range query {
			want := []int{-1}
			for id := 0; id < 32; id++ {
				if id*4 <= q[2] && q[3] <= 1000+id*4 {
					want = append(want, id)
					anyMatch = true
				}
			}
			if !slices.Equal(want, out[i]) {
				t.Fatalf("%s row %d differs", mode, i)
			}
		}
		if matched != anyMatch {
			t.Fatal("wrong bool")
		}
	}
}
