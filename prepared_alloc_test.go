//go:build !race

package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Under -race sync.Pool can randomly discard a warm entry.
func TestPreparedAllocations(t *testing.T) {
	for _, layout := range []string{"mixed", "blocks", "scatter"} {
		shape := "G"
		if layout == "mixed" {
			shape = "EBG"
		}
		ix := trialIndex(t, wideSchema(shape), preparedEntries(16384, layout), adaptiveGroup)
		q := preparedBank(16384)[0]
		dst := make([][]int, len(q))
		for i := range dst {
			dst[i] = make([]int, 0, 256)
		}
		require.Zero(t, testing.AllocsPerRun(30, func() { preparedSearch(ix, q, dst) }))
	}
}
