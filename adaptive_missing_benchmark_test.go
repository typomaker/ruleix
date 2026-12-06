package ruleix_test

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	"github.com/typomaker/ruleix"
)

func adaptiveMissingSchema() ruleix.Rule[[5]int] {
	return ruleix.All(ruleix.Include(func(v [5]int) (int, bool) { return v[0], true }),
		ruleix.Include(func(v [5]int) (int, bool) { return v[1], true }),
		ruleix.Between(func(v [5]int) (int, bool) { return v[2], v[4]&1 == 0 },
			func(v [5]int) (int, bool) { return v[3], v[4]&2 == 0 }, cmp.Compare[int]))
}

func adaptiveMissingRows() ([][5]int, []int) {
	rows := make([][5]int, 1024)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = [5]int{i / 32, (i % 32) / 2, 4 * (i % 32), 1000 + 4*(i%32), 0}
		ids[i] = i
	}
	return rows, ids
}

func adaptiveMissingQuery(turn, missing int) [][5]int {
	query := make([][5]int, 100)
	for i := range query {
		query[i] = [5]int{turn % 16, i % 16, 64 + i%3, 1001 + i%3, missing}
	}
	return query
}

// Missing endpoints must not pay dictionary work after the compiled wildcard
// mask proves an empty row. Paired results: docs/adaptive-between.md.
// Latest row checkpoint: M1 Max/Go 1.27.3/P1/GOGC100, six 10000-call pairs:
// present/lower-missing/upper-missing -13.86%/-15.95%/-14.05%; both missing
// -0.81% unresolved, zero allocations. See docs/adaptive-between.md.
func BenchmarkAdaptiveMissing(b *testing.B) {
	for _, missing := range []int{0, 1, 2, 3} {
		b.Run(fmt.Sprintf("Flags%d", missing), func(b *testing.B) {
			rows, ids := adaptiveMissingRows()
			index, err := ruleix.New[[5]int, int](adaptiveMissingSchema()).Build(ruleix.Zip(rows, ids))
			if err != nil {
				b.Fatal(err)
			}
			var bank [16][][5]int
			for k := range bank {
				bank[k] = adaptiveMissingQuery(k, missing)
			}
			out := make([][]int, 100)
			for i := range out {
				out[i] = make([]int, 0, 32)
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

func TestOrderedAllCaptureScalarAdaptiveMissing(t *testing.T) {
	rows, ids := adaptiveMissingRows()
	index, err := ruleix.New[[5]int, int](adaptiveMissingSchema()).Build(ruleix.Zip(rows, ids))
	if err != nil {
		t.Fatal(err)
	}
	for _, missing := range []int{0, 1, 2, 3} {
		query := adaptiveMissingQuery(0, missing)
		out := make([][]int, len(query))
		wantAny := false
		for i := range out {
			out[i] = []int{-1}
		}
		gotAny := index.Search(query, out)
		for i, q := range query {
			want := []int{-1}
			for j, row := range rows {
				if row[0] == q[0] && row[1] == q[1] && q[4] == 0 && row[2] <= q[2] && q[3] <= row[3] {
					want = append(want, ids[j])
				}
			}
			wantAny = wantAny || len(want) > 1
			if !slices.Equal(want, out[i]) {
				t.Fatalf("missing flags %d row %d differs from scalar", missing, i)
			}
		}
		if gotAny != wantAny {
			t.Fatal("missing flags Search bool differs from scalar")
		}
	}
}

func TestAdaptiveMissingSkipsLaterOperandsWithoutReplayingGetters(t *testing.T) {
	reads := [4]int{}
	schema := ruleix.All(ruleix.Include(func(v [5]int) (int, bool) { return v[0], true }),
		ruleix.Include(func(v [5]int) (int, bool) { return v[1], true }),
		ruleix.Between(func(v [5]int) (int, bool) { reads[0]++; return v[2], v[4]&1 == 0 },
			func(v [5]int) (int, bool) { reads[1]++; return v[3], v[4]&2 == 0 }, cmp.Compare[int]),
		ruleix.Between(func(v [5]int) (int, bool) { reads[2]++; return v[2] + 10, true },
			func(v [5]int) (int, bool) { reads[3]++; return v[3] + 10, true }, cmp.Compare[int]))
	rows, ids := adaptiveMissingRows()
	index, err := ruleix.New[[5]int, int](schema).Build(ruleix.Zip(rows, ids))
	if err != nil {
		t.Fatal(err)
	}
	reads = [4]int{}
	query := adaptiveMissingQuery(0, 3)
	out := make([][]int, len(query))
	if index.Search(query, out) {
		t.Fatal("missing endpoints unexpectedly matched")
	}
	if reads != [4]int{100, 100, 0, 0} {
		t.Fatalf("unexpected endpoint reads: %v", reads)
	}
}
