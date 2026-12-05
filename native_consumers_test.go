package ruleix

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func nativeConsumerMatches(query, stored nativeConsumerFixture) bool {
	if stored.missing {
		return true
	}
	if query.missing {
		return false
	}
	return orderedSmallMatches(query.a, stored.a, stored.op)
}
func nativeConsumerWant(shape string, rows []nativeConsumerFixture, ids []int, query nativeConsumerFixture) []int {
	masks := make(map[int]uint8)
	order := []int{}
	for i, row := range rows {
		id := ids[i]
		if _, ok := masks[id]; !ok {
			order = append(order, id)
		}
		a := nativeConsumerMatches(query, row)
		if shape == "AllRange" || shape == "ShuffledRange" || shape == "Range" || shape == "RangeWildcard" {
			a = row.missing || !query.missing && query.a >= row.a
		}
		mask := masks[id]
		if a {
			mask |= 1
		}
		if orderedSmallMatches(query.b, row.b, row.op) {
			mask |= 2
		}
		if query.b <= row.b {
			mask |= 4
		}
		if query.group == row.group {
			mask |= 8
		}
		masks[id] = mask
	}
	required := uint8(1)
	switch shape {
	case "AllNative":
		required |= 2
	case "AllRange":
		required |= 4
	case "AllEQ", "WideAllEQ":
		required |= 8
	}
	want := []int{}
	for _, id := range order {
		if masks[id]&required == required {
			want = append(want, id)
		}
	}
	return want
}

func TestNativeConsumerOracle(t *testing.T) {
	for _, shape := range nativeConsumerShapes {
		for _, count := range []int{1, 8, 32} {
			t.Run(fmt.Sprintf("%s/%d", shape, count), func(t *testing.T) { checkNativeConsumerOracle(t, shape, count) })
		}
	}
}
func checkNativeConsumerOracle(t *testing.T, shape string, count int) {
	t.Helper()
	rows, ids := nativeConsumerData(shape, count)
	extra := nativeConsumerFixture{a: 511, b: 512, group: 0, op: OperatorEQ}
	rows = append(rows, extra, extra)
	ids = append(ids, 0, 0)
	ix, err := New[nativeConsumerFixture, int](nativeConsumerSchema(shape)).Build(Zip(rows, ids))
	require.NoError(t, err)
	queries := []nativeConsumerFixture{}
	for _, a := range []int{-1, 0, 1, 511, 512, 1023, 1024} {
		for _, missing := range []bool{false, true} {
			queries = append(queries, nativeConsumerFixture{a: a, b: 512, group: a % 7, missing: missing})
		}
	}
	found := make([][]int, len(queries))
	for i := range found {
		found[i] = []int{-42}
	}
	changed := ix.Search(queries, found)
	wantChanged := false
	for i, query := range queries {
		want := nativeConsumerWant(shape, rows, ids, query)
		wantChanged = wantChanged || len(want) != 0
		require.Equal(t, append([]int{-42}, want...), found[i], "query %d", i)
	}
	require.Equal(t, wantChanged, changed)
	// Independent source order must still determine output order.
	slices.Reverse(rows)
	slices.Reverse(ids)
	ix, err = New[nativeConsumerFixture, int](nativeConsumerSchema(shape)).Build(Zip(rows, ids))
	require.NoError(t, err)
	for i := range found {
		found[i] = nil
	}
	ix.Search(queries, found)
	for i, query := range queries {
		require.Equal(t, nativeConsumerWant(shape, rows, ids, query), append([]int{}, found[i]...))
	}
}

func TestNativeCacheReset(t *testing.T) {
	rows, ids := nativeConsumerData("EQ", 1)
	ix, err := New[nativeConsumerFixture, int](nativeConsumerSchema("EQ")).Build(Zip(rows, ids))
	require.NoError(t, err)
	require.True(t, ix.native)
	context := ix.batchContext(0)
	pool := context.pool
	queries := make([]nativeConsumerFixture, 100)
	found := make([][]int, len(queries))
	for i := range queries {
		queries[i].a = i % 13
		ix.search(queries[i], &found[i], pool)
	}
	root := ix.root.(*compareByRule[nativeConsumerFixture, int])
	cache := pool.local[int(root.nodeID)].compareBy.(*nativeLeafCache[int])
	buffer := cache.buffer
	require.Len(t, buffer.entries, 8)
	context.close()
	require.Nil(t, cache.buffer)
	require.Empty(t, buffer.entries)
	for _, entry := range buffer.entries[:cap(buffer.entries)] {
		require.Equal(t, nativeCacheEntry[int]{}, entry)
	}
}
