package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRedundantGroupingResolvesCollisionsAtChunkBoundary(t *testing.T) {
	schema := All(Include(func(v [2]int) (int, bool) { return v[0], true }),
		Include(func(v [2]int) (int, bool) { return v[1], true }))
	data := make([][2]int, 32768)
	external := make([]int, len(data))
	for i := range data {
		data[i] = [2]int{i, 0}
		external[i] = i
	}
	index, err := New[[2]int, int](schema).Build(Zip(data, external))
	require.NoError(t, err)
	root := index.root.(*allRule[[2]int])
	require.True(t, root.narrowMaskPrepared)
	source := root.children[0].(candidateMaskSource[[2]int])
	var buckets [256][]int
	for i := range data {
		posting := source.candidateMaskPosting(data[i])
		bucket := batchPostingGroupBucket(posting)
		buckets[bucket] = append(buckets[bucket], i)
	}
	var keys []int
	for _, bucket := range buckets {
		if len(bucket) >= 128 {
			keys = bucket[:128]
			break
		}
	}
	require.Len(t, keys, 128)
	query := make([][2]int, 128)
	found := make([][]int, len(query))
	for i, key := range keys {
		query[i] = [2]int{key, 0}
		found[i] = []int{-1}
	}
	for range 2 {
		for i := range found {
			found[i] = found[i][:1]
		}
		require.True(t, index.Search(query, found))
		for i, key := range keys {
			require.Equal(t, []int{-1, key}, found[i])
		}
	}
}
