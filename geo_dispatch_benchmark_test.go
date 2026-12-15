package ruleix

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

// Run with -benchtime=1x -v. Individual cells rotate execution order and
// reuse preallocated results. Only the request loop contributes to ns/call.
// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, RULEIX_GEO_HOLDOUT=1:
// median Adaptive/Typed at group size one was 0.65 for K=1 and 0.89
// for K=32. See docs/geo-radius.md for sample sizes and output columns.
func BenchmarkGeoDispatchMatrix(b *testing.B) {
	seed := uint64(11)
	if os.Getenv("RULEIX_GEO_HOLDOUT") == "1" {
		seed = 7919
	}
	for _, k := range []int{1, 2, 4, 8, 12, 16, 24, 32, 48, 64, 65, 128, 256, 512} {
		ix := geoMatrixIndex(b, k, seed)
		geoMatrixWidths(b, ix, k, seed)
	}
}

func geoMatrixWidths(b *testing.B, ix *Index[geoRow, int], k int, seed uint64) {
	for _, w := range []int{1, 5, 15, 16, 50, 100, 128} {
		for _, g := range []int{1, 2, 4, 8, 16, 32, 64, 100} {
			if g > w {
				continue
			}
			for _, pct := range []int{0, 10, 50, 100} {
				for _, repeat := range []bool{false, true} {
					c := geoCell{k, w, g, pct, repeat}
					c.measure(b, ix, seed)
				}
			}
		}
	}
}

type geoCell struct {
	k, w, g, pct int
	repeat       bool
}

const geoMatrixSize = 102400

func geoMatrixIndex(b *testing.B, k int, seed uint64) *Index[geoRow, int] {
	rng := rand.New(rand.NewPCG(seed, 42))
	rows := make([]geoRow, geoMatrixSize)
	ids := make([]int, len(rows))
	for i, j := range rng.Perm(len(rows)) {
		group := j / k
		pct := []int{0, 10, 50, 100}[group%4]
		rows[i] = geoRow{group: group, meters: 300 + 500*rng.Float64(),
			p: GeoPoint{48 + rng.Float64()*.001, 10 + rng.Float64()*.001}}
		if j%k < (k*pct+50)/100 {
			rows[i].banned = 1
		}
		ids[i] = i
	}
	selector := Include(func(v geoRow) (int, bool) { return v.banned, true })
	ix, err := New[geoRow, int](All(geoGroup(), selector, geoSchema())).Build(Zip(rows, ids))
	if err != nil {
		b.Fatal(err)
	}
	return ix
}

func (c geoCell) requests(seed uint64) [][]geoRow {
	rng := rand.New(rand.NewPCG(seed, uint64(c.w*1000+c.g)))
	class := slices.Index([]int{0, 10, 50, 100}, c.pct)
	count := (geoMatrixSize / c.k) / 4
	bank := make([][]geoRow, max(8, 512/c.w))
	for j := range bank {
		start := rng.IntN(count)
		bank[j] = make([]geoRow, c.w)
		for i := range bank[j] {
			p := GeoPoint{48.0005, 10.0005}
			if !c.repeat {
				p.Lat += .0002 * rng.Float64()
				p.Lon += .0002 * rng.Float64()
			}
			group := ((start+i/c.g)%count)*4 + class
			bank[j][i] = geoRow{group: group, banned: 1, p: p, query: true}
		}
	}
	return bank
}

func geoMatrixRun(ix *Index[geoRow, int], mode int, bank [][]geoRow, dst [][]int, n int) int64 {
	root := ix.root.(*allRule[geoRow])
	enabled := root.geoDirectGroups
	// This private fixture is searched serially. Only disable group dispatch,
	// leaving ordinary fallback and the 64-ID capacity intact.
	if mode == 1 {
		root.geoDirectGroups = false
	}
	start := time.Now()
	for i := range n {
		for j := range dst {
			dst[j] = dst[j][:0]
		}
		q := bank[i%len(bank)]
		if mode == 0 {
			ix.searchBatch(q, dst, batchLocal, nil)
		} else {
			ix.Search(q, dst)
		}
	}
	elapsed := time.Since(start).Nanoseconds()
	root.geoDirectGroups = enabled
	return elapsed
}

func (c geoCell) measure(b *testing.B, ix *Index[geoRow, int], seed uint64) {
	bank := c.requests(seed)
	dst := make([][]int, c.w)
	for i := range dst {
		dst[i] = make([]int, 0, c.k)
	}
	c.verify(b, ix, bank, dst)
	c.timeModes(b, ix, bank, dst, seed)
}

func (c geoCell) verify(b *testing.B, ix *Index[geoRow, int], bank [][]geoRow, dst [][]int) {
	// Check identical IDs and order on the same input before timing.
	geoMatrixRun(ix, 0, bank, dst, 1)
	want := make([][]int, c.w)
	for i := range dst {
		want[i] = slices.Clone(dst[i])
	}
	for mode := 1; mode <= 2; mode++ {
		geoMatrixRun(ix, mode, bank, dst, 1)
		for i := range dst {
			if !slices.Equal(dst[i], want[i]) {
				b.Fatalf("wrong IDs for %+v mode %d", c, mode)
			}
		}
	}
}

func (c geoCell) timeModes(b *testing.B, ix *Index[geoRow, int], bank [][]geoRow, dst [][]int, seed uint64) {
	var samples [3][3]int64
	var before, after runtime.MemStats
	var alloc [3]uint64
	for round := range 3 {
		for offset := range len(samples) {
			mode := (round + offset + int(seed) + c.w + c.k) % len(samples)
			warm := geoMatrixRun(ix, mode, bank, dst, 4)
			for _, ids := range dst {
				if len(ids) != (c.k*c.pct+50)/100 {
					b.Fatalf("bad matches for %+v", c)
				}
			}
			n := min(4096, max(2, int(1400000/max(warm, 1))))
			runtime.ReadMemStats(&before)
			elapsed := geoMatrixRun(ix, mode, bank, dst, n)
			runtime.ReadMemStats(&after)
			alloc[mode] += after.Mallocs - before.Mallocs
			samples[mode][round] = elapsed / int64(n)
		}
	}
	for m := range samples {
		slices.Sort(samples[m][:])
	}
	fmt.Printf("CELL %d %d %d %d %t %d %d %d %d %d %d\n", c.k, c.w, c.g, c.pct, c.repeat,
		samples[0][1], samples[1][1], samples[2][1], alloc[0], alloc[1], alloc[2])
}
