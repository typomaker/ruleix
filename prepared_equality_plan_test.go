package ruleix

import (
	"fmt"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

//nolint:gocognit // Keep the independent membership oracle adjacent to packing and rollback.
func TestEqualityPlanOffsetsSurvivePackingAndRollback(t *testing.T) {
	cases := []struct {
		size                       int
		deleted, changed, inserted []int
	}{
		{64, nil, []int{1, 63}, []int{100, 101}},
		{64, []int{0, 1, 3, 62}, []int{63}, []int{100}},
		{6, []int{0, 1, 2, 3}, []int{4, 5}, []int{100}},
		{3, []int{0}, []int{2}, []int{100}},
		{6, []int{0, 1, 2, 3, 4, 5}, nil, []int{100}},
	}
	for n, tc := range cases {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			index := newEqualityIndex[int](128)
			before := make(map[int][]uint32)
			for key := range tc.size {
				index.add(key, uint32(key))
				index.add(key, uint32(key+1000))
				before[key] = []uint32{uint32(key), uint32(key + 1000)}
			}
			removed, added := roaring.New(), map[int][]uint32{}
			for _, key := range tc.deleted {
				removed.Add(uint32(key))
				removed.Add(uint32(key + 1000))
			}
			var addedKeys []int
			for _, key := range tc.changed {
				removed.Add(uint32(key))
				added[key] = []uint32{uint32(key + 2000)}
				addedKeys = append(addedKeys, key)
			}
			for _, key := range tc.inserted {
				added[key] = []uint32{uint32(key + 2000)}
				addedKeys = append(addedKeys, key)
			}
			expected := make(map[int][]uint32)
			for key, ids := range before {
				for _, id := range ids {
					if !removed.Contains(id) {
						expected[key] = append(expected[key], id)
					}
				}
			}
			for key, ids := range added {
				expected[key] = append(expected[key], ids...)
			}
			plan := planEqualityMutation(&index, removed, added, addedKeys)
			assertEqualityPlanContents(t, &index, before)
			for _, entry := range plan.entries {
				if entry.existed {
					require.Same(t, index.get(entry.key), index.sets.at(entry.offset))
				}
			}
			undo := plan.apply()
			assertEqualityPlanContents(t, &index, expected)
			undo()
			assertEqualityPlanContents(t, &index, before)
		})
	}
}

func assertEqualityPlanContents(t *testing.T, index *equalityIndex[int], expected map[int][]uint32) {
	t.Helper()
	require.Equal(t, len(expected), index.sets.Len())
	for key, ids := range expected {
		set := index.get(key)
		require.NotNil(t, set)
		actual := roaring.New()
		set.addTo(actual)
		require.Equal(t, roaring.BitmapOf(ids...).ToArray(), actual.ToArray(), "key %d", key)
	}
}
