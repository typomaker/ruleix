package ruleix

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIDSlotsFollowCommittedLifecycle(t *testing.T) {
	ix, err := New[int, int](Include(func(v int) (int, bool) { return v, true })).Build()
	require.NoError(t, err)
	check := func() {
		t.Helper()
		require.Equal(t, int(ix.live.GetCardinality()), len(ix.slots))
		ix.live.Iterate(func(slot uint32) bool {
			actual, exists := ix.slots[ix.values.get(slot)]
			require.True(t, exists)
			require.Equal(t, slot, actual)
			return true
		})
	}
	check()
	for cycle := 0; cycle < 4; cycle++ {
		ids, sets := make([]int, 100), make([][]int, 100)
		for i := range ids {
			ids[i], sets[i] = cycle*100+i, []int{i}
		}
		require.NoError(t, ix.Upsert(ids, sets))
		check()
		require.NoError(t, ix.Sync())
		check()
	}
	require.NoError(t, ix.Upsert([]int{301, 301, 302, 301}, [][]int{{1}, nil, nil, {9}}))
	check()
	require.Greater(t, ix.slots[301], ix.slots[399])
	before := maps.Clone(ix.slots)
	require.Error(t, ix.Upsert([]int{900}, nil))
	require.Equal(t, before, ix.slots)
	require.NoError(t, ix.Sync())
	check()
	require.Equal(t, 1, len(ix.slots))
	require.NoError(t, ix.Sync())
	check()
	require.Empty(t, ix.slots)
}
