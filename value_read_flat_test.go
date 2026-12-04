package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestFlatReadAccessorMaterializesWithoutRetainingSources(t *testing.T) {
	writer := newIndexValues[int]()
	writer.grow(8192)
	for n := range 8192 {
		writer.set(uint32(n), n*3)
	}
	values := writer.freezeForReads().searchValues()
	require.NotNil(t, values.flat)
	pool := &bitmapPool{local: make([]localNodeCache, 1)}
	for _, count := range []int{0, 4, 16, 64, 4096, 6000} {
		for _, sparse := range []bool{false, true} {
			bits := roaring.New()
			bits.AddRange(0, uint64(count))
			if sparse && count > 0 {
				bits.Remove(0)
				bits.Add(8191)
			}
			want := []int{-1}
			bits.Iterate(func(id uint32) bool { want = append(want, int(id)*3); return true })
			for _, capacity := range []int{1, 9000} {
				storage := make([]int, 1, capacity)
				storage[0] = -1
				require.Equal(t, want, appendPoolBitmapValues(bits, &values, storage, pool))
				storage = make([]int, 1, capacity)
				storage[0] = -1
				require.Equal(t, want, appendPoolBitmapValues(bits, &values, storage, newBitmapPool()))
			}
			if pool.readScratch != nil {
				require.Equal(t, roaring.ManyIntIterator{}, pool.readScratch.iterator)
			}
		}
	}
	bits := roaring.BitmapOf(1, 5, 15, 7000)
	storage := make([]int, 0, 4)
	appendPoolBitmapValues(bits, &values, storage, pool)
	require.Zero(t, testing.AllocsPerRun(100, func() {
		storage = appendPoolBitmapValues(bits, &values, storage[:0], pool)
	}))
	require.Panics(t, func() { appendPoolBitmapValues(roaring.BitmapOf(8192), &values, nil, pool) })
	ix := &Index[int, int]{values: writer.freezeForReads()}
	require.Equal(t, 21, ix.borrowValues().get(7))
}
