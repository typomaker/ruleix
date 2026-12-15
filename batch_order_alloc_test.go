//go:build !race

package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The race detector may evict sync.Pool entries at random.
func TestBatchOrderAllocations(t *testing.T) {
	for _, shape := range []string{"EB", "EBG", "GBE"} {
		for _, layout := range []string{"common", "vary", "equal"} {
			for _, k := range []int{32, 128, 512} {
				ix, q := orderFixture(t, shape, k, layout)
				dst := make([][]int, len(q))
				for i := range dst {
					dst[i] = make([]int, 0, k)
				}
				require.Zero(t, testing.AllocsPerRun(25, func() { preparedSearch(ix, q, dst) }))
			}
		}
	}
}
