package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func checkEqualityBitmapOffsets[K comparable](t *testing.T, index *equalityIndex[K]) {
	t.Helper()
	var want, got []*equalitySet
	for n := range index.sets.indices() {
		if index.sets.get(uint32(n)).bits != nil {
			want = append(want, index.sets.at(uint32(n)))
		}
	}
	index.visitBitmapSets(func(set *equalitySet) { got = append(got, set) })
	require.Equal(t, want, got)
	if index.bitmapReady {
		var offsets []uint32
		for n, set := range index.sets.all() {
			if set.bits != nil {
				offsets = append(offsets, uint32(n))
			}
		}
		if len(offsets) == 0 {
			require.Nil(t, index.bitmapOffsets)
		} else {
			require.Equal(t, offsets, index.bitmapOffsets.ToArray())
		}
	}
}

func TestEqualityBitmapOffsetsFollowPromotionPackingAndRollback(t *testing.T) {
	index := newEqualityIndex[int](0)
	for key := range 8 {
		index.add(key, uint32(key))
	}
	for id := uint32(8); id < 48; id++ {
		index.add(7, id)
	}
	checkEqualityBitmapOffsets(t, &index)
	require.Equal(t, []uint32{7}, index.bitmapOffsets.ToArray())
	undo := mutateEquality(&index, roaring.BitmapOf(0), nil, nil)
	checkEqualityBitmapOffsets(t, &index)
	require.Nil(t, index.get(0))
	require.Equal(t, []uint32{0}, index.bitmapOffsets.ToArray())
	require.True(t, index.get(7).contains(47))
	undo()
	checkEqualityBitmapOffsets(t, &index)
	require.True(t, index.get(0).contains(0))
	require.True(t, index.get(7).contains(47))
	removed := roaring.New()
	removed.AddRange(8, 48)
	// The restored key may be packed at a different offset; resolve it from keys.
	offset, _ := equalityMutationOffset(&index, 7)
	plan := planSelectedEqualityMutation(&index, removed, nil, nil, map[uint32]struct{}{offset: {}})
	restore := plan.apply()
	checkEqualityBitmapOffsets(t, &index)
	require.Nil(t, index.bitmapOffsets)
	require.True(t, index.get(7).contains(7))
	restore()
	checkEqualityBitmapOffsets(t, &index)
	require.NotNil(t, index.bitmapOffsets)
	index.eraseKeys(map[int]struct{}{7: {}})
	checkEqualityBitmapOffsets(t, &index)
	require.Nil(t, index.bitmapOffsets)
}

func TestEqualityBitmapOffsetsCoverForcedBitmapsAndUnions(t *testing.T) {
	index := newEqualityIndex[int](0)
	index.add(1, 1)
	index.addBitmap(1, 2)
	index.addSet(2, &equalitySet{bits: roaring.BitmapOf(3)})
	index.addSet(2, &equalitySet{single: 4})
	index.addSet(3, &equalitySet{single: 5})
	for id := uint32(6); id < 50; id++ {
		index.addSet(3, &equalitySet{single: id})
	}
	index.addSet(4, &equalitySet{bits: roaring.BitmapOf(99)})
	checkEqualityBitmapOffsets(t, &index)
	require.Equal(t, []uint32{0, 1, 2, 3}, index.bitmapOffsets.ToArray())
	index.assign(2, equalitySet{single: 3})
	checkEqualityBitmapOffsets(t, &index)
	index.eraseKeys(map[int]struct{}{1: {}, 3: {}, 4: {}})
	checkEqualityBitmapOffsets(t, &index)
	require.Nil(t, index.bitmapOffsets)
}

func TestEqualityBitmapOffsetsLiteralFallbackIsReadOnly(t *testing.T) {
	index := equalityIndex[int]{keys: [3]int{4}, count: 1,
		sets: versionedVectorFrom([]equalitySet{{bits: roaring.BitmapOf(2)}})}
	checkEqualityBitmapOffsets(t, &index)
	require.False(t, index.bitmapReady)
	index.ensureBitmapOffsets()
	require.True(t, index.bitmapReady)
	checkEqualityBitmapOffsets(t, &index)
	index.ensureBitmapOffsets()
	index.storeSet(0, equalitySet{single: 2})
	checkEqualityBitmapOffsets(t, &index)
}

func TestEqualitySourceCountExcludesInlineSets(t *testing.T) {
	index := newEqualityIndex[int](0)
	for key := range 10000 {
		index.add(key, uint32(key))
	}
	rule := &eqRule[int, int, int]{values: index, wildcard: roaring.New()}
	require.Equal(t, 1, rule.equalitySourceCount())
	for id := uint32(10000); id < 10040; id++ {
		rule.values.add(3, id)
	}
	require.Equal(t, 2, rule.equalitySourceCount())
	rule.internBitmaps(newBitmapInterner())
	var pairs []equalitySourcePair
	rule.visitEqualitySources(func(pair equalitySourcePair) { pairs = append(pairs, pair) })
	require.Len(t, pairs, 2)
	rule.assignEqualityClasses(map[equalitySourcePair]uint32{pairs[0]: 1, pairs[1]: 2})
	require.EqualValues(t, 2, rule.values.get(3).class)
	require.Zero(t, rule.values.get(4).class)
}
