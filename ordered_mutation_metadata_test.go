package ruleix

import (
	"cmp"
	"testing"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func mutateOrderedMetadataForTest(index *orderedIndex[int], removed *roaring.Bitmap,
	added []orderedAddition[int], ranges bool,
) func() {
	old := *index
	mutateOrdered(index, removed, added, lessThan, false)
	prepareOrderedMutationMetadata(&old, index, ranges)
	return func() { *index = old }
}

func TestOrderedMutationReusesEqualAggregateAndMetadata(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	for value := range 256 {
		for id := range uint32(64) {
			index.insertWithDuplicateCheck(value, id, true)
		}
	}
	index.prepareSearch()
	old := index
	oldMembers := old.blocks[0].bits.ToArray()
	undo := mutateOrderedMetadataForTest(&index, roaring.BitmapOf(7),
		[]orderedAddition[int]{{10, 7}, {70, 7}, {200, 7}}, false)
	require.Len(t, index.blocks, len(old.blocks))
	for bi := range index.blocks {
		require.Same(t, old.blocks[bi].bits, index.blocks[bi].bits)
	}
	require.Same(t, &old.blockPrefix[0], &index.blockPrefix[0])
	require.Same(t, &old.routing.blocks[0], &index.routing.blocks[0])
	require.True(t, index.metadataPrepared)
	require.False(t, index.exact(20).Contains(7))
	require.True(t, index.exact(10).Contains(7))
	require.Equal(t, oldMembers, old.blocks[0].bits.ToArray())
	prefix := index.blockPrefix
	index.prepareSearchWith(&bitmapSearchPreparation{reuse: true, done: make(map[*roaring.Bitmap]struct{})})
	require.Same(t, &prefix[0], &index.blockPrefix[0])
	undo()
	require.True(t, index.metadataPrepared)
	require.True(t, index.exact(20).Contains(7))
}

func TestOrderedMutationUpdatesCardinalityAndRoutingBounds(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	for value := range 200 {
		index.insert(value, uint32(value))
	}
	index.prepareSearch()
	old := index
	require.Equal(t, []uint64{0, 64, 128, 200}, old.blockPrefix)
	undo := mutateOrderedMetadataForTest(&index, roaring.BitmapOf(0), []orderedAddition[int]{{999, 0}},
		false)
	require.Equal(t, []uint64{0, 63, 127, 200}, index.blockPrefix)
	require.Equal(t, []uint64{0, 64, 128, 200}, old.blockPrefix)
	require.NotSame(t, &old.blockPrefix[0], &index.blockPrefix[0])
	wantMin, ok := orderedRoutingKey(1)
	require.True(t, ok)
	require.Equal(t, wantMin, index.routing.min)
	require.EqualValues(t, 333, index.routing.width)
	require.Equal(t, []int{0, 2, 2}, index.routing.blocks)
	require.NotSame(t, &old.routing.blocks[0], &index.routing.blocks[0])
	require.True(t, index.metadataPrepared)
	require.Same(t, old.blocks[1].bits, index.blocks[1].bits)
	undo()
	require.Equal(t, old.blockPrefix, index.blockPrefix)
}

func TestOrderedMutationHandlesEmptyAndUnpreparedMetadata(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	for value := range 20 {
		index.insert(value, uint32(value))
	}
	require.False(t, index.metadataPrepared)
	mutateOrderedMetadataForTest(&index, roaring.BitmapOf(0), []orderedAddition[int]{{30, 0}},
		false)
	require.True(t, index.metadataPrepared)
	require.Equal(t, []uint64{0, 20}, index.blockPrefix)
	removed := roaring.New()
	removed.AddRange(0, 20)
	mutateOrderedMetadataForTest(&index, removed, nil, true)
	require.Empty(t, index.blocks)
	require.Empty(t, index.rangeBlocks)
	require.Equal(t, []uint64{0}, index.blockPrefix)
	require.True(t, index.metadataPrepared)
	require.True(t, index.rangesPrepared)
	index.prepareRangeSearchWith(&bitmapSearchPreparation{reuse: true, done: make(map[*roaring.Bitmap]struct{})})
	require.Empty(t, index.rangeBlocks)
}

func TestOrderedMetadataFlagsUseExistingHeaderPadding(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("64-bit header baseline")
	}
	// The previous 64-bit ordered header was 168 bytes. Readiness flags must
	// occupy its existing padding, rather than enlarging every operator index.
	require.EqualValues(t, 168, unsafe.Sizeof(orderedIndex[int]{}))
}
