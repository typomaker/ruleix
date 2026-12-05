package ruleix

import (
	"bytes"
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNativeWarmBatches(t *testing.T) {
	for _, shape := range []string{"AllEQ", "WideAllEQ", "AllNative", "SkewedWildcard"} {
		for _, count := range []int{1, 8} {
			rows, ids := nativeConsumerData(shape, count)
			// Repeated IDs in different leaves leave one bitmap block alongside native blocks.
			if shape != "SkewedWildcard" {
				rows = append(rows, nativeConsumerFixture{a: 1, b: 1, group: 0, op: OperatorEQ})
				ids = append(ids, 0)
			}
			ix, err := New[nativeConsumerFixture, int](nativeConsumerSchema(shape)).Build(Zip(rows, ids))
			require.NoError(t, err)
			queries := make([]nativeConsumerFixture, 100)
			found := make([][]int, 100)
			for i := range queries {
				key := i % 7
				queries[i] = nativeConsumerFixture{a: key, b: key, group: key % 7}
				if shape == "SkewedWildcard" {
					queries[i].a = 500 + key
				}
			}
			ix.Search(queries, found)
			for i, q := range queries {
				require.Equal(t, nativeConsumerWant(shape, rows, ids, q), append([]int{}, found[i]...))
			}
		}
	}
}

func TestNativeLargeWildcardAndDuplicate(t *testing.T) {
	rows, ids := nativeConsumerData("EQ", 1)
	for i := 0; i < 5000; i++ {
		rows = append(rows, nativeConsumerFixture{missing: true})
		ids = append(ids, 1024+i)
	}
	rows = append(rows, nativeConsumerFixture{missing: true})
	ids = append(ids, 500)
	ix, err := New[nativeConsumerFixture, int](nativeConsumerSchema("EQ")).Build(Zip(rows, ids))
	require.NoError(t, err)
	require.True(t, ix.native)
	queries := []nativeConsumerFixture{{a: 500}, {a: 2}, {a: 1025}, {missing: true}}
	found := make([][]int, len(queries))
	ix.Search(queries, found)
	for i, q := range queries {
		require.Equal(t, nativeConsumerWant("EQ", rows, ids, q), append([]int{}, found[i]...))
	}
}

func TestNativeExclusionsAndSmallRangeBatch(t *testing.T) {
	rows, ids := nativeConsumerData("EQ", 1)
	positive := nativeConsumerSchema("EQ")
	excluded := Exclude(func(v nativeConsumerFixture) (int, bool) { return v.group, true })
	ix, err := New[nativeConsumerFixture, int](All(positive, excluded)).Build(Zip(rows, ids))
	require.NoError(t, err)
	require.True(t, ix.native)
	queries := []nativeConsumerFixture{{a: 500, group: 500 % 7}, {a: 500, group: (500 + 1) % 7}}
	found := make([][]int, 2)
	ix.Search(queries, found)
	require.Empty(t, found[0])
	require.Equal(t, []int{500}, found[1])
	rangeIndex, err := New[nativeConsumerFixture, int](nativeConsumerSchema("Range")).Build(Zip(rows, ids))
	require.NoError(t, err)
	queries = make([]nativeConsumerFixture, 100)
	found = make([][]int, 100)
	for i := range queries {
		queries[i].a = i % 7
	}
	rangeIndex.Search(queries, found)
	for i, q := range queries {
		require.Equal(t, nativeConsumerWant("Range", rows, ids, q), append([]int{}, found[i]...))
	}
}

func TestNativeNonComparableValuesAndLossy(t *testing.T) {
	values := make([][]byte, 1024)
	ids := make([]int, len(values))
	for i := range values {
		values[i] = []byte{byte(i >> 8), byte(i)}
		ids[i] = i
	}
	schema := CompareBy(
		func(v []byte) ([]byte, bool) { return v, len(v) != 0 },
		func([]byte) (Operator, bool) { return OperatorEQ, true }, bytes.Compare,
	)
	index, err := New[[]byte, int](schema).Build(Zip(values, ids))
	require.NoError(t, err)
	require.True(t, index.native)
	conditions := [][]byte{{1, 0}, {1, 0}, nil, {3, 255}}
	found := make([][]int, len(conditions))
	index.Search(conditions, found)
	require.Equal(t, [][]int{{256}, {256}, nil, {1023}}, found)
	approximate, err := New[orderedSmallFixture, int](Lossy(CompareBy(
		func(v orderedSmallFixture) (int, bool) { return v.value, true },
		func(orderedSmallFixture) (Operator, bool) { return OperatorEQ, true }, cmp.Compare[int]),
		MemoryLimit(20_000))).Build(
		func(yield func(orderedSmallFixture, int) bool) {
			for id := 0; id < 1024; id++ {
				if !yield(orderedSmallFixture{value: id}, id) {
					return
				}
			}
		})
	require.NoError(t, err)
	queries := []orderedSmallFixture{{value: 0}, {value: 511}, {value: 1023}}
	matches := make([][]int, len(queries))
	approximate.Search(queries, matches)
	for i, q := range queries {
		require.Contains(t, matches[i], q.value)
	}
}
