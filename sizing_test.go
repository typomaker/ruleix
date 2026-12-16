package ruleix

import (
	"cmp"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSizingOptions(t *testing.T) {
	s := New[geoRow, int](geoSchema())
	for _, opt := range []BuilderOption{nil, WithSizeHint(-1)} {
		b := s.NewBuilder(opt)
		err := b.Add(geoRow{}, 1)
		require.Error(t, err)
		ix, again := b.Build()
		require.Nil(t, ix)
		require.Same(t, err, again)
	}
	b := s.NewBuilder(WithSizeHint(20), WithSizeHint(100))
	require.Equal(t, 100, cap(b.values))
	require.NoError(t, b.Add(geoRow{}, 1))
	require.NoError(t, b.Add(geoRow{missing: true}, 1))
	require.NoError(t, b.Add(geoRow{}, 2))
	ix, err := b.Build()
	require.NoError(t, err)
	require.Nil(t, ix.root.(*geoRule[geoRow]).input)
	require.Equal(t, 3, s.hints.forecast)
	require.Equal(t, 2, s.hints.uniqueIDs)
	require.Equal(t, uint32(2), s.hints.nodes[0].circles)
	require.Zero(t, s.hints.expected)
	prior := s.hints
	b = s.NewBuilder(WithSizeHint(300))
	require.Equal(t, 200, cap(b.values))
	require.Equal(t, 200, b.ids.circles.expected)
	require.Error(t, b.Add(geoRow{meters: -1}, 3))
	require.Equal(t, prior, s.hints)
	b = s.NewBuilder(WithSizeHint(100), WithSizeHint(0))
	require.Equal(t, 3, cap(b.values))
	_, err = b.Build()
	require.NoError(t, err)
	require.Equal(t, 2, s.hints.forecast)
	require.Equal(t, uint32(1), s.hints.nodes[0].circles)
	require.Equal(t, []int{1, 2}, ix.values)
}

func TestSizingAllNodes(t *testing.T) {
	key := func(v int) (int, bool) { return v, true }
	upper := func(v int) (int, bool) { return v + 10, true }
	op := func(v int) (Operator, bool) { return Operator(v % 5), true }
	schema := All(Include(key), Exclude(upper), GreaterOrEqual(key, cmp.Compare[int]),
		Between(key, upper, cmp.Compare[int]), CompareBy(key, op, cmp.Compare[int]))
	s := New[int, int](schema)
	for _, n := range []int{1000, 10, 10, 2000} {
		prev := s.hints
		b := s.NewBuilder(WithSizeHint(n))
		for i := range n {
			require.NoError(t, b.Add(i, i))
		}
		_, err := b.Build()
		require.NoError(t, err)
		h := s.hints
		require.Equal(t, n, h.entries)
		require.Equal(t, smoothCount(prev.forecast, n), h.forecast)
		require.Equal(t, h.forecast, h.uniqueIDs)
		require.Len(t, h.nodes, 5)
		for j := range 2 {
			require.Equal(t, uint32(h.forecast), h.nodes[j].equalityValues)
		}
		require.Equal(t, h.forecast, h.nodes[2].ordered.uniqueValues)
		for _, v := range h.nodes[3].between {
			require.Equal(t, h.forecast, v.uniqueValues)
		}
		for j, v := range h.nodes[4].compareBy {
			require.Positive(t, v.blocks)
			require.Equal(t, smoothCount(prev.node(4).compareBy[j].uniqueValues, n/5), v.uniqueValues)
		}
	}
	h := s.hints.forRows(500)
	require.Equal(t, 500, h.equalitySize(0))
	require.Equal(t, 100, h.operatorSizes(4)[0].uniqueValues)
	require.Equal(t, 500, h.orderSize(h.nodes[2].ordered, 1).uniqueValues)
}

func TestSizingLimits(t *testing.T) {
	n := smoothCount(1000000, 10)
	require.Equal(t, 800002, n)
	for n > 10 {
		next := smoothCount(n, 10)
		require.Less(t, next, n)
		n = next
	}
	require.Equal(t, 10, n)
	h := buildStatistics{forecast: math.MaxInt, expected: math.MaxInt, nodes: []nodeBuildStatistics{{equalityValues: 5}}}
	require.Equal(t, maxReservation-1, h.estimate(math.MaxInt-1))
	require.Equal(t, 0, h.estimate(0))
	require.Equal(t, 6, h.equalitySize(0))
	s := New[geoRow, int](geoSchema())
	s.hints = buildStatistics{forecast: 1000000, uniqueIDs: 1000000, nodes: []nodeBuildStatistics{{circles: 1000000}}}
	for _, expected := range []int{0, math.MaxInt} {
		b := s.NewBuilder(WithSizeHint(expected))
		for i := range 10 {
			require.NoError(t, b.Add(geoRow{}, i))
		}
		require.Less(t, cap(b.values), 32)
		require.Less(t, cap(b.ids.circles.tree.circles), 32)
		_, err := b.Build()
		require.NoError(t, err)
	}
}

func TestSizingPromotions(t *testing.T) {
	for _, expected := range []int{0, 1, 10000, 160000, 1000000} {
		s := New[int, int](Include(incrementalValue))
		b := s.NewBuilder(WithSizeHint(expected))
		const n = 140000
		for i := range n {
			if err := b.Add(i, i); err != nil {
				t.Fatal(err)
			}
		}
		for i := n - 1; i >= 0; i-- {
			if err := b.Add(i, i); err != nil {
				t.Fatal(err)
			}
		}
		require.NotNil(t, b.table)
		ix, err := b.Build()
		require.NoError(t, err)
		require.Len(t, ix.values, n)
		require.LessOrEqual(t, cap(ix.values), n+n/4)
		dst := make([][]int, 4)
		ix.Search([]int{0, 65536, 100000, n - 1}, dst)
		require.Equal(t, [][]int{{0}, {65536}, {100000}, {n - 1}}, dst)
	}
}

func TestSizingCircleChunks(t *testing.T) {
	rows, ids := geoFixture(50000)
	s := New[geoRow, int](geoSchema())
	for _, size := range []int{0, 10, 50000, 500000} {
		b := s.NewBuilder(WithSizeHint(size))
		for j, row := range rows {
			if err := b.Add(row, ids[j]); err != nil {
				t.Fatal(err)
			}
		}
		ix, err := b.Build()
		require.NoError(t, err)
		tree := &ix.root.(*geoRule[geoRow]).tree
		require.Len(t, tree.circles, len(rows))
		require.Equal(t, len(rows), cap(tree.circles))
		for j := 0; j < len(rows); j += 97 {
			require.True(t, tree.matches(rows[j].p.vector(), uint32(j)))
		}
	}
}

func TestSizingSparsePrefix(t *testing.T) {
	s := New[int, int](Include(incrementalValue))
	b := s.NewBuilder(WithSizeHint(100000))
	for i := range 16000 {
		if err := b.Add(i/4, i/4); err != nil {
			t.Fatal(err)
		}
	}
	require.Nil(t, b.table)
	require.Less(t, cap(b.values), 10000)
	ix, err := b.Build()
	require.NoError(t, err)
	require.Len(t, ix.values, 4000)
	require.Less(t, cap(ix.root.(*eqRule[int, int, int]).values.sets), 10000)
	require.Equal(t, 0, (*buildStatistics)(nil).estimate(1))
	require.Equal(t, 0, (*buildStatistics)(nil).idCapacity())
}

func TestSizingLinkWidths(t *testing.T) {
	a, b := GeoPoint{1, 2}, GeoPoint{2, 3}
	cs := []geoCircle{newGeoCircle(a, 1, 1), newGeoCircle(b, 1, 2), newGeoCircle(b, 1, 1)}
	tree := geoTree{circles: cs, wide: makeWideLinks(cs, 3), heads: []uint32{}}
	require.True(t, tree.matches(a.vector(), 1))
	require.True(t, tree.matches(b.vector(), 1))
	require.False(t, tree.matches(a.vector(), 2))
	require.False(t, tree.matches(a.vector(), 3))
	var scratch levelScratch
	require.Equal(t, []geoCircle{cs[2], cs[0], cs[1]}, scratch.levelCircles(cs, []uint32{2, 0, 1}))
	require.Same(t, &cs[0], &scratch.levelCircles(cs, []uint32{0, 1, 2})[0])
}

func TestSizingMeasuredEqualitySample(t *testing.T) {
	h := buildStatistics{forecast: 100000, nodes: []nodeBuildStatistics{{equalityValues: 100000}}}
	idx := sizedEquality[int](&h, 0)
	buffers := &equalityBuildBuffers{sampleRows: -1}
	const expected = 101000
	const sample = expected / 128
	for j := range sample {
		idx.addWithBuffers(j, uint32(j), buffers)
		if j == 9 {
			require.Less(t, cap(idx.sets), 32)
		}
	}
	require.Equal(t, sample, cap(idx.sets))
	require.Equal(t, -expected, idx.hint)
	idx.addWithBuffers(0, 0, buffers)
	require.Equal(t, sample, cap(idx.sets))
	idx.addWithBuffers(sample, sample, buffers)
	require.Equal(t, expected, cap(idx.sets))
	idx.finishSizing()
	require.Equal(t, sample+1, cap(idx.sets))
	for j := range sample + 1 {
		require.Equal(t, uint32(j), idx.get(j).single)
	}
}

func TestSizingTrimsIncompleteSample(t *testing.T) {
	h := buildStatistics{forecast: 1000000, nodes: []nodeBuildStatistics{{equalityValues: 1000000}}}
	idx := sizedEquality[int](&h, 0)
	buffers := &equalityBuildBuffers{sampleRows: -1}
	for j := range 257 {
		idx.addWithBuffers(j, uint32(j), buffers)
	}
	require.Greater(t, cap(idx.sets), 4096)
	idx.finishSizing()
	require.Equal(t, 257, cap(idx.sets))
	require.Len(t, idx.offsets, 257)
	require.Equal(t, uint32(256), idx.get(256).single)
}
