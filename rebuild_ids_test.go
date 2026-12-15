package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRebuildIDs(t *testing.T) {
	require.Nil(t, newRebuildIDs(1024))
	table := newRebuildIDs(100000)
	for _, size := range []int{len(table.slots), 16} {
		table.slots = make([]uint32, size)
		fallback := make(map[int]uint32)
		var values []int
		for pass := range 2 {
			for i := range 500 {
				key := 499 - i
				ordinal, found := resolveID(table, fallback, values, key)
				require.Equal(t, pass != 0, found)
				require.Equal(t, uint32(i), ordinal)
				if !found {
					values = append(values, key)
				}
			}
		}
		if size == 16 {
			require.Len(t, fallback, 484)
		}
	}
}
