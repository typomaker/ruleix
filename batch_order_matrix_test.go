package ruleix

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

// Compare public dispatch with different per-index orders. Only a
// benchmark-owned index is changed, outside the measured loops.
// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, RULEIX_WIDE_HOLDOUT=1, -benchtime=1x -v.
// Median adaptive/control at K=65–2048, width >=5 was 0.629 for BG and 0.784 for EG.
func BenchmarkOrderMatrix(b *testing.B) {
	seed := uint64(11)
	if os.Getenv("RULEIX_WIDE_HOLDOUT") != "" {
		seed = 7919
	}
	for _, k := range []int{1, 8, 16, 32, 63, 64, 65, 96, 128, 192, 256, 384, 512, 1024, 2048} {
		for _, shape := range []string{"E", "B", "G", "EG", "BG"} {
			if only := os.Getenv("RULEIX_WIDE_SHAPE"); only != "" && only != shape {
				continue
			}
			for _, pct := range []int{0, 10, 50, 100} {
				ix, groups := wideFixture(b, shape, k, pct, seed)
				c := wideCell{shape: shape, k: k, pct: pct}
				c.runOrderCells(b, ix, groups, seed)
			}
		}
	}
}

func (c wideCell) runOrderCells(b *testing.B, ix *Index[wideRow, int], groups int, seed uint64) {
	for _, w := range []int{1, 5, 15, 16, 50, 100, 128} {
		for _, g := range []int{1, 2, 4, 8, 16, 32, 64, 100} {
			if g > w || (w+g-1)/g > groups {
				continue
			}
			for pattern := range 3 {
				c.w, c.g, c.pattern = w, g, pattern
				c.compareOrders(b, ix, c.queries(groups, seed))
			}
		}
	}
}

func (c wideCell) compareOrders(b *testing.B, ix *Index[wideRow, int], q []wideRow) {
	want, dst := make([][]int, c.w), make([][]int, c.w)
	for i := range dst {
		dst[i] = make([]int, 0, c.k)
		want[i] = make([]int, 0, c.k)
	}
	root := ix.root.(*allRule[wideRow])
	root.order = originalOrder
	yes := preparedSearch(ix, q, want)
	if len(want[0]) != (c.k*c.pct+50)/100 {
		b.Fatalf("invalid survival %+v", c)
	}
	active := []int{0}
	for i := 1; i < 5; i++ {
		if c.w < 5 || c.k <= 8 || len(root.children) < 3 || i == int(geoFirst) && root.geoLimit == 0 {
			continue
		}
		root.order = operandOrder(i)
		if preparedSearch(ix, q, dst) != yes {
			b.Fatalf("flag %+v %d", c, i)
		}
		for j := range dst {
			if !slices.Equal(dst[j], want[j]) {
				b.Fatalf("order %+v %d row %d", c, i, j)
			}
		}
		active = append(active, i)
	}
	samples := make([][3]int64, 5)
	n := max(1, 15000/(c.w*(150+c.k*6)))
	for round := range 3 {
		for j := range active {
			mode := active[(j+round*7+c.g+c.pct)%len(active)]
			root.order = operandOrder(mode)
			start := time.Now()
			for range n {
				preparedSearch(ix, q, dst)
			}
			samples[mode][round] = time.Since(start).Nanoseconds() / int64(n)
		}
	}
	fmt.Printf("ORDER %s %d %d %d %d %d", c.shape, c.k, c.w, c.g, c.pct, c.pattern)
	for i := range samples {
		if samples[i][0] == 0 {
			samples[i] = samples[0]
		}
		slices.Sort(samples[i][:])
		fmt.Printf(" %d", samples[i][1])
	}
	fmt.Println()
	runtime.KeepAlive(ix)
}
