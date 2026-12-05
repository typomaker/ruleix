package ruleix

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNativeBroadBatchOracle(t *testing.T) {
	for _, shape := range []string{"Range", "RangeWildcard", "CompareGTE"} {
		for _, count := range []int{1, 8, 32} {
			t.Run(fmt.Sprintf("%s/%d", shape, count), func(t *testing.T) {
				rows, ids := nativeConsumerData(shape, count)
				// One repeated ID links distant values and leaves a mixed block layout.
				extra := rows[0]
				extra.a = 501
				extra.missing = false
				rows = append(rows, extra)
				ids = append(ids, 0)
				index, err := New[nativeConsumerFixture, int](nativeConsumerSchema(shape)).Build(Zip(rows, ids))
				require.NoError(t, err)
				queries := make([]nativeConsumerFixture, 100)
				found := make([][]int, len(queries))
				for i := range queries {
					queries[i] = nativeConsumerFixture{a: 500 + i%7, missing: i%13 == 0}
					if i%17 == 0 {
						queries[i].a = -1
					}
					found[i] = []int{-42}
				}
				require.True(t, index.Search(queries, found))
				for i, query := range queries {
					want := append([]int{-42}, nativeConsumerWant(shape, rows, ids, query)...)
					require.Equal(t, want, found[i], "query %d", i)
				}
				if shape != "RangeWildcard" {
					for i := range queries {
						queries[i] = nativeConsumerFixture{a: -1}
						found[i] = []int{-42}
					}
					require.False(t, index.Search(queries, found))
					for _, result := range found {
						require.Equal(t, []int{-42}, result)
					}
				}
			})
		}
	}
}
