package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdaptiveGroupDoesNotReplayReachedOperands(t *testing.T) {
	var reads [4]int
	first := Between(func(v [4]int) (int, bool) { reads[0]++; return v[2], true },
		func(v [4]int) (int, bool) { reads[1]++; return v[3], true }, cmp.Compare[int])
	second := Between(func(v [4]int) (int, bool) { reads[2]++; return v[2] + 10, true },
		func(v [4]int) (int, bool) { reads[3]++; return v[3] + 10, true }, cmp.Compare[int])
	schema := All(Include(func(v [4]int) (int, bool) { return v[0], true }),
		Include(func(v [4]int) (int, bool) { return v[1], true }), first, second)
	rows := make([][4]int, 1024)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = [4]int{i / 32, (i % 32) / 2, (i % 32) * 4, 1000 + (i%32)*4}
		ids[i] = i
	}
	index, err := New[[4]int, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	for _, c := range []struct {
		query [4]int
		want  [4]int
	}{
		{[4]int{0, 0, 128, 1000}, [4]int{100, 100, 100, 100}},
		{[4]int{0, 0, -1, 1000}, [4]int{100, 100, 0, 0}},
		{[4]int{0, -1, 128, 1000}, [4]int{}},
	} {
		reads = [4]int{}
		query := make([][4]int, 100)
		for i := range query {
			query[i] = c.query
		}
		index.Search(query, make([][]int, len(query)))
		require.Equal(t, c.want, reads)
	}
}
