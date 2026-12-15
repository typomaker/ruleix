//go:build !race

package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The race detector deliberately discards random sync.Pool entries.
func TestWidePublicAllocations(t *testing.T) {
	for _, shape := range []string{"B", "G", "EG", "BG"} {
		for _, k := range []int{65, 256, 512, 1024, 2048} {
			ix, groups := wideFixture(t, shape, k, 50, 11)
			c := wideCell{shape, k, 100, 32, 50, 0}
			q := c.queries(groups, 11)
			dst := make([][]int, len(q))
			for i := range dst {
				dst[i] = make([]int, 0, k)
			}
			var work batchWork
			require.True(t, ix.searchBatch(q, dst, batchTyped, &work))
			require.NotZero(t, work.groups, shape)
			require.Zero(t, work.fallbackOffers, shape)
			require.Zero(t, testing.AllocsPerRun(25, func() { wideRun(ix, q, dst, 4, k) }), shape)
		}
	}
}
