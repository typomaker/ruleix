package ruleix

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestEqualityPinnedVersionWhileWriterReplacesAndPacks(t *testing.T) {
	for _, members := range []int{1, 6, 40} {
		index := newEqualityIndex[int](0)
		for key := range 96 {
			for n := range members {
				index.add(key, uint32(key*128+n))
			}
		}
		index.visitBitmapSets(func(set *equalitySet) { prepareBitmapForSearch(set.bits) })
		old := index.readonly()
		var invalid atomic.Bool
		var readers sync.WaitGroup
		start := make(chan struct{})
		for range 4 {
			readers.Add(1)
			go func() {
				defer readers.Done()
				<-start
				for range 20 {
					for key := range 96 {
						set := old.get(key)
						if set == nil || set.cardinality() != uint64(members) || !set.contains(uint32(key*128)) {
							invalid.Store(true)
						}
					}
				}
			}()
		}
		close(start)
		for key := range 96 {
			index.add(key, uint32(20000+key))
		}
		removed := roaring.New()
		removed.AddRange(0, 13000)
		removed.AddRange(20000, 20096)
		plan := planEqualityMutation(&index, removed, nil, nil)
		plan.apply()
		require.Zero(t, index.sets.Len())
		for key := range 96 {
			index.add(key+100, uint32(key))
		}
		readers.Wait()
		require.False(t, invalid.Load())
		require.Nil(t, old.get(100))
	}
}
