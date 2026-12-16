package ruleix

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/RoaringBitmap/roaring/v2"
)

func gridFixture(n int, layout string) ([]geoRow, []int) {
	rows, ids := geoFixture(n)
	rng := rand.New(rand.NewPCG(1234, 975))
	for i := range rows {
		r := &rows[i]
		switch layout {
		case "compact":
			r.p.Lat *= 0.1
			r.p.Lon *= 0.1
			r.meters = 250
		case "islands":
			j := rng.IntN(32)
			r.p.Lat = r.p.Lat*0.004 + float64(j/8)*10
			r.p.Lon = r.p.Lon*0.004 + float64(j%8)*10
			r.meters = 350
		case "global":
			r.p.Lat *= 18
			r.p.Lon *= 36
			r.meters = 1500
		case "overlap":
			r.p.Lat *= 0.01
			r.p.Lon *= 0.01
		case "skew":
			r.meters = 100
			if i%1000 == 0 {
				r.meters = 1000000
			}
		}
	}
	return rows, ids
}

func gridIndex(b testing.TB, rows []geoRow, ids []int, mode gridMode) *Index[geoRow, int] {
	b.Helper()
	ix, _, err := buildIndexPhysicalAliases(geoSchema(), Zip(rows, ids), true, &buildStatistics{}, buildOptions{
		fallback:               referenceGeo,
		compilePhysicalAliases: true, compileStrictAntonyms: true, enableStreaming: true, groups: adaptiveGroup, grid: mode})
	if err != nil {
		b.Fatal(err)
	}
	return ix
}

func gridWork(t *geoTree, q geoVector) (int, int) {
	if t.grid != nil {
		if !t.box.contains(q) {
			return 0, 0
		}
		refs, mask := t.grid.candidates(q)
		exact := 0
		for _, ref := range refs {
			if ref&mask == mask && ref&gridInside == 0 {
				exact++
			}
		}
		return len(refs), exact
	}
	r, ok := t.cover.(*referenceBVH)
	if !ok {
		return len(t.circles), len(t.circles)
	}
	count := 0
	for i := 0; i < len(r.nodes); {
		a := r.nodes[i]
		if !a.contains(q) {
			i = a.skip
			continue
		}
		count += a.end - a.start
		i++
	}
	return count, count
}

func gridSample(b *testing.B, rows []geoRow, ids []int, mode gridMode, layout string) {
	var ix *Index[geoRow, int]
	build := sampleBuild(func() { ix = gridIndex(b, rows, ids, mode) })
	t := &ix.root.(*geoRule[geoRow]).tree
	kind, step, slots, links := "bvh", 0.0, 0, 0
	if g := t.grid; g != nil {
		kind = "dense"
		if g.keys != nil {
			kind = "sparse"
		}
		step, slots, links = earthRadiusMeters/g.scale, len(g.start)-1, len(g.refs)
	}
	dst := [][]int{make([]int, 0, len(rows))}
	var times [1024]int64
	var total int64
	var candidates, checks int
	for j := range times {
		i := (j * 7919) % len(rows)
		q := rows[i : i+1]
		dst[0] = dst[0][:0]
		start := time.Now()
		ix.Search(q, dst)
		times[j] = time.Since(start).Nanoseconds()
		total += times[j]
		if len(dst[0]) == 0 {
			b.Fatal("missing center")
		}
	}
	for j := range times {
		a, c := gridWork(t, rows[(j*7919)%len(rows)].p.vector())
		candidates += a
		checks += c
	}
	slices.Sort(times[:])
	fmt.Printf("GRID %s %d %d %s %.2f %d %d %d %d %d %d %d %d %.1f %.1f\n",
		layout, len(rows), mode, kind, step, slots, links,
		build.ns, build.bytes, build.objects, build.retained, total/1024, times[1013],
		float64(candidates)/1024, float64(checks)/1024)
	runtime.KeepAlive(ix)
}

// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, one run at -benchtime=1x -v.
// Standard 1M varying points, BVH/auto 193,265/117,761 ns. Build 2,072/266 ms.
// See docs/geo-grid.md for allocation, retained memory and other layouts.
func BenchmarkGridLayouts(b *testing.B) {
	for _, n := range []int{1000, 10000, 100000, 1000000} {
		for _, layout := range []string{"standard", "compact", "islands", "global", "overlap", "skew"} {
			if n != 10000 && layout != "standard" {
				continue
			}
			rows, ids := gridFixture(n, layout)
			for _, mode := range []gridMode{gridBVH, gridDense, gridSparse, gridAuto} {
				gridSample(b, rows, ids, mode, layout)
			}
			runtime.KeepAlive(rows)
			runtime.KeepAlive(ids)
		}
	}
}

// Compare step sizes with identical query points and the same posting budget.
// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, -benchtime=1x -v, five passes of 2,048 queries.
// Standard 10K, dense 0.5 and 2.5 RMS widths measured 1,098 and 1,335 ns. See docs/geo-grid.md.
func BenchmarkGridSteps(b *testing.B) {
	for _, layout := range []string{"standard", "islands", "compact", "skew"} {
		rows, ids := gridFixture(10000, layout)
		base := gridIndex(b, rows, ids, gridBVH).root.(*geoRule[geoRow]).tree.circles
		stats, _ := gridSummary(base)
		for _, mode := range []gridMode{gridDense, gridSparse} {
			for _, factor := range []float64{0.5, 0.75, 1, 1.5, 2, 2.5, 3, 4, 6, 8, 16, 128} {
				tree := geoTree{circles: base}
				step := stats.rms * factor
				start := time.Now()
				tree.planGrid(mode, step)
				elapsed := time.Since(start).Nanoseconds()
				g := tree.grid
				if g == nil {
					fmt.Printf("SKIP %s %d %.2f\n", layout, mode, factor)
					continue
				}
				gridStepTiming(layout, mode, factor, elapsed, &tree, rows)
			}
		}
	}
}

func gridStepTiming(layout string, mode gridMode, factor float64, elapsed int64, tree *geoTree, rows []geoRow) {
	g := tree.grid
	dst := roaring.New()
	var exact, work int
	var times [5]int64
	for round := range times {
		start := time.Now()
		for j := range 2048 {
			dst.Clear()
			tree.search(rows[j].p.vector(), dst)
		}
		times[round] = time.Since(start).Nanoseconds() / 2048
	}
	for j := range 2048 {
		a, c := gridWork(tree, rows[j].p.vector())
		work += a
		exact += c
	}
	slices.Sort(times[:])
	fmt.Printf("STEP %s %d %.2f %d %d %d %.2f %.2f\n", layout, mode, factor, elapsed,
		4*(len(g.refs)+len(g.start))+8*len(g.keys), times[2], float64(work)/2048, float64(exact)/2048)
}

// Isolate the summary pass and policy selection without filling the grid.
// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, -benchtime=300ms -count=3 -benchmem.
// Median at 1M circles was 6,660,688 ns, 0 B/op, 0 allocs/op. See docs/geo-grid.md.
func BenchmarkGridPlanning(b *testing.B) {
	for _, n := range []int{1000, 10000, 100000, 1000000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rows, _ := geoFixture(n)
			cs := make([]geoCircle, n)
			for i, r := range rows {
				cs[i] = newGeoCircle(r.p, r.meters, uint32(i))
			}
			b.ReportAllocs()
			for b.Loop() {
				s, ok := gridSummary(cs)
				if !ok || s.choose(cs, gridAuto, 0).slots == 0 {
					b.Fatal("no grid")
				}
			}
		})
	}
}
