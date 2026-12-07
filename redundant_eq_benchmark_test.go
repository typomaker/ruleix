package ruleix_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/typomaker/ruleix"
)

type redundantEqCondition[V comparable] struct {
	anchor  int
	key     V
	present bool
}

func redundantEqFixture[V comparable](
	b testing.TB, makeKey func(int) V, mode string,
) (*ruleix.Index[redundantEqCondition[V], int], []redundantEqCondition[V]) {
	b.Helper()
	schema := ruleix.All(
		ruleix.Include(func(v redundantEqCondition[V]) (int, bool) { return v.anchor, true }),
		ruleix.Include(func(v redundantEqCondition[V]) (V, bool) { return v.key, v.present }),
	)
	rows := make([]redundantEqCondition[V], 4096)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = redundantEqCondition[V]{i / 32, makeKey(i % 32), true}
		ids[i] = i
	}
	index, err := ruleix.New[redundantEqCondition[V], int](schema).Build(ruleix.Zip(rows, ids))
	if err != nil {
		b.Fatal(err)
	}
	query := make([]redundantEqCondition[V], 100)
	for i := range query {
		k := 3
		switch mode {
		case "distinct":
			k = i
		case "alternating":
			k = i % 2
		case "missing":
			k = 1000
		case "mixed":
			if i%2 == 0 {
				k = 1000
			}
		}
		query[i] = redundantEqCondition[V]{0, makeKey(k), mode != "absent"}
	}
	return index, query
}

// M1 Max, Go 1.27.3, P1/GOGC100, six 10000-call pairs versus f6e355f:
// repeated int/string/large keys improve 23.02%/36.12%/36.58%.
// Distinct/alternating and no-match confirmations are in docs/production-path-experiments.md.
func BenchmarkRedundantEq(b *testing.B) {
	for _, mode := range []string{"repeat", "distinct", "alternating", "missing", "mixed", "absent"} {
		b.Run("Int/"+mode, func(b *testing.B) { benchmarkRedundantEq(b, func(i int) int { return i }, mode) })
		b.Run("String/"+mode, func(b *testing.B) {
			benchmarkRedundantEq(b, func(i int) string { return strings.Repeat("prefix", 32) + fmt.Sprint(i) }, mode)
		})
		b.Run("Large/"+mode, func(b *testing.B) {
			benchmarkRedundantEq(b, func(i int) [32]uint64 {
				var k [32]uint64
				for j := range k {
					k[j] = 7
				}
				k[31] = uint64(i)
				return k
			}, mode)
		})
	}
}
func benchmarkRedundantEq[V comparable](b *testing.B, makeKey func(int) V, mode string) {
	index, query := redundantEqFixture(b, makeKey, mode)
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
}
func TestOrderedAllCaptureScalarRedundantEq(t *testing.T) {
	for _, mode := range []string{"repeat", "distinct", "alternating", "missing", "mixed", "absent"} {
		index, query := redundantEqFixture(t, func(i int) int { return i }, mode)
		out := make([][]int, len(query))
		for i := range out {
			out[i] = []int{-1}
		}
		matched := index.Search(query, out)
		anyMatch := false
		for i, q := range query {
			want := []int{-1}
			if q.present && q.key >= 0 && q.key < 32 {
				want = append(want, q.key)
				anyMatch = true
			}
			if !slices.Equal(want, out[i]) {
				t.Fatalf("%s row %d: %v != %v", mode, i, out[i], want)
			}
		}
		if matched != anyMatch {
			t.Fatal("wrong bool")
		}
	}
}
