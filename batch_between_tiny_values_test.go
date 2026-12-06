package ruleix

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTinyBetweenSupportsNonComparableEndpoints(t *testing.T) {
	type row struct {
		key          int
		lower, upper []int
	}
	rows := make([]row, 512)
	ids := make([]int, 512)
	for i := range rows {
		rows[i] = row{key: i / 2, lower: []int{i % 32}, upper: []int{100 + i%32}}
		ids[i] = i
	}
	schema := All(Include(func(v row) (int, bool) { return v.key, true }), Between(
		func(v row) ([]int, bool) { return v.lower, v.lower != nil },
		func(v row) ([]int, bool) { return v.upper, v.upper != nil }, slices.Compare[[]int]))
	index, err := New[row, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	queries := make([]row, 100)
	found := make([][]int, 100)
	for i := range queries {
		queries[i] = row{key: 0, lower: []int{1}, upper: []int{100}}
	}
	for range 2 {
		for i := range found {
			found[i] = found[i][:0]
		}
		index.Search(queries, found)
		for _, got := range found {
			slices.Sort(got)
			require.Equal(t, []int{0, 1}, got)
		}
	}
}
