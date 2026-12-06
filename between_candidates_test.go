package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBetweenPreparedCandidateLaziness(t *testing.T) {
	for _, small := range []bool{false, true} {
		lower, upper := 0, 0
		schema := Between(
			func(v [3]int) (int, bool) { lower++; return v[0], v[2]&1 == 0 },
			func(v [3]int) (int, bool) { upper++; return v[1], v[2]&2 == 0 }, cmp.Compare[int])
		rows := make([][3]int, 512)
		ids := make([]int, 512)
		for i := range rows {
			rows[i] = [3]int{4 * (i % 32), 4*(i%32) + 100, 0}
			ids[i] = i
		}
		// Wildcard-only candidates must not read either query bound.
		rows[510] = [3]int{0, 0, 3}
		rows[511] = rows[510]
		index, err := New[[3]int, int](schema).Build(Zip(rows, ids))
		require.NoError(t, err)
		rule := index.root
		if small {
			rule = prepareSmallBetweenChild(rule)
		}
		operand, ok := rule.(orderedCandidateOperand[[3]int])
		require.True(t, ok)
		for _, c := range []struct {
			q          [3]int
			ids        [16]uint32
			mask, want uint64
			lo, hi     int
		}{
			{[3]int{8, 100, 0}, [16]uint32{0, 1}, 3, 3, 1, 1},
			{[3]int{-1, 100, 0}, [16]uint32{0, 1}, 3, 0, 1, 0},
			{[3]int{8, 100, 0}, [16]uint32{510, 511}, 3, 3, 0, 0},
			{[3]int{8, 100, 3}, [16]uint32{0, 1}, 3, 0, 1, 0},
			{[3]int{8, 100, 0}, [16]uint32{0, 1}, 0, 0, 0, 0},
			{[3]int{8, 100, 0}, [16]uint32{0, 1}, 1, 1, 1, 1},
			{[3]int{8, 101, 0}, [16]uint32{0, 1}, 3, 2, 1, 1},
			{[3]int{8, 100, 2}, [16]uint32{0, 1}, 3, 0, 1, 1},
			{[3]int{-1, 100, 0}, [16]uint32{0, 1}, 1, 0, 1, 0},
			{[3]int{64, 100, 0}, [16]uint32{0, 1, 2, 3, 4, 5, 6, 7}, 255, 255, 1, 1},
			{[3]int{64, 100, 0}, [16]uint32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, 65535, 65535, 1, 1},
		} {
			lower, upper = 0, 0
			require.Equal(t, c.want, operand.filterOrderedCandidates(c.q, c.ids, c.mask))
			require.Equal(t, c.lo, lower)
			require.Equal(t, c.hi, upper)
		}
	}
}
