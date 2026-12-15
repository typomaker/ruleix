package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRebuildSharingDetachesEitherOwner(t *testing.T) {
	for _, size := range []int{2, 3, 7, 32} {
		sets := make([]equalitySet, 3*rebuildWindow)
		b := &equalityBuildBuffers{large: true, released: equalityBufferAdmission - 1}
		shareMatureLists(sets[:rebuildWindow], b)
		shareMatureLists(sets, b)
		for i := 0; i < 130; i++ {
			for j := 1; j < size; j++ {
				sets[i].add(uint32(j * 2))
			}
		}
		shareMatureLists(sets, b)
		require.Same(t, sets[0].data, sets[1].data)
		sets[0].addWithBuffers(2, b)
		require.Same(t, sets[0].data, sets[1].data)
		sets[0].addWithBuffers(1, b)
		sets[1].addWithBuffers(99, b)
		require.True(t, sets[0].contains(1))
		require.False(t, sets[1].contains(1))
		require.True(t, sets[1].contains(99))
		require.False(t, sets[0].contains(99))
		require.Equal(t, uint64(size), sets[2].cardinality())
		require.False(t, sets[2].contains(99))
		require.False(t, sets[2].contains(1))
	}
}
