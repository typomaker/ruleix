package ruleix

import (
	"testing"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestLazyNativeRankingPreservesRejectionOrder(t *testing.T) {
	source := &planningCountingRule{countingRule: &countingRule{ids: []uint32{0, 1}}, bits: roaring.BitmapOf(0, 1)}
	broad := &countingRule{ids: []uint32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}}
	reject := &countingRule{ids: []uint32{1, 2, 3}}
	children := []Rule[int]{source, broad, reject}
	for range 5 {
		children = append(children, broad)
	}
	root := &allRule[int]{children: children}
	root.prepareSearch()
	root.native = true
	pool := newLocalBitmapPool(0)
	pool.searchFlags = singleQueryFlag
	ranked := make([]rankedBitmap, len(children))
	require.True(t, root.rankChildren(0, pool, ranked[:]))
	require.True(t, ranked[0].isDeferred())
	require.Equal(t, 1, ranked[1].childIdx)
	values := []int{100, 101, 102, 103, 104, 105, 106, 107, 108, 109}
	result, ok := appendNativeLazyRanked(root, 0, ranked[:], pool, nil, values, nil)
	require.True(t, ok)
	require.Equal(t, []int{101}, result)
	require.Equal(t, 2, reject.matchIDCalls)
	require.Equal(t, len(children)-2, broad.matchIDCalls)
	require.Equal(t, 2, ranked[1].childIdx)
}

func TestLazyNativeRankingUsesExistingBufferPadding(t *testing.T) {
	type previous struct {
		bits     *roaring.Bitmap
		card     uint64
		childIdx int
		owned    bool
	}
	require.Equal(t, unsafe.Sizeof(previous{}), unsafe.Sizeof(rankedBitmap{}))
	require.Equal(t, unsafe.Offsetof(previous{}.owned), unsafe.Offsetof(rankedBitmap{}.flags))
}

func TestSingleSourceKeepsBroadAndObservedPlansSorted(t *testing.T) {
	root := &allRule[int]{native: true, directIDComplete: true}
	pool := newLocalBitmapPool(0)
	pool.searchFlags = singleQueryFlag
	require.False(t, root.selectSingleSource(pool, []rankedBitmap{{card: 9}}))
	pool.observeRuntime = true
	require.False(t, root.selectSingleSource(pool, []rankedBitmap{{card: 1}}))
	pool.observeRuntime = false
	ranked := []rankedBitmap{{card: 5, childIdx: 0}, {card: 2, childIdx: 1}, {card: 2, childIdx: 2}}
	require.True(t, root.selectSingleSource(pool, ranked))
	require.Equal(t, 1, ranked[0].childIdx)
	selectNextNativeOperand(ranked[1:])
	require.Equal(t, 2, ranked[1].childIdx)
}

func TestLazyPublicMinimumFixture(t *testing.T) {
	for _, reject := range []bool{false, true} {
		index, query := newCountsMinimumIndex(t, reject)
		found := make([][]int, 1)
		require.Equal(t, !reject, index.Search([]countsMinimumFixture{query}, found))
		if reject {
			require.Empty(t, found[0])
		} else {
			require.Equal(t, []int{0}, found[0])
		}
	}
}

func TestLazyNativeRankingHandlesNativeWildcardPostings(t *testing.T) {
	rows, ids := nativeConsumerData("Wildcard", 1)
	index, err := New[nativeConsumerFixture, int](nativeConsumerSchema("Wildcard")).Build(Zip(rows, ids))
	require.NoError(t, err)
	root := &allRule[nativeConsumerFixture]{children: []Rule[nativeConsumerFixture]{index.root, index.root}}
	context := index.batchContext(1)
	defer context.close()
	ranked := []rankedBitmap{
		{bits: roaring.BitmapOf(97, 500, 700), card: 3, childIdx: 0, flags: rankedDeferredFlag},
		{card: ^uint64(0), childIdx: 1},
	}
	result, ok := appendNativeLazyRanked(root, nativeConsumerFixture{a: 500}, ranked, context.pool, nil, index.values, nil)
	require.True(t, ok)
	require.Equal(t, []int{97, 500}, result)
}

func TestLazyNativeRankingRetainsUnsupportedSourceFallback(t *testing.T) {
	root := &allRule[int]{children: []Rule[int]{&countingRule{ids: []uint32{0}}}}
	result, ok := appendNativeLazyRanked(root, 0, []rankedBitmap{{card: 1}}, newLocalBitmapPool(0), nil, []int{0}, nil)
	require.False(t, ok)
	require.Nil(t, result)
}

func TestRankedFlagsKeepBorrowedNativePostingsImmutable(t *testing.T) {
	bits := roaring.BitmapOf(1, 2)
	ranked := []rankedBitmap{{bits: bits, flags: rankedDeferredFlag}}
	require.False(t, ranked[0].isOwned())
	require.True(t, ranked[0].isDeferred())
	root := &allRule[int]{}
	root.releaseRanked(newBitmapPool(), ranked)
	require.Equal(t, []uint32{1, 2}, bits.ToArray())
	ranked[0].flags = rankedOwnedFlag
	require.True(t, ranked[0].isOwned())
	require.False(t, ranked[0].isDeferred())
}
