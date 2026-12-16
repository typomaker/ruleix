//go:build ruleix_exactgrid

package ruleix

import (
	"math"
	"math/bits"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// Pin a single strategy for the existing external benchmark binaries.
// Ordinary builds always use the constant gridAuto.
func init() {
	switch os.Getenv("RULEIX_EXACT_GRID") {
	case "single":
		defaultGrid = gridSingleExact
	case "multi":
		defaultGrid = gridMultiExact
	case "adaptive":
		defaultGrid = gridAdaptiveExact
	case "bvh":
		defaultGrid = gridBVH
		experimentalFallback = referenceGeo
	}
}

var exactModes = []gridMode{gridSingleExact, gridMultiExact, gridAdaptiveExact}

func exactFixture(n int, layout string) ([]geoRow, []int) {
	rows, ids := gridFixture(n, layout)
	if layout == "extreme" {
		for i := range rows {
			rows[i].meters = []float64{0, .001, 5, 50, 500, 5000, 50000}[i%7]
			if i%1000 == 0 {
				rows[i].meters = math.Pi*earthRadiusMeters - float64(i%3)
			}
		}
	}
	return rows, ids
}

func TestExactGridLayouts(t *testing.T) {
	for _, layout := range []string{"standard", "compact", "islands", "global", "skew", "overlap", "extreme"} {
		rows, ids := exactFixture(2048, layout)
		queries := slices.Clone(rows[:135])
		for i := range queries {
			if i%2 == 0 {
				queries[i].p.Lat += .002
			}
		}
		for i := range rows {
			if i%89 == 0 {
				ids[i] = 0
			}
		}
		want := make([][]int, len(queries))
		gridIndex(t, rows, ids, gridBVH).Search(queries, want)
		for _, mode := range exactModes {
			ix := gridIndex(t, rows, ids, mode)
			require.NotNil(t, ix.late)
			got := make([][]int, len(queries))
			require.True(t, ix.Search(queries, got))
			require.Equal(t, want, got, "%s mode=%d", layout, mode)
		}
	}
}

func TestExactGridBoundary(t *testing.T) {
	rows := []geoRow{
		{p: GeoPoint{90, 12}}, {p: GeoPoint{0, 180}}, {p: GeoPoint{0, 179.99}, meters: 3000},
		{meters: math.Pi * earthRadiusMeters / 2}, {meters: math.Pi*earthRadiusMeters - 1},
		{meters: math.Pi * earthRadiusMeters}, {missing: true}, {}, {p: GeoPoint{-90, 10}},
		{p: GeoPoint{0, 0}, meters: geoDistance(GeoPoint{}, GeoPoint{.125, 0})},
	}
	ids := []int{7, 6, 5, 4, 3, 2, 1, 7, 9, 10}
	q := []geoRow{{p: GeoPoint{90, 45}}, {p: GeoPoint{-90, 40}}, {p: GeoPoint{0, -180}},
		{p: GeoPoint{0, -179.99}}, {p: GeoPoint{0, 90}}, {}, {missing: true}, {p: GeoPoint{0, 181}},
		{p: GeoPoint{.125, 0}}, {p: GeoPoint{math.NaN(), 0}}}
	for i := range q {
		q[i].query = true
	}
	want := make([][]int, len(q))
	gridIndex(t, rows, ids, gridBVH).Search(q, want)
	for _, mode := range exactModes {
		got := make([][]int, len(q))
		require.True(t, gridIndex(t, rows, ids, mode).Search(q, got))
		require.Equal(t, want, got)
	}
}

func TestExactGridAll(t *testing.T) {
	rows, ids := geoFixture(4096)
	for i := range rows {
		rows[i].group = i % 4
		rows[i].meters = 1000
		rows[i].p = GeoPoint{48, 10}
		rows[i].banned = i % 5
	}
	q := make([]geoRow, 257)
	for i := range q {
		q[i] = rows[i]
		q[i].query = true
		if i%2 == 1 {
			q[i].p.Lat += .05
		}
	}
	for _, exclude := range []bool{false, true} {
		rules := []Rule[geoRow]{geoGroup(), geoSchema(), geoSchema()}
		if exclude {
			rules = append(rules, Exclude(func(r geoRow) (int, bool) { return r.banned, r.banned != 0 }))
		}
		var want [][]int
		for _, mode := range []gridMode{gridBVH, gridSingleExact, gridMultiExact, gridAdaptiveExact} {
			ix, _, err := buildIndexPhysicalAliases(All(rules...), Zip(rows, ids), true, &buildStatistics{}, buildOptions{
				fallback:               referenceGeo,
				compilePhysicalAliases: true, compileStrictAntonyms: true, enableStreaming: true,
				groups: adaptiveGroup, grid: mode})
			require.NoError(t, err)
			if mode == gridBVH {
				want = make([][]int, len(q))
				ix.Search(q, want)
				continue
			}
			require.Len(t, ix.late.operands, 2)
			var wg sync.WaitGroup
			for range 3 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					dst := make([][]int, len(q))
					if !ix.Search(q, dst) || !slices.EqualFunc(dst, want, slices.Equal[[]int]) {
						t.Error("wrong ordered IDs")
					}
				}()
			}
			wg.Wait()
		}
	}
}

func TestExactGridRefinement(t *testing.T) {
	// Distinct points in one posting must retain separate decisions.
	rows := []geoRow{{p: GeoPoint{0, 0}}, {p: GeoPoint{0, 0}}, {p: GeoPoint{0, 0}, meters: 100}}
	for _, mode := range exactModes {
		ix := gridIndex(t, rows, []int{8, 7, 3}, mode)
		op := ix.late.operands[0]
		a, b := rows[0], rows[0]
		b.p.Lat = 1e-8
		require.Same(t, op.eq.candidateMaskPosting(a), op.eq.candidateMaskPosting(b))
		dst := [][]int{{9}, {9}, {9}}
		require.True(t, ix.Search([]geoRow{a, b, a}, dst))
		require.Equal(t, [][]int{{9, 8, 7, 3}, {9, 3}, {9, 8, 7, 3}}, dst)
		require.False(t, ix.Search([]geoRow{{missing: true}}, dst[:1]))
	}
	var ix Index[geoRow, int]
	require.Error(t, ix.compileCells(&buildOptions{
		fallback: referenceGeo, grid: gridSingleExact}, true))
}

func TestExactGridBudget(t *testing.T) {
	rows, ids := geoFixture(10000)
	for i := range rows {
		if i%100 == 0 {
			rows[i].meters = math.Pi * earthRadiusMeters
		} else {
			rows[i].meters = 0
		}
	}
	ix := gridIndex(t, rows, ids, gridAdaptiveExact)
	require.Equal(t, 1, bits.OnesCount32(ix.late.operands[0].levels))
	dst := [][]int{{}}
	require.True(t, ix.Search(rows[1:2], dst))
	require.Len(t, dst[0], 101)
}

func TestExactGridProof(t *testing.T) {
	// Both sides of the dropped axis project into this cell.
	// The back side must not use a front-side containment proof.
	for _, lon := range []float64{0, 180} {
		rows, ids := geoFixture(1024)
		for i := range rows {
			rows[i].p = GeoPoint{0, lon}
			rows[i].group = i % 2
			rows[i].meters = 1
		}
		rows[0].meters = 50000
		ix, _, err := buildIndexPhysicalAliases(All(geoGroup(), geoSchema()), Zip(rows, ids), true, &buildStatistics{},
			buildOptions{
				fallback: referenceGeo, grid: gridSingleExact})
		require.NoError(t, err)
		op := ix.late.operands[0]
		var probe cellProbe
		op.probe(rows[0], &probe)
		require.NotNil(t, probe.full)
		require.True(t, probe.full.contains(0))
		q := []geoRow{rows[0], {p: GeoPoint{0, 180 - lon}}}
		got := make([][]int, 2)
		require.True(t, ix.Search(q, got))
		require.Len(t, got[0], 512)
		require.Empty(t, got[1])
	}
}

func TestExactGridMerge(t *testing.T) {
	var g cellGeometry
	g.levels = 1<<2 | 1<<4 | 1<<7
	var index equalityIndex[uint64]
	fine := exactKey(7, 48, 48)
	middle := ancestorKey(fine, 4)
	coarse := ancestorKey(fine, 2)
	index.add(fine, 3)
	index.add(middle, 2)
	index.add(coarse, 1)
	g.inside.add(coarse, 1)
	require.True(t, g.mergeLevels(&index, 3))
	require.Equal(t, []uint32{1, 2, 3}, batchPostingIDs(index.get(fine), nil))
	require.Equal(t, []uint32{1, 2}, batchPostingIDs(index.get(middle), nil))
	require.True(t, g.inside.get(fine).contains(1))
	require.Equal(t, uint64(3), g.merged)
}

func TestExactGridMembership(t *testing.T) {
	// A non-multiple of 64 exercises the partial word. Interleave IDs
	// to leave holes in both the cell and equality membership masks.
	rows, ids := geoFixture(2051)
	for i := range rows {
		rows[i].group = i % 3
		rows[i].p = GeoPoint{Lat: float64(i % 2)}
		rows[i].meters = 0
	}
	ix, _, err := buildIndexPhysicalAliases(All(geoGroup(), geoSchema()), Zip(rows, ids), true, &buildStatistics{},
		buildOptions{
			fallback: referenceGeo, grid: gridSingleExact, groups: adaptiveGroup})
	require.NoError(t, err)
	op := ix.late.operands[0]
	require.Equal(t, uint32(1<<maxCellLevel), op.levels)
	set := op.eq.candidateMaskPosting(rows[0])
	require.NotNil(t, set)
	require.Len(t, set.dense, (len(rows)+63)/64)
	for i := range rows {
		require.Equal(t, i%2 == 0, set.contains(uint32(i)))
	}
	q := slices.Clone(rows[:100])
	got := make([][]int, len(q))
	require.True(t, ix.Search(q, got))
	for i := range q {
		var want []int
		for j := i % 6; j < len(rows); j += 6 {
			want = append(want, j)
		}
		require.Equal(t, want, got[i])
	}
}

func TestExactGridEmptyAndLarge(t *testing.T) {
	for _, n := range []int{0, wideLimit*4 + 1} {
		rows, ids := geoFixture(n)
		for i := range rows {
			rows[i] = geoRow{}
		}
		ix := gridIndex(t, rows, ids, gridSingleExact)
		dst := [][]int{nil}
		require.Equal(t, n > 0, ix.Search([]geoRow{{}}, dst))
		require.True(t, slices.Equal(ids, dst[0]))
	}
}
