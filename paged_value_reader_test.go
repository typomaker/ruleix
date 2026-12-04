package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestPagedValueReaderBoundariesMissingPagesAndPinnedRoot(t *testing.T) {
	var values versionedVector[int]
	values.grow(16643)
	values.set(255, 1)
	values.set(256, 2)
	values.set(16384, 3)
	frozen := values.freeze()
	reader := frozen.reader()
	values.set(255, 999)
	values.truncate(0)
	for _, query := range []struct {
		slot uint32
		want int
	}{
		{0, 0}, {255, 1}, {255, 1}, {256, 2}, {257, 0}, {1000, 0}, {1000, 0}, {16384, 3}, {16642, 0},
	} {
		require.Equal(t, query.want, reader.get(query.slot))
	}
	require.Panics(t, func() { reader.get(16643) })
}

func TestPagedSmallBitmapMaterializationHasNoScratchAllocation(t *testing.T) {
	var values versionedVector[int]
	for n := range 1000 {
		values.append(n * 2)
	}
	values = values.freeze()
	bits := roaring.BitmapOf(1, 255, 256, 700, 999)
	storage := make([]int, 0, 5)
	allocations := testing.AllocsPerRun(100, func() {
		readValues := values.searchValues()
		result := appendBitmapValues(bits, &readValues, storage[:0])
		if len(result) != 5 || result[4] != 1998 {
			panic("incorrect paged materialization")
		}
	})
	require.Zero(t, allocations)
}
