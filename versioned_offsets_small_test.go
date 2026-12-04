package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVersionedOffsetsPromoteAndDemoteWithoutHistoricalKeys(t *testing.T) {
	writer := newVersionedOffsets[int](4096)
	for key := range nativeOffsetLimit {
		writer.put(key, uint32(key+1))
	}
	first := writer.readonly()
	require.NotNil(t, first.small)
	require.Nil(t, first.frozen.groups.root)
	writer.put(nativeOffsetLimit, 9)
	require.Nil(t, writer.small)
	require.Zero(t, writer.hint)
	large := writer.readonly()
	require.NotNil(t, large.frozen.groups.root)
	require.Nil(t, large.small)
	for key := 512; key <= nativeOffsetLimit; key++ {
		require.True(t, writer.drop(key))
	}
	require.False(t, writer.drop(99999))
	small := writer.readonly()
	require.NotNil(t, small.small)
	require.Nil(t, writer.frozen.groups.root)
	require.Nil(t, small.frozen.groups.root)
	writer.put(0, 123)
	require.False(t, writer.drop(99999))
	require.True(t, writer.drop(511))
	for key := range 512 {
		value, found := small.get(key)
		require.True(t, found)
		require.Equal(t, uint32(key+1), value)
	}
	require.Equal(t, nativeOffsetLimit, first.Len())
	require.Equal(t, nativeOffsetLimit+1, large.Len())
	value, found := large.get(nativeOffsetLimit)
	require.True(t, found)
	require.Equal(t, uint32(9), value)
	count := 0
	for range large.all() {
		count++
	}
	require.Equal(t, nativeOffsetLimit+1, count)
	for range large.all() {
		break
	}
	for key := range 511 {
		require.True(t, writer.drop(key))
	}
	require.Zero(t, writer.readonly().Len())
}

func TestVersionedOffsetsNativeMapsAreSharedOnlyWhileImmutable(t *testing.T) {
	writer := newVersionedOffsets[int](0)
	writer.put(7, 1)
	old := writer.readonly()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 10000 {
			value, found := old.get(7)
			if !found || value != 1 {
				t.Error("published native lookup changed")
				return
			}
		}
	}()
	for n := range 100 {
		writer.put(7, uint32(n+2))
		writer.readonly()
	}
	<-done
}
