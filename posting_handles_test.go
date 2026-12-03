package ruleix

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPostingHandlesSurviveMovementAndReuse(t *testing.T) {
	var directory postingHandles
	first, err := directory.reserve(0)
	require.NoError(t, err)
	second, err := directory.reserve(math.MaxUint32)
	require.NoError(t, err)
	require.NotEqual(t, first, second)
	require.True(t, directory.move(first, 77))
	position, live := directory.position(first)
	require.True(t, live)
	require.Equal(t, uint32(77), position)
	position, live = directory.position(second)
	require.True(t, live)
	require.Equal(t, uint32(math.MaxUint32), position)
	require.True(t, directory.release(first))
	_, live = directory.position(first)
	require.False(t, live)
	require.False(t, directory.move(first, 88))
	require.False(t, directory.release(first))
	reused, err := directory.reserve(99)
	require.NoError(t, err)
	require.Equal(t, first, reused)
	position, live = directory.position(reused)
	require.True(t, live)
	require.Equal(t, uint32(99), position)
	require.Equal(t, uint64(2), directory.live)
	_, live = directory.position(0)
	require.False(t, live)
	_, live = directory.position(100000)
	require.False(t, live)
}

func TestPostingHandlesReclaimSparseDirectoryPages(t *testing.T) {
	const count = 100000
	var directory postingHandles
	for i := range count {
		handle, err := directory.reserve(uint32(i))
		require.NoError(t, err)
		require.Equal(t, postingHandle(i+1), handle)
	}
	for handle := postingHandle(1); handle < count; handle++ {
		require.True(t, directory.release(handle))
	}
	directory.compactFree()
	require.Len(t, directory.pages, 1)
	require.Equal(t, uint32(1), directory.pagePeak)
	require.Equal(t, uint64(1), directory.live)
	require.Equal(t, uint64(count-1), directory.free.GetCardinality())
	require.Less(t, directory.free.GetSizeInBytes(), uint64(4096))
	position, live := directory.position(count)
	require.True(t, live)
	require.Equal(t, uint32(count-1), position)
	reused, err := directory.reserve(700)
	require.NoError(t, err)
	require.Equal(t, postingHandle(1), reused)
	require.Len(t, directory.pages, 2)
	require.True(t, directory.release(count))
	require.True(t, directory.release(reused))
	require.Equal(t, postingHandles{}, directory)
	directory.compactFree()
}

func TestPostingHandlesExhaustionStillAllowsReuse(t *testing.T) {
	directory := postingHandles{next: math.MaxUint32}
	last, err := directory.reserve(3)
	require.NoError(t, err)
	require.Equal(t, postingHandle(math.MaxUint32), last)
	_, err = directory.reserve(4)
	require.ErrorContains(t, err, "posting handle space exhausted")
	require.Equal(t, uint64(1), directory.live)
	// Keep the high handle alive while retiring and reusing a lower one.
	directory.next = 1
	lower, err := directory.reserve(5)
	require.NoError(t, err)
	directory.next = uint64(math.MaxUint32) + 1
	require.True(t, directory.release(lower))
	reused, err := directory.reserve(6)
	require.NoError(t, err)
	require.Equal(t, lower, reused)
	position, live := directory.position(last)
	require.True(t, live)
	require.Equal(t, uint32(3), position)
}
