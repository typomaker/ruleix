package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestPooledReadPagesMaterializeAndReleaseSource(t *testing.T) {
	var writer versionedVector[int]
	for i := 0; i < 10000; i++ {
		writer.append(i * 3)
	}
	checked := writer.freeze().searchValues()
	cached := writer.freezeForReads().searchValues()
	pool := &bitmapPool{local: make([]localNodeCache, 1)}
	for _, count := range []int{0, 64, 4096, 8500} {
		for _, sparse := range []bool{false, true} {
			bits := roaring.New()
			bits.AddRange(0, uint64(count))
			if sparse && count > 0 {
				bits.Remove(0)
				bits.Add(9999)
			}
			for _, capacity := range []int{0, count} {
				want := appendBitmapValues(bits, &checked, make([]int, 0, capacity))
				got := appendPoolBitmapValues(bits, &cached, make([]int, 0, capacity), pool)
				require.Equal(t, want, got)
				if pool.readScratch != nil {
					require.Equal(t, roaring.ManyIntIterator{}, pool.readScratch.iterator)
				}
				require.Equal(t, want, appendPoolBitmapValues(bits, &checked, make([]int, 0, capacity), pool))
			}
		}
	}
	invalid := roaring.BitmapOf(10000)
	require.Panics(t, func() { appendPoolBitmapValues(invalid, &cached, nil, pool) })
}
