package ruleix

import (
	"cmp"
	"fmt"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

type auditBoundaryCostlyRule struct{ *costlyEstimateRule }

func (r *auditBoundaryCostlyRule) isBoundaryCardinalityZero(int) bool {
	return len(r.child.ids) == 0
}

type auditBoundaryCachedRule struct{ *cachedEstimateRule }

func (*auditBoundaryCachedRule) isBoundaryCardinalityZero(int) bool { return false }

func TestOrderedBoundaryEmptyProofMatchesCount(t *testing.T) {
	for _, direction := range []direction{lessThan, greaterThan} {
		for _, inclusive := range []bool{false, true} {
			for _, wildcard := range []bool{false, true} {
				for _, empty := range []bool{false, true} {
					name := fmt.Sprintf("direction=%d/inclusive=%t/wildcard=%t/empty=%t", direction, inclusive, wildcard, empty)
					t.Run(name, func(t *testing.T) {
						checkOrderedBoundaryEmptyProof(t, direction, inclusive, wildcard, empty)
					})
				}
			}
		}
	}
}

func checkOrderedBoundaryEmptyProof(t *testing.T, direction direction, inclusive, wildcard, empty bool) {
	t.Helper()
	schema := newOrderedRule(func(v int) (int, bool) { return v, v >= 0 }, cmp.Compare[int], direction, inclusive)
	r := schema.newStateWithID(0, orderedBuildStatistics{})
	r.build.repeatedID = new(bool)
	if !empty {
		for id := range 128 {
			r.insert(id*2, uint32(id))
		}
	}
	if wildcard {
		r.insert(-1, 128)
	}
	r.prepareSearch()
	for _, query := range []int{-1, 0, 1, 63, 64, 254, 255, 512} {
		require.Equal(t, r.estimateCardinality(query) == 0, r.isCardinalityZero(query), "query %d", query)
	}
}

func TestSingletonTailKeepsEmptyProofsAndFallback(t *testing.T) {
	for _, cached := range []bool{false, true} {
		t.Run(fmt.Sprintf("cached-source=%t", cached), func(t *testing.T) {
			firstProbe := &costlyEstimateRule{child: &countingRule{ids: []uint32{1}}}
			var first Rule[int] = firstProbe
			if cached {
				first = &cachedEstimateRule{costlyEstimateRule: firstProbe, bits: roaring.BitmapOf(1)}
			}
			later := &auditBoundaryCostlyRule{costlyEstimateRule: &costlyEstimateRule{child: &countingRule{}}}
			r := &allRule[int]{children: []Rule[int]{first, later}}
			r.prepareSearch()
			var ranked [2]rankedBitmap
			require.False(t, r.rankChildren(0, newLocalBitmapPool(0), ranked[:]))
			require.Zero(t, firstProbe.child.searchCalls)
			require.Zero(t, later.estimateCalls)
		})
	}
	// An exact cached Between-style intersection may be empty even when both
	// independent boundary ranges are nonempty. Preserve that stronger proof.
	for _, bits := range []*roaring.Bitmap{roaring.New(), roaring.BitmapOf(1)} {
		tail := &auditBoundaryCachedRule{cachedEstimateRule: &cachedEstimateRule{
			costlyEstimateRule: &costlyEstimateRule{child: &countingRule{ids: []uint32{1}}}, bits: bits,
		}}
		r := &allRule[int]{children: []Rule[int]{tail}}
		r.prepareSearch()
		ranked := []rankedBitmap{{card: ^uint64(0)}}
		complete, empty := r.checkSingletonTail(0, newLocalBitmapPool(0), ranked)
		require.True(t, complete)
		require.Equal(t, bits.IsEmpty(), empty)
		require.Same(t, bits, ranked[0].bits)
	}
	unsupported := &costlyEstimateRule{child: &countingRule{ids: []uint32{1}}}
	r := &allRule[int]{children: []Rule[int]{unsupported}}
	complete, empty := r.checkSingletonTail(0, newBitmapPool(), []rankedBitmap{{card: ^uint64(0)}})
	require.False(t, complete)
	require.False(t, empty)
	complete, empty = r.checkSingletonTail(0, newBitmapPool(), []rankedBitmap{{card: 9}})
	require.True(t, complete)
	require.False(t, empty)
}

func TestBetweenBoundaryEmptyProof(t *testing.T) {
	get := func(v [2]int) (int, bool) { return v[0], true }
	until := func(v [2]int) (int, bool) { return v[1], true }
	index, err := New[[2]int, int](Between(get, until, cmp.Compare[int])).Build(Zip(
		[][2]int{{10, 20}, {15, 25}}, []int{1, 2}))
	require.NoError(t, err)
	r := unwrapExecutionRule(index.root).(*betweenRule[[2]int, int])
	for _, query := range [][2]int{{0, 5}, {30, 35}, {15, 20}} {
		require.Equal(t, r.estimateCardinality(query) == 0, r.isBoundaryCardinalityZero(query))
	}
}

type auditLocalCacheProbe struct {
	*costlyEstimateRule
	lookups, cachedEstimates int
}

func (r *auditLocalCacheProbe) lookupCachedBitmap(int, *bitmapPool) (*roaring.Bitmap, bool) {
	r.lookups++
	return nil, false
}
func (r *auditLocalCacheProbe) estimateCachedCardinality(int, *bitmapPool) (uint64, bool) {
	r.cachedEstimates++
	return 2, true
}

func TestPlanningSkipsLocalCacheOperationsOnlyWithoutLocal(t *testing.T) {
	for _, local := range []bool{false, true} {
		t.Run(fmt.Sprint(local), func(t *testing.T) {
			probe := &auditLocalCacheProbe{costlyEstimateRule: &costlyEstimateRule{
				child: &countingRule{ids: []uint32{0, 1, 2, 3, 4, 5, 6, 7, 8}},
			}}
			r := &allRule[int]{children: []Rule[int]{probe}}
			r.prepareSearch()
			pool := newBitmapPool()
			if local {
				pool = newLocalBitmapPool(0)
			}
			var ranked [1]rankedBitmap
			require.True(t, r.rankChildren(0, pool, ranked[:]))
			if local {
				require.Equal(t, 1, probe.lookups)
				require.Equal(t, 1, probe.cachedEstimates)
				require.Zero(t, probe.estimateCalls)
				require.Equal(t, uint64(2), ranked[0].card)
			} else {
				require.Zero(t, probe.lookups)
				require.Zero(t, probe.cachedEstimates)
				require.Equal(t, 1, probe.estimateCalls)
				require.Equal(t, uint64(9), ranked[0].card)
			}
		})
	}
}
