package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRebuildBufferOverflow(t *testing.T) {
	b := &equalityBuildBuffers{large: true, released: equalityBufferAdmission - 1}
	for range 32 {
		b.release(make([]uint32, 4))
	}
	require.Nil(t, b.bins.overflow[1])
	for range rebuildBinLimit + 1 {
		b.release(make([]uint32, 4))
	}
	require.Len(t, b.bins.overflow[1], rebuildBinLimit)
	require.Nil(t, b.bins.overflow[2])
	seen := make(map[*uint32]bool)
	for range 32 + rebuildBinLimit + 1 {
		list := b.acquire(4)
		require.Equal(t, 4, cap(list))
		ptr := &list[:1][0]
		require.False(t, seen[ptr])
		seen[ptr] = true
	}
	require.Empty(t, b.bins.overflow[1])
}
