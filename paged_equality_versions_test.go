package ruleix

import (
	"fmt"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestEqualityPagesKeepPinnedPayloadsAndDictionaryAcrossPacking(t *testing.T) {
	for _, members := range []int{1, 6, 40} {
		t.Run(fmt.Sprint(members), func(t *testing.T) {
			index := newEqualityIndex[int](0)
			for key := range 8 {
				for n := range members {
					index.add(key, uint32(key*128+n))
				}
			}
			old := index.readonly()
			index.add(0, 9000)
			require.False(t, old.get(0).contains(9000))
			require.True(t, index.get(0).contains(9000))
			removed := roaring.BitmapOf(9000)
			for key := range 5 {
				for n := range members {
					removed.Add(uint32(key*128 + n))
				}
			}
			plan := planEqualityMutation(&index, removed, nil, nil)
			undo := plan.apply()
			require.Equal(t, 3, index.sets.Len())
			require.Nil(t, index.offsets, "packing may demote the current dictionary")
			for key := range 8 {
				set := old.get(key)
				require.NotNil(t, set)
				require.Equal(t, uint64(members), set.cardinality())
				for n := range members {
					require.True(t, set.contains(uint32(key*128+n)))
				}
			}
			undo()
			require.Equal(t, 8, index.sets.Len())
			require.True(t, index.get(0).contains(9000))
			require.False(t, old.get(0).contains(9000))
		})
	}
}

func TestFrozenEqualityUpdatePreservesOldSourceAndInvalidatesNewBinding(t *testing.T) {
	index := newEqualityIndex[int](0)
	for n := range uint32(40) {
		index.add(7, n)
	}
	set := index.sets.mutable(0)
	set.source, set.class = 99, 88
	index.dirtyBitmaps = nil
	old := index.readonly()
	index.add(7, 100)
	require.Equal(t, physicalSourceID(99), old.get(7).source)
	require.Equal(t, uint32(88), old.get(7).class)
	require.Zero(t, index.get(7).source)
	require.Zero(t, index.get(7).class)
	require.Equal(t, []uint32{0}, index.dirtyBitmaps.ToArray())
}

func TestEqualityCompactionRebindsAliasesWithoutOverwritingOldPayloads(t *testing.T) {
	index := newEqualityIndex[int](0)
	for n := uint32(10); n < 13; n++ {
		index.add(1, n)
	}
	bits := roaring.New()
	bits.AddRange(40, 80)
	index.assign(2, equalitySet{bits: bits})
	index.assign(3, equalitySet{bits: bits})
	old := index.readonly()
	cow := bits.GetCopyOnWrite()
	c := &idCompaction{slots: make([]uint32, 100), seen: make(map[*roaring.Bitmap]*roaring.Bitmap)}
	for n := range c.slots {
		c.slots[n] = uint32(n + 5)
	}
	compactEquality(c, &index)
	require.Same(t, index.get(2).bits, index.get(3).bits)
	require.NotSame(t, bits, index.get(2).bits)
	require.Equal(t, cow, bits.GetCopyOnWrite())
	require.True(t, bits.Contains(40))
	require.False(t, index.get(2).bits.Contains(40))
	require.True(t, index.get(2).bits.Contains(84))
	require.Equal(t, []uint32{10, 11, 12}, old.get(1).small)
	require.Equal(t, []uint32{15, 16, 17}, index.get(1).small)
	require.True(t, old.get(2).contains(40))
}
