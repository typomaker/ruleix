package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVersionedOffsetsSeparatePublishedStateFromEditor(t *testing.T) {
	writer := newVersionedOffsets[int](100)
	require.Zero(t, writer.Len())
	writer.put(10, 1)
	writer.put(20, 2)
	require.Equal(t, 2, writer.Len())
	value, found := writer.get(10)
	require.True(t, found)
	require.Equal(t, uint32(1), value)
	first := writer.readonly()
	require.NotSame(t, writer, first)
	require.Nil(t, first.editor)
	require.Nil(t, writer.editor)
	writer.put(10, 100)
	require.True(t, writer.drop(20))
	writer.put(30, 3)
	second := writer.readonly()
	before, found := first.get(10)
	require.True(t, found)
	require.Equal(t, uint32(1), before)
	_, found = first.get(20)
	require.True(t, found)
	current, found := second.get(10)
	require.True(t, found)
	require.Equal(t, uint32(100), current)
	_, found = second.get(20)
	require.False(t, found)
	seen := make(map[int]uint32)
	for key, offset := range writer.all() {
		seen[key] = offset
	}
	require.Equal(t, map[int]uint32{10: 100, 30: 3}, seen)
	for range first.all() {
		break
	}
	require.Equal(t, 2, second.Len())
	require.Nil(t, writer.readonly().editor)
}

func TestVersionedOffsetsEmptyAndEditorIteration(t *testing.T) {
	var empty *versionedOffsets[int]
	require.Zero(t, empty.Len())
	require.Nil(t, empty.readonly())
	require.False(t, empty.drop(0))
	for range empty.all() {
		t.Fatal("nil dictionary yielded a key")
	}
	require.Panics(t, func() { newVersionedOffsets[int](-1) })
	writer := newVersionedOffsets[int](0)
	writer.put(1, 2)
	count := 0
	for key, value := range writer.all() {
		count++
		require.Equal(t, 1, key)
		require.Equal(t, uint32(2), value)
	}
	require.Equal(t, 1, count)
	require.True(t, writer.drop(1))
	require.Zero(t, writer.readonly().Len())
}
