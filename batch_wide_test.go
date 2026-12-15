package ruleix

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWideGroups(t *testing.T) {
	for _, shape := range []string{"E", "G", "B", "EG", "BG", "EBG", "GBEG"} {
		for _, k := range []int{63, 64, 65, 127, 128, 129, 512, 1025, 2048} {
			checkWideGroups(t, shape, k)
		}
	}
}

func checkWideGroups(t *testing.T, shape string, k int) {
	t.Helper()
	n := max(k, 512)
	rows := make([]wideRow, n)
	ids := make([]int, n)
	for i := range rows {
		rows[i] = wideRow{gate: i / k, tag: i % 3, from: i % 20, until: 20 + i%16, point: GeoPoint{Lat: float64(i % 2)},
			noTag: i%7 == 0, noFrom: i%11 == 0, noUntil: i%13 == 0, noPoint: i%17 == 0}
		ids[i] = n - i
	}
	// A second point for an existing ID must not duplicate the output.
	ix, err := New[wideRow, int](wideSchema(shape)).Build(Zip(append(rows, rows[2]), append(ids, ids[1])))
	require.NoError(t, err)
	root := ix.root.(*allRule[wideRow])
	require.True(t, root.narrowMaskPrepared)
	q := []wideRow{
		{from: 15, until: 23}, {from: 15, until: 23}, {from: 15, until: 23, point: GeoPoint{Lat: 1}},
		{noFrom: true, noUntil: true, noPoint: true, noTag: true},
		{tag: -1, from: 1, until: 34, point: GeoPoint{Lat: math.NaN()}},
		{tag: 1, from: 23, until: 19}, {from: 0, until: 99}, {from: 15, until: 23},
	}
	want := make([][]int, len(q))
	indices := make([]int, len(q))
	for i := range q {
		indices[i] = i
		want[i] = []int{-1}
	}
	yes := ix.searchBatch(q, want, batchLocal, nil)
	src := root.children[0].(batchPostingSource[wideRow]).candidateMaskPosting(q[0])
	require.Equal(t, uint64(k), src.cardinality())
	for _, wide := range []bool{false, true} {
		local := ix.batchContext(len(q))
		found := make([][]int, len(q))
		for i := range q {
			found[i] = []int{-1}
		}
		var work batchWork
		matched := ix.searchWideGroup(root, &local, q, found, indices, src, 0, wide, &work)
		local.close()
		require.Equal(t, yes, matched)
		require.Equal(t, want, found, "shape=%s k=%d wide=%t", shape, k, wide)
		require.Equal(t, uint64(1), work.groups)
		require.Zero(t, work.fallbackOffers)
	}
}

func TestWideMixedPostings(t *testing.T) {
	for _, shape := range []string{"G", "BG", "B", "EG"} {
		var rows []wideRow
		var ids []int
		for group, k := range []int{65, 1, 64, 2048, 2049, 128} {
			for i := range k {
				rows = append(rows, wideRow{gate: group, from: i % 16, until: 100 + i%16, tag: 1})
				ids = append(ids, len(ids))
			}
		}
		ix, err := New[wideRow, int](wideSchema(shape)).Build(Zip(rows, ids))
		require.NoError(t, err)
		for _, start := range []int{0, 1, 4, 6} {
			q := make([]wideRow, 265)
			for i := range q {
				q[i] = wideRow{gate: (i + start) % 7, tag: 1, from: 8, until: 105}
			}
			want := make([][]int, len(q))
			require.True(t, ix.searchBatch(q, want, batchLocal, nil))
			dst := make([][]int, len(q))
			require.True(t, ix.Search(q, dst))
			for i := range dst {
				require.True(t, slices.Equal(want[i], dst[i]), "shape=%s row=%d", shape, i)
			}
		}
	}
}

func TestWideAdmission(t *testing.T) {
	for _, tc := range []struct {
		shape    string
		width, k int
		enabled  bool
	}{
		{"G", 4, 65, false}, {"G", 5, 65, true}, {"EG", 15, 128, true}, {"B", 16, 65, true},
		{"E", 100, 65, false}, {"G", 100, 2048, true}, {"BG", 100, 2048, true},
	} {
		ix, groups := wideFixture(t, tc.shape, tc.k, 10, 11)
		c := wideCell{tc.shape, tc.k, tc.width, tc.width, 10, 2}
		q := c.queries(groups, 11)
		var work batchWork
		require.True(t, ix.searchBatch(q, make([][]int, len(q)), batchTyped, &work))
		require.Equal(t, tc.enabled, work.groups != 0, "%+v", tc)
	}
}

func TestWideEmptyAndChangingPrefix(t *testing.T) {
	ix, _ := wideFixture(t, "EG", 129, 50, 11)
	q := make([]wideRow, 18)
	found := make([][]int, len(q))
	for i := range q {
		q[i] = wideRow{tag: 1, point: GeoPoint{Lat: 70}}
		found[i] = []int{-1}
	}
	require.False(t, ix.Search(q, found))
	for i := range found {
		require.Equal(t, []int{-1}, found[i])
	}
	for i := 1; i < len(q); i++ {
		q[i].point = GeoPoint{Lat: 48, Lon: 10}
		if i%3 == 0 {
			q[i].tag = 99
		}
		if i%5 == 0 {
			q[i].tag = 0
		}
	}
	want := make([][]int, len(q))
	require.True(t, ix.searchBatch(q, want, batchLocal, nil))
	require.True(t, ix.Search(q, found))
	for i := range found {
		require.Equal(t, append([]int{-1}, want[i]...), found[i])
	}
}

func TestWideDisjointPrefix(t *testing.T) {
	ix, _ := wideFixture(t, "EG", 1024, 0, 11)
	q := make([]wideRow, 18)
	found := make([][]int, len(q))
	want := make([][]int, len(q))
	for i := range q {
		q[i] = wideRow{tag: 1, point: GeoPoint{Lat: 48 + float64(i)*1e-6, Lon: 10}}
		if i%4 == 2 {
			q[i].tag = 0
		}
	}
	require.True(t, ix.searchBatch(q, want, batchLocal, nil))
	require.True(t, ix.Search(q, found))
	require.Equal(t, want, found)
}

func TestWidePreparedOnce(t *testing.T) {
	var read [4]int
	schema := All(
		Include(func(v wideRow) (int, bool) { return v.gate, true }),
		Include(func(v wideRow) (int, bool) { read[0]++; return v.tag, !v.noTag }),
		Between(func(v wideRow) (int, bool) { read[1]++; return v.from, true },
			func(v wideRow) (int, bool) { read[2]++; return v.until, true }, cmp.Compare[int]),
		WithinRadiusBy(func(v wideRow) (GeoPoint, bool) { read[3]++; return v.point, true },
			func(wideRow) (float64, bool) { return 500, true }))
	rows := make([]wideRow, 2048)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = wideRow{gate: i / 1024, from: i % 16, until: 40 + i%16}
		ids[i] = i
	}
	// A wildcard keeps the secondary key out of the anchor-selection pass.
	rows[0].noTag = true
	ix, err := New[wideRow, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	q := make([]wideRow, 100)
	for i := range q {
		q[i] = wideRow{from: 20, until: 20}
	}
	read = [4]int{}
	require.True(t, ix.Search(q, make([][]int, len(q))))
	require.Equal(t, [4]int{100, 100, 100, 100}, read)
}

func TestWideShortTailKeepsNarrowGroup(t *testing.T) {
	ix, _ := wideFixture(t, "G", 64, 100, 11)
	q := make([]wideRow, batchWidth+1)
	for i := range q {
		q[i].point = GeoPoint{Lat: 48, Lon: 10}
	}
	var work batchWork
	require.True(t, ix.searchBatch(q, make([][]int, len(q)), batchTyped, &work))
	require.Equal(t, uint64(2), work.groups)
	require.Zero(t, work.fallbackOffers)
}

func TestWideBoundsSingleton(t *testing.T) {
	ix, groups := wideFixture(t, "B", 96, 50, 7919)
	c := wideCell{"B", 96, 16, 1, 50, 0}
	q := c.queries(groups, 7919)
	dst := make([][]int, len(q))
	want := make([][]int, len(q))
	var work batchWork
	require.True(t, ix.searchBatch(q, want, batchLocal, nil))
	require.True(t, ix.searchBatch(q, dst, batchTyped, &work))
	require.Equal(t, uint64(16), work.groups)
	require.Equal(t, want, dst)
}

func TestWideDenseBounds(t *testing.T) {
	var ids [64]uint32
	var keys [64]uint8
	var pairs [64]uint16
	for i := range ids {
		ids[i] = uint32(i)
		keys[i] = uint8(i)
		a := []uint16{0, 1, 2, 63, 127, 128, 254, 255}[i%8]
		b := []uint16{0, 1, 2, 63, 127, 128, 254, 255}[i/8]
		pairs[i] = a | b<<8
	}
	check := wideCheck{bounds: &betweenSmallBounds{keys: keys[:], values: pairs[:]}}
	for upper := range uint32(256) {
		for lower := uint32(1); lower <= 256; lower++ {
			check.key = upper<<16 | lower
			var want uint64
			for i, pair := range pairs {
				a, b := uint32(uint8(pair)), uint32(pair>>8)
				if a != 0 && a <= upper && b >= lower {
					want |= 1 << i
				}
			}
			for _, mask := range []uint64{1, 1<<63 - 1, ^uint64(0), 0x8000000000000001} {
				if got := check.filterBounds(ids[:], mask); got != want&mask {
					t.Fatalf("upper=%d lower=%d mask=%x got=%x want=%x", upper, lower, mask, got, want&mask)
				}
			}
		}
	}
}
