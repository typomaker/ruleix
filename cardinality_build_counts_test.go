package ruleix

import (
	"cmp"
	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
	"testing"
)

type refreshPostingProbe struct {
	*countingRule
	bits   *roaring.Bitmap
	probes int
}

func (p *refreshPostingProbe) lookupPlanningBitmap(int) (*roaring.Bitmap, bool) {
	p.probes++
	return p.bits, true
}

func TestCardinalityRefreshUsesAcquiredPosting(t *testing.T) {
	first := &refreshPostingProbe{countingRule: &countingRule{}, bits: roaring.BitmapOf(1, 2)}
	second := &refreshPostingProbe{countingRule: &countingRule{}, bits: roaring.BitmapOf(1, 2, 3)}
	root := &allRule[int]{children: []Rule[int]{first, second}}
	root.prepareSearch()
	pool := newLocalBitmapPool(0)
	root.rememberLocalPlan(pool, []rankedBitmap{{card: 100, childIdx: 1}, {card: 100, childIdx: 0}})
	var ranked [2]rankedBitmap
	require.True(t, root.rankChildren(0, pool, ranked[:]))
	require.Equal(t, 2, first.probes)
	require.Equal(t, 2, second.probes)
	require.Equal(t, 0, ranked[0].childIdx)
	require.Same(t, first.bits, ranked[0].bits)
	require.Equal(t, uint64(2), ranked[0].card)
}

func TestCardinalityRefreshAcquiresLocalFacts(t *testing.T) {
	for _, observed := range []bool{false, true} {
		first := &refreshPostingProbe{countingRule: &countingRule{}, bits: roaring.BitmapOf(1)}
		other := &localPlanCacheProbe{countingRule: &countingRule{}}
		root := &allRule[int]{children: []Rule[int]{first, other}}
		root.prepareSearch()
		pool := newLocalBitmapPool(0)
		pool.observeRuntime = observed
		ranked := []rankedBitmap{{bits: first.bits, card: 1, childIdx: 0}, {card: 9, childIdx: 1}}
		require.True(t, root.acquireRefreshedPlan(0, pool, ranked))
		want := 0
		if observed {
			want = 1
		}
		require.Equal(t, want, other.calls)
		require.Equal(t, ^uint64(0), ranked[1].card)
	}
	empty := &cachedEstimateRule{costlyEstimateRule: &costlyEstimateRule{child: &countingRule{}}, bits: roaring.New()}
	root := &allRule[int]{children: []Rule[int]{empty}}
	require.False(t, root.acquireRefreshedPlan(0, newLocalBitmapPool(0), []rankedBitmap{{card: 9}}))
	unknown := &costlyEstimateRule{child: &countingRule{ids: []uint32{1, 2}}}
	root = &allRule[int]{children: []Rule[int]{unknown}}
	ranked := []rankedBitmap{{card: 9}}
	require.True(t, root.acquireRefreshedPlan(0, newLocalBitmapPool(0), ranked))
	require.Equal(t, uint64(2), ranked[0].card)
}

func TestCardinalityMissDoesNotRepeatBitmapCacheLookup(t *testing.T) {
	for _, between := range []bool{false, true} {
		calls := 0
		get := func(v int) (int, bool) { calls++; return v, true }
		var rule Rule[int] = GreaterOrEqual(get, cmp.Compare[int])
		want := 2
		if between {
			rule = Between(get, get, cmp.Compare[int])
			want = 4
		}
		rule = rule.newState(&nodeIDAllocator{}, nil)
		for id := range 32 {
			rule.insert(id, uint32(id))
		}
		rule.(ruleSearchPreparer).prepareSearch()
		root := &allRule[int]{children: []Rule[int]{rule}}
		root.prepareSearch()
		calls = 0
		ranked := []rankedBitmap{{card: ^uint64(0)}}
		pool := newLocalBitmapPool(1)
		if !between {
			pool.local[0].ordered = newValueBitmapCache[int](pool)
		}
		require.True(t, root.rankCostlyChildren(15, pool, ranked))
		require.Equal(t, want, calls)
		require.Equal(t, uint64(16), ranked[0].card)
	}
}
