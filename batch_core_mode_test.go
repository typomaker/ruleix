package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A non-Typed group must use the Local kernel rather than silently applying
// mask capabilities that its caller did not select. Public Local calls already
// bypass grouping; this tests the kernel boundary independently.
func TestBatchCoreGroupLocalFallback(t *testing.T) {
	rows := []batchFixture{{group: 1, store: 4}, {group: 1, store: 8}, {group: 2, store: 4}}
	schema := All(Include(func(v batchFixture) (int, bool) { return v.group, true }),
		Include(func(v batchFixture) (int, bool) { return v.store, true }))
	index, err := New[batchFixture, int](schema).Build(Zip(rows, []int{10, 20, 30}))
	require.NoError(t, err)
	conditions := []batchFixture{rows[0], rows[0]}
	root := index.root.(*allRule[batchFixture])
	anchor, source, _ := batchAnchor(root, conditions[0], nil)
	posting := source.candidateMaskPosting(conditions[0])
	for _, mode := range []batchStrategy{batchLocal, 255} {
		context := index.batchContext(len(conditions))
		found := [][]int{{-7}, {-7}}
		var work batchWork
		matched := index.searchBatchGroup(root, &context, conditions, found, []int{0, 1}, posting,
			anchor, mode, new(batchScratch), &work)
		context.close()
		require.True(t, matched)
		require.Equal(t, [][]int{{-7, 10}, {-7, 10}}, found)
		require.Equal(t, uint64(2), work.fallbackOffers)
	}
}
