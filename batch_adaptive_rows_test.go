package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdaptiveNextUsesBoundedProof(t *testing.T) {
	source := ^uint64(0)
	for _, masks := range [][]uint64{nil, {0, 0}, {1 << 63}, {1, 1 << 63}, {1, 2, 4, 8}, {source, 1}} {
		var actual uint64
		for _, mask := range masks {
			actual |= mask
		}
		state := batchAdaptiveNext(masks)
		if actual == 0 || actual == 1<<63 || actual == 1|1<<63 {
			require.Equal(t, actual, state)
		} else {
			require.True(t, state == batchAdaptiveWide || state == batchAdaptiveRows)
		}
	}
	require.Equal(t, batchAdaptiveWide, batchAdaptiveNext([]uint64{source, 1}),
		"a later sparse row must not require a separate admission scan")
	require.Equal(t, batchAdaptiveRows, batchAdaptiveNext([]uint64{1, 2, 4, 8}),
		"sparse contributors can use the row lane despite a wide group union")
	require.Less(t, uint64(1<<63|1<<62), batchAdaptiveRows, "the largest tiny union cannot collide with a reserved state")
}
