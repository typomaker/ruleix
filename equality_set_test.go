package ruleix

import (
	"testing"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestEqualitySetTransitions(t *testing.T) {
	set := newEqualitySet(1)
	require.Equal(t, uint64(1), set.cardinality())
	require.Nil(t, set.smallIDs())
	require.Nil(t, set.bits)

	for id := uint32(2); id <= equalityArrayLimit; id++ {
		set.add(id)
	}
	require.Len(t, set.smallIDs(), equalityArrayLimit)
	require.Nil(t, set.bits)
	require.Equal(t, uint64(equalityArrayLimit), set.cardinality())

	set.add(equalityArrayLimit + 1)
	require.Nil(t, set.smallIDs())
	require.NotNil(t, set.bits)
	require.Equal(t, uint64(equalityArrayLimit+1), set.cardinality())

	dst := roaring.New()
	set.addTo(dst)
	require.Equal(t, equalityArrayLimit+1, int(dst.GetCardinality()))
}

func TestEqualitySetAddToForCompactRepresentations(t *testing.T) {
	for _, ids := range [][]uint32{{7}, {1, 3, 9}} {
		set := newEqualitySet(ids[0])
		for _, id := range ids[1:] {
			set.add(id)
		}
		dst := roaring.New()
		set.addTo(dst)
		require.Equal(t, ids, dst.ToArray())
	}
}

func TestEqualityIndexPromotesInlineValuesToMap(t *testing.T) {
	index := newEqualityIndex[int](4)
	index.add(10, 1)
	index.add(20, 2)
	index.add(30, 3)
	require.Nil(t, index.offsets)

	index.add(40, 4)
	require.NotNil(t, index.offsets)
	for value, id := range map[int]uint32{10: 1, 20: 2, 30: 3, 40: 4} {
		require.True(t, index.get(value).contains(id))
	}
	require.Nil(t, index.get(50))
}

func BenchmarkEqualityPostingSearch(b *testing.B) {
	adaptive := newEqualitySet(42)
	legacy := roaring.New()
	legacy.Add(42)
	for id := uint32(142); id < 10_000; id += 100 {
		adaptive.add(id)
		legacy.Add(id)
	}
	bench := func(b *testing.B, add func(*roaring.Bitmap)) {
		dst := roaring.New()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			dst.Clear()
			add(dst)
		}
	}
	b.Run("Adaptive", func(b *testing.B) { bench(b, adaptive.addTo) })
	b.Run("Roaring", func(b *testing.B) { bench(b, func(dst *roaring.Bitmap) { dst.Or(legacy) }) })
}

func TestShortPostingStorage(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) == 8 {
		// ruleix_exactgrid embeds a slice header for experimental cell masks.
		// The production build embeds an empty struct and stays at 32 bytes.
		require.Equal(t, uintptr(32)+unsafe.Sizeof(cellMask{}), unsafe.Sizeof(equalitySet{}))
	}
	set := newEqualitySet(100)
	for id := uint32(1); id < equalityArrayLimit; id++ {
		set.add(id)
		ids := set.smallIDs()
		require.Equal(t, len(ids), cap(ids))
		require.Equal(t, id, ids[id-1])
		require.Equal(t, uint32(100), ids[id])
		require.True(t, set.contains(id))
		require.GreaterOrEqual(t, set.capacity, set.size)
		clone := set.clone()
		require.Equal(t, ids, clone.smallIDs())
		require.NotSame(t, set.data, clone.data)
		clone.add(0)
		require.False(t, set.contains(0))
	}
	set.add(0)
	require.Nil(t, set.data)
	require.Zero(t, set.capacity)
	require.Zero(t, set.size)
	require.True(t, set.contains(100))
}

func TestEqualityInlineGrowth(t *testing.T) {
	index := newEqualityIndex[int](0)
	index.add(1, 10)
	require.Equal(t, 1, cap(index.sets))
	index.add(2, 20)
	require.GreaterOrEqual(t, cap(index.sets), len(index.keys))
	first := index.get(1)
	index.addSet(3, newEqualitySet(30))
	require.Same(t, first, index.get(1))
	index.add(4, 40)
	for key := 1; key <= 4; key++ {
		require.True(t, index.get(key).contains(uint32(key*10)))
	}
}
