package ruleix

import (
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func coverTree(rows []geoRow) *geoTree {
	t := new(geoTree)
	for j, r := range rows {
		t.circles = append(t.circles, newGeoCircle(r.p, r.meters, uint32(j)))
	}
	return t
}

func TestCoverPublic(t *testing.T) {
	for _, name := range []string{"small", "world10", "world500", "partial", "signed", "short", "tiers",
		"nested", "inspect", "exclude",
		"limited", "tight", "loose", "wild", "mixed", "shared", "chains", "polar", "outliers", "islands"} {
		t.Run(name, func(t *testing.T) {
			n := 4096
			if name == "small" {
				n = 53
			}
			rows, ids := coverFixture(name, n)
			ix, err := New[geoRow, int](coverSchema(name)).Build(Zip(rows, ids))
			require.NoError(t, err)
			q := make([]geoRow, 257)
			for i := range q {
				q[i] = rows[i%n]
				q[i].p = rows[i%4].p
				if name == "exclude" {
					q[i].banned = (q[i].banned + 1) % 3
				}
			}
			q[2].p = GeoPoint{90, 180}
			q[3].p.Lat = math.NaN()
			q[4].missing = true
			want := coverOracle(name, rows, ids, q)
			dst := make([][]int, len(q))
			for j := range dst {
				dst[j] = []int{-1}
				want[j] = append([]int{-1}, want[j]...)
			}
			require.Equal(t, slices.ContainsFunc(want, func(s []int) bool { return len(s) > 1 }), ix.Search(q, dst))
			require.Equal(t, want, dst)
			for _, i := range []int{0, 2, 3, 4, 50, 128} {
				v := [][]int{{-1}}
				require.Equal(t, len(want[i]) > 1, ix.Search(q[i:i+1], v))
				require.Equal(t, want[i], v[0])
			}
		})
	}
}

func TestCoverPages(t *testing.T) {
	rows, _ := geoFixture(4097)
	for i := range rows {
		if i%31 == 0 {
			rows[i].meters = 2e7
		}
		if i%17 == 0 {
			rows[i].meters = 2.1e7
		}
	}
	tree := coverTree(rows)
	require.False(t, tree.buildCover(coverExact, 1<<20, 500))
	require.False(t, tree.buildCover(coverWide, 1<<20, 500))
	require.False(t, tree.buildCover(coverAll, 64, 500))
	require.Nil(t, tree.cover)
	require.True(t, tree.buildCover(coverAll, 1<<20, 500))
	require.Len(t, tree.cover.(*geoCover).pages, 9)
	tree.prepare()
	var probes []geoVector
	for j := range 128 {
		probes = append(probes, rows[j*31].p.vector())
	}
	probes = append(probes, GeoPoint{88, -179}.vector(), GeoPoint{-90, 0}.vector())
	checkGridProbes(t, tree, probes)
	for i, r := range rows {
		require.True(t, tree.matches(r.p.vector(), uint32(i)))
	}
}

func TestCoverShared(t *testing.T) {
	rows, ids := coverFixture("shared", 10000)
	for i := range rows {
		if i%8 == 0 {
			rows[i].meters = 2.1e7
		}
	}
	tree := coverTree(rows)
	for i := range tree.circles {
		tree.circles[i].id = uint32(ids[i])
	}
	p := &geoPostings{features: geoIntern | geoReuse}
	require.True(t, p.compact(tree, 1000, false))
	tree.post = p
	require.True(t, tree.buildCover(coverAll, 1<<20, gridOffset))
	tree.prepare()
	for _, q := range rows[:12] {
		want := coverOracle("shared", rows, ids, []geoRow{q})[0]
		words := make([]uint64, 16)
		tree.collect(q.p.vector(), geoOutput{words: words})
		bitmap := roaring.New()
		tree.search(q.p.vector(), bitmap)
		for id := range 1000 {
			ok := slices.Contains(want, id)
			require.Equal(t, ok, tree.matches(q.p.vector(), uint32(id)))
			require.Equal(t, ok, words[id/64]&(1<<(id%64)) != 0)
			require.Equal(t, ok, bitmap.Contains(uint32(id)))
		}
	}
}

func TestCoverTiny(t *testing.T) {
	rng := rand.New(rand.NewPCG(1234, 79))
	for n := 13; n <= 64; n++ {
		rows, _ := geoFixture(n)
		var probes []geoVector
		for i := range rows {
			a := GeoPoint{90 * rng.Float64(), 180 * rng.Float64()}
			b := GeoPoint{a.Lat - .25, a.Lon}
			rows[i].p = a
			rows[i].meters = geoDistance(a, b)
			probes = append(probes, a.vector(), b.vector())
		}
		tree := coverTree(rows)
		require.True(t, tree.planTiny())
		tree.prepare()
		checkGridProbes(t, tree, probes)
	}
}

func TestCoverBudget(t *testing.T) {
	rows, _ := geoFixture(1024)
	tree := coverTree(rows)
	s, ok := gridSummary(tree.circles)
	require.True(t, ok)
	require.Nil(t, s.coverGrid(tree.circles, len(rows), coverAll))
	require.Nil(t, s.coverGrid(tree.circles, 4*len(rows)+8, coverExact))
	g := s.coverGrid(tree.circles, 4*len(rows)+8, coverAll)
	require.NotNil(t, g)
	require.Equal(t, len(rows), len(g.refs))
	require.Len(t, g.start, 2)
	tree.planCover(coverScan, false, false)
	require.NotNil(t, tree.box)
	tree.prepare()
	checkGridProbes(t, tree, []geoVector{rows[100].p.vector()})
	rows[0].meters = 2.1e7
	tree = coverTree(rows)
	tree.planCover(coverExact, true, false)
	require.Nil(t, tree.box)
	tree.directCover()
	checkGridProbes(t, tree, []geoVector{GeoPoint{90, 0}.vector()})
}

func TestCoverConcurrent(t *testing.T) {
	rows, ids := coverFixture("world500", 4096)
	ix, err := New[geoRow, int](geoSchema()).Build(Zip(rows, ids))
	require.NoError(t, err)
	q := rows[:16]
	want := coverOracle("world500", rows, ids, q)
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 8 {
				dst := make([][]int, len(q))
				if !ix.Search(q, dst) || !slices.EqualFunc(dst, want, slices.Equal[[]int]) {
					t.Error("wrong concurrent result")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestCoverUniform(t *testing.T) {
	rows, _ := geoFixture(1024)
	for i := range rows {
		rows[i].p = GeoPoint{1, 2}
		rows[i].meters = 123
	}
	rows[0].meters = 2.1e7
	tree := coverTree(rows)
	require.True(t, tree.buildCover(coverAll, 1<<20, gridOffset))
	require.NotNil(t, tree.cover.(*geoCover).uniform)
	tree.prepare()
	for _, p := range []GeoPoint{{1, 2}, {-1, 12}} {
		words := make([]uint64, 16)
		tree.queryCover(p.vector(), geoOutput{words: words})
		result := roaring.New()
		tree.search(p.vector(), result)
		for i := range rows {
			hit := i == 0 || p == rows[i].p
			require.Equal(t, hit, result.Contains(uint32(i)))
			require.Equal(t, hit, words[i/64]&(1<<(i%64)) != 0)
		}
	}
}

func TestCoverTinySigned(t *testing.T) {
	for _, n := range []int{13, 32, 33, 64} {
		rows, _ := coverFixture("empty", n)
		tree := coverTree(rows)
		require.True(t, tree.planTiny())
		tree.prepare()
		checkGridProbes(t, tree, []geoVector{rows[2].p.vector(), {0, 0, 1}, {0, 0, -1}, {-1, 0, 0}})
		for j := range rows {
			rows[j].meters = 1.5e7
		}
		require.False(t, coverTree(rows).planTiny())
	}
}

// An indirect call passing the word slice used to force this 2 KiB array
// onto the heap even for the common single-point Exact path.
func TestCoverStack(t *testing.T) {
	rows, _ := coverFixture("world10", 1024)
	tree := coverTree(rows)
	tree.post = &geoPostings{features: geoReuse}
	tree.planCover(coverAll, false, false)
	require.NotNil(t, tree.cover)
	q := rows[0].p.vector()
	var hit uint64
	allocs := testing.AllocsPerRun(100, func() {
		var storage [geoWordLimit / 64]uint64
		tree.collect(q, geoOutput{words: storage[:]})
		hit = storage[0]
	})
	require.NotZero(t, hit)
	require.Zero(t, allocs)
}

func TestCoverFallbackLevels(t *testing.T) {
	rows, ids := coverFixture("tiers", 10000)
	ix, err := New[geoRow, int](coverSchema("tiers")).Build(Zip(rows, ids))
	require.NoError(t, err)
	tree := &levelGeo(ix.root).tree
	require.Equal(t, "levels", coverName(tree))
	require.GreaterOrEqual(t, len(tree.post.levels.grids), 2)
	require.False(t, tree.usePointBatch(100, 1024))
	checkGridProbes(t, tree, []geoVector{rows[100].p.vector(), rows[217].p.vector(), {0, 0, 1}})
}

func TestCoverResidualOrder(t *testing.T) {
	rows, _ := coverFixture("partial", 10000)
	tree := coverTree(rows)
	tree.planCover(coverAll, false, false)
	residual := tree.cover.(*geoCover).residual
	require.Len(t, residual, 1000)
	for j, index := range residual {
		require.Equal(t, uint32(10*j), tree.circles[index].id)
	}
}
