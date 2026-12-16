package ruleix

import (
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLevelParity(t *testing.T) {
	for _, profile := range []string{"mixed", "rare", "extreme", "balanced", "center", "global"} {
		t.Run(profile, func(t *testing.T) {
			rows, ids, bank := tuningFixture(profile)
			q := slices.Repeat(bank[2], 2)
			q[3].missing = true
			q[70].p.Lat = math.NaN()
			q[102].p = GeoPoint{89, 179}
			want := postingScan(rows, ids, q, 2)
			for _, mode := range levelModes {
				ix := levelIndex(t, postingSchema(), rows, ids, levelOptions(mode))
				got := make([][]int, len(q))
				for j := range got {
					got[j] = []int{-1}
				}
				ix.Search(q, got)
				require.Equal(t, want, got, mode)
				for i := range 5 {
					dst := [][]int{{-1}}
					ix.Search(q[i:i+1], dst)
					require.Equal(t, want[i], dst[0])
				}
			}
		})
	}
}

func TestLevelBounds(t *testing.T) {
	rng := rand.New(rand.NewPCG(123, 456))
	for _, center := range []GeoPoint{{0, 180}, {0, -180}, {90, 0}, {-90, 0}, {45, 45}, {0, 0}} {
		var cs []geoCircle
		var probes []geoVector
		for i := range 120 {
			a := center
			if i%2 == 1 {
				a.Lat = max(-90, min(90, a.Lat+rng.Float64()-.5))
			}
			b := GeoPoint{Lat: min(90, a.Lat+.125), Lon: a.Lon}
			distance := geoDistance(a, b)
			for _, r := range []float64{0, 1e-9, 30, 500, distance, math.Nextafter(distance, 0), 1e6, 1.3e7, 3e7} {
				cs = append(cs, newGeoCircle(a, r, uint32(len(cs))))
			}
			probes = append(probes, a.vector(), b.vector(), GeoPoint{-a.Lat, -a.Lon}.vector())
		}
		for _, cfg := range []levelPolicy{{1, 8, true, true, true}, {2, 6, false, true, true}, {4, 8, false, false, false}} {
			p := &geoPostings{features: geoExactCells}
			require.True(t, p.planCells(cs, len(cs), false, &cfg))
			checkLevelOwnership(t, p.levels, len(cs))
			tree := geoTree{circles: cs, post: p}
			tree.prepare()
			checkGridProbes(t, &tree, probes)
		}
	}
}

func checkLevelOwnership(t *testing.T, m *geoLevels, n int) {
	t.Helper()
	owner := make([]int, n)
	for j, g := range m.grids {
		for _, ref := range g.refs {
			i := ref & gridOffset
			if owner[i] != 0 && owner[i] != j+1 {
				t.Fatal("inherited shape")
			}
			owner[i] = j + 1
		}
	}
	for _, i := range m.direct {
		require.Zero(t, owner[i])
		owner[i] = -1
	}
	require.NotContains(t, owner, 0)
}

func TestLevelAdmission(t *testing.T) {
	rows, ids, bank := tuningFixture("extreme")
	ix := postingIndex(t, postingSchema(), rows, ids, geoAdaptive)
	g := levelGeo(ix.root)
	p := g.tree.post
	require.NotNil(t, p)
	require.NotNil(t, p.levels)
	require.NotEmpty(t, p.levels.direct)
	require.Len(t, p.levels.owners, len(rows))
	require.Empty(t, p.owners.ids)
	require.EqualValues(t, len(rows), g.estimateCardinality(bank[0][0]))
	checkLevelOwnership(t, p.levels, len(g.tree.circles))
	for _, r := range []float64{0, 30, 1e5} {
		for i := range rows {
			rows[i].meters = r
		}
		single := levelGeo(postingIndex(t, postingSchema(), rows, ids, geoAdaptive).root)
		if single.tree.post != nil {
			require.Nil(t, single.tree.post.levels)
		}
	}
}

func TestLevelLimits(t *testing.T) {
	rows, _ := geoFixture(1024)
	cs := make([]geoCircle, len(rows))
	for j, r := range rows {
		cs[j] = newGeoCircle(r.p, 30, uint32(j))
	}
	cfg := levelPolicy{stride: 2, count: 6, merge: true, direct: true}
	var tmp levelScratch
	require.Nil(t, cfg.build(cs, 1e-6, 64, &tmp))
	require.Nil(t, cfg.build(cs, 1e-4, 400, &tmp))
	require.Nil(t, cfg.build(cs, 1e-4, 7000, &tmp))
	require.False(t, mixedScale(cs))
	copyCfg := cfg
	copyCfg.bySpan = true
	copyCfg.count = 1
	copyCfg.direct = false
	require.Nil(t, copyCfg.build(cs, 1e-8, 1<<20, &tmp))
	for i := range cs {
		cs[i] = newGeoCircle(rows[i].p, 3e7, uint32(i))
	}
	base, largest := typicalRadius(cs)
	require.Equal(t, 1.0, base)
	require.True(t, math.IsInf(largest, 1))
	require.True(t, mixedScale(cs))
	require.True(t, allowDenseLevels(cs, 64, true, nil))
	require.False(t, allowDenseLevels(cs, 64, false, nil))
	require.False(t, allowDenseLevels(cs, 64, true, &cfg))
	m := cfg.build(cs, 1, 1<<20, &tmp)
	require.Len(t, m.direct, len(rows))
	require.Empty(t, m.grids)
}

func TestLevelConcurrent(t *testing.T) {
	rows, ids, bank := tuningFixture("mixed")
	ix := postingIndex(t, postingSchema(), rows, ids, geoAdaptive)
	p := levelGeo(ix.root).tree.post
	require.NotNil(t, p)
	require.NotNil(t, p.levels)
	require.Greater(t, len(p.levels.grids), 1)
	q := slices.Repeat(bank[10], 6)
	want := make([][]int, len(q))
	ix.Search(q, want)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 8 {
				got := make([][]int, len(q))
				ix.Search(q, got)
				if !slices.EqualFunc(want, got, slices.Equal[[]int]) {
					t.Error("concurrent result differs")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestLevelLargeCaps(t *testing.T) {
	rows, ids := geoFixture(10000)
	for i := range rows {
		rows[i].meters = LevelRadiusForTest("global", i)
	}
	ix := postingIndex(t, geoSchema(), rows, ids, geoAdaptive)
	tree := &levelGeo(ix.root).tree
	require.NotNil(t, tree.post)
	require.NotNil(t, tree.post.levels)
	require.Len(t, tree.post.levels.direct, 10)
	checkLevelOwnership(t, tree.post.levels, len(rows))
	probes := make([]geoVector, 100)
	for i := range probes {
		probes[i] = rows[i*53].p.vector()
	}
	checkGridProbes(t, tree, probes)
}

func TestLevelPolicyGuards(t *testing.T) {
	rows, _ := geoFixture(4096)
	cs := make([]geoCircle, len(rows))
	for j, r := range rows {
		cs[j] = newGeoCircle(r.p, 30, uint32(j))
	}
	var p geoPostings
	require.False(t, p.tryLevels(cs, .001, .005, 1<<22, false))
	require.False(t, p.tryLevels(cs, 1e-8, 1, 16, false))
	for i := range cs {
		cs[i] = newGeoCircle(rows[i].p, math.Pi*earthRadiusMeters, uint32(i))
	}
	require.False(t, p.tryLevels(cs, 1, math.Inf(1), 1<<22, false))
	cfg := levelPolicy{stride: 2, count: 3, merge: true, direct: true}
	for i := range cs {
		radius := 30.0
		if i < 20 {
			radius = 300
		}
		if i >= 20 && i < 100 {
			radius = 1200
		}
		cs[i] = newGeoCircle(rows[i].p, radius, uint32(i))
	}
	groups, direct := cfg.assign(gridFrame{scale: earthRadiusMeters / 200}, cs, levelBuckets{})
	require.Empty(t, direct)
	require.Empty(t, groups[1])
	require.Len(t, groups[2], 100)
	require.False(t, (&geoLevels{grids: []geoLevel{{}}, direct: []uint32{0}}).improves(&p, cs))
}

// A densely covered dataset can become too small for independent
// levels after interning. The fallback must restore every owner link.
func TestLevelDenseRollback(t *testing.T) {
	const ids = 64
	var tree geoTree
	for id := range ids {
		for j := range 8 {
			radius := 30.0
			if j == 7 {
				radius = 10000
			}
			point := GeoPoint{Lat: float64(j), Lon: 5}
			tree.circles = append(tree.circles, newGeoCircle(point, radius, uint32(id)))
		}
	}
	before := slices.Clone(tree.circles)
	require.True(t, denseGeoCoverage(before))
	require.True(t, allowDenseLevels(before, ids, true, nil))
	require.False(t, broadCaps(before))
	tree.planPostings(ids, geoAdaptive, true, nil)
	require.Nil(t, tree.post)
	require.Equal(t, before, tree.circles)
}

func TestLevelNoBenefit(t *testing.T) {
	// Distinct widths alone cannot justify displacing an inexpensive lookup.
	var cs []geoCircle
	for i := range 256 {
		radius := 30.0
		if i%2 == 0 {
			radius = 3000
		}
		cs = append(cs, newGeoCircle(GeoPoint{Lat: 40, Lon: 10}, radius, uint32(i)))
	}
	var p geoPostings
	require.False(t, p.tryLevels(cs, 30/earthRadiusMeters, 3000/earthRadiusMeters, 1<<20, true))
	require.Nil(t, p.levels)

	// A sparse directory can have a hole within its rectangular bounds.
	g := geoLevel{geoGrid: geoGrid{gridFrame: gridFrame{width: 4, height: 4}, keys: make([]uint64, 8)}}
	g.keys[gridSlot(g.keys, gridKey(0, 0))] = gridKey(0, 0)
	refs, mask := g.lookup(4, 4)
	require.Empty(t, refs)
	require.Zero(t, mask)
}
