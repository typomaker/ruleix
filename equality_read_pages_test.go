package ruleix

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadOnlyEqualityCachesRecordsWithoutChangingNativeAccess(t *testing.T) {
	ix, err := New[int, int](Include(func(value int) (int, bool) { return value, true })).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 5000), make([][]int, 5000)
	for i := range ids {
		ids[i], rows[i] = i, []int{i}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	native := ix.writeRoot.(*eqRule[int, int, int])
	old := ix.currentReadView()
	read := old.root.(*eqRule[int, int, int])
	require.Nil(t, native.values.sets.readPages)
	require.NotEmpty(t, read.values.sets.readPages)
	require.Same(t, native.values.sets.at(0), read.values.sets.at(0))
	require.Panics(t, func() { read.values.sets.at(5000) })
	require.NoError(t, ix.Upsert([]int{2500, 4999}, [][]int{{9000}, nil}))
	queries := []int{2500, 4999, 9000}
	found := make([][]int, len(queries))
	require.True(t, old.Search(queries, found))
	require.Equal(t, [][]int{{2500}, {4999}, nil}, found)
	found = make([][]int, len(queries))
	require.True(t, ix.Search(queries, found))
	require.Equal(t, [][]int{nil, nil, {2500}}, found)
	require.Nil(t, native.values.sets.readPages)
	stats := ix.TestPagedStorageCensus()
	require.Positive(t, stats["paged-record-read-directory-B"])
}

func TestReadOnlyEqualityCachesSmallRecordTables(t *testing.T) {
	for _, size := range []int{31, 32, 64, 255, 256, 257} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			index := newEqualityIndex[int](size)
			for key := range size {
				index.add(key, uint32(key))
			}
			old := index.readonly()
			require.Equal(t, size >= 32, old.sets.readPages != nil)
			require.Nil(t, index.sets.readPages)
			index.add(0, uint32(size))
			index.add(size, uint32(size))
			next := index.readonly()
			for key := range size {
				require.Equal(t, uint64(1), old.get(key).cardinality())
				require.True(t, old.get(key).contains(uint32(key)))
			}
			require.Nil(t, old.get(size))
			require.Equal(t, uint64(2), next.get(0).cardinality())
			require.True(t, next.get(size).contains(uint32(size)))
		})
	}
}
