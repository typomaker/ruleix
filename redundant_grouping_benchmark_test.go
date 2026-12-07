package ruleix_test

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	"github.com/typomaker/ruleix"
)

type redundantGroupCondition [4]int

var redundantGroupingModes = []string{
	"interleaved", "contiguous", "tail-different", "nil-mix", "prefix-nil",
	"all-nil", "range-miss", "eq-miss", "late-oversize",
}

func redundantGroupingFixture(t testing.TB, groups, width int, mode string) (
	*ruleix.Index[redundantGroupCondition, int], []redundantGroupCondition, []redundantGroupCondition,
) {
	t.Helper()
	schema := ruleix.All(
		ruleix.Include(func(v redundantGroupCondition) (int, bool) { return v[0], true }),
		ruleix.Include(func(v redundantGroupCondition) (int, bool) { return v[1], true }),
		ruleix.Between(func(v redundantGroupCondition) (int, bool) { return v[2], true },
			func(v redundantGroupCondition) (int, bool) { return v[3], true }, cmp.Compare[int]),
	)
	rows := make([]redundantGroupCondition, 0, 1024)
	for anchor := 0; anchor < 128; anchor++ {
		size := 2
		if mode == "late-oversize" && anchor != 0 {
			size = 80
		}
		for slot := 0; slot < size; slot++ {
			bound := (anchor*2 + slot) % 16
			rows = append(rows, redundantGroupCondition{anchor, 0, bound, 1000 + bound})
		}
	}
	ids := make([]int, len(rows))
	for i := range ids {
		ids[i] = i
	}
	index, err := ruleix.New[redundantGroupCondition, int](schema).Build(ruleix.Zip(rows, ids))
	if err != nil {
		t.Fatal(err)
	}
	query := make([]redundantGroupCondition, width)
	for i := range query {
		anchor := i % groups
		if mode == "contiguous" {
			anchor = i * groups / width
		}
		if mode == "tail-different" {
			anchor = 0
			if i == width-1 {
				anchor = 1
			}
		}
		if mode == "nil-mix" && i%3 == 0 || mode == "all-nil" || mode == "prefix-nil" && i < width/4 {
			anchor = -1
		}
		q := redundantGroupCondition{anchor, 0, 128, 1000}
		if mode == "range-miss" {
			q[2] = -1
		}
		if mode == "eq-miss" {
			if i == 0 {
				q[2] = -1
			} else {
				q[1] = -1
			}
		}
		query[i] = q
	}
	return index, query, rows
}

// M1 Max, Go 1.27.3, P1/GOGC100; calibrated paired samples versus c0f3c9db:
// 128 groups: 29644.5 -> 25092 ns/op (-15.36%).
// Production, misses and lifecycle: docs/production-path-experiments.md.
func BenchmarkRedundantGrouping(b *testing.B) {
	for _, groups := range []int{1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 32, 128} {
		for _, width := range []int{16, 63, 64, 100, 128} {
			for _, mode := range redundantGroupingModes {
				if !redundantGroupingBenchmarkCase(groups, width, mode) {
					continue
				}
				b.Run(fmt.Sprintf("Groups%d/Width%d/%s", groups, width, mode), func(b *testing.B) {
					index, query, _ := redundantGroupingFixture(b, groups, width, mode)
					out := make([][]int, width)
					for i := range out {
						out[i] = make([]int, 0, 80)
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
func TestOrderedAllCaptureScalarRedundantGrouping(t *testing.T) {
	for _, groups := range []int{1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 32, 128} {
		for _, width := range []int{1, 5, 15, 16, 100, 128} {
			for _, mode := range redundantGroupingModes {
				checkRedundantGrouping(t, groups, width, mode)
			}
		}
	}
}
func checkRedundantGrouping(t *testing.T, groups, width int, mode string) {
	t.Helper()
	index, query, rows := redundantGroupingFixture(t, groups, width, mode)
	out := make([][]int, width)
	for i := range out {
		out[i] = []int{-1}
	}
	matched := index.Search(query, out)
	anyMatch := false
	for i, q := range query {
		want := []int{-1}
		for id, stored := range rows {
			if stored[0] == q[0] && stored[1] == q[1] && stored[2] <= q[2] && q[3] <= stored[3] {
				want = append(want, id)
				anyMatch = true
			}
		}
		if !slices.Equal(want, out[i]) {
			t.Fatalf("groups %d width %d %s row %d differs", groups, width, mode, i)
		}
	}
	if matched != anyMatch {
		t.Fatal("wrong bool")
	}
}

// Omit duplicate distributions while retaining all sizes in scalar checks.
func redundantGroupingBenchmarkCase(groups, width int, mode string) bool {
	if width == 63 || width == 64 {
		return (groups == 3 || groups == 4 || groups == 5 || groups == 7 ||
			groups == 8 || groups == 9 || groups == 15 || groups == 16 || groups == 32) &&
			(mode == "interleaved" || mode == "contiguous" || mode == "eq-miss" || mode == "range-miss")
	}
	if groups > width && width == 16 {
		return false
	}
	switch mode {
	case "contiguous":
		return groups > 1
	case "tail-different":
		return groups == 2
	case "nil-mix":
		return groups == 2 || groups == 8 || groups == 128
	case "prefix-nil":
		return groups == 1 || groups == 128
	case "all-nil":
		return groups == 1
	case "late-oversize":
		return groups == 2 || groups == 128
	}
	return true
}
