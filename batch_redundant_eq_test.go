package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestRedundantEqPostingReuseBudget(t *testing.T) {
	for _, tc := range []struct {
		name     string
		queries  [][2]int
		wantKeys int
	}{
		{"repeated", [][2]int{{1, 1}, {1, 1}, {1, 1}}, 1},
		{"distinct", [][2]int{{1, 1}, {2, 1}, {3, 1}}, 8},
		{"missing", [][2]int{{99, 0}, {42, 0}, {42, 0}}, 0},
		{"presentAfterMissing", [][2]int{{0, 0}, {1, 1}, {1, 1}}, 7},
		{"zeroKey", [][2]int{{0, 1}, {0, 1}, {0, 1}}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for len(tc.queries) < 8 {
				tc.queries = append(tc.queries, tc.queries[len(tc.queries)-1])
			}
			reads, keys := 0, 0
			r := &eqRule[[2]int, int, int]{
				get:      func(v [2]int) (int, bool) { reads++; return v[0], v[1] != 0 },
				wildcard: roaring.BitmapOf(3),
				values:   newEqualityIndex[int](4),
				encode:   func(v int, _ equalityQuantizer) int { keys++; return v },
			}
			for i := range 4 {
				r.values.add(i, uint32(i))
			}
			rows := make([]int, len(tc.queries))
			masks := make([]uint64, len(rows))
			for i := range rows {
				rows[i] = i
				masks[i] = 15
			}
			var work batchWork
			r.applyBatchMasks(tc.queries, rows, []uint32{0, 1, 2, 3}, masks, &work)
			require.Equal(t, len(rows), reads)
			require.Equal(t, tc.wantKeys, keys)
			for i, q := range tc.queries {
				want := uint64(8)
				if q[1] != 0 && q[0] >= 0 && q[0] < 4 {
					want |= 1 << q[0]
				}
				require.Equal(t, want, masks[i])
			}
			masks = make([]uint64, len(rows))
			reads, keys = 0, 0
			r.applyBatchMasks(tc.queries, rows, []uint32{0, 1, 2, 3}, masks, nil)
			require.Zero(t, reads)
			require.Zero(t, keys)
		})
	}
}

func TestRedundantEqPrefixSharedPostingAndSparseMasks(t *testing.T) {
	reads := 0
	r := &eqRule[[2]int, int, int]{
		get:      func(v [2]int) (int, bool) { reads++; return v[0], true },
		wildcard: roaring.BitmapOf(63),
		values:   newEqualityIndex[int](1),
		encode:   func(v int, _ equalityQuantizer) int { return v / 2 },
	}
	r.values.add(1, 0)
	for k := 2; k < 5; k++ {
		r.values.add(k, uint32(k))
	}
	query := make([][2]int, 12)
	rows := make([]int, len(query))
	masks := make([]uint64, len(query))
	for i := range query {
		query[i][0] = 2
		if i >= 5 {
			query[i][0] = 3
		}
		rows[i] = i
		masks[i] = 7
	}
	masks[0], masks[3] = 0, 0
	// Different raw values share the same physical posting, as with Lossy keys.
	r.applyBatchMasks(query, rows, []uint32{0, 63, 9999}, masks, nil)
	require.Equal(t, 10, reads)
	for i, mask := range masks {
		if i == 0 || i == 3 {
			require.Zero(t, mask)
		} else {
			require.Equal(t, uint64(3), mask)
		}
	}
	clear(masks)
	reads = 0
	start, count := applyEqualityPrefix(r, query, rows, []uint32{0, 63, 9999}, masks, 2,
		make([]*equalitySet, batchWidth), make([]uint64, batchWidth), nil)
	require.Equal(t, len(rows), start)
	require.Zero(t, count)
	require.Zero(t, reads)
}
