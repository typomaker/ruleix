package ruleix

import (
	"cmp"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestNativePreparationKeepsPublishedOwnershipMarkersReadOnly(t *testing.T) {
	getter := func(value int) (int, bool) { return value, value != 0 }
	equality := Include(getter).newState(&nodeIDAllocator{}, nil).(*eqRule[int, int, int])
	ordered := GreaterOrEqual(getter, cmp.Compare[int]).newState(&nodeIDAllocator{}, nil).(*orderedRule[int, int])
	for id := range uint32(40) {
		for _, key := range []int{0, 1, 2} {
			equality.insert(key, id)
			ordered.insert(key, id)
		}
	}
	equality.prepareSearch()
	ordered.prepareSearch()
	oldValues := equality.values.readonly()
	sources := []*roaring.Bitmap{equality.wildcard, oldValues.get(1).bits, oldValues.get(2).bits,
		ordered.wildcard, ordered.index.blocks[0].bits, ordered.index.exact(1), ordered.index.exact(2)}
	checksums := make([]uint64, len(sources))
	for n, bits := range sources {
		requirePreparedPosting(t, bits)
		checksums[n] = bits.Checksum()
	}
	var invalid atomic.Bool
	var reader sync.WaitGroup
	reader.Add(1)
	go func() {
		defer reader.Done()
		scratch := roaring.New()
		for range 500 {
			for _, bits := range sources {
				scratch.Clear()
				scratch.Or(bits) // Reads actual container ownership markers.
				if scratch.GetCardinality() != 40 {
					invalid.Store(true)
				}
				scratch.Remove(0)
			}
		}
	}()
	for range 30 {
		interner := newBitmapInterner()
		equality.internBitmaps(interner)
		ordered.internBitmaps(interner)
		equality.prepareSearch()
		ordered.prepareSearch()
	}
	reader.Wait()
	require.False(t, invalid.Load())
	for n, bits := range sources {
		require.Equal(t, checksums[n], bits.Checksum())
		requirePreparedPosting(t, bits)
	}
}

func TestPackedBoundsConversionKeepsBothOldHeaderVersions(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	for key := range 16 {
		index.insert(key, uint32(key))
	}
	index.prepareSearch()
	original := index
	side := &orderedRule[int, int]{index: index, dir: greaterThan, wildcard: roaring.New()}
	compactBetweenSide(side, 16)
	packed := side.index
	for key := range 16 {
		require.NotNil(t, original.blocks[0].items[key].bits)
		require.Nil(t, packed.blocks[0].items[key].bits)
	}
	other := *side
	rule := &betweenRule[int, int]{from: side, until: &other}
	rule.materializePackedBounds(newBitmapInterner())
	for key := range 16 {
		require.Nil(t, packed.blocks[0].items[key].bits)
		require.True(t, side.index.exact(key).Contains(uint32(key)))
		require.True(t, other.index.exact(key).Contains(uint32(key)))
		requirePreparedPosting(t, side.index.exact(key))
	}
}

func TestOrderedFittingDoesNotRecyclePublishedHeaderArrays(t *testing.T) {
	getter := func(value int) (int, bool) { return value, true }
	rule := GreaterOrEqual(getter, cmp.Compare[int]).newState(&nodeIDAllocator{}, nil).(*orderedRule[int, int])
	for value := 1; value <= 3; value++ {
		rule.insert(value, uint32(value))
	}
	rule.prepareSearch()
	first := rule.index.readonly()
	_, apply, ok := rule.prepareStreamingNext()
	require.True(t, ok)
	apply()
	require.Nil(t, rule.rebuildBlocks)
	second := rule.index.readonly()
	_, apply, ok = rule.prepareStreamingNext()
	require.True(t, ok)
	apply()
	require.Nil(t, rule.rebuildBlocks)
	require.Len(t, first.blocks[0].items, 3)
	require.Len(t, second.blocks[0].items, 2)
	for value := 1; value <= 3; value++ {
		require.True(t, first.exact(value).Contains(uint32(value)))
	}
	require.Equal(t, uint64(2), second.exact(1).GetCardinality())
	require.True(t, second.exact(3).Contains(3))
	require.Equal(t, uint64(3), rule.index.exact(1).GetCardinality())
}
