package ruleix

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestRowBetweenCachesCompleteRepeatedQueryMasks(t *testing.T) {
	rows, ids := betweenCaptureRows(512, false)
	for i := range rows {
		rows[i].lower, rows[i].upper, rows[i].missing = 4*(i%32), 100+4*(i%32), 0
	}
	rows[510].missing = 3
	index, err := New[betweenCaptureValue, int](betweenCaptureSchema(false)).Build(Zip(rows, ids))
	require.NoError(t, err)
	r := prepareSmallBetweenChild(index.root).(*smallBetweenRule[betweenCaptureValue, int])
	candidates := make([]uint32, 64)
	for i := range candidates {
		candidates[i] = uint32(i)
	}
	candidates[63], candidates[31] = 510, 99999
	patterns := []uint64{1, 1 << 63, 3, 1 << 31, 255, 1 << 7, 1 << 40, 7, 0, ^uint64(0)}
	queries := make([]betweenCaptureValue, 128)
	positions := make([]int, len(queries))
	masks := make([]uint64, len(queries))
	for i := range queries {
		queries[i] = betweenCaptureValue{lower: 128, upper: 100}
		positions[i] = i
		masks[i] = patterns[i%len(patterns)]
		switch (i / 20) % 4 {
		case 1:
			queries[i].lower = -1
		case 2:
			queries[i].missing = 3
		case 3:
			queries[i].lower, queries[i].upper = 4+i%3, 101+i%3
		}
	}
	want := append([]uint64(nil), masks...)
	for i, q := range queries {
		var matched uint64
		for slot, id := range candidates {
			if int(id) >= len(rows) {
				continue
			}
			row := rows[id]
			if (row.missing&1 != 0 || q.missing&1 == 0 && row.lower <= q.lower) &&
				(row.missing&2 != 0 || q.missing&2 == 0 && q.upper <= row.upper) {
				matched |= uint64(1) << slot
			}
		}
		want[i] &= matched
	}
	var work batchWork
	r.applyRowBatchMasks(queries, positions, candidates, masks, &work)
	require.Equal(t, want, masks)
	require.Positive(t, work.peakScratchBytes)
	require.Positive(t, work.maskEvaluations)
}
