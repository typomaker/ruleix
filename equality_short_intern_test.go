package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShortPostingInternCollision(t *testing.T) {
	sets := make([]equalitySet, 128)
	for i, middle := range []uint32{2, 2, 3, 3, 2} {
		sets[i].add(middle)
		sets[i].add(4)
	}
	internShortLists(sets[:5])
	require.NotSame(t, sets[0].data, sets[1].data)
	internShortLists(sets)
	require.Same(t, sets[0].data, sets[1].data)
	require.Same(t, sets[2].data, sets[3].data)
	require.NotSame(t, sets[0].data, sets[2].data)
	require.Equal(t, []uint32{0, 2, 4}, sets[4].smallIDs())
	require.Equal(t, []uint32{0, 3, 4}, sets[3].smallIDs())
	require.Equal(t, sets[1].size, sets[1].capacity)
}

func TestShortPostingAdmission(t *testing.T) {
	sets := make([]equalitySet, 128)
	require.False(t, repeatedShortLists(sets[:127]))
	require.False(t, repeatedShortLists(sets))
	for i := range sets {
		sets[i].add(uint32(i + 1))
	}
	require.False(t, repeatedShortLists(sets))
	for i := 1; i < 5; i++ {
		sets[i] = sets[0].clone()
	}
	require.True(t, repeatedShortLists(sets))
}
