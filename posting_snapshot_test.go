package ruleix

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func snapshotPostingFixture() *roaring.Bitmap {
	bits := roaring.New()
	bits.AddRange(0, 10000)
	bits.RunOptimize()
	for id := uint32(65536); id < 131072; id += 2 {
		bits.Add(id)
	}
	bits.Add(131077)
	return bits
}

func TestPostingSnapshotKeepsSourceImmutable(t *testing.T) {
	for _, mode := range []string{"ordinary", "cow-unmarked", "published"} {
		t.Run(mode, func(t *testing.T) {
			source := snapshotPostingFixture()
			if mode == "cow-unmarked" {
				source.SetCopyOnWrite(true)
			}
			if mode == "published" {
				prepareBitmapForSearch(source)
			}
			checksum, count := source.Checksum(), source.GetCardinality()
			cow := source.GetCopyOnWrite()
			prepared := snapshotPosting(source)
			require.True(t, prepared.GetCopyOnWrite())
			require.True(t, source.Equals(prepared))
			prepared.RemoveRange(0, 10000)
			prepared.Add(65537)
			prepared.Remove(131077)
			require.Equal(t, count, source.GetCardinality())
			require.Equal(t, checksum, source.Checksum())
			require.Equal(t, cow, source.GetCopyOnWrite())
			require.True(t, source.Contains(131077))
			require.False(t, source.Contains(65537))
		})
	}
	require.True(t, snapshotPosting(roaring.New()).IsEmpty())
}

func TestPostingSnapshotConcurrentPreparationAndReaders(t *testing.T) {
	source := snapshotPostingFixture()
	prepareBitmapForSearch(source)
	checksum, count := source.Checksum(), source.GetCardinality()
	var invalid atomic.Bool
	var workers sync.WaitGroup
	start := make(chan struct{})
	for worker := range 8 {
		workers.Add(1)
		go func(worker int) {
			defer workers.Done()
			<-start
			for range 100 {
				prepared := snapshotPosting(source)
				if !prepared.Equals(source) {
					invalid.Store(true)
				}
				prepared.RemoveRange(0, 65536)
				prepared.Add(uint32(200000 + worker))
				prepared.Remove(65536)
			}
		}(worker)
	}
	close(start)
	for range 100 {
		if source.GetCardinality() != count || source.Checksum() != checksum {
			invalid.Store(true)
		}
		iterator := source.Iterator()
		var visited uint64
		for iterator.HasNext() {
			iterator.Next()
			visited++
		}
		if visited != count {
			invalid.Store(true)
		}
	}
	workers.Wait()
	require.False(t, invalid.Load())
	require.Equal(t, checksum, source.Checksum())
	require.Equal(t, count, source.GetCardinality())
}
