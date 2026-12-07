package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A dispersed prefix admits hashing; later collisions still need exact identity
// checks. An all-colliding prefix now deliberately keeps the ordinary loop.
func TestRedundantGroupingResolvesLateCollisions(t *testing.T) {
	schema := All(Include(func(v [2]int) (int, bool) { return v[0], true }),
		Include(func(v [2]int) (int, bool) { return v[1], true }))
	data := make([][2]int, 32768)
	ids := make([]int, len(data))
	for i := range data {
		data[i], ids[i] = [2]int{i, 0}, i
	}
	index, err := New[[2]int, int](schema).Build(Zip(data, ids))
	require.NoError(t, err)
	source := index.root.(*allRule[[2]int]).children[0].(candidateMaskSource[[2]int])
	var buckets [256][]int
	for key, value := range data {
		bucket := batchPostingGroupBucket(source.candidateMaskPosting(value))
		buckets[bucket] = append(buckets[bucket], key)
	}
	heavy := 0
	for bucket := range buckets {
		if len(buckets[bucket]) > len(buckets[heavy]) {
			heavy = bucket
		}
	}
	require.GreaterOrEqual(t, len(buckets[heavy]), 112)
	var keys []int
	for bucket, values := range buckets {
		if bucket != heavy && len(values) != 0 {
			keys = append(keys, values[0])
		}
		if len(keys) == 16 {
			break
		}
	}
	require.Len(t, keys, 16)
	keys = append(keys, buckets[heavy][:112]...)
	query := make([][2]int, len(keys))
	found := make([][]int, len(keys))
	for row, key := range keys {
		query[row], found[row] = [2]int{key, 0}, []int{-1}
	}
	require.True(t, index.Search(query, found))
	for row, key := range keys {
		require.Equal(t, []int{-1, key}, found[row])
	}
}
