package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCapturedNativeCacheReadsGetterOnce(t *testing.T) {
	for _, shape := range []string{"EQ", "Wildcard"} {
		rows, ids := nativeConsumerData(shape, 1)
		calls := 0
		schema := CompareBy(func(v nativeConsumerFixture) (int, bool) {
			calls++
			return v.a, !v.missing
		}, func(v nativeConsumerFixture) (Operator, bool) { return v.op, true }, cmp.Compare[int])
		index, err := New[nativeConsumerFixture, int](schema).Build(Zip(rows, ids))
		require.NoError(t, err)
		root := unwrapExecutionRule(index.root).(*compareByRule[nativeConsumerFixture, int])
		pool := newLocalBitmapPool(index.nodes)
		for _, key := range []int{500, 500, 501, 502, 503, 504, 505, 506, 507, 508, 509, 500, 5000} {
			query := nativeConsumerFixture{a: key}
			want, eligible := root.nativeCandidate(query)
			require.True(t, eligible)
			calls = 0
			got, eligible := root.cachedNativeCandidate(query, pool, true)
			require.True(t, eligible)
			require.Equal(t, 1, calls, "shape %s key %d", shape, key)
			require.Equal(t, want, got)
			for id, row := range rows {
				require.Equal(t, row.missing || row.a == key, got.contains(uint32(id)))
			}
			if root.nativeSmall {
				calls = 0
				posting, ok := root.cachedSmallPosting(query, pool)
				require.True(t, ok)
				require.Equal(t, 1, calls)
				require.Equal(t, want.posting(), posting)
			}
		}
		pool.resetLocal()
		if root.nativeSmall {
			for _, key := range []int{500, 501, 500} {
				calls = 0
				posting, ok := root.cachedSmallPosting(nativeConsumerFixture{a: key}, pool)
				require.True(t, ok)
				require.Equal(t, 1, calls)
				require.True(t, posting.one)
			}
		}
		pool.resetLocal()
	}
}

func TestCapturedNativeCandidateMatchesUnpackedAndUnsupportedSources(t *testing.T) {
	for _, shape := range []string{"EQ", "Wildcard", "CompareGTE"} {
		rows, _ := nativeConsumerData(shape, 1)
		schema := nativeConsumerSchema(shape)
		root := schema.newState(&nodeIDAllocator{}, nil).(*compareByRule[nativeConsumerFixture, int])
		for id, row := range rows {
			root.insert(row, uint32(id))
		}
		root.prepareSearch()
		for _, query := range []nativeConsumerFixture{{a: -1}, {a: 500}, {a: 5000}, {missing: true}} {
			want, eligible := root.nativeCandidate(query)
			got, capturedEligible := root.nativeCandidateForValue(getOptional(root.value, query))
			require.Equal(t, eligible, capturedEligible)
			require.Equal(t, want, got)
		}
	}
	empty := nativeConsumerSchema("EQ").newState(&nodeIDAllocator{}, nil).(*compareByRule[nativeConsumerFixture, int])
	got, ok := empty.nativeCandidateForValue(optionalValue[int]{value: 500, ok: true})
	require.True(t, ok)
	require.False(t, got.contains(0))
}
