package ruleix_test

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	"github.com/typomaker/ruleix"
)

func adaptivePrefixValue(n int) (v [32]uint64) { v[31] = uint64(n); return v }

func adaptivePrefixCompare(a, b [32]uint64) int {
	for i := range a {
		if order := cmp.Compare(a[i], b[i]); order != 0 {
			return order
		}
	}
	return 0
}

func adaptivePrefixSchema() ruleix.Rule[[4]int] {
	return ruleix.All(ruleix.Include(func(v [4]int) (int, bool) { return v[0], true }),
		ruleix.Include(func(v [4]int) (int, bool) { return v[1], true }),
		ruleix.Between(func(v [4]int) ([32]uint64, bool) { return adaptivePrefixValue(v[2]), true },
			func(v [4]int) ([32]uint64, bool) { return adaptivePrefixValue(v[3]), true }, adaptivePrefixCompare))
}

func adaptivePrefixRows(survivors int) ([][4]int, []int) {
	rows := make([][4]int, 1024)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = [4]int{i / 16, (i % 16) / survivors, 4 * (i % 8), 1000 + 4*(i%8)}
		ids[i] = i
	}
	return rows, ids
}

// A large ordered key with a common prefix and eight distinct endpoints makes
// extra comparator calls visible. Paired results: docs/adaptive-between.md.
// Latest row checkpoint: M1 Max/Go 1.27.3/P1/GOGC100, six paired samples:
// repeated wide masks +0.28% (100000 calls, unresolved), unique -32.97%
// (30000 calls); both allocate zero. See docs/adaptive-between.md.
func BenchmarkAdaptivePrefix(b *testing.B) {
	for _, survivors := range []int{2, 4, 8} {
		b.Run(fmt.Sprintf("Remain%d", survivors), func(b *testing.B) {
			rows, ids := adaptivePrefixRows(survivors)
			index, err := ruleix.New[[4]int, int](adaptivePrefixSchema()).Build(ruleix.Zip(rows, ids))
			if err != nil {
				b.Fatal(err)
			}
			var bank [16][][4]int
			for k := range bank {
				bank[k] = make([][4]int, 100)
				for j := range bank[k] {
					bank[k][j] = [4]int{k, 0, 64 + j%3, 1001 + j%3}
				}
			}
			out := make([][]int, 100)
			for j := range out {
				out[j] = make([]int, 0, 16)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for j := range out {
					out[j] = out[j][:0]
				}
				index.Search(bank[i%len(bank)], out)
			}
		})
	}
}

func TestOrderedAllCaptureScalarAdaptivePrefix(t *testing.T) {
	for _, survivors := range []int{2, 4, 8} {
		rows, ids := adaptivePrefixRows(survivors)
		index, err := ruleix.New[[4]int, int](adaptivePrefixSchema()).Build(ruleix.Zip(rows, ids))
		if err != nil {
			t.Fatal(err)
		}
		query := make([][4]int, 100)
		out := make([][]int, len(query))
		for i := range query {
			query[i] = [4]int{i % 16, 0, 64 + i%3, 1001 + i%3}
		}
		index.Search(query, out)
		for i, q := range query {
			var want []int
			for j, row := range rows {
				if row[0] == q[0] && row[1] == q[1] && row[2] <= q[2] && q[3] <= row[3] {
					want = append(want, ids[j])
				}
			}
			if !slices.Equal(want, out[i]) {
				t.Fatalf("prefix condition row %d differs from scalar", i)
			}
		}
	}
}

// Equal query values with disjoint two-ID masks require a complete shared
// result, rather than evaluating every surviving source ID with the comparator.
func BenchmarkAdaptivePrefixWide(b *testing.B) { benchmarkAdaptivePrefixWide(b, false) }

func BenchmarkAdaptivePrefixWideUnique(b *testing.B) { benchmarkAdaptivePrefixWide(b, true) }

func benchmarkAdaptivePrefixWide(b *testing.B, distinct bool) {
	rows, ids := adaptivePrefixRows(2)
	index, err := ruleix.New[[4]int, int](adaptivePrefixSchema()).Build(ruleix.Zip(rows, ids))
	if err != nil {
		b.Fatal(err)
	}
	var bank [16][][4]int
	for k := range bank {
		bank[k] = make([][4]int, 100)
		for j := range bank[k] {
			bank[k][j] = [4]int{k, j % 8, 64, 1001}
			if distinct {
				bank[k][j][2], bank[k][j][3] = 64+j%3, 1001+j%3
			}
		}
	}
	out := make([][]int, 100)
	for i := range out {
		out[i] = make([]int, 0, 16)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := range out {
			out[j] = out[j][:0]
		}
		index.Search(bank[i%len(bank)], out)
	}
}

func TestAdaptiveRepeatedValuesDoNotRecheckEverySourceEndpoint(t *testing.T) {
	for _, differentFirst := range []bool{false, true} {
		comparisons, reads := 0, 0
		schema := ruleix.All(ruleix.Include(func(v [4]int) (int, bool) { return v[0], true }),
			ruleix.Include(func(v [4]int) (int, bool) { return v[1], true }),
			ruleix.Between(func(v [4]int) ([32]uint64, bool) { reads++; return adaptivePrefixValue(v[2]), true },
				func(v [4]int) ([32]uint64, bool) { reads++; return adaptivePrefixValue(v[3]), true },
				func(a, b [32]uint64) int { comparisons++; return adaptivePrefixCompare(a, b) }))
		rows, ids := adaptivePrefixRows(2)
		index, err := ruleix.New[[4]int, int](schema).Build(ruleix.Zip(rows, ids))
		if err != nil {
			t.Fatal(err)
		}
		query := make([][4]int, 100)
		out := make([][]int, len(query))
		for i := range query {
			query[i] = [4]int{0, i % 8, 64, 1001}
		}
		budget := 205
		if differentFirst {
			query[0][2] = 65
			budget = 211
		}
		comparisons, reads = 0, 0
		if !index.Search(query, out) {
			t.Fatal("repeated Search returned false")
		}
		if reads != 200 {
			t.Fatalf("endpoint getters replayed: %d reads", reads)
		}
		if comparisons > budget {
			t.Fatalf("repeated disjoint masks exceed legacy comparison budget: %d > %d", comparisons, budget)
		}
		for i, q := range query {
			var want []int
			for j, row := range rows {
				if row[0] == q[0] && row[1] == q[1] && row[2] <= q[2] && q[3] <= row[3] {
					want = append(want, ids[j])
				}
			}
			if !slices.Equal(want, out[i]) {
				t.Fatalf("repeated row %d differs from scalar", i)
			}
		}
	}
}
