package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type countedNodeCacheReset struct {
	calls int
	pool  *bitmapPool
}

func (c *countedNodeCacheReset) reset(pool *bitmapPool) {
	c.calls++
	c.pool = pool
}

func TestNodeCacheResetPreservesEveryPopulatedSlot(t *testing.T) {
	for _, slot := range []string{"equality", "ordered", "compareBy", "between", "exclusion"} {
		t.Run(slot, func(t *testing.T) {
			pool := newLocalBitmapPool(0)
			resetter := new(countedNodeCacheReset)
			node := localNodeCache{}
			switch slot {
			case "equality":
				node.equality = resetter
			case "ordered":
				node.ordered = resetter
			case "compareBy":
				node.compareBy = resetter
			case "between":
				node.between = resetter
			case "exclusion":
				node.exclusion = resetter
			}
			require.False(t, node.empty())
			before := node
			node.reset(pool)
			require.Equal(t, 1, resetter.calls)
			require.Same(t, pool, resetter.pool)
			require.Equal(t, before, node, "cache objects remain reusable after reset")
		})
	}
}

func TestNodeCacheResetLeavesUninitializedSlotsEmpty(t *testing.T) {
	node := localNodeCache{}
	require.True(t, node.empty())
	node.reset(nil)
	require.Equal(t, localNodeCache{}, node)
}

func TestResetLocalSkipsOnlyEmptyNodes(t *testing.T) {
	pool := newLocalBitmapPool(70)
	var slots [5]countedNodeCacheReset
	for i := range pool.local {
		require.True(t, pool.local[i].empty())
	}
	pool.resetLocal()
	pool.local[0].equality = &slots[0]
	pool.local[31].ordered = &slots[1]
	pool.local[32].compareBy = &slots[2]
	pool.local[69].between = &slots[3]
	pool.local[69].exclusion = &slots[4]
	for pass := 1; pass <= 2; pass++ {
		pool.resetLocal()
		for i := range slots {
			require.Equal(t, pass, slots[i].calls)
			require.Same(t, pool, slots[i].pool)
		}
	}
}

func TestLocalNodeCacheTypedNilIsPopulated(t *testing.T) {
	var typedNil *countedNodeCacheReset
	node := localNodeCache{exclusion: typedNil}
	require.False(t, node.empty())
}
