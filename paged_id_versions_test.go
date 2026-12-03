package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIndexIDPagesPreservePinnedMappingAcrossCompaction(t *testing.T) {
	ix, err := New[int, int](Include(func(value int) (int, bool) { return value, true })).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 128), make([][]int, 128)
	for n := range ids {
		ids[n] = n + 1000
		rows[n] = []int{n % 3}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	// Pin only ID pages here. Full immutable Search views are not enabled yet.
	old := ix.values.freeze()
	require.NoError(t, ix.Upsert(ids[:100], make([][]int, 100)))
	require.Equal(t, 28, ix.values.Len())
	require.Equal(t, 1100, ix.values.get(0))
	require.Equal(t, 128, old.Len())
	for n := range ids {
		require.Equal(t, ids[n], old.get(uint32(n)))
	}
	require.NoError(t, ix.Sync())
	require.NoError(t, ix.Sync())
	for n := range ids {
		require.Equal(t, ids[n], old.get(uint32(n)), "later clears cannot overwrite pinned ID pages")
	}
}
