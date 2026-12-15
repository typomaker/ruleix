package ruleix

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

// Fixed column order for matrix output and phase measurements. The zero
// column retains the ordinary dispatcher and all its existing shortcuts.
var groupTrials = []struct {
	name string
	f    groupFeatures
}{
	{"Base", 0}, {"A", 1}, {"B", 2}, {"C", 4}, {"D", 8}, {"E", 16}, {"F", 32}, {"G", 64},
	{"AB", 3}, {"ABCD", 15}, {"ABE", 19}, {"ABEF", 51}, {"ABEG", 83}, {"ABEFG", 115},
	{"All", 127}, {"-A", 126}, {"-B", 125}, {"-C", 123}, {"-D", 119},
	{"-E", 111}, {"-F", 95}, {"-G", 63}, {"H", adaptiveGroup},
}

// M1 Max Go 1.27.3, RULEIX_WIDE_HOLDOUT=1, K>64 W>=5, median H/Base
// G 0.916, EG 0.938, BG 0.861. See docs/prepared-groups.md.
// Run with GOMAXPROCS=1 GOGC=100 -benchtime=1x -v.
func BenchmarkPreparedMatrix(b *testing.B) {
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
				c.runPreparedCells(b, ix, groups, seed)
			}
		}
	}
}

func (c wideCell) runPreparedCells(b *testing.B, ix *Index[wideRow, int], groups int, seed uint64) {
	root := ix.root.(*allRule[wideRow])
	plans := make([]*preparedPlan[wideRow], len(groupTrials))
	for i, t := range groupTrials {
		if t.f == adaptiveGroup {
			plans[i] = ix.prepared
		} else {
			plans[i] = root.prepareGroups(t.f)
		}
	}
	for _, w := range []int{1, 5, 15, 16, 50, 100, 128} {
		for _, g := range []int{1, 2, 4, 8, 16, 32, 64, 100} {
			if g > w || (w+g-1)/g > groups {
				continue
			}
			for pattern := range 3 {
				c.w, c.g, c.pattern = w, g, pattern
				c.comparePrepared(b, ix, plans, c.queries(groups, seed))
			}
		}
	}
}

func preparedSearch(ix *Index[wideRow, int], q []wideRow, dst [][]int) bool {
	for i := range dst {
		dst[i] = dst[i][:0]
	}
	return ix.Search(q, dst)
}

func (c wideCell) comparePrepared(b *testing.B, ix *Index[wideRow, int], plans []*preparedPlan[wideRow], q []wideRow) {
	want, dst := make([][]int, c.w), make([][]int, c.w)
	for i := range dst {
		dst[i] = make([]int, 0, c.k)
		want[i] = make([]int, 0, c.k)
	}
	ix.prepared = nil
	yes := preparedSearch(ix, q, want)
	if len(want[0]) != (c.k*c.pct+50)/100 {
		b.Fatalf("invalid survival %+v", c)
	}
	active := []int{0}
	for i, plan := range plans {
		// Identical nil plans and scalar calls execute exactly the same code.
		if plan == nil || c.w == 1 {
			continue
		}
		ix.prepared = plan
		if preparedSearch(ix, q, dst) != yes {
			b.Fatalf("flag %+v %s", c, groupTrials[i].name)
		}
		for j := range dst {
			if !slices.Equal(dst[j], want[j]) {
				b.Fatalf("order %+v %s row %d", c, groupTrials[i].name, j)
			}
		}
		active = append(active, i)
	}
	samples := make([][3]int64, len(plans))
	n := max(1, 15000/(c.w*(150+c.k*6)))
	for round := range 3 {
		for j := range active {
			mode := active[(j+round*7+c.g+c.pct)%len(active)]
			ix.prepared = plans[mode]
			start := time.Now()
			for range n {
				preparedSearch(ix, q, dst)
			}
			samples[mode][round] = time.Since(start).Nanoseconds() / int64(n)
		}
	}
	fmt.Printf("GROUP %s %d %d %d %d %d", c.shape, c.k, c.w, c.g, c.pct, c.pattern)
	for i := range samples {
		if samples[i][0] == 0 {
			samples[i] = samples[0]
		}
		slices.Sort(samples[i][:])
		fmt.Printf(" %d", samples[i][1])
	}
	fmt.Println()
	runtime.KeepAlive(plans)
}
