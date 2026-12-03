package ruleix

import (
	"cmp"
	"sync"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

// Concurrent cloning deliberately exercises Roaring's COW flag reads. Calling
// Clone on the source would write those flags even when already prepared.
func TestOrderedPrivateBuildClonesKeepPublishedSourcesReadOnly(t *testing.T) {
	for _, packed := range []bool{false, true} {
		index := newOrderedIndex(cmp.Compare[int])
		index.insertPosting(1, snapshotPostingFixture())
		index.insertPosting(2, snapshotPostingFixture())
		index.prepareSearch()
		if packed {
			// A compact directory can coexist with ordinary bitmap-backed blocks.
			first := &orderedItem[int]{value: 3}
			index.blocks = append(index.blocks, orderedBlock[int]{
				items: []*orderedItem[int]{first, {value: 4}},
				bits:  roaring.BitmapOf(200000, 200001),
			})
			prepareBitmapForSearch(index.blocks[1].bits)
			index.singletons = map[*orderedItem[int]][]uint32{first: {200000, 200001}}
		}
		source := index.blocks[0].items[0].bits
		checksum := source.Checksum()
		var workers sync.WaitGroup
		for range 4 {
			workers.Add(1)
			go func() {
				defer workers.Done()
				for range 20 {
					copyIndex := index.cloneBuild()
					copyIndex.blocks[0].items[0].bits.RemoveRange(0, 10000)
				}
			}()
		}
		workers.Wait()
		require.Equal(t, checksum, source.Checksum())
		require.True(t, source.Contains(0))
	}
}
