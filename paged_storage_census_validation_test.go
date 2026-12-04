package ruleix

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

func TestPagedStorageCensusDeduplicatesPublishedPages(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 300), make([][]syncConstraint, 300)
	for i := range ids {
		ids[i], rows[i] = i, []syncConstraint{{a: i}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	stats := ix.TestPagedStorageCensus()
	require.Equal(t, uint64(2), stats["paged-id-pages"])
	require.Equal(t, uint64(2), stats["paged-record-pages"])
	require.Positive(t, stats["native-offset-maps"])
	require.Equal(t, uint64(2*unsafe.Sizeof((*[vectorPageSize]int)(nil))), stats["paged-id-read-directory-B"])
	require.Equal(t, uint64(unsafe.Sizeof([vectorPageSize]int{})), stats["paged-id-read-tail-B"])
	require.Equal(t, uint64(300), stats["paged-id-data-capacity"])
	require.Equal(t, uint64(300), stats["paged-id-data-length"])
	require.Zero(t, stats["paged-id-editor-B"])
	require.Positive(t, stats["published-index-header-B"])
	require.Positive(t, stats["request-read-scratch-B"])
}

func TestPagedStorageCensusIncludesPrivateAndSharedRoots(t *testing.T) {
	var values versionedVector[int]
	for i := range 300 {
		values.append(i)
	}
	old := values.freezeForReads()
	values.set(0, -1)
	c := &pagedStorageCensus{seen: make(map[any]bool), stats: make(map[string]uint64)}
	censusVersionedVector(c, "test-", &values)
	censusVersionedVector(c, "test-", &old)
	require.Equal(t, uint64(3), c.stats["test-pages"])
	require.Equal(t, uint64(576), c.stats["test-data-capacity"])
	require.Positive(t, c.stats["test-editor-B"])
	require.Equal(t, uint64(2), c.stats["paged-owner-tokens"])
	before := c.stats["test-data-capacity-B"]
	censusVersionedVector(c, "test-", &old)
	require.Equal(t, before, c.stats["test-data-capacity-B"])
	var index equalityIndex[int]
	index.offsets = newVersionedOffsets[int](100)
	for key := range nativeOffsetLimit + 1 {
		index.offsets.put(key, uint32(key))
	}
	censusEqualityStorage(c, &index)
	require.Positive(t, c.stats["paged-offset-vector-editor-B"])
	require.Positive(t, c.stats["paged-offset-data-capacity-B"])
}
