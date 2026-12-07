package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRedundantGroupingPreservesGetterOrder(t *testing.T) {
	for _, shape := range []string{"interleaved", "large-prefix", "return-after-prefix"} {
		for _, firstNil := range []bool{false, true} {
			checkGroupingGetterOrder(t, groupingOrderValues(shape, firstNil))
		}
	}
}

func checkGroupingGetterOrder(t *testing.T, values [][5]int) {
	t.Helper()
	var reads []int
	schema := All(
		Include(func(v [5]int) (int, bool) { return v[0], true }),
		Include(func(v [5]int) (int, bool) { reads = append(reads, v[4]); return v[1], true }),
		Between(func(v [5]int) (int, bool) { return v[2], true },
			func(v [5]int) (int, bool) { return v[3], true }, cmp.Compare[int]),
	)
	data := make([][5]int, 256)
	external := make([]int, len(data))
	for i := range data {
		data[i] = [5]int{i / 2, 0, i % 16, 1000 + i%16, 0}
		external[i] = i
	}
	index, err := New[[5]int, int](schema).Build(Zip(data, external))
	require.NoError(t, err)
	require.True(t, index.root.(*allRule[[5]int]).narrowMaskPrepared)
	found := make([][]int, len(values))
	reads = reads[:0]
	require.True(t, index.Search(values, found))
	require.Equal(t, groupingOrderReads(values), reads)
	for i, value := range values {
		if value[0] < 0 {
			require.Empty(t, found[i])
		} else {
			require.Equal(t, []int{2 * value[0], 2*value[0] + 1}, found[i])
		}
	}
}

func groupingOrderValues(shape string, firstNil bool) [][5]int {
	values := make([][5]int, 128)
	order := []int{3, 1, 3, -1, 2, 1, 0, 3}
	for i := range values {
		anchor := order[i%len(order)]
		if shape != "interleaved" {
			anchor = 1
			switch {
			case i == 0:
				anchor = 0
			case shape == "large-prefix" && i == len(values)-1:
				anchor = 2
			case shape == "return-after-prefix" && i == 90:
				anchor = 2
			case shape == "return-after-prefix" && i > 90:
				anchor = i % 3
			}
		}
		values[i] = [5]int{anchor, 0, 128, 1000, i}
	}
	if firstNil {
		values[0][0] = -1
	}
	return values
}

func groupingOrderReads(values [][5]int) []int {
	var want []int
	if values[0][0] >= 0 {
		want = append(want, 0) // The first-query anchor probe.
	}
	seen := make(map[int]bool)
	for _, value := range values {
		anchor := value[0]
		if anchor < 0 || seen[anchor] {
			continue
		}
		seen[anchor] = true
		for row, v := range values {
			if v[0] == anchor {
				want = append(want, row)
			}
		}
	}
	return want
}
