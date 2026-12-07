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
	node.reset(nil)
	require.Equal(t, localNodeCache{}, node)
}
