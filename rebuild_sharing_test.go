package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRebuildSharingDetachesEitherOwner(t *testing.T) {
	for _, size := range []int{2, 3, 7, 32} {
		sets := make([]equalitySet, 3*rebuildWindow)
		b := &equalityBuildBuffers{large: true, released: equalityBufferAdmission - 1}
		shareMatureLists(sets[:rebuildWindow], b)
		shareMatureLists(sets, b)
		for i := 0; i < 130; i++ {
			for j := 1; j < size; j++ {
				sets[i].add(uint32(j * 2))
			}
		}
		shareMatureLists(sets, b)
		require.Same(t, sets[0].data, sets[1].data)
		sets[0].addWithBuffers(2, b)
		require.Same(t, sets[0].data, sets[1].data)
		sets[0].addWithBuffers(1, b)
		sets[1].addWithBuffers(99, b)
		require.True(t, sets[0].contains(1))
		require.False(t, sets[1].contains(1))
		require.True(t, sets[1].contains(99))
		require.False(t, sets[0].contains(99))
		require.Equal(t, uint64(size), sets[2].cardinality())
		require.False(t, sets[2].contains(99))
		require.False(t, sets[2].contains(1))
	}
}

// Exercise the real window trigger, including late updates to both owners,
// a duplicate and a transition to a bitmap. The old Index remains live.
func TestRebuildSharingThroughSearch(t *testing.T) {
	const keys = 65536
	b := New[int, int](Include(func(v int) (int, bool) { return v, true }))
	build := func(late bool) *Index[int, int] {
		t.Helper()
		ix, err := b.Build(func(yield func(int, int) bool) {
			for key := range keys {
				if !yield(key, 10) || !yield(key, 20) {
					return
				}
			}
			if late {
				if !yield(0, 20) || !yield(1, 30) {
					return
				}
				for id := 40; id < 71; id++ {
					if !yield(0, id) {
						return
					}
				}
			}
		})
		require.NoError(t, err)
		return ix
	}
	old := build(false)
	current := build(true)
	want := []int{10, 20}
	for id := 40; id < 71; id++ {
		want = append(want, id)
	}
	queries := []int{0, 1, 2, keys}
	found := make([][]int, len(queries))
	current.Search(queries, found)
	require.Equal(t, want, found[0])
	require.Equal(t, []int{10, 20, 30}, found[1])
	require.Equal(t, []int{10, 20}, found[2])
	require.Empty(t, found[3])
	prior := make([][]int, len(queries))
	old.Search(queries, prior)
	for _, ids := range prior[:3] {
		require.Equal(t, []int{10, 20}, ids)
	}
	require.Empty(t, prior[3])
}
