package ruleix

import (
	"cmp"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestPreparedEqualityColdExtensionsKeepOldViewAndReadiness(t *testing.T) {
	index := newEqualityIndex[int](0)
	index.add(1, 7)
	old := index.readonly()
	index.addBitmap(1, 900000)
	requirePreparedPosting(t, index.get(1).bits)
	index.addSet(1, &equalitySet{bits: roaring.BitmapOf(910000)})
	requirePreparedPosting(t, index.get(1).bits)
	require.True(t, index.payloadsPrepared)
	require.True(t, old.get(1).contains(7))
	require.Equal(t, uint64(1), old.get(1).cardinality())
	require.False(t, old.get(1).contains(900000))
	require.False(t, old.get(1).contains(910000))
}

func TestColdCompareByPreparationSealsWildcardAndPreservesResults(t *testing.T) {
	getter := func(value int) (int, bool) { return value, value != 0 }
	operator := func(int) (Operator, bool) { return OperatorGTE, true }
	rule := CompareBy(getter, operator, cmp.Compare[int]).newState(&nodeIDAllocator{}, nil).(*compareByRule[int, int])
	rule.insert(1, 1)
	rule.insert(2, 2)
	rule.insert(0, 3)
	rule.prepareSearch()
	requirePreparedPosting(t, rule.wildcard)
	rule.insert(0, 4) // Cold build helpers invalidate their own prior marker.
	require.False(t, rule.wildcardPrepared)
	rule.prepareSearch()
	requirePreparedPosting(t, rule.wildcard)
	result := roaring.New()
	rule.search(3, result, newBitmapPool())
	require.Equal(t, []uint32{1, 2, 3, 4}, result.ToArray())
}
