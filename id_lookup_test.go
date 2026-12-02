package ruleix

import (
	"hash/maphash"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIDLookupWrappedCollisionsAndBackwardShift(t *testing.T) {
	table := idLookup[int]{slots: make([]uint32, 16), seed: maphash.MakeSeed()}
	var values []int
	for candidate := 0; len(values) < 12; candidate++ {
		if maphash.Comparable(table.seed, candidate)&15 != 14 {
			continue
		}
		slot := uint32(len(values))
		values = append(values, candidate)
		table.put(values, candidate, slot)
	}
	for _, slot := range []int{0, 6, 11, 3} {
		table.erase(values, values[slot])
		values[slot] = -1
	}
	require.Equal(t, 8, table.count)
	for slot, id := range values {
		if id == -1 {
			continue
		}
		found, ok := table.get(values, id)
		require.True(t, ok)
		require.Equal(t, uint32(slot), found)
	}
	table.erase(values, -123)
	require.Equal(t, 8, table.count)
	_, ok := table.get(values, -123)
	require.False(t, ok)
}

func TestIDLookupGrowthAndReplacement(t *testing.T) {
	var table idLookup[string]
	table.erase(nil, "absent")
	_, ok := table.get(nil, "absent")
	require.False(t, ok)
	values := make([]string, 1500)
	for n := range values {
		values[n] = string(rune(n))
		table.put(values, values[n], uint32(n))
	}
	require.Equal(t, 1500, table.count)
	for n := 0; n < 1500; n += 2 {
		table.erase(values, values[n])
	}
	for n, id := range values {
		slot, ok := table.get(values, id)
		require.Equal(t, n%2 == 1, ok)
		if ok {
			require.Equal(t, uint32(n), slot)
		}
	}
	values = append(values, values[1])
	table.put(values, values[1], 1500)
	slot, ok := table.get(values, values[1])
	require.True(t, ok)
	require.Equal(t, uint32(1500), slot)
	require.Equal(t, 750, table.count)
}
