package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVersionedVectorPublishesWithoutSharingEditor(t *testing.T) {
	var writer versionedVector[int]
	writer.append(10)
	writer.grow(1000)
	writer.grow(10)
	require.Equal(t, 1000, writer.Len())
	require.Zero(t, writer.get(500))
	first := writer.freeze()
	require.Nil(t, first.editor)
	require.Nil(t, writer.editor)
	writer.set(0, 20)
	*writer.mutable(500) = 30
	require.Equal(t, 20, *writer.at(0))
	require.Equal(t, 10, first.get(0))
	require.Zero(t, first.get(500))
	second := writer.freeze()
	require.Nil(t, second.editor)
	require.Equal(t, 30, second.get(500))
	writer.truncate(1)
	writer.append(40)
	third := writer.freeze()
	require.Equal(t, 2, third.Len())
	require.Equal(t, 40, third.get(1))
	require.Equal(t, 1000, second.Len())
	require.Equal(t, 30, second.get(500))
	last := writer.freeze()
	require.Equal(t, 2, last.Len())
}

func TestVersionedVectorValidatesBounds(t *testing.T) {
	var writer versionedVector[int]
	require.Panics(t, func() { writer.mutable(0) })
	require.Panics(t, func() { writer.truncate(-1) })
	require.Panics(t, func() { writer.grow(uint64(1)<<32 + 1) })
	writer.grow(uint64(1) << 32)
	require.Panics(t, func() { writer.append(0) })
	writer.set(0, 12)
	require.Equal(t, 12, writer.get(0))
	require.Zero(t, writer.get(1<<30))
}

func versionedVectorTestCapacity[T any](values versionedVector[T]) int {
	var count func(*vectorNode[T]) int
	count = func(node *vectorNode[T]) int {
		if node == nil {
			return 0
		}
		total := 0
		for _, child := range node.children {
			total += count(child)
		}
		for _, page := range node.pages {
			if page.owner != nil {
				total += cap(page.items)
			}
		}
		return total
	}
	return count(values.view().root)
}
