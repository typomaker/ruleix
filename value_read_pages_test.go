package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestReadPagesPreservePublishedValues(t *testing.T) {
	var writer versionedVector[int]
	for i := 0; i < 600; i++ {
		writer.append(i + 10)
	}
	first := writer.freezeForReads()
	require.Len(t, first.readPages, 3)
	require.Same(t, &first.frozen.page(0).items[0], &first.readPages[0][0])
	require.Equal(t, first.readPages, writer.freezeForReads().readPages)
	writer.set(0, -1)
	require.Nil(t, writer.readPages)
	*writer.mutable(256) = -2
	second := writer.freezeForReads()
	require.Equal(t, 10, first.get(0))
	require.Equal(t, 266, first.get(256))
	require.Equal(t, -1, second.get(0))
	require.Equal(t, -2, second.get(256))
	writer.truncate(1)
	require.Nil(t, writer.readPages)
	third := writer.freezeForReads()
	require.Equal(t, -1, third.get(0))
	require.Panics(t, func() { writer.get(1) })
}

func TestReadPagesEmptySparseAndShortTail(t *testing.T) {
	var empty versionedVector[int]
	require.Nil(t, empty.freezeForReads().readPages)
	empty.grow(1000)
	require.Nil(t, empty.freezeForReads().readPages)
	require.Zero(t, empty.get(5))
	short := versionedVectorFrom([]int{11, 12})
	view := short.freezeForReads()
	require.Equal(t, 12, view.get(1))
	require.NotSame(t, &view.frozen.page(0).items[0], &view.readPages[0][0])
}

func TestReadPageMaterializationMatchesCheckedReader(t *testing.T) {
	var writer versionedVector[int]
	for i := 0; i < 9000; i++ {
		writer.append(i * 3)
	}
	checked := writer.freeze().searchValues()
	cached := writer.freezeForReads().searchValues()
	for _, count := range []int{0, 64, 4096, 8500} {
		bits := roaring.New()
		bits.AddRange(0, uint64(count))
		want := appendBitmapValues(bits, &checked, nil)
		require.Equal(t, want, appendBitmapValues(bits, &cached, nil))
		reused := appendBitmapValues(bits, &checked, make([]int, 0, count))
		require.Equal(t, reused, appendBitmapValues(bits, &cached, make([]int, 0, count)))
	}
	invalid := roaring.BitmapOf(9000)
	require.Panics(t, func() { appendBitmapValues(invalid, &cached, nil) })
}
