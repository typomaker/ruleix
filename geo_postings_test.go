package ruleix

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func postingFixture(homes int, spacing float64) ([]geoRow, []int) {
	rows, ids := make([]geoRow, 4096), make([]int, 4096)
	for i := range rows {
		id := i / 8
		k := (i * 313) % homes
		rows[i] = geoRow{p: GeoPoint{42 + float64(k/16)*spacing, 23 + float64(k%16)*spacing},
			meters: float64(10 + k%11*10), group: id % 7, banned: id % 3}
		ids[i] = 512 - id
	}
	return rows, ids
}

func postingIndex(t testing.TB, schema Rule[geoRow], rows []geoRow, ids []int, mode geoFeatures) *Index[geoRow, int] {
	t.Helper()
	ix, _, err := buildIndexPhysicalAliases(schema, Zip(rows, ids), true, &buildStatistics{}, buildOptions{
		fallback:               referenceGeo,
		compilePhysicalAliases: true, compileStrictAntonyms: true, enableStreaming: true, groups: adaptiveGroup, geo: mode})
	require.NoError(t, err)
	return ix
}

func postingSchema() Rule[geoRow] {
	return All(geoGroup(), geoSchema(), Include(func(v geoRow) (int, bool) { return v.banned, true }))
}

func TestGeoPostingParity(t *testing.T) {
	for _, spacing := range []float64{.003, .00001} {
		rows, ids := postingFixture(128, spacing)
		queries := make([]geoRow, 257)
		for i := range queries {
			q := rows[i%11]
			q.group = i % 8
			q.banned = i % 3
			q.query = true
			queries[i] = q
		}
		queries[5].missing = true
		queries[7].p.Lat = math.NaN()
		queries[15].p.Lon += .0005
		for kind, schema := range []Rule[geoRow]{geoSchema(), All(geoGroup(), geoSchema()), postingSchema()} {
			want := postingScan(rows, ids, queries, kind)
			for mode := geoFeatures(0); mode <= geoAdaptive; mode++ {
				ix := postingIndex(t, schema, rows, ids, mode)
				for _, n := range []int{1, 7, 8, 100, 257} {
					dst := make([][]int, n)
					for i := range dst {
						dst[i] = []int{-1}
					}
					ix.Search(queries[:n], dst)
					for i := range dst {
						require.True(t, slices.Equal(dst[i], want[i]), "mode=%d schema=%d width=%d query=%d",
							mode, kind, n, i)
					}
				}
			}
		}
	}
}

func TestGeoPostingEdges(t *testing.T) {
	for _, mode := range []geoFeatures{geoExactCells, geoIntern, geoExactCells | geoIntern | geoReuse} {
		for _, large := range []bool{false, true} {
			rows := []geoRow{{p: GeoPoint{90, 10}}, {p: GeoPoint{90, 60}}, {p: GeoPoint{0, -180}, meters: 2000},
				{p: GeoPoint{0, 180}, meters: 2000}, {p: GeoPoint{0, 180}, meters: 2000}, {missing: true}, {}}
			ids := []int{5, 4, 3, 2, 2, 1, 7}
			if large {
				rows = append(rows, geoRow{meters: math.Pi * earthRadiusMeters})
				ids = append(ids, 6)
			}
			ix := postingIndex(t, geoSchema(), rows, ids, mode)
			queries := []geoRow{{p: GeoPoint{0, 179.99}}, {p: GeoPoint{90, -90}}, {p: GeoPoint{0, -180}}, {}, {missing: true}}
			for _, q := range queries {
				expected := []int{}
				for i, r := range rows {
					inside := geoDistance(r.p, q.p) <= r.meters || r.p.Lat == q.p.Lat && math.Abs(q.p.Lat) == 90
					if (r.missing || !q.missing && inside) && !slices.Contains(expected, ids[i]) {
						expected = append(expected, ids[i])
					}
				}
				out := make([][]int, 1)
				ix.Search([]geoRow{q}, out)
				require.Equal(t, expected, out[0])
			}
			tree := &ix.root.(*geoRule[geoRow]).tree
			require.False(t, tree.matches(geoVector{}, math.MaxUint32))
		}
	}
}

func TestGeoPostingAdmission(t *testing.T) {
	rows, ids := postingFixture(128, .003)
	ix := postingIndex(t, postingSchema(), rows, ids, geoAdaptive)
	root := ix.root.(*allRule[geoRow])
	g := root.children[1].(*geoRule[geoRow])
	require.NotNil(t, g.tree.post)
	require.NotNil(t, g.tree.post.partition)
	require.Len(t, g.tree.circles, 128)
	require.Equal(t, uint64(len(ids)), g.estimateCardinality(rows[0]))
	rows[0].group = 2
	ix = postingIndex(t, postingSchema(), rows, ids, geoAdaptive)
	require.Nil(t, ix.root.(*allRule[geoRow]).children[1].(*geoRule[geoRow]).tree.post.partition)
	for i := range rows {
		rows[i].meters = float64(i)
	}
	ix = postingIndex(t, geoSchema(), rows, ids, geoAdaptive)
	require.Nil(t, ix.root.(*geoRule[geoRow]).tree.post)
}

func TestGeoPostingOverlap(t *testing.T) {
	// Two frequent circles overlap and feed the same owners. No complete
	// partition exists after the second key is added for each of those IDs.
	rows, ids := postingFixture(128, .003)
	for i := range rows {
		switch i % 8 {
		case 0, 1:
			rows[i].p = GeoPoint{1, 1}
			rows[i].meters = float64(10 + i%8)
		}
		rows[i].group = i % 2
	}
	schema := All(geoSchema(), geoGroup())
	ix := postingIndex(t, schema, rows, ids, geoReuse|geoIntern|geoExactCells)
	tree := &ix.root.(*allRule[geoRow]).children[0].(*geoRule[geoRow]).tree
	require.NotNil(t, tree.post)
	require.Nil(t, tree.post.partition)
	for _, mode := range []geoFeatures{geoAdaptive, geoReuse, geoExactCells | geoReuse, geoIntern | geoReuse} {
		index := postingIndex(t, schema, rows, ids, mode)
		q := make([]geoRow, 129)
		for i := range q {
			q[i] = geoRow{p: GeoPoint{1, 1}, group: i % 2}
		}
		dst := make([][]int, len(q))
		require.True(t, index.Search(q, dst))
		for _, result := range dst {
			require.Len(t, result, 512)
			for i, id := range result {
				require.Equal(t, 512-i, id)
			}
		}
		for i := range q {
			q[i].p = GeoPoint{1, 1.001}
		}
		require.False(t, index.Search(q, dst))
	}
}

func TestGeoPostingConcurrency(t *testing.T) {
	rows, ids := postingFixture(128, .003)
	ix := postingIndex(t, postingSchema(), rows, ids, geoAdaptive)
	for i := range 8 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			q := make([]geoRow, 100)
			for j := range q {
				q[j] = rows[i+j%3]
			}
			dst := make([][]int, len(q))
			require.True(t, ix.Search(q, dst))
			for j := range dst {
				require.Contains(t, dst[j], ids[i+j%3])
			}
		})
	}
}

func TestGeoPostingFallback(t *testing.T) {
	rows, ids := postingFixture(128, .003)
	var obs Inspector
	for _, schema := range []Rule[geoRow]{
		All(geoGroup(), Inspect(&obs, geoSchema())),
		All(geoGroup(), geoSchema(), Exclude(func(v geoRow) (int, bool) { return v.banned, true })),
	} {
		ix := postingIndex(t, schema, rows, ids, geoAdaptive)
		require.Nil(t, ix.root.(*allRule[geoRow]).children[1].(*geoRule[geoRow]).tree.post)
	}
	rows[0].missing = true
	ix := postingIndex(t, All(geoGroup(), geoSchema()), rows, ids, geoAdaptive)
	require.Zero(t, ix.root.(*allRule[geoRow]).geoBatch)
	q := make([]geoRow, 100)
	dst := make([][]int, len(q))
	for i := range q {
		q[i].missing = true
	}
	require.True(t, ix.Search(q, dst))
	for _, result := range dst {
		require.Equal(t, []int{512}, result)
	}
}

func postingScan(rows []geoRow, ids []int, queries []geoRow, kind int) [][]int {
	want := make([][]int, len(queries))
	for j, q := range queries {
		want[j] = []int{-1}
		for i, r := range rows {
			if q.missing || !q.p.valid() || kind > 0 && q.group != r.group || kind > 1 && q.banned != r.banned {
				continue
			}
			if geoDistance(q.p, r.p) <= r.meters && want[j][len(want[j])-1] != ids[i] {
				want[j] = append(want[j], ids[i])
			}
		}
	}
	return want
}

func TestGeoPostingVariableRadii(t *testing.T) {
	// One large outlier forces the directory to widen. Recheck a crowded
	// cell with an off-center query so cell identity alone cannot pass.
	rows, ids := geoFixture(2048)
	for i := range rows {
		rows[i].meters = float64(i % 100)
		if i%2 == 0 {
			rows[i].p = GeoPoint{45, 10}
		}
	}
	rows[1].meters = 500000
	ix := postingIndex(t, geoSchema(), rows, ids, geoExactCells|geoReuse)
	tree := &ix.root.(*geoRule[geoRow]).tree
	require.NotNil(t, tree.post)
	require.True(t, fitsGeoCells(tree.post.frame, tree.circles))
	queries := []geoRow{{p: GeoPoint{45, 10}}, {p: GeoPoint{45.00045, 10}}, {p: GeoPoint{45.001, 10}},
		{p: GeoPoint{-90, 0}}, {p: rows[1].p}, {p: GeoPoint{0, 180}}}
	dst := make([][]int, len(queries))
	for j := range dst {
		dst[j] = []int{-1}
	}
	require.True(t, ix.Search(queries, dst))
	require.Equal(t, postingScan(rows, ids, queries, 0), dst)
}

func TestGeoPostingSmallTree(t *testing.T) {
	rows := []geoRow{{p: GeoPoint{1, 1}}, {p: GeoPoint{1, 1}}, {p: GeoPoint{2, 2}}}
	ids := []int{1, 2, 3}
	ix := postingIndex(t, geoSchema(), rows, ids, geoIntern|geoReuse)
	q := slices.Repeat(rows, 4)
	dst := make([][]int, len(q))
	require.True(t, ix.Search(q, dst))
	for i := range q {
		if i%3 == 2 {
			require.Equal(t, []int{3}, dst[i])
		} else {
			require.Equal(t, []int{1, 2}, dst[i])
		}
	}
}

func TestGeoPostingDenseCoverage(t *testing.T) {
	rows, ids := postingFixture(128, .0003)
	ix := postingIndex(t, postingSchema(), rows, ids, geoAdaptive)
	require.Nil(t, ix.root.(*allRule[geoRow]).children[1].(*geoRule[geoRow]).tree.post)
}
