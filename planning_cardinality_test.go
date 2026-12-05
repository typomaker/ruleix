package ruleix

import (
	"cmp"
	"fmt"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestPlanningProbeCapturesEachQueryGetterOnce(t *testing.T) {
	for _, kind := range []string{"ordered", "between", "equality", "compare"} {
		for _, wrapped := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/wrapped=%t", kind, wrapped), func(t *testing.T) {
				calls := 0
				get := func(v int) (int, bool) { calls++; return v, true }
				var schema Rule[int]
				want := 1
				switch kind {
				case "ordered":
					schema = GreaterOrEqual(get, cmp.Compare[int])
				case "between":
					schema = Between(get, get, cmp.Compare[int])
					want = 2
				case "equality":
					schema = Include(get)
				case "compare":
					schema = CompareBy(get, func(int) (Operator, bool) { return OperatorEQ, true }, cmp.Compare[int])
				}
				rule := schema.newState(&nodeIDAllocator{}, nil)
				for id := range 32 {
					rule.insert(id, uint32(id))
				}
				rule.(ruleSearchPreparer).prepareSearch()
				if wrapped {
					rule = &inspectionDetailsRule[int]{child: rule}
				}
				calls = 0
				bits, count, known := probePlanningRule(rule, 15, newLocalBitmapPool(1))
				require.True(t, known)
				require.Nil(t, bits)
				require.Positive(t, count)
				require.Equal(t, want, calls)
			})
		}
	}
}

func TestPlanningProbeObservesCachedBitmapAndAliasesOnce(t *testing.T) {
	get := func(v int) (int, bool) { return v, true }
	rule := GreaterOrEqual(get, cmp.Compare[int]).newState(&nodeIDAllocator{}, nil).(*orderedRule[int, int])
	pool := newLocalBitmapPool(1)
	cache := newValueBitmapCache[int](pool)
	bits := cache.replace(optionalValue[int]{value: 15, ok: true}, pool)
	bits.AddMany([]uint32{1, 2, 3})
	var cacheMetrics, metrics, alias inspectorRuntime
	cache.observers = &cacheObservers{}
	cache.observers.push(inspectorRuntimeObserver{shared: &cacheMetrics})
	pool.local[0].ordered = cache
	wrapped := &inspectedRuntimeRule[int]{child: rule, metrics: &metrics, aliases: []*inspectorRuntime{&alias}}
	actual, count, known := wrapped.probePlanningCardinality(15, pool)
	require.True(t, known)
	require.Same(t, bits, actual)
	require.Equal(t, uint64(3), count)
	pool.flushInspectorMetrics()
	require.Equal(t, uint64(1), cacheMetrics.cacheHits.Load())
	require.Zero(t, cacheMetrics.cacheMisses.Load())
	require.Equal(t, uint64(1), metrics.cardinality[2].Load())
	require.Equal(t, uint64(1), alias.cardinality[2].Load())
}

func TestPlanningProbeKeepsNativeCountWithoutBitmap(t *testing.T) {
	rows, ids := nativeConsumerData("EQ", 1)
	index, err := New[nativeConsumerFixture, int](nativeConsumerSchema("EQ")).Build(Zip(rows, ids))
	require.NoError(t, err)
	rule := unwrapExecutionRule(index.root).(*compareByRule[nativeConsumerFixture, int])
	context := index.batchContext(0)
	defer context.close()
	query := nativeConsumerFixture{a: 500}
	_, eligible := rule.cachedNativeCandidate(query, context.pool, true)
	require.True(t, eligible)
	bits, count, known := rule.probePlanningCardinality(query, context.pool)
	require.Nil(t, bits)
	require.True(t, known)
	require.Equal(t, uint64(1), count)
}

func TestPlanningProbeRetainsCachedEmptyProof(t *testing.T) {
	get := func(v int) (int, bool) { return v, true }
	rule := Between(get, get, cmp.Compare[int])
	rule = rule.newState(&nodeIDAllocator{}, nil)
	typed := rule.(*betweenRule[int, int])
	pool := newLocalBitmapPool(1)
	cache := newBetweenCache[int](pool)
	cache.count = 1
	cache.entries[0] = betweenCacheEntry[int]{initialized: true, hasFrom: true, hasUntil: true,
		from: 1, until: 1, bits: roaring.New()}
	pool.local[0].between = cache
	bits, count, known := typed.probePlanningCardinality(1, pool)
	require.True(t, known)
	require.NotNil(t, bits)
	require.Zero(t, count)
}

func TestPlanningProbeNativeMissDoesNotReadGetterTwiceOrAdmit(t *testing.T) {
	calls := 0
	get := func(v int) (int, bool) { calls++; return v, true }
	schema := CompareBy(get, func(int) (Operator, bool) { return OperatorEQ, true }, cmp.Compare[int])
	var rows, ids []int
	for key := range 512 {
		for range 1 + key%2 {
			rows = append(rows, key)
			ids = append(ids, len(ids))
		}
	}
	index, err := New[int, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	rule := unwrapExecutionRule(index.root).(*compareByRule[int, int])
	context := index.batchContext(0)
	defer context.close()
	_, eligible := rule.cachedNativeCandidate(500, context.pool, true)
	require.True(t, eligible)
	cache := context.pool.local[int(rule.nodeID)].compareBy.(*nativeLeafCache[int])
	entries := len(cache.buffer.entries)
	calls = 0
	bits, count, known := rule.probePlanningCardinality(501, context.pool)
	require.Nil(t, bits)
	require.True(t, known)
	require.Equal(t, uint64(2), count)
	require.Equal(t, 1, calls)
	require.Len(t, cache.buffer.entries, entries)
}
