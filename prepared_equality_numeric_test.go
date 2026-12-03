package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestNumericEqualityPlanSurvivorsAndRollback(t *testing.T) {
	for _, size := range []int{3, 64} {
		index := newEqualityIndex[int](size)
		before := make(map[int][]uint32)
		for key := range size {
			index.add(key, uint32(key))
			index.add(key, uint32(key+1000))
			before[key] = []uint32{uint32(key), uint32(key + 1000)}
		}
		offset, _ := equalityMutationOffset(&index, 1)
		// The added zero key must not be mistaken for an unknown selected key.
		added := map[int][]uint32{0: {2000}, size + 1: {3000}}
		removed := roaring.BitmapOf(1)
		plan := planSelectedEqualityMutation(&index, removed, added, []int{0, size + 1}, map[uint32]struct{}{offset: {}})
		require.True(t, plan.numeric)
		expected := make(map[int][]uint32)
		for key, ids := range before {
			expected[key] = append([]uint32(nil), ids...)
		}
		expected[1] = []uint32{1001}
		expected[0] = append(expected[0], 2000)
		expected[size+1] = []uint32{3000}
		assertEqualityPlanContents(t, &index, before)
		undo := plan.apply()
		assertEqualityPlanContents(t, &index, expected)
		undo()
		assertEqualityPlanContents(t, &index, before)
	}
}

func TestNumericEqualityPlanMergeNoopAndEraseFallback(t *testing.T) {
	index := newEqualityIndex[int](64)
	for key := range 64 {
		index.add(key, uint32(key))
	}
	offset, _ := equalityMutationOffset(&index, 63)
	selected := map[uint32]struct{}{offset: {}}
	removed := roaring.BitmapOf(63)
	unchanged := planSelectedEqualityMutation(&index, removed, map[int][]uint32{63: {63}}, []int{63}, selected)
	require.True(t, unchanged.numeric)
	require.Empty(t, unchanged.entries)
	unchanged.apply()()
	changed := planSelectedEqualityMutation(&index, removed, map[int][]uint32{63: {1000}}, []int{63}, selected)
	require.True(t, changed.numeric)
	require.Len(t, changed.entries, 1)
	undo := changed.apply()
	require.True(t, index.get(63).contains(1000))
	undo()
	require.True(t, index.get(63).contains(63))
	deleted := planSelectedEqualityMutation(&index, removed, nil, nil, selected)
	require.False(t, deleted.numeric)
	undo = deleted.apply()
	require.Nil(t, index.get(63))
	undo()
	require.True(t, index.get(63).contains(63))
}
