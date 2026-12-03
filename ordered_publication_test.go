package ruleix

import (
	"cmp"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestOrderedInterningDetachesHeadersAndKeepsPinnedReaders(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	index.insertPosting(1, roaring.BitmapOf(3, 5))
	index.insertPosting(2, roaring.BitmapOf(3, 5))
	index.prepareSearch()
	old := index
	canonical := roaring.BitmapOf(3, 5)
	prepareBitmapForSearch(canonical)
	interner := newBitmapInterner()
	interner.intern(&canonical)
	previousAggregate := old.blocks[0].bits
	previousFirst := old.blocks[0].items[0]
	var invalid atomic.Bool
	var reader sync.WaitGroup
	reader.Add(1)
	go func() {
		defer reader.Done()
		for range 1000 {
			if old.blocks[0].bits != previousAggregate || old.blocks[0].items[0] != previousFirst ||
				!old.exact(1).Contains(3) || old.estimateCardinality(2, true, true) != 2 {
				invalid.Store(true)
			}
		}
	}()
	for range 100 {
		index.internBitmaps(interner)
	}
	reader.Wait()
	require.False(t, invalid.Load())
	require.Same(t, canonical, index.blocks[0].bits)
	require.Same(t, canonical, index.exact(1))
	require.Same(t, canonical, index.exact(2))
	require.NotSame(t, previousFirst, index.blocks[0].items[0])
	require.NotSame(t, previousFirst.bits, canonical)
}

func TestOrderedSingletonPreparationDetachesOnlyReboundHeader(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	index.insert(1, 7)
	old := index
	aggregate, posting := old.blocks[0].bits, old.blocks[0].items[0].bits
	require.NotSame(t, aggregate, posting)
	prepareBitmapForSearch(aggregate)
	prepareBitmapForSearch(posting)
	prepared := &bitmapSearchPreparation{
		reuse: true,
		done:  make(map[*roaring.Bitmap]struct{}),
		published: map[*roaring.Bitmap]bitmapSourceState{
			aggregate: newBitmapSourceState(bitmapFingerprint{}, true),
			posting:   newBitmapSourceState(bitmapFingerprint{}, true),
		},
	}
	index.prepareSearchWith(prepared)
	require.Same(t, aggregate, old.blocks[0].bits)
	require.Same(t, posting, index.blocks[0].bits)
	require.Same(t, old.blocks[0].items[0], index.blocks[0].items[0])
	currentHeader := &index.blocks[0]
	index.prepareSearchWith(prepared)
	require.Same(t, currentHeader, &index.blocks[0], "unchanged bindings keep the header slice")
	index.internBitmaps(newBitmapInterner())
	require.Same(t, currentHeader, &index.blocks[0], "identity interning must not copy headers")
}
