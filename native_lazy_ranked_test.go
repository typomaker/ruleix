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
	root := &allRule[int]{children: []Rule[int]{source, broad, reject}}
	root.prepareSearch()
	root.native = true
	pool := newLocalBitmapPool(0)
	pool.searchFlags = singleQueryFlag
	var ranked [3]rankedBitmap
	require.True(t, root.rankChildren(0, pool, ranked[:]))
	require.True(t, ranked[0].lazy)
	require.Equal(t, 1, ranked[1].childIdx)
	result, ok := appendNativeRanked(root, 0, ranked[:], pool, nil, []int{100, 101, 102, 103, 104, 105, 106, 107, 108, 109}, nil)
	require.True(t, ok)
	require.Equal(t, []int{101}, result)
	require.Equal(t, 2, reject.matchIDCalls)
	require.Equal(t, 1, broad.matchIDCalls)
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
