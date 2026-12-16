package ruleix

import (
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestGridPublic(t *testing.T) {
	for _, layout := range []string{"standard", "compact", "islands", "global", "overlap", "skew"} {
		rows, ids := gridFixture(10000, layout)
		ids[9999] = 0
		rows[22].missing = true
		queries := slices.Clone(rows[:100])
		queries = append(queries, rows[9999], geoRow{missing: true}, geoRow{p: GeoPoint{math.NaN(), 0}})
		want := make([][]int, len(queries))
		base := gridIndex(t, rows, ids, gridBVH)
		require.True(t, base.Search(queries, want))
		for _, mode := range []gridMode{gridAuto, gridDense, gridSparse} {
			ix := gridIndex(t, rows, ids, mode)
			r := ix.root.(*geoRule[geoRow])
			require.NotNil(t, r.tree.grid, "%s %d", layout, mode)
			if mode == gridAuto {
				require.Equal(t, layout == "islands", r.tree.grid.keys != nil)
				g := r.tree.grid
				require.Less(t, 4*(len(g.refs)+len(g.start))+8*len(g.keys), gridBudget(len(r.tree.circles)))
			}
			dst := make([][]int, len(queries))
			require.True(t, ix.Search(queries, dst))
			require.Equal(t, want, dst)
			require.True(t, r.matchesID(rows[9999], 0))
		}
	}
}

func TestGridBoundaries(t *testing.T) {
	rng := rand.New(rand.NewPCG(719, 246))
	for _, center := range []GeoPoint{{0, 180}, {90, 0}, {-90, 0}, {0, -90}, {45, 45}, {-45, -120}, {0, 0}} {
		var cs []geoCircle
		var probes []geoVector
		for i := range 320 {
			p := center
			if i%2 == 0 {
				p.Lat = max(-90, min(90, p.Lat+rng.Float64()-0.5))
			}
			p.Lon = math.Mod(p.Lon+540+rng.Float64()-0.5, 360) - 180
			q := GeoPoint{Lat: math.Min(90, p.Lat+0.125), Lon: p.Lon}
			distance := geoDistance(p, q)
			for _, d := range []float64{0, distance, math.Nextafter(distance, 0), rng.Float64() * 50000} {
				cs = append(cs, newGeoCircle(p, d, uint32(len(cs))))
			}
			probes = append(probes, p.vector(), q.vector())
		}
		for _, mode := range []gridMode{gridDense, gridSparse} {
			tree := geoTree{circles: slices.Clone(cs)}
			tree.planGrid(mode, 15000/earthRadiusMeters)
			require.NotNil(t, tree.grid)
			tree.prepare()
			checkGridProbes(t, &tree, probes)
		}
	}
}

func checkGridProbes(t *testing.T, tree *geoTree, probes []geoVector) {
	t.Helper()
	got, want := roaring.New(), roaring.New()
	for _, q := range probes {
		got.Clear()
		want.Clear()
		tree.search(q, got)
		scanCircles(tree.circles, q, want)
		if !got.Equals(want) {
			t.Fatalf("grid mismatch at %v", q)
		}
	}
}

func TestGridPacking(t *testing.T) {
	rows, ids := geoFixture(65536)
	ix := gridIndex(t, rows, ids, gridAuto)
	tree := &ix.root.(*geoRule[geoRow]).tree
	require.NotNil(t, tree.grid)
	var probes []geoVector
	for i := 0; i < len(rows); i += 973 {
		q := rows[i].p.vector()
		probes = append(probes, q)
		require.True(t, tree.matches(q, uint32(i)))
	}
	checkGridProbes(t, tree, probes)
}

func TestGridFallback(t *testing.T) {
	rows, ids := geoFixture(1024)
	rows[17].meters = math.Pi * earthRadiusMeters
	for _, mode := range []gridMode{gridAuto, gridDense, gridSparse} {
		ix := gridIndex(t, rows, ids, mode)
		tree := &ix.root.(*geoRule[geoRow]).tree
		require.Nil(t, tree.grid)
		require.True(t, tree.matches(GeoPoint{88, 0}.vector(), 17))
	}
	rows[17].meters = 500
	tree := &gridIndex(t, rows, ids, gridBVH).root.(*geoRule[geoRow]).tree
	stats, ok := gridSummary(tree.circles)
	require.True(t, ok)
	f := stats.frame(0.001)
	g := geoGrid{gridFrame: f, keys: make([]uint64, 8), start: make([]uint32, 9)}
	require.False(t, g.fill(tree.circles, &stats.box, 1))
	require.False(t, g.fill(tree.circles, &stats.box, 1<<20))
	tree.heads = nil
	tree.planGrid(gridDense, 1e-20)
	require.Nil(t, tree.grid)
	tree.planGrid(gridSparse, 1e-20)
	require.Nil(t, tree.grid)
	require.False(t, gridPlan{}.clustered(tree.circles))
}

func TestGridAll(t *testing.T) {
	rows, ids := geoFixture(8192)
	for i := range rows {
		rows[i].group = i % 2
	}
	var obs Inspector
	ix, err := New[geoRow, int](All(geoGroup(), Inspect(&obs, geoSchema()))).Build(Zip(rows, ids))
	require.NoError(t, err)
	root := ix.root.(*allRule[geoRow])
	require.NotNil(t, root.children[1].(*geoRule[geoRow]).tree.grid)
	q := rows[:100]
	dst, want := make([][]int, len(q)), make([][]int, len(q))
	require.True(t, ix.Search(q, dst))
	for i, v := range q {
		for j, row := range rows {
			if row.group == v.group && geoDistance(v.p, row.p) <= row.meters {
				want[i] = append(want[i], j)
			}
		}
	}
	require.Equal(t, want, dst)
}

func TestGridMissAndEmptySlots(t *testing.T) {
	rows, ids := gridFixture(10000, "islands")
	ix := gridIndex(t, rows, ids, gridSparse)
	tree := &ix.root.(*geoRule[geoRow]).tree
	require.NotNil(t, tree.grid)
	gap := GeoPoint{Lat: 12, Lon: 22}.vector()
	require.True(t, tree.box.contains(gap))
	refs, _ := tree.grid.candidates(gap)
	require.Empty(t, refs)
	checkGridProbes(t, tree, []geoVector{gap, GeoPoint{Lat: -90}.vector()})
}

func TestGridAccounting(t *testing.T) {
	for _, n := range []int{13, 24, 25, 48, 49, 50, 51, 255, 256, 1000, 10000} {
		rows, _ := geoFixture(n)
		tree := geoTree{}
		for i, r := range rows {
			tree.circles = append(tree.circles, newGeoCircle(r.p, r.meters, uint32(i)))
		}
		referenceGeo(&tree)
		require.Equal(t, len(tree.cover.(*referenceBVH).nodes)*int(unsafe.Sizeof(referenceNode{})), gridBudget(n))
	}
}

func TestGridForcedAll(t *testing.T) {
	for _, k := range []int{16, 64, 65, 128, 512, 2048} {
		rows, ids := geoFixture(k * 8)
		for i := range rows {
			rows[i].group = i / k
		}
		rows[5].missing = true
		q := rows[:100]
		var want [][]int
		for _, mode := range []gridMode{gridBVH, gridAuto, gridDense, gridSparse} {
			schema := All(geoGroup(), geoSchema())
			ix, _, err := buildIndexPhysicalAliases(schema, Zip(rows, ids), true, &buildStatistics{}, buildOptions{
				fallback:               referenceGeo,
				compilePhysicalAliases: true, compileStrictAntonyms: true, enableStreaming: true,
				groups: adaptiveGroup, grid: mode})
			require.NoError(t, err)
			root := ix.root.(*allRule[geoRow])
			require.Equal(t, mode == gridDense || mode == gridSparse, root.children[1].(*geoRule[geoRow]).tree.grid != nil)
			dst := make([][]int, len(q))
			require.True(t, ix.Search(q, dst))
			if mode == gridBVH {
				want = dst
			} else {
				require.Equal(t, want, dst)
			}
		}
	}
}

func TestGridConcurrent(t *testing.T) {
	for _, layout := range []string{"islands", "compact"} {
		rows, ids := gridFixture(10000, layout)
		ix := gridIndex(t, rows, ids, gridAuto)
		q := rows[:100]
		want := make([][]int, len(q))
		require.True(t, ix.Search(q, want))
		var wg sync.WaitGroup
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				dst := make([][]int, len(q))
				if !ix.Search(q, dst) || !slices.EqualFunc(dst, want, slices.Equal[[]int]) {
					t.Error("concurrent grid search changed results")
				}
			}()
		}
		wg.Wait()
	}
}
