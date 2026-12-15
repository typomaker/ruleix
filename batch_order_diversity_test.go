package ruleix

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Vary operator permutations, surviving fractions and repetition separately
// from the production fixtures. The exact gate is always the narrowest key.
func orderFixture(t testing.TB, shape string, k int, layout string) (*Index[wideRow, int], []wideRow) {
	t.Helper()
	n := k * 32
	rows := make([]wideRow, n)
	ids := make([]int, n)
	rng := rand.New(rand.NewPCG(719, 17))
	for i, j := range rng.Perm(n) {
		gate, slot := j/k, j%k
		lat := float64(gate)
		if layout != "common" {
			lat += float64(slot%4) * 0.02
		}
		v := wideRow{gate: gate, tag: slot % 4, from: slot % 16, until: 20 + slot%16, point: GeoPoint{Lat: lat}}
		if layout == "wild" {
			v.noTag = slot%7 == 0
			v.noPoint = slot%13 == 0
			v.noFrom = slot%11 == 0
			v.noUntil = slot%19 == 0
		}
		rows[i] = v
		ids[i] = n - i
	}
	ix, err := New[wideRow, int](wideSchema(shape)).Build(Zip(rows, ids))
	require.NoError(t, err)
	q := make([]wideRow, 100)
	for i := range q {
		gate := i / 8
		lat := float64(gate)
		if layout == "vary" {
			lat += float64(i%4) * 0.02
		}
		if layout == "miss" || layout == "common" && gate%2 == 0 {
			lat += 0.5
		}
		q[i] = wideRow{gate: gate, tag: i % 4, from: 8 + i%8, until: 20 + i%8, point: GeoPoint{Lat: lat}}
		if layout == "equal" {
			q[i].tag = 2
		}
		if layout == "range" {
			q[i].until = 100
		}
	}
	return ix, q
}

func checkOrderRequests(t testing.TB, ix *Index[wideRow, int], q []wideRow) {
	t.Helper()
	root := ix.root.(*allRule[wideRow])
	want := preparedDest(len(q))
	yes := ix.searchBatch(q, want, batchLocal, nil)
	for mode := originalOrder; mode <= reuseFirst; mode++ {
		root.order = mode
		dst := preparedDest(len(q))
		require.Equal(t, yes, ix.Search(q, dst))
		for i := range dst {
			require.True(t, slices.Equal(want[i], dst[i]), "mode %d row %d", mode, i)
		}
	}
}

func TestBatchOrderPermutations(t *testing.T) {
	for _, s := range []string{"EBG", "GBE", "BGE", "EB", "BE", "GG", "BEB", "GEG", "EBGG", "GGBBE"} {
		for _, k := range []int{8, 16, 64, 65, 128, 255, 512} {
			for _, layout := range []string{"common", "wild", "vary", "miss", "range", "equal"} {
				ix, q := orderFixture(t, s, k, layout)
				checkOrderRequests(t, ix, q)
			}
		}
	}
}

// GOMAXPROCS=1 GOGC=100, -benchtime=1x -v. Median of five
// interleaved rounds per layout. Unmeasured setup checks ordered results.
// M1 Max, Go 1.27.3, K=128–512 median adaptive/control was 0.290 for EBG,
// 0.630 for EB and 0.627 for BE. See docs/all-batch-order.md.
func BenchmarkOrderDiversity(b *testing.B) {
	for _, s := range []string{"EBG", "GBE", "BGE", "BG", "EG", "BE", "EB", "GG", "BEB", "GEG"} {
		for _, k := range []int{16, 64, 65, 128, 256, 512} {
			for _, layout := range []string{"common", "wild", "vary", "miss", "range", "equal"} {
				ix, q := orderFixture(b, s, k, layout)
				checkOrderRequests(b, ix, q)
				root := ix.root.(*allRule[wideRow])
				dst := make([][]int, len(q))
				for i := range dst {
					dst[i] = make([]int, 0, k)
				}
				var times [5][5]int64
				for round := range 5 {
					for i := range 5 {
						mode := (i + round) % 5
						root.order = operandOrder(mode)
						start := time.Now()
						for range 5 {
							preparedSearch(ix, q, dst)
						}
						times[mode][round] = time.Since(start).Nanoseconds() / 5
					}
				}
				fmt.Printf("DIVERSE %s %d %s", s, k, layout)
				for _, sample := range times {
					slices.Sort(sample[:])
					fmt.Printf(" %d", sample[2])
				}
				fmt.Println()
			}
		}
	}
}

// Focused controls for already selective and repeated leading operands.
// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, 350ms with benchmem, CPU and heap profiles.
// At K=256 BE/range fell from 1,323,304 to 58,075 ns/op, both 0 allocs/op.
func BenchmarkOrderFocus(b *testing.B) {
	for _, c := range []struct {
		shape, layout string
		k             int
	}{
		{"BG", "range", 128}, {"EB", "equal", 128}, {"GG", "wild", 128}, {"EBG", "vary", 256}, {"BE", "range", 256},
	} {
		ix, q := orderFixture(b, c.shape, c.k, c.layout)
		dst := make([][]int, len(q))
		for i := range dst {
			dst[i] = make([]int, 0, c.k)
		}
		for _, mode := range []operandOrder{originalOrder, reuseFirst} {
			ix.root.(*allRule[wideRow]).order = mode
			b.Run(fmt.Sprintf("%s/%s/%d", c.shape, c.layout, mode), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					preparedSearch(ix, q, dst)
				}
			})
		}
	}
}
