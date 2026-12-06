package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

// Captured query capability is independent of native compaction eligibility.
// Exercise EQ native/bitmap leaves, mixed operators, aliases and wildcards
// against the scalar row oracle, including providers whose public fast path
// instead selects equality emission or the ordinary bitmap kernel.
func TestCapturedNativeValueBuilderScalar(t *testing.T) {
	for _, kind := range []string{"Compare", "Bitmap", "Mixed"} {
		rows, ids := nativeCaptureData[[0]uint64](kind, "wildcard")
		if kind != "Mixed" {
			for i := range rows {
				rows[i].op = OperatorEQ
			}
		}
		schema := nativeCaptureSchema(kind, nativeCaptureGet[[0]uint64])
		index, err := New[nativeCaptureValue[[0]uint64], int](schema).Build(Zip(rows, ids))
		require.NoError(t, err)
		context := index.batchContext(5)
		source := index.nativeExecutionRoot().(nativeCapturedQuerySource[nativeCaptureValue[[0]uint64]])
		queries := []nativeCaptureValue[[0]uint64]{
			{key: -1, present: true}, {key: 0, present: true}, {key: 500, present: true},
			{key: 3000, present: true}, {},
		}
		for _, query := range queries {
			found := []int{-7}
			if kind == "Mixed" {
				require.False(t, source.supportsCapturedNativeQuery())
				require.Zero(t, index.nativeRootFlags&nativeCapturedQueryFlag)
				root := index.nativeExecutionRoot().(*compareByRule[nativeCaptureValue[[0]uint64], int])
				var q nativeQuery
				root.nativeValueQuery(getOptional(root.value, query), &q, context.pool)
				found = appendNativeValues(&q, index.values, found)
				q.close(context.pool)
			} else {
				require.True(t, source.supportsCapturedNativeQuery())
				q := source.buildCapturedNativeQuery(query, context.pool)
				if q.small {
					appendPreparedNativeBatch(index.values, &found, &context.pool.partial)
				} else {
					found = appendCapturedNativeQuery(q, index.values, found, context.pool)
				}
			}
			require.Equal(t, nativeCaptureWant(kind, rows, ids, query), found)
		}
		context.close()
	}
}

// An exact zero upper bound ends planning: emission must not repeat the boundary
// search. Compare work with the existing standalone cardinality estimator.
func TestCapturedNativeZeroDoesNotRepeatBoundary(t *testing.T) {
	for _, kind := range []string{"Ordered", "Compare"} {
		rows, ids := nativeCaptureData[[0]uint64](kind, "small")
		comparisons := 0
		compare := func(a, b int) int { comparisons++; return cmp.Compare(a, b) }
		get := nativeCaptureGet[[0]uint64]
		var schema Rule[nativeCaptureValue[[0]uint64]]
		if kind == "Ordered" {
			schema = GreaterOrEqual(get, compare)
		} else {
			schema = CompareBy(
				get, func(v nativeCaptureValue[[0]uint64]) (Operator, bool) { return v.op, true }, compare,
			)
		}
		index, err := New[nativeCaptureValue[[0]uint64], int](schema).Build(Zip(rows, ids))
		require.NoError(t, err)
		require.True(t, index.native)
		query := nativeCaptureValue[[0]uint64]{key: -1, present: true}
		comparisons = 0
		estimate := index.root.(cardinalityEstimator[nativeCaptureValue[[0]uint64]])
		require.Zero(t, estimate.estimateCardinality(query))
		cardinalityWork := comparisons
		require.Positive(t, cardinalityWork)
		for _, width := range []int{1, 16} {
			queries := make([]nativeCaptureValue[[0]uint64], width)
			for i := range queries {
				queries[i] = query
			}
			comparisons = 0
			require.False(t, index.Search(queries, make([][]int, width)))
			require.Equal(t, cardinalityWork*width, comparisons)
		}
	}
}

func TestCapturedNativeQueryRejectsMultipleFragments(t *testing.T) {
	pool := &bitmapPool{}
	q := nativeQuery{count: 2}
	require.PanicsWithValue(t, "ruleix: captured native query requires a single operator", func() {
		captureNativeQuery(&q, pool)
	})
}
