package ruleix

import (
	"cmp"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestOrderedCompactionPreservesOldBlocksAndPayloads(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	for key := range 200 {
		for member := range 40 {
			index.insert(key, uint32(key*40+member))
		}
	}
	index.prepareSearch()
	old := index
	prefix := append([]uint64(nil), old.blockPrefix...)
	c := &idCompaction{slots: make([]uint32, 8000), seen: make(map[*roaring.Bitmap]*roaring.Bitmap)}
	for n := range c.slots {
		c.slots[n] = uint32(n + 7)
	}
	compactOrdered(c, &index)
	require.Equal(t, prefix, old.blockPrefix)
	require.Nil(t, index.blockPrefix)
	for key := range 200 {
		before, after := old.exact(key), index.exact(key)
		require.NotSame(t, before, after)
		require.True(t, before.Contains(uint32(key*40)))
		require.True(t, after.Contains(uint32(key*40+7)))
		require.Equal(t, uint64(40), before.GetCardinality())
	}
	for bi := range index.blocks {
		require.NotSame(t, old.blocks[bi].bits, index.blocks[bi].bits)
		require.True(t, old.blocks[bi].bits.GetCopyOnWrite())
	}
}

func TestOrderedCompactionRekeysPackedSingletonMetadata(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	for key := range 16 {
		index.insert(key, uint32(key))
	}
	index.prepareSearch()
	ids := make([]uint32, 16)
	for n, item := range index.blocks[0].items {
		ids[n] = uint32(n)
		item.bits = nil
	}
	first := index.blocks[0].items[0]
	index.singletons = map[*orderedItem[int]][]uint32{first: ids}
	old := index
	c := &idCompaction{slots: make([]uint32, 16), seen: make(map[*roaring.Bitmap]*roaring.Bitmap)}
	for n := range c.slots {
		c.slots[n] = uint32(n + 7)
	}
	compactOrdered(c, &index)
	nextFirst := index.blocks[0].items[0]
	require.NotSame(t, first, nextFirst)
	_, retainedOldKey := index.singletons[first]
	require.False(t, retainedOldKey)
	for n := range 16 {
		require.Equal(t, uint32(n), old.singletons[first][n])
		require.Equal(t, uint32(n+7), index.singletons[nextFirst][n])
	}
	index.hydrateBlock(&index.blocks[0])
	for key := range 16 {
		require.True(t, index.exact(key).Contains(uint32(key+7)))
		require.Nil(t, old.blocks[0].items[key].bits)
	}
	require.Contains(t, old.singletons, first)
}
