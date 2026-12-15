package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGeoGroupThresholds(t *testing.T) {
	for _, tc := range []struct {
		rows   int
		k      uint64
		direct bool
	}{{1, 1, true}, {1, 64, true}, {2, 4, true}, {2, 5, false}, {3, 1, false}, {100, 64, false}} {
		require.Equal(t, tc.direct, directGeoGroup(tc.rows, tc.k))
	}
}

// Groups on both sides of the crossover share one request. Several rows
// deliberately miss on the second key, or retain only part of the posting.
func TestGeoGroupDispatch(t *testing.T) {
	for _, k := range []int{1, 4, 5, 8, 64, 65} {
		rows, ids := geoFixture(32 * k)
		for i := range rows {
			rows[i].group = i / k
			rows[i].banned = i % 2
			rows[i].missing = i%11 == 0
			rows[i].meters = float64(i%5) * 100000
		}
		selector := Include(func(v geoRow) (int, bool) { return v.banned, true })
		ix, err := New[geoRow, int](All(geoSchema(), geoGroup(), selector)).Build(Zip(rows, ids))
		require.NoError(t, err)
		root := ix.root.(*allRule[geoRow])
		require.True(t, root.geoDirectGroups)
		for _, w := range []int{5, 15, 16, 100, 129} {
			queries := make([]geoRow, w)
			want := make([][]int, w)
			for i := range queries {
				q := rows[(i*13)%len(rows)]
				q.group = []int{1, 2, 2, 3, 3, 3, 4, 5, 6, 7, 8}[i%11]
				q.missing = i%7 == 6
				q.query = true
				if i%13 == 3 {
					q.banned = 7
				}
				queries[i] = q
				want[i] = []int{-1}
				for j, row := range rows {
					if q.group == row.group && q.banned == row.banned &&
						(row.missing || !q.missing && geoDistance(q.p, row.p) <= row.meters) {
						want[i] = append(want[i], ids[j])
					}
				}
			}
			checkGeoModes(t, ix, queries, want)
		}
	}
}

func checkGeoModes(t *testing.T, ix *Index[geoRow, int], queries []geoRow, want [][]int) {
	t.Helper()
	root := ix.root.(*allRule[geoRow])
	for _, mode := range []string{"direct", "typed", "adaptive"} {
		dst := make([][]int, len(queries))
		matched := false
		for i := range dst {
			dst[i] = []int{-1}
			matched = matched || len(want[i]) > 1
		}
		root.geoDirectGroups = mode != "typed"
		strategy := batchTyped
		if mode == "direct" {
			strategy = batchLocal
		}
		var work batchWork
		require.Equal(t, matched, ix.searchBatch(queries, dst, strategy, &work), mode)
		require.Equal(t, want, dst, mode)
	}
}

func TestGeoDirectMaskSurvivors(t *testing.T) {
	rows, ids := geoFixture(64)
	for i := range rows {
		rows[i].group = 0
		rows[i].banned = i % 2
		rows[i].meters = 2000000
	}
	selector := Include(func(v geoRow) (int, bool) { return v.banned, true })
	extra := Include(func(v geoRow) (bool, bool) { return v.p.Lat > 0, true })
	ix, err := New[geoRow, int](All(geoGroup(), selector, extra, geoSchema())).Build(Zip(rows, ids))
	require.NoError(t, err)
	root := ix.root.(*allRule[geoRow])
	require.True(t, root.geoDirectGroups)
	slots := make([]uint32, 64)
	var want uint64
	for i, v := range rows {
		slots[i] = uint32(i)
		if v.banned == 1 && (v.p.Lat > 0) == (rows[63].p.Lat > 0) {
			want |= 1 << i
		}
	}
	var work batchWork
	require.Equal(t, want, root.directGeoMask(rows[63], slots, 0, &work))
	require.Equal(t, uint64(3), work.maskEvaluations)
	require.NotZero(t, want>>63)
	require.Zero(t, root.directGeoMask(geoRow{banned: 7}, slots, 0, nil))
}

func TestGeoDispatchWildcardGuard(t *testing.T) {
	rows, ids := geoFixture(80)
	optional := Include(func(v geoRow) (int, bool) { return v.group % 2, v.group != 0 })
	for _, schema := range []Rule[geoRow]{All(geoGroup(), optional, geoSchema()), All(geoGroup(), optional)} {
		ix, err := New[geoRow, int](schema).Build(Zip(rows, ids))
		require.NoError(t, err)
		require.False(t, ix.root.(*allRule[geoRow]).geoDirectGroups)
	}
}
