package ruleix

import (
	"cmp"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestLocalAllResultCacheMatchesExactQueryBeforeChildLookup(t *testing.T) {
	type constraint struct{ left, right int }
	var leftCalls, rightCalls int
	schema := All(
		Include(func(value constraint) (int, bool) {
			leftCalls++
			return value.left, true
		}),
		Include(func(value constraint) (int, bool) {
			rightCalls++
			return value.right, true
		}),
	)
	constraints := make([]constraint, 10_000)
	ids := make([]int, len(constraints))
	for id := range constraints {
		constraints[id] = constraint{left: 2, right: 2}
		if id < 5_000 {
			constraints[id].left = 1
		}
		if id >= 4_955 {
			constraints[id].right = 1
		}
		ids[id] = id
	}
	index, err := New[constraint, int](schema).Build(Zip(constraints, ids))
	require.NoError(t, err)
	local := index.batchContext(0)
	t.Cleanup(local.close)
	query := constraint{left: 1, right: 1}
	var matches []int
	for range 3 {
		matches = matches[:0]
		local.index.search(query, &matches, local.pool)
	}
	require.Len(t, matches, 45)

	leftCalls, rightCalls = 0, 0
	matches = matches[:0]
	local.index.search(query, &matches, local.pool)

	require.Len(t, matches, 45)
	require.Equal(t, 1, leftCalls)
	require.Equal(t, 1, rightCalls)

	changed := constraint{left: 1, right: 2}
	var want []int
	matches = matches[:0]
	wantRows := [][]int{want}
	index.Search([]constraint{changed}, wantRows)
	want = wantRows[0]
	local.index.search(changed, &matches, local.pool)
	require.Equal(t, want, matches)
}

func TestLocalQueryKeysUseOperationEquality(t *testing.T) {
	type query struct {
		equality int
		ordered  int
		from     int
		until    int
		value    int
		operator Operator
	}
	base := query{equality: 1, ordered: 2, from: 3, until: 4, value: 5, operator: OperatorGT}
	providers := []localQueryKeyProvider[query]{
		&eqRule[query, int, int]{get: func(value query) (int, bool) { return value.equality, true }},
		&orderedRule[query, int]{
			get: func(value query) (int, bool) { return value.ordered, true }, compare: cmp.Compare[int],
		},
		&betweenRule[query, int]{
			from: &orderedRule[query, int]{
				get: func(value query) (int, bool) { return value.from, true }, compare: cmp.Compare[int],
			},
			until: &orderedRule[query, int]{get: func(value query) (int, bool) { return value.until, true }},
		},
		&compareByRule[query, int]{
			value:    func(value query) (int, bool) { return value.value, true },
			operator: func(value query) (Operator, bool) { return value.operator, true },
			compare:  cmp.Compare[int],
		},
	}
	for _, provider := range providers {
		key, retained := provider.localQueryKey(base)
		require.Positive(t, retained)
		require.True(t, provider.localQueryKeyMatches(base, key))
	}

	compareKey, _ := providers[3].localQueryKey(base)
	base.operator = OperatorLTE
	require.True(t, providers[3].localQueryKeyMatches(base, compareKey), "query-side CompareBy operator is ignored")
}

func TestLocalAllResultCacheValidatesOrdinaryPreparedKeys(t *testing.T) {
	provider := &eqRule[int, int, int]{get: func(value int) (int, bool) { return value, true }}
	rule := &allRule[int]{children: []Rule[int]{provider}}
	pool := newLocalBitmapPool(1)
	plan := &localAllPlan{results: make([]localAllResult, 1)}
	pool.allPlans = map[any]*localAllPlan{rule: plan}

	require.Nil(t, rule.loadLocalQueryResult(pool, 7), "an unprepared execution cannot own a cached result")
	rule.execution = []allChildExecution[int]{{queryKey: provider}}
	plan.results[0] = localAllResult{bits: roaring.BitmapOf(1), epoch: pool.cacheEpoch}
	require.Nil(t, rule.loadLocalQueryResult(pool, 7), "a key-count mismatch cannot hit")

	wrong, _ := provider.localQueryKey(8)
	plan.results[0].keys = []any{wrong}
	require.Nil(t, rule.loadLocalQueryResult(pool, 7), "a different query cannot hit")
	rule.execution[0].queryKey = nil
	require.Nil(t, rule.loadLocalQueryResult(pool, 7), "a missing provider cannot validate a hit")

	rule.execution[0].queryKey = provider
	key, _ := provider.localQueryKey(7)
	plan.results[0].keys[0] = key
	require.Same(t, &plan.results[0], rule.loadLocalQueryResult(pool, 7))
}

func TestLocalAllResultCacheValidatesGroupedKeys(t *testing.T) {
	provider := &eqRule[int, int, int]{get: func(value int) (int, bool) { return value, true }}
	rule := &allRule[int]{queryKeyProviders: []localQueryKeyProvider[int]{provider}}
	plan := &localAllPlan{results: make([]localAllResult, 4)}
	plan.results[0] = localAllResult{epoch: 2}
	plan.results[1] = localAllResult{bits: roaring.BitmapOf(1), epoch: 1}
	plan.results[2] = localAllResult{bits: roaring.BitmapOf(2), epoch: 2}
	key, _ := provider.localQueryKey(7)
	plan.results[3] = localAllResult{bits: roaring.BitmapOf(3), epoch: 2, keys: []any{key}}

	require.Same(t, &plan.results[3], rule.loadGroupedLocalQueryResult(plan, 2, 7))
	rule.queryKeyProviders[0] = nil
	require.Nil(t, rule.loadGroupedLocalQueryResult(plan, 2, 7), "a missing grouped provider cannot validate a hit")
	rule.queryKeyProviders[0] = provider
	wrong, _ := provider.localQueryKey(8)
	plan.results[3].keys[0] = wrong
	require.Nil(t, rule.loadGroupedLocalQueryResult(plan, 2, 7), "a different grouped query cannot hit")
}

func TestLocalAllResultCacheRetainsWideCompactResults(t *testing.T) {
	pool := newLocalBitmapPool(1)
	pool.observeRuntime = false
	rule := &allRule[int]{}
	plan := &localAllPlan{order: []int{0}}
	pool.allPlans = map[any]*localAllPlan{rule: plan}
	ranked := []rankedBitmap{{bits: roaring.BitmapOf(1), childIdx: 0}}

	large := roaring.New()
	for id := uint32(0); large.GetSizeInBytes() <= maxPooledBitmapBytes; id++ {
		large.Add(id << 16)
	}
	rule.storeLocalResult(pool, ranked, large, 0)
	require.NotNil(t, plan.results[0].bits)
	require.Equal(t, large.GetCardinality(), uint64(len(plan.results[0].ids)))
	require.Equal(t, uint32(0), plan.results[0].ids[0])
	plan.resetResults(pool)
	require.Nil(t, plan.results)
}

func TestLocalAllResultCacheKeepsEveryResultOnCompactPath(t *testing.T) {
	pool := newLocalBitmapPool(1)
	rule := &allRule[int]{}
	plan := &localAllPlan{order: []int{0}}
	pool.allPlans = map[any]*localAllPlan{rule: plan}
	ranked := []rankedBitmap{{bits: roaring.BitmapOf(1), childIdx: 0}}
	wide := roaring.New()
	wide.AddRange(0, 4<<10)

	rule.storeLocalResult(pool, ranked, wide, 0)

	require.NotNil(t, plan.results[0].bits)
	require.Len(t, plan.results[0].ids, 4<<10)
}

func TestLocalAllPlanRetainsWideSchema(t *testing.T) {
	pool := newLocalBitmapPool(0)
	children := make([]Rule[int], 10_000)
	ranked := make([]rankedBitmap, len(children))
	for i := range ranked {
		ranked[i] = rankedBitmap{childIdx: i, card: 1}
	}
	rule := &allRule[int]{children: children}
	rule.rememberLocalPlan(pool, ranked)
	require.NotNil(t, pool.allPlans[rule])
	require.Len(t, pool.allPlans[rule].order, len(children))
}

func TestLocalRejectsInvalidCachedPlan(t *testing.T) {
	pool := newLocalBitmapPool(0)
	rule := &allRule[int]{children: []Rule[int]{&countingRule{}, &countingRule{}}}
	rule.rememberLocalPlan(pool, []rankedBitmap{{childIdx: 0, card: 1}, {childIdx: 0, card: 1}})
	require.False(t, pool.allPlans[rule].valid)
	ranked := make([]rankedBitmap, 2)
	_, reused := rule.reuseLocalPlan(0, pool, ranked)
	require.False(t, reused)
}

func TestLocalResetDropsPlansAndResults(t *testing.T) {
	pool := newLocalBitmapPool(0)
	rule := &allRule[int]{children: []Rule[int]{&countingRule{}}}
	rule.rememberLocalPlan(pool, []rankedBitmap{{childIdx: 0, card: 1}})
	require.NotEmpty(t, pool.allPlans)

	pool.resetLocal()
	require.Nil(t, pool.allPlans)
}

func TestLocalChildCacheRetainsWideBitmap(t *testing.T) {
	pool := newLocalBitmapPool(1)
	cache := newValueBitmapCache[int](pool)
	value := optionalValue[int]{value: 1, ok: true}
	bits := cache.replace(value, pool)
	for id := uint32(0); bits.GetSizeInBytes() <= maxPooledBitmapBytes; id++ {
		bits.Add(id << 16)
	}
	reused, found := comparableValueCacheLookup(cache, value)
	require.True(t, found)
	require.Same(t, bits, reused)
	cache.reset(pool)
	reused, found = comparableValueCacheLookup(cache, value)
	require.False(t, found)
	require.Nil(t, reused)
}
