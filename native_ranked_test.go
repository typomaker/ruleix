package ruleix

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNativeRankedCacheOracle(t *testing.T) {
	for _, shape := range []string{"AllEQ", "AllAlias", "AllNative"} {
		for _, count := range []int{1, 8} {
			t.Run(fmt.Sprintf("%s/%d", shape, count), func(t *testing.T) {
				rows, ids := nativeConsumerData(shape, count)
				// Sharing an ID within the first block preserves a bitmap boundary.
				ids[count] = 0
				index, err := New[nativeConsumerFixture, int](nativeConsumerSchema(shape)).Build(Zip(rows, ids))
				require.NoError(t, err)
				if shape != "AllAlias" || count == 1 {
					require.True(t, index.native)
				}
				context := index.batchContext(0)
				defer context.close()
				for i := 0; i < 64; i++ {
					key := i % 7
					if i >= 32 {
						key += 700
					}
					query := nativeConsumerFixture{a: key, b: key, group: i % 7}
					found := []int{-42}
					want := nativeConsumerWant(shape, rows, ids, query)
					changed := index.search(query, &found, context.pool)
					require.Equal(t, len(want) != 0, changed)
					require.Equal(t, append([]int{-42}, want...), found, "query %d", i)
				}
			})
		}
	}
}
