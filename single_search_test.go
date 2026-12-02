package ruleix

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSingleEqualitySearchReadsAllPostingShapes(t *testing.T) {
	for _, count := range []int{1, 10, 80} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			ix, err := New[int, int](Include(func(value int) (int, bool) { return value, true })).Build()
			require.NoError(t, err)
			ids, sets := make([]int, count), make([][]int, count)
			want := []int{-1}
			for i := range ids {
				ids[i], sets[i] = i, []int{42}
				want = append(want, i)
			}
			require.NoError(t, ix.Upsert(ids, sets))
			require.NoError(t, ix.Sync())
			found := [][]int{{-1}}
			require.True(t, ix.Search([]int{42}, found))
			require.Equal(t, want, found[0])
			found[0] = found[0][:1]
			require.False(t, ix.Search([]int{99}, found))
			require.Equal(t, []int{-1}, found[0])
			require.NoError(t, ix.Upsert([]int{0}, [][]int{nil}))
			require.NoError(t, ix.Upsert([]int{0}, [][]int{{42}}))
			found[0] = found[0][:1]
			require.True(t, ix.Search([]int{42}, found))
			want = append(append([]int{-1}, ids[1:]...), 0)
			require.Equal(t, want, found[0])
		})
	}
}
