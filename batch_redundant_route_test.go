package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

// Match the supplemental public fixture's positive schema and stored values.
// A source-size label alone does not prove that compact Between was admitted.
func TestRedundantMissPreparedRoutes(t *testing.T) {
	for _, source := range []int{2, 8, 64, 80} {
		for _, compact := range []bool{false, true} {
			rules := []Rule[[7]int]{
				Include(func(v [7]int) (int, bool) { return v[0], true }),
				Include(func(v [7]int) (int, bool) { return v[1], true }),
				Between(
					func(v [7]int) (int, bool) { return v[2], v[6]&1 == 0 },
					func(v [7]int) (int, bool) { return v[3], true }, cmp.Compare[int]),
				Between(
					func(v [7]int) (int, bool) { return v[4], true },
					func(v [7]int) (int, bool) { return v[5], true }, cmp.Compare[int]),
			}
			if !compact {
				rules = append(rules, Exclude(func(v [7]int) (int, bool) { return 1, v[6]&2 != 0 }))
			}
			schema := All(rules...)
			values := make([][7]int, 128*source)
			ids := make([]int, len(values))
			for i := range values {
				a, bound := i/source, 0
				if compact {
					bound = i % 8
				}
				values[i] = [7]int{a, a % 2, bound, 100 + bound, bound, 100 + bound, 2}
				ids[i] = i
			}
			index, err := New[[7]int, int](schema).Build(Zip(values, ids))
			require.NoError(t, err)
			root := index.root.(*allRule[[7]int])
			require.Equal(t, compact, root.narrowMaskPrepared)
			if compact {
				require.True(t, root.directIDComplete)
				anchor, _, card := batchAnchor(root, [7]int{0, 0, 50, 50, 50, 50, 0}, nil)
				require.GreaterOrEqual(t, anchor, 0)
				require.Equal(t, uint64(source), card)
				require.Equal(t, source <= 64, root.shortBatchAnchor != 0)
			}
		}
	}
}
