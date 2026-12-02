package ruleix

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRemovingLastExclusionKeepsRemainingIDsSearchable(t *testing.T) {
	for _, standalone := range []bool{false, true} {
		for _, sweep := range []bool{false, true} {
			t.Run(fmt.Sprintf("standalone=%v/sync=%v", standalone, sweep), func(t *testing.T) {
				schema := Exclude(syncB)
				if !standalone {
					schema = All(Include(syncA), schema)
				}
				ix, err := New[syncConstraint, int](schema).Build()
				require.NoError(t, err)
				survivor := syncConstraint{a: 1, missingB: true}
				require.NoError(t, ix.Upsert([]int{1, 2}, [][]syncConstraint{{{a: 1, b: 1}}, {survivor}}))
				require.NoError(t, ix.Sync())
				if sweep {
					require.NoError(t, ix.Upsert([]int{2}, [][]syncConstraint{{survivor}}))
					require.NoError(t, ix.Sync())
				} else {
					require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{nil}))
				}
				for _, size := range []int{1, 16, 100} {
					queries := make([]syncConstraint, size)
					for i := range queries {
						queries[i] = syncConstraint{a: 1, b: 1}
					}
					found := searchSync(t, ix, queries)
					for _, row := range found {
						require.Equal(t, []int{2}, row)
					}
				}
			})
		}
	}
}
