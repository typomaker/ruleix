package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

type coldSourceFilterRule struct {
	*countingRule
	bits    *roaring.Bitmap
	filters int
}

func (r *coldSourceFilterRule) filterCandidates(_ int, candidates *roaring.Bitmap, _ *bitmapPool) {
	r.filters++
	candidates.And(r.bits)
}

func TestColdAllSourceUsesReadyPostingWithoutMaterializingEstimatedOperand(t *testing.T) {
	ids, values := make([]uint32, 100), make([]int, 100)
	for n := range ids {
		ids[n], values[n] = uint32(n), 1000+n
	}
	narrow := &coldSourceFilterRule{countingRule: &countingRule{ids: ids[:90]}, bits: roaring.New()}
	narrow.bits.AddRange(0, 90)
	broad := roaring.New()
	broad.AddRange(0, 100)
	ready := &planningCountingRule{countingRule: &countingRule{ids: ids}, bits: broad}
	root := &allRule[int]{children: []Rule[int]{narrow, ready}}
	root.prepareSearch()
	pool := newLocalBitmapPool(1)
	pool.singleQuery = true
	found := []int{-1}
	storage := versionedVectorFrom(values).searchValues()
	searchAllMatches(root, &storage, pool, nil, 0, &found, nil)
	require.Equal(t, append([]int{-1}, values[:90]...), found)
	require.Zero(t, narrow.searchCalls)
	require.Equal(t, 1, narrow.filters)
	require.Zero(t, ready.searchCalls)
	pool.resetLocal()
	require.False(t, pool.singleQuery)
	require.Equal(t, uint64(90), narrow.bits.GetCardinality())
	require.Equal(t, uint64(100), broad.GetCardinality())
}
