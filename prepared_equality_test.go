package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestPreparedEqualitySkipsUnchangedPayloadAndRollsBackReplacement(t *testing.T) {
	index := newEqualityIndex[int](0)
	for id := range uint32(1024) {
		index.add(1, id)
	}
	original := index.get(1).bits
	prepareBitmapForSearch(original)
	plan := prepareEqualityMutation(&index, roaring.BitmapOf(7, 8), map[int][]uint32{1: {7, 8, 7}}, []int{1})
	require.Same(t, original, index.get(1).bits)
	undo := plan()
	require.Same(t, original, index.get(1).bits)
	undo()
	require.Same(t, original, index.get(1).bits)

	plan = prepareEqualityMutation(&index, roaring.BitmapOf(7), map[int][]uint32{99: {7}}, []int{99})
	require.True(t, index.get(1).contains(7))
	require.Nil(t, index.get(99))
	undo = plan()
	require.False(t, index.get(1).contains(7))
	require.True(t, index.get(99).contains(7))
	require.True(t, original.Contains(7), "published source payload must remain immutable")
	undo()
	require.Same(t, original, index.get(1).bits)
	require.Nil(t, index.get(99))
}

func TestPreparedWildcardPreservesUnchangedSourceAndDefersPublication(t *testing.T) {
	original := roaring.BitmapOf(1, 7, 8, 20)
	prepareBitmapForSearch(original)
	current := original
	plan := prepareWildcardMutation(&current, roaring.BitmapOf(7, 8), []uint32{8, 7, 7})
	undo := plan()
	require.Same(t, original, current)
	undo()
	plan = prepareWildcardMutation(&current, roaring.BitmapOf(7), []uint32{9})
	require.Same(t, original, current)
	undo = plan()
	require.Equal(t, []uint32{1, 8, 9, 20}, current.ToArray())
	require.Equal(t, []uint32{1, 7, 8, 20}, original.ToArray())
	undo()
	require.Same(t, original, current)
}

func TestPreparedEqualityErasurePacksBeforeAddingNewKeys(t *testing.T) {
	index := newEqualityIndex[int](0)
	for key := range 300 {
		index.add(key, uint32(key))
	}
	removed := roaring.New()
	for key := range uint32(299) {
		removed.Add(key)
	}
	plan := prepareEqualityMutation(&index, removed, map[int][]uint32{1000: {0}}, []int{1000})
	require.Equal(t, 300, index.sets.Len())
	undo := plan()
	require.Equal(t, 2, index.sets.Len())
	require.True(t, index.get(299).contains(299))
	require.True(t, index.get(1000).contains(0))
	undo()
	require.Equal(t, 300, index.sets.Len())
	for key := range 300 {
		require.True(t, index.get(key).contains(uint32(key)))
	}
	require.Nil(t, index.get(1000))
}
