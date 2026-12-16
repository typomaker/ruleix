package ruleix

import (
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPointGroups(t *testing.T) {
	var g pointGroups
	for i := range pointWindow - 1 {
		g.add(i, GeoPoint{Lon: float64(i) / 10}, true)
	}
	g.add(pointWindow-1, GeoPoint{Lat: math.Copysign(0, -1)}, true)
	require.Equal(t, pointWindow-1, g.count)
	require.EqualValues(t, pointWindow, g.next[0])
	require.Zero(t, g.next[pointWindow-1])
	require.True(t, g.hashed)
}

func TestPointWindows(t *testing.T) {
	for _, homes := range []int{128, 512, 4096} {
		rows, ids := postingFixture(homes, .003)
		ix := postingIndex(t, postingSchema(), rows, ids, geoAdaptive)
		g := ix.root.(*allRule[geoRow]).children[1].(*geoRule[geoRow])
		require.NotNil(t, g.tree.post)
		if homes == 4096 {
			require.Same(t, &reuseTreePostings, g.tree.post)
		}
		for _, distinct := range []int{1, 2, 9, pointWindow} {
			q := make([]geoRow, 2*pointWindow+1)
			for i := range q {
				q[i] = rows[i%distinct]
				q[i].group = i % 7
				q[i].banned = i % 3
				q[i].query = true
			}
			if distinct > 1 {
				q[batchWidth].missing = true
				q[pointWindow].p.Lat = math.NaN()
				q[len(q)-1].p = GeoPoint{}
			}
			checkPointRows(t, ix, rows, ids, q)
		}
		empty := make([]geoRow, 100)
		require.False(t, ix.Search(empty, make([][]int, len(empty))))
	}
}

func checkPointRows(t *testing.T, ix *Index[geoRow, int], rows []geoRow, ids []int, q []geoRow) {
	t.Helper()
	want := postingScan(rows, ids, q, 2)
	dst := make([][]int, len(q))
	anyMatch := false
	for i := range dst {
		dst[i] = []int{-1}
		anyMatch = anyMatch || len(want[i]) > 1
	}
	require.Equal(t, anyMatch, ix.Search(q, dst))
	for i := range dst {
		require.True(t, slices.Equal(dst[i], want[i]), "row %d", i)
	}
}

func TestPointDirectoryWithoutInterning(t *testing.T) {
	rows, ids := postingFixture(64, .01)
	// Keep the number of cells small relative to the displaced BVH.
	rows = slices.Repeat(rows, 4)
	ids = slices.Repeat(ids, 4)
	for i := range rows {
		ids[i] = i / 4
		rows[i].group = ids[i] % 7
		rows[i].banned = ids[i] % 3
		rows[i].meters = 10 + float64(i)/100000
	}
	ix := postingIndex(t, postingSchema(), rows, ids, geoAdaptive)
	g := ix.root.(*allRule[geoRow]).children[1].(*geoRule[geoRow])
	require.NotNil(t, g.tree.post)
	require.Zero(t, g.tree.post.features&geoIntern)
	require.NotZero(t, g.tree.post.features&geoExactCells)
	checkPointRows(t, ix, rows, ids, rows[:100])
	require.False(t, fitsSharedShapes(4096, 4096, 512))
	require.True(t, fitsSharedShapes(1024, 4096, 512))
}
