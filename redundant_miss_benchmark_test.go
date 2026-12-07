package ruleix_test

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	"github.com/typomaker/ruleix"
)

// The first two fields are equality keys; the next four are range endpoints.
// Flags: bit 0 means missing first lower endpoint; bit 1 enables exclusion.
type redundantMissCondition [7]int

func redundantMissFixture(
	b testing.TB, source, width int, mode string,
) (*ruleix.Index[redundantMissCondition, int], []redundantMissCondition) {
	return redundantMissFixtureMode(b, source, width, mode, false)
}

func redundantMissFixtureMode(
	b testing.TB, source, width int, mode string, compact bool,
) (*ruleix.Index[redundantMissCondition, int], []redundantMissCondition) {
	b.Helper()
	rules := []ruleix.Rule[redundantMissCondition]{
		ruleix.Include(func(v redundantMissCondition) (int, bool) { return v[0], true }),
		ruleix.Include(func(v redundantMissCondition) (int, bool) { return v[1], true }),
		ruleix.Between(
			func(v redundantMissCondition) (int, bool) { return v[2], v[6]&1 == 0 },
			func(v redundantMissCondition) (int, bool) { return v[3], true }, cmp.Compare[int]),
		ruleix.Between(
			func(v redundantMissCondition) (int, bool) { return v[4], true },
			func(v redundantMissCondition) (int, bool) { return v[5], true }, cmp.Compare[int]),
	}
	if !compact || mode == "excluded" {
		rules = append(rules, ruleix.Exclude(func(v redundantMissCondition) (int, bool) { return 1, v[6]&2 != 0 }))
	}
	schema := ruleix.All(rules...)
	rows := make([]redundantMissCondition, 128*source)
	ids := make([]int, len(rows))
	for i := range rows {
		a := i / source
		bound, key := 0, a%2
		if compact {
			bound = i % 8
		}
		if mode == "rowfirst" || mode == "rowlater" || mode == "unionfirst" || mode == "unionlater" {
			key = i % source
		}
		rows[i] = redundantMissCondition{a, key, bound, 100 + bound, bound, 100 + bound, 2}
		ids[i] = i
	}
	index, err := ruleix.New[redundantMissCondition, int](schema).Build(ruleix.Zip(rows, ids))
	if err != nil {
		b.Fatal(err)
	}
	query := make([]redundantMissCondition, width)
	for i := range query {
		q := redundantMissCondition{0, 0, 50, 50, 50, 50, 0}
		switch mode {
		case "rowfirst", "rowlater", "unionfirst", "unionlater":
			if mode == "rowfirst" || mode == "rowlater" {
				q[1] = i % source
			}
			if mode == "rowfirst" || mode == "unionfirst" {
				q[2] = -1
			} else {
				q[4] = -1
			}
		case "anchor":
			q[0] = -1
		case "equality":
			q[1] = -1
		case "intersection":
			q[1] = 1
		case "first":
			q[2] = -1
		case "later":
			q[4] = -1
		case "missing":
			q[6] = 1
		case "excluded":
			q[6] = 2
		case "mixed":
			if i%2 == 0 {
				q[4] = -1
			}
		}
		query[i] = q
	}
	return index, query
}

var redundantMissModes = []string{
	"anchor", "equality", "intersection", "first", "later", "missing", "excluded", "mixed", "hit",
}

// Local fallback no-match controls; M1 Max, Go 1.27.3, P1/GOGC100.
// Six 10000-call pairs plus selected 100000-call confirmations versus f6e355f:
// 18733.5 -> 18835 ns/op (+0.54%).
// See docs/production-path-experiments.md for route proofs and unresolved deltas.
func BenchmarkRedundantMiss(b *testing.B) {
	for _, source := range []int{2, 8, 64, 80} {
		for _, width := range []int{1, 5, 15, 100} {
			for _, mode := range redundantMissModes {
				b.Run(fmt.Sprintf("Source%d/Width%d/%s", source, width, mode), func(b *testing.B) {
					index, query := redundantMissFixture(b, source, width, mode)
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
func TestOrderedAllCaptureScalarRedundantMiss(t *testing.T) {
	for _, source := range []int{2, 8, 64, 80} {
		for _, width := range []int{1, 5, 15, 100} {
			for _, mode := range redundantMissModes {
				checkRedundantMissCase(t, source, width, mode)
			}
		}
	}
}

func checkRedundantMissCase(t *testing.T, source, width int, mode string) {
	t.Helper()
	index, query := redundantMissFixture(t, source, width, mode)
	out := make([][]int, width)
	for i := range out {
		out[i] = []int{-1}
	}
	matched := index.Search(query, out)
	anyMatch := false
	for i, q := range query {
		want := []int{-1}
		for id := 0; id < 128*source; id++ {
			a := id / source
			if redundantMissMatches(q, a) {
				want = append(want, id)
				anyMatch = true
			}
		}
		if !slices.Equal(want, out[i]) {
			t.Fatalf("source %d width %d %s row %d: %v != %v", source, width, mode, i, out[i], want)
		}
	}
	if matched != anyMatch {
		t.Fatal("wrong bool")
	}
}

func redundantMissMatches(q redundantMissCondition, a int) bool {
	return q[0] == a && q[1] == a%2 && q[6]&1 == 0 && 0 <= q[2] && q[3] <= 100 &&
		0 <= q[4] && q[5] <= 100 && q[6]&2 == 0
}
