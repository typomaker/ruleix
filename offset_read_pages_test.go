package ruleix

import (
	"hash/maphash"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

func TestOffsetFreezeNormalizesShortPageWithoutChangingKeys(t *testing.T) {
	edit := (persistentOffsets[int]{}).Edit()
	edit.Reserve(1000)
	groupOf := func(key int) uint32 { return uint32(maphash.Comparable(edit.view.seed, key)>>7) & edit.view.mask }
	key := 0
	for groupOf(key) != 199 {
		key++
	}
	keys := []int{key}
	edit.Set(key, 0)
	var counts [200]uint8
	counts[199] = 1
	for len(keys) < 1000 {
		key++
		group := groupOf(key)
		if group >= uint32(len(counts)) || counts[group] == 5 {
			continue
		}
		edit.Set(key, uint32(len(keys)))
		keys = append(keys, key)
		counts[group]++
	}
	require.Equal(t, 200, cap(edit.groups.view.page(0).items))
	view := edit.Freeze()
	require.Len(t, view.readPages, 1)
	require.Equal(t, vectorPageSize, cap(view.groups.page(0).items))
	require.Equal(t, uint64(len(keys)), view.Len())
	for i, key := range keys {
		value, found := view.Get(key)
		require.True(t, found)
		require.Equal(t, uint32(i), value)
	}
}

func TestOffsetReadPagesShareDataAndKeepPublishedLookups(t *testing.T) {
	edit := (persistentOffsets[int]{}).Edit()
	edit.Reserve(5000)
	for i := range 5000 {
		edit.Set(i, uint32(i))
	}
	first := edit.Freeze()
	require.Len(t, first.readPages, 4)
	require.Same(t, &first.groups.page(0).items[0], &first.readPages[0][0])
	changed := first.Edit()
	require.Nil(t, changed.view.readPages)
	changed.Set(100, 999)
	current := changed.current()
	value, found := current.Get(100)
	require.True(t, found)
	require.Equal(t, uint32(999), value)
	old, found := first.Get(100)
	require.True(t, found)
	require.Equal(t, uint32(100), old)
	second := changed.Freeze()
	require.NotEmpty(t, second.readPages)
	value, found = second.Get(100)
	require.True(t, found)
	require.Equal(t, uint32(999), value)
	_, found = second.Get(-1)
	require.False(t, found)
}

func TestOffsetReadPagesSkipSparseAndShortAllocations(t *testing.T) {
	var empty persistentOffsets[int]
	empty.prepareReadPages()
	require.Nil(t, empty.readPages)
	groups := (persistentVector[offsetGroup[int]]{}).Edit()
	groups.Set(2000, offsetGroup[int]{})
	sparse := persistentOffsets[int]{groups: groups.Freeze()}
	sparse.prepareReadPages()
	require.Nil(t, sparse.readPages)
	short := persistentOffsets[int]{groups: versionedVectorFrom([]offsetGroup[int]{{}}).frozen}
	short.prepareReadPages()
	require.Nil(t, short.readPages)
}

func TestOffsetQuartetsKeepKeyStorageCompact(t *testing.T) {
	require.Equal(t, uintptr(208), 2*unsafe.Sizeof(offsetGroup[uint64]{}))
	require.Equal(t, uintptr(336), 2*unsafe.Sizeof(offsetGroup[[16]byte]{}))
	require.Equal(t, uintptr(336), 2*unsafe.Sizeof(offsetGroup[string]{}))
	require.Equal(t, uintptr(144), 2*unsafe.Sizeof(offsetGroup[uint32]{}))
	require.Equal(t, uintptr(112), 2*unsafe.Sizeof(offsetGroup[uint16]{}))
	require.Equal(t, uintptr(96), 2*unsafe.Sizeof(offsetGroup[uint8]{}))
	require.Equal(t, uintptr(128), 2*unsafe.Sizeof(offsetGroup[[3]byte]{}))
}
