package ruleix

import (
	"runtime"
	"testing"
	"weak"

	"github.com/stretchr/testify/require"
)

func publishReadViewHistory(t *testing.T, ix *Index[syncConstraint, int]) (
	[]weak.Pointer[Index[syncConstraint, int]], []*bitmapPool,
) {
	t.Helper()
	var history []weak.Pointer[Index[syncConstraint, int]]
	var pools []*bitmapPool
	ids, rows := make([]int, 16), make([][]syncConstraint, 16)
	for n := range ids {
		ids[n] = n
		rows[n] = []syncConstraint{{}}
	}
	for n := range 128 {
		history = append(history, weak.Make(ix.currentReadView()))
		context := ix.currentReadView().batchContext()
		pools = append(pools, context.pool)
		var found []int
		context.index.search(syncConstraint{a: n % 7, b: n % 9}, &found, context.pool)
		context.close()
		for i := range rows {
			rows[i][0] = syncConstraint{a: (n + i) % 7, b: (n + i) % 9}
		}
		require.NoError(t, ix.Upsert(ids, rows))
	}
	history = append(history, weak.Make(ix.currentReadView()))
	require.NoError(t, ix.Sync())
	return history, pools
}

func TestPublishedReadViewHistoryIsReclaimedWithOwnerAndPoolsAlive(t *testing.T) {
	ix, err := New[syncConstraint, int](All(Include(syncA), Include(syncB))).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 2048), make([][]syncConstraint, 2048)
	for n := range ids {
		ids[n], rows[n] = n, []syncConstraint{{a: n % 7, b: n % 9}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	require.NoError(t, ix.Sync())
	history, pools := publishReadViewHistory(t, ix)
	runtime.GC()
	runtime.GC()
	for n, version := range history {
		require.Nil(t, version.Value(), "completed version %d remains retained", n)
	}
	require.Equal(t, 16, len(ix.slots))
	runtime.KeepAlive(pools)
	runtime.KeepAlive(ix)
}
