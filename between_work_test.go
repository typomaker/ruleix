package ruleix

import (
	"cmp"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestBetweenDoesNotReadLocalKeysForUncachedSearch(t *testing.T) {
	fromCalls, untilCalls := 0, 0
	schema := Between(func(v [2]int) (int, bool) { fromCalls++; return v[0], true },
		func(v [2]int) (int, bool) { untilCalls++; return v[1], true }, cmp.Compare[int])
	rows := make([][2]int, 64)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i], ids[i] = [2]int{i, i + 100}, i
	}
	index, err := New[[2]int, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	r := index.root.(*betweenRule[[2]int, int])
	fromCalls, untilCalls = 0, 0
	dst := roaring.New()
	r.search([2]int{50, 150}, dst, newBitmapPool())
	require.Equal(t, []uint32{50}, dst.ToArray())
	// Ranking and emission reuse each captured bound, without a Local cache key.
	require.Equal(t, 1, fromCalls)
	require.Equal(t, 1, untilCalls)
}

func TestBetweenReusesLoadedCacheAndObservesOneHit(t *testing.T) {
	schema := Between(func(v [2]int) (int, bool) { return v[0], true },
		func(v [2]int) (int, bool) { return v[1], true }, cmp.Compare[int])
	index, err := New[[2]int, int](schema).Build(Zip([][2]int{{10, 20}, {15, 25}}, []int{1, 2}))
	require.NoError(t, err)
	r := index.root.(*betweenRule[[2]int, int])
	pool := newLocalBitmapPool(int(r.nodeID) + 1)
	cache := newBetweenCache[int](pool)
	cache.count = 1
	cache.entries[0] = betweenCacheEntry[int]{initialized: true, hasFrom: true, hasUntil: true,
		from: 15, until: 20, bits: roaring.BitmapOf(0, 1)}
	var metrics inspectorRuntime
	cache.observers = &cacheObservers{}
	cache.observers.push(inspectorRuntimeObserver{shared: &metrics})
	pool.local[int(r.nodeID)].between = cache
	dst := roaring.New()
	r.search([2]int{15, 20}, dst, pool)
	require.Equal(t, []uint32{0, 1}, dst.ToArray())
	require.Equal(t, uint64(1), metrics.cacheHits.Load())
	require.Zero(t, metrics.cacheMisses.Load())
	require.Zero(t, metrics.cacheAdmissions.Load())
}

func TestBetweenPublicSearchCapturesCacheMissBounds(t *testing.T) {
	fromCalls, untilCalls := 0, 0
	schema := Between(
		func(v [2]int) (int, bool) { fromCalls++; return v[0], true },
		func(v [2]int) (int, bool) { untilCalls++; return v[1], true }, cmp.Compare[int])
	rows := make([][2]int, 64)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = [2]int{i, i + 100}
		ids[i] = i
	}
	index, err := New[[2]int, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	fromCalls, untilCalls = 0, 0
	found := make([][]int, 1)
	index.Search([][2]int{{50, 150}}, found)
	require.Equal(t, [][]int{{50}}, found)
	require.Equal(t, 1, fromCalls)
	require.Equal(t, 1, untilCalls)
}
