package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFlatIDVectorPreservesVersionsAndPromotes(t *testing.T) {
	writer := newIndexValues[int]()
	writer.grow(20)
	for n := range 20 {
		writer.set(uint32(n), n+100)
	}
	first := writer.freezeForReads()
	require.True(t, first.frozen.isFlat())
	require.Nil(t, first.editor)
	require.Nil(t, first.readPages)
	require.Same(t, &first.frozen.flatValues()[0], &writer.frozen.flatValues()[0])
	reader := first.reader()
	*writer.mutable(2) = 999
	writer.set(3, 888)
	second := writer.freeze()
	require.Equal(t, 102, first.get(2))
	require.Equal(t, 102, reader.get(2))
	require.Equal(t, 999, second.get(2))
	require.Equal(t, 888, *second.at(3))
	require.NotSame(t, &first.frozen.flatValues()[0], &second.frozen.flatValues()[0])
	writer.append(77)
	require.Equal(t, 21, writer.Len())
	writer.grow(flatVectorLimit[int]() + 1)
	paged := writer.freezeForReads()
	require.False(t, paged.frozen.isFlat())
	require.Nil(t, paged.readPages, "sparse promotion keeps checked lookup")
	require.Equal(t, 999, paged.get(2))
	require.Equal(t, 77, paged.get(20))
	require.Zero(t, paged.get(uint32(flatVectorLimit[int]())))
	require.Equal(t, 103, first.get(3))
	require.Nil(t, first.frozen.page(1))
	require.NotNil(t, first.frozen.page(0))
	require.Panics(t, func() { first.get(20) })
	require.Panics(t, func() { first.at(20) })
}

func TestFlatIDTruncationClearsOnlyPrivateStorage(t *testing.T) {
	writer := newIndexValues[*int]()
	value := 12
	writer.grow(20)
	writer.set(15, &value)
	old := writer.freeze()
	writer.truncate(20)
	writer.truncate(3)
	short := writer.freeze()
	for _, retained := range short.frozen.flatValues()[3:cap(short.frozen.flatValues())] {
		require.Nil(t, retained)
	}
	require.Same(t, &value, old.get(15))
	writer.grow(10)
	require.Nil(t, writer.get(8))
	writer.truncate(0)
	require.Zero(t, writer.Len())
	writer.append(&value)
	require.Same(t, &value, writer.get(0))
	require.Panics(t, func() { writer.truncate(5) })
	require.Panics(t, func() { writer.truncate(-1) })
	require.Panics(t, func() { writer.mutable(1) })
	require.Panics(t, func() { writer.grow(uint64(1)<<32 + 1) })
	huge := newIndexValues[[flatIDStorageBytes + 1]byte]()
	require.False(t, huge.view().isFlat())
}
