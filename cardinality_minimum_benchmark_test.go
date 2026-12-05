package ruleix

import (
	"cmp"
	"fmt"
	"testing"
)

type countsMinimumFixture struct {
	key, epoch int
	flags      [12]int
	op         Operator
}

// A selective equality source precedes descending broad filters and a late
// rejecting filter. This controls the work lost when only the source is ranked.
// M1 Max, Go 1.27.3, GOMAXPROCS=1, GOGC=100; 360933d/8f5b64d, da37b20
// common fixtures, 1000000x/six interleaved samples: positive 1838 -> 1826.5 ns,
// rejecting 1101 -> 995.45 ns, zero allocations both. Full history and commands:
// docs/cardinality-build-counts.md and docs/experiments/cardinality-counts/README.md.
func BenchmarkCardinalityMinimum(b *testing.B) {
	for _, reject := range []bool{false, true} {
		b.Run(fmt.Sprintf("Reject=%t", reject), func(b *testing.B) {
			index, query := newCountsMinimumIndex(b, reject)
			queries := []countsMinimumFixture{query}
			found := [][]int{make([]int, 0, 4)}
			got := index.Search(queries, found)
			if got == reject {
				b.Fatal("unexpected fixture result")
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				found[0] = found[0][:0]
				index.Search(queries, found)
			}
		})
	}
}

func newCountsMinimumIndex(tb testing.TB, reject bool) (*Index[countsMinimumFixture, int], countsMinimumFixture) {
	tb.Helper()
	getKey := func(v countsMinimumFixture) (int, bool) { return v.key, true }
	rules := []Rule[countsMinimumFixture]{Include(getKey)}
	for pos := range 12 {
		rules = append(rules, Include(func(v countsMinimumFixture) (int, bool) { return v.flags[pos], true }))
	}
	rules = append(rules, CompareBy(
		func(v countsMinimumFixture) (int, bool) { return v.epoch, true },
		func(v countsMinimumFixture) (Operator, bool) { return v.op, true }, cmp.Compare[int],
	))
	rows := make([]countsMinimumFixture, 512)
	ids := make([]int, len(rows))
	for id := range rows {
		rows[id].key = id / 4
		rows[id].epoch = id
		rows[id].op = OperatorEQ
		ids[id] = id
		for pos := range 12 {
			if id < 512-pos*25 {
				rows[id].flags[pos] = 1
			}
		}
		rows[id].flags[11] = 0
		if (!reject && id < 8) || (reject && id >= 4 && id < 12) {
			rows[id].flags[11] = 1
		}
	}
	index, err := New[countsMinimumFixture, int](All(rules...)).Build(Zip(rows, ids))
	if err != nil {
		tb.Fatal(err)
	}
	if !index.native {
		tb.Fatal("fixture did not enter native search")
	}
	query := countsMinimumFixture{op: OperatorEQ}
	for pos := range query.flags {
		query.flags[pos] = 1
	}

	return index, query
}
