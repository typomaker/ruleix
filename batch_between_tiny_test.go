package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTinyBetweenMasksPreserveIncomingSurvivors(t *testing.T) {
	rows, ids := betweenCaptureRows(512, false)
	for i := range rows {
		rows[i].lower = 4 * (i % 32)
		rows[i].upper = rows[i].lower + 100
		rows[i].missing = 0
	}
	rows[510].missing, rows[511].missing = 3, 3
	index, err := New[betweenCaptureValue, int](betweenCaptureSchema(false)).Build(Zip(rows, ids))
	require.NoError(t, err)
	root := prepareSmallBetweenChild(index.root).(*smallBetweenRule[betweenCaptureValue, int])
	queries := []betweenCaptureValue{
		{lower: 8, upper: 100}, {lower: 8, upper: 100},
		{lower: 8, upper: 101}, {lower: 8, upper: 101}, {lower: -1, upper: 100},
		{missing: 3}, {lower: 8, upper: 100, missing: 1}, {lower: 8, upper: 100, missing: 2},
	}
	positions := []int{0, 1, 2, 3, 4, 5, 6, 7}
	for _, candidates := range [][]uint32{{0}, {0, 1}, {510, 511}, {99999}, {0, 0}, {0, 1, 2, 3}} {
		masks := []uint64{3, 1, 0, 3, 3, 3, 3, 3}
		want := append([]uint64(nil), masks...)
		for i, q := range queries {
			var matches uint64
			for slot, id := range candidates {
				if int(id) >= len(rows) {
					continue
				}
				row := rows[id]
				lower := row.missing&1 != 0 || (q.missing&1 == 0 && row.lower <= q.lower)
				upper := row.missing&2 != 0 || (q.missing&2 == 0 && q.upper <= row.upper)
				if lower && upper {
					matches |= uint64(1) << slot
				}
			}
			want[i] &= matches
		}
		var work batchWork
		if len(candidates) <= 2 {
			root.applyTinyBatchMasks(queries, positions, candidates, masks, &work)
		} else {
			root.applyBatchMasks(queries, positions, candidates, masks, &work)
		}
		require.Equal(t, want, masks)
		require.Positive(t, work.peakScratchBytes)
	}
}
