package ruleix

import (
	"cmp"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func geoGroup() Rule[geoRow] {
	return Include(func(v geoRow) (int, bool) { return v.group, true })
}

func TestGeoCandidateRoutes(t *testing.T) {
	for _, n := range []int{1, 2, 8, 16, 32, 64, 65, 256, 513, 2048, 2049} {
		rows, ids := geoFixture(n)
		for i := range rows {
			rows[i].group = 1
			rows[i].meters = 0
			rows[i].missing = i%7 == 3
		}
		// Give the last ID a second circle across the date line.
		rows = append(rows, geoRow{p: GeoPoint{0, 179.999}, meters: 300, group: 1})
		ids = append(ids, n-1)
		ix, err := New[geoRow, int](All(geoGroup(), geoSchema())).Build(Zip(rows, ids))
		require.NoError(t, err)
		root := ix.root.(*allRule[geoRow])
		require.True(t, root.narrowMaskPrepared)
		require.Equal(t, n <= 64, root.shortBatchAnchor != 0)
		for _, w := range []int{1, 5, 15, 16, 100, 129} {
			queries := make([]geoRow, w)
			dst, want := make([][]int, w), make([][]int, w)
			for i := range queries {
				q := rows[i%n]
				switch i % 5 {
				case 0:
					q.p = GeoPoint{0, -179.999}
					q.missing = false
				case 1:
					q.missing = true
				case 2:
					q.p.Lat = math.NaN()
				case 3:
					q.group = 99
				}
				q.query = true
				queries[i] = q
				dst[i], want[i] = []int{-1}, []int{-1}
				for j, row := range rows[:n] {
					duplicate := j == n-1 && geoDistance(rows[n].p, q.p) <= rows[n].meters
					hit := row.missing || (!q.missing && q.p.valid() && (q.p == row.p || duplicate))
					if q.group == 1 && hit {
						want[i] = append(want[i], j)
					}
				}
			}
			var work batchWork
			require.True(t, ix.searchBatch(queries, dst, batchTyped, &work))
			require.Equal(t, want, dst, "n=%d w=%d", n, w)
			require.Equal(t, w >= 5 && n <= wideLimit, work.groups > 0, "n=%d w=%d", n, w)
		}
	}
}

func TestGeoMixedDirect(t *testing.T) {
	rows, ids := geoFixture(128)
	for i := range rows {
		rows[i].meters = 1000000
		rows[i].group = i % 4
		rows[i].banned = i % 3
	}
	broad := Include(func(v geoRow) (int, bool) { return v.banned, true })
	by := CompareBy(func(v geoRow) (float64, bool) { return v.p.Lat, true },
		func(geoRow) (Operator, bool) { return OperatorGTE, true }, cmp.Compare[float64])
	schema := All(broad, geoGroup(), geoSchema(), by)
	ix, err := New[geoRow, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	require.Equal(t, uint16(batchCandidateLimit), ix.root.(*allRule[geoRow]).geoLimit)
	results := make([][]int, len(rows))
	require.True(t, ix.Search(rows, results))
	for i, q := range rows {
		var want []int
		for j, row := range rows {
			if row.banned == q.banned && row.group == q.group && row.p.Lat <= q.p.Lat && geoDistance(row.p, q.p) <= row.meters {
				want = append(want, j)
			}
		}
		require.Equal(t, want, results[i])
	}
}

func TestGeoMaskSurvivors(t *testing.T) {
	rows, ids := geoFixture(64)
	rows[63].missing = true
	ix, err := New[geoRow, int](geoSchema()).Build(Zip(rows, ids))
	require.NoError(t, err)
	r := ix.root.(*geoRule[geoRow])
	slots := make([]uint32, 64)
	for i := range slots {
		slots[i] = uint32(i)
	}
	const high = uint64(1) << 63
	var state localAllIntersection
	require.Zero(t, r.applyCandidateMask(rows[0], slots, 0))
	require.Equal(t, high|1, r.applyPackedEqualityMask(rows[0], slots, high|1, 0, &state))
	require.Equal(t, high, r.applyCachedBetweenMask(rows[63], slots, high|1, 0, &state))
	masks := []uint64{high, 1, 0}
	indices := []int{63, 0, 1}
	var work batchWork
	r.applyRowBatchMasks(rows, indices, slots, masks, &work)
	r.applyUnionBatchMasks(rows, indices, slots, masks, high|1, &work)
	require.Equal(t, []uint64{high, 1, 0}, masks)
	require.Equal(t, uint64(4), work.candidateChecks)
	require.Equal(t, uint64(4), work.maskEvaluations)
}

func TestGeoCandidatePointReadOnce(t *testing.T) {
	rows, ids := geoFixture(64)
	for i := range rows {
		rows[i].group = 1
		rows[i].meters = 2000000
	}
	calls := 0
	geo := WithinRadiusBy(func(v geoRow) (GeoPoint, bool) {
		calls++
		return v.p, true
	}, func(v geoRow) (float64, bool) { return v.meters, true })
	ix, err := New[geoRow, int](All(geoGroup(), geo)).Build(Zip(rows, ids))
	require.NoError(t, err)
	for _, width := range []int{1, 5, 64} {
		calls = 0
		dst := make([][]int, width)
		require.True(t, ix.Search(rows[:width], dst))
		require.Equal(t, width, calls)
		for _, result := range dst {
			require.Equal(t, ids, result)
		}
	}
}

func TestGeoMultiplePredicates(t *testing.T) {
	rows, ids := geoFixture(80)
	for i := range rows {
		rows[i].group = i % 2
		rows[i].meters = 1000000
		rows[i].banned = i % 5
	}
	other := WithinRadiusBy(func(v geoRow) (GeoPoint, bool) { return GeoPoint{Lat: float64(v.banned)}, true },
		func(geoRow) (float64, bool) { return 0, true })
	optional := Include(func(v geoRow) (int, bool) { return v.banned, v.banned != 0 })
	ix, err := New[geoRow, int](All(geoGroup(), optional, other, geoSchema())).Build(Zip(rows, ids))
	require.NoError(t, err)
	for _, w := range []int{1, 100} {
		dst := make([][]int, w)
		queries := make([]geoRow, w)
		for i := range queries {
			queries[i] = rows[(i+2)%len(rows)]
		}
		require.True(t, ix.Search(queries, dst))
		for i, q := range queries {
			var want []int
			for j, row := range rows {
				if q.banned == row.banned && q.group == row.group && geoDistance(q.p, row.p) <= row.meters {
					want = append(want, j)
				}
			}
			require.Equal(t, want, dst[i])
		}
	}
}
