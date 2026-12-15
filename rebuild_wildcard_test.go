package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRebuildWildcardPrefix(t *testing.T) {
	schema := Include(func(v int) (int, bool) { return v, v >= 0 })
	for _, lossy := range []bool{false, true} {
		rule := schema
		if lossy {
			rule = Lossy(schema, MemoryLimit(1<<20))
		}
		b := New[int, int](rule)
		values, ids := make([]int, 65540), make([]int, 65540)
		for i := range values {
			values[i], ids[i] = -1, i
		}
		old, err := b.Build(Zip(values, ids))
		require.NoError(t, err)
		next, err := b.Build(Zip(values, ids))
		require.NoError(t, err)
		history := b.hints
		_, err = b.Build(nil)
		require.Error(t, err)
		require.Equal(t, history, b.hints)
		values[100] = 7
		changed, err := b.Build(Zip(values, ids))
		require.NoError(t, err)
		found := make([][]int, 2)
		changed.Search([]int{7, 8}, found)
		require.Equal(t, ids, found[0])
		require.Equal(t, append(append([]int{}, ids[:100]...), ids[101:]...), found[1])
		for _, ix := range []*Index[int, int]{old, next} {
			result := make([][]int, 1)
			ix.Search([]int{8}, result)
			require.Equal(t, ids, result[0])
		}
	}
}

func TestRebuildWildcardGapAndRepeat(t *testing.T) {
	ids := &nodeIDAllocator{reuseEqualityBuffers: true}
	schema := Include(func(v int) (int, bool) { return v, false })
	state := schema.newState(ids, &buildStatistics{uniqueIDs: 5000}).(*prefixBuildRule[int, int, int])
	ids.equalityBuffers.prefixes().enabled = true
	for _, id := range []uint32{0, 1, 0, 4, 3} {
		state.insert(0, id)
	}
	ids.equalityBuffers.prefixes().finish()
	require.Equal(t, []uint32{0, 1, 3, 4}, state.wildcard.ToArray())
}
