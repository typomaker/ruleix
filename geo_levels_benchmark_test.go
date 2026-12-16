package ruleix

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

// Only test binaries expose controls. "current" keeps all admission checks
// but disables independent levels. BVH retains owner and point reuse.
var levelModes = []string{"current", "bvh", "single", "multi", "single-direct", "multi-direct", "adaptive"}

func levelOptions(mode string) buildOptions {
	o := buildOptions{geo: geoAdaptive, groups: adaptiveGroup, compilePhysicalAliases: true,
		compileStrictAntonyms: true, enableStreaming: true}
	switch mode {
	case "adaptive":
		o.cover = defaultCover
	case "current":
		o.levels = &levelPolicy{}
	case "bvh":
		o.geo = geoIntern | geoReuse
	case "single":
		o.geo = geoIntern | geoReuse | geoExactCells
	case "multi", "multi-direct", "single-direct":
		o.geo = geoIntern | geoReuse | geoExactCells
		o.levels = &levelPolicy{stride: 2, count: 6, merge: mode != "multi", direct: mode != "multi"}
		if mode == "single-direct" {
			o.levels.count = 1
		}
	}
	if mode != "adaptive" {
		o.fallback = referenceGeo
	}
	return o
}

func levelIndex[T any, ID comparable](b testing.TB, rule Rule[T], rows []T, ids []ID, o buildOptions) *Index[T, ID] {
	b.Helper()
	ix, _, err := buildIndexPhysicalAliases(rule, Zip(rows, ids), true, &buildStatistics{}, o)
	if err != nil {
		b.Fatal(err)
	}
	// Historical prepared groups reclaimed the node capacity they spent.
	if ix.prepared != nil && o.fallback != nil {
		tree := &levelGeo(ix.root).tree
		if r, ok := tree.cover.(*referenceBVH); ok {
			r.nodes = trimGroupData(r.nodes)
			tree.box = &r.nodes[0].geoNode
		}
	}
	return ix
}

func levelGeo[T any](r Rule[T]) *geoRule[T] {
	if g, ok := r.(*geoRule[T]); ok {
		return g
	}
	for _, op := range r.(*allRule[T]).children {
		if g, ok := op.(*geoRule[T]); ok {
			return g
		}
	}
	panic("missing geo rule")
}

func levelWork(t *geoTree, q geoVector) (int, int) {
	if _, ok := t.cover.(*geoCover); ok {
		return coverWork(t, q)
	}
	if t.post == nil || t.post.features&geoExactCells == 0 {
		return gridWork(t, q)
	}
	if m := t.post.levels; m != nil {
		seen, checks := len(m.direct), len(m.direct)
		u, v := m.frame.cell(q, 0)
		for i := range m.grids {
			refs, mask := m.grids[i].lookup(u, v)
			seen += len(refs)
			for _, ref := range refs {
				if ref&mask == mask {
					checks++
				}
			}
		}
		return seen, checks
	}
	x, y := t.post.frame.cell(q, 0)
	if set := t.post.cells.get(gridKey(x, y)); set != nil {
		n := int(set.cardinality())
		return n, n
	}
	return 0, 0
}

func reportLevels(b *testing.B, t *geoTree) {
	b.ReportMetric(1, "plan-"+coverName(t))
	if _, ok := t.cover.(*geoCover); ok {
		reportCover(b, t)
		return
	}
	keys, refs, levels := 0, 0, 0
	if p := t.post; p != nil && p.levels != nil {
		m := p.levels
		levels = len(m.grids)
		b.ReportMetric(float64(len(m.direct)), "direct")
		for i, g := range m.grids {
			n := 0
			for j := range len(g.start) - 1 {
				if g.start[j] != g.start[j+1] {
					n++
				}
			}
			keys += n
			refs += len(g.refs)
			b.ReportMetric(float64(g.bytes()), fmt.Sprintf("L%d-B", i))
		}
	} else if p != nil && p.features&geoExactCells != 0 {
		levels, keys = 1, len(p.cells.sets)
		for i := range p.cells.sets {
			refs += int(p.cells.sets[i].cardinality())
		}
	} else if t.grid != nil {
		levels, refs = 1, len(t.grid.refs)
		for i := range len(t.grid.start) - 1 {
			if t.grid.start[i] != t.grid.start[i+1] {
				keys++
			}
		}
	}
	b.ReportMetric(float64(levels), "levels")
	b.ReportMetric(float64(keys), "keys")
	b.ReportMetric(float64(refs), "links")
	b.ReportMetric(float64(refs)/float64(len(t.circles)), "links/shape")
}

func runLevels[T any, ID comparable](b *testing.B, rule Rule[T], rows []T, ids []ID,
	bank [][]T, want [][][]ID, o buildOptions) {
	var ix *Index[T, ID]
	cost := sampleBuild(func() { ix = levelIndex(b, rule, rows, ids, o) })
	g := levelGeo(ix.root)
	dst := make([][]ID, len(bank[0]))
	for j := range dst {
		dst[j] = make([]ID, 0, len(ix.values))
	}
	seen, checks := 0, 0
	for i, q := range bank {
		for j := range dst {
			dst[j] = dst[j][:0]
		}
		match := ix.Search(q, dst)
		if i < len(want) {
			found := slices.ContainsFunc(want[i], func(a []ID) bool { return len(a) > 0 })
			if match != found || !slices.EqualFunc(dst, want[i], slices.Equal[[]ID]) {
				b.Fatalf("query %d differs", i)
			}
		}
		pt, _ := g.point(q[0])
		a, z := levelWork(&g.tree, pt.vector())
		seen += a
		checks += z
		if i >= max(255, len(want)-1) {
			break
		}
	}
	times := make([]int64, b.N)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		for j := range dst {
			dst[j] = dst[j][:0]
		}
		q := bank[i%len(bank)]
		start := time.Now()
		ix.Search(q, dst)
		times[i] = time.Since(start).Nanoseconds()
	}
	b.StopTimer()
	slices.Sort(times)
	for _, p := range []int{500, 950, 990, 999} {
		b.ReportMetric(float64(times[(p*b.N+999)/1000-1]), fmt.Sprintf("p%g-ns", float64(p)/10))
	}
	b.ReportMetric(float64(cost.ns), "build-ns")
	b.ReportMetric(float64(cost.bytes), "build-B")
	b.ReportMetric(float64(cost.objects), "objects")
	b.ReportMetric(float64(cost.retained), "live-B")
	b.ReportMetric(float64(cost.peak), "peak-B")
	n := float64(min(len(bank), max(256, len(want))))
	b.ReportMetric(float64(seen)/n, "candidates")
	b.ReportMetric(float64(checks)/n, "checks")
	reportPreparedCover(b, ix)
	reportLevels(b, &g.tree)
	runtime.KeepAlive(ix)
	runtime.KeepAlive(rows)
	runtime.KeepAlive(ids)
}

// LevelBenchForTest is the bridge from the external production fixture.
func LevelBenchForTest[T any, ID comparable](b *testing.B, rule Rule[T], rows []T, ids []ID,
	bank [][]T, want [][][]ID) {
	for _, mode := range levelModes {
		b.Run(mode, func(b *testing.B) { runLevels(b, rule, rows, ids, bank, want, levelOptions(mode)) })
	}
}

func levelSeed() uint64 {
	if os.Getenv("RULEIX_GEO_HOLDOUT") != "" {
		return 7919
	}
	return 11
}

// LevelRadiusForTest assigns a stable radius to each location.
func LevelRadiusForTest(profile string, i int) float64 {
	switch profile {
	case "houses":
		return float64(10 + i%91)
	case "mixed":
		if i%20 == 0 {
			return 3000
		}
		if i%20 < 4 {
			return 300
		}
	case "rare":
		if i%100 == 0 {
			return 5000
		}
	case "extreme":
		if i%1000 == 0 {
			return 50000
		}
	case "balanced", "center":
		return []float64{10, 100, 1000, 10000, 100000}[i%5]
	case "global":
		if i%1000 == 0 {
			return math.Pi * earthRadiusMeters
		}
		if i%100 == 0 {
			return 50000
		}
	}
	return 30
}

// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, -benchtime=1024x -benchmem.
// At 1M mixed, the screen measured 1.29/0.80 us shared BVH/adaptive.
// See docs/geo-cover.md for the retained and query measurements.
func BenchmarkLevelScale(b *testing.B) {
	for _, n := range []int{1000, 10000, 100000, 1000000} {
		for _, layout := range []string{"standard", "compact", "islands", "global", "overlap",
			"skew", "mixed", "extreme", "caps"} {
			if n != 10000 && layout != "standard" && layout != "mixed" {
				continue
			}
			b.Run(fmt.Sprintf("%d/%s", n, layout), func(b *testing.B) {
				runLevelScale(b, n, layout)
			})
		}
	}
}

func runLevelScale(b *testing.B, n int, layout string) {
	rows, ids := gridFixture(n, layout)
	rng := rand.New(rand.NewPCG(levelSeed(), 313))
	bank := make([][]geoRow, 1024)
	for i := range rows {
		if layout == "caps" {
			rows[i].meters = LevelRadiusForTest("global", i)
		}
		if layout == "mixed" || layout == "extreme" {
			rows[i].meters = LevelRadiusForTest(layout, i)
		}
	}
	for i := range bank {
		bank[i] = rows[rng.IntN(n):][:1]
	}
	want := make([][][]int, min(32, 10000000/n))
	for k := range want {
		want[k] = make([][]int, 1)
		for i, r := range rows {
			if geoDistance(r.p, bank[k][0].p) <= r.meters {
				want[k][0] = append(want[k][0], ids[i])
			}
		}
	}
	LevelBenchForTest(b, geoSchema(), rows, ids, bank, want)
}

func reportPreparedCover[T any, ID comparable](b *testing.B, ix *Index[T, ID]) {
	if ix.prepared != nil {
		b.ReportMetric(float64(len(ix.prepared.groups)), "prepared")
		for _, group := range ix.prepared.groups {
			for _, col := range group.columns {
				if col.heads != nil {
					b.ReportMetric(1, "heads")
				}
				if col.pairs != nil {
					b.ReportMetric(1, "bounds")
				}
				if col.box != nil {
					b.ReportMetric(1, "box")
				}
			}
			break
		}
	}
}
