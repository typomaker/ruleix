package ruleix

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnionBetweenPreservesSparseOriginalSlots(t *testing.T) {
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
	queries := []betweenCaptureValue{
		{lower: 128, upper: 100}, {lower: 128, upper: 100},
		{lower: -1, upper: 100}, {missing: 3}, {lower: 128, upper: 101},
	}
	positions := []int{0, 1, 2, 3, 4}
	for _, active := range []uint64{1, 1 << 63, 1<<63 | 1<<31, 1<<1 | 1<<63,
		1<<7 | 1<<15, 3} {
		masks := []uint64{active, active & -active, active, active, 0}
		want := append([]uint64(nil), masks...)
		for i, q := range queries {
			var matched uint64
			for slot, id := range candidates {
				if int(id) >= len(rows) {
					continue
				}
				row := rows[id]
				lower := row.missing&1 != 0 || q.missing&1 == 0 && row.lower <= q.lower
				upper := row.missing&2 != 0 || q.missing&2 == 0 && q.upper <= row.upper
				if lower && upper {
					matched |= uint64(1) << slot
				}
			}
			want[i] &= matched
		}
		var work batchWork
		r.applyUnionBatchMasks(queries, positions, candidates, masks, active, &work)
		require.Equal(t, want, masks)
		require.Positive(t, work.peakScratchBytes)
	}
}

func TestUnionBetweenComparatorValuesNeedNotBeComparable(t *testing.T) {
	type value struct {
		group, key   int
		lower, upper []int
	}
	rows := make([]value, 512)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = value{i / 32, (i % 32) / 2, []int{i % 32}, []int{100 + i%32}}
		ids[i] = i
	}
	schema := All(Include(func(v value) (int, bool) { return v.group, true }),
		Include(func(v value) (int, bool) { return v.key, true }),
		Between(func(v value) ([]int, bool) { return v.lower, true },
			func(v value) ([]int, bool) { return v.upper, true }, slices.Compare[[]int]))
	index, err := New[value, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	query := make([]value, 100)
	for i := range query {
		query[i] = value{0, 15, []int{30 + i%2}, []int{130}}
	}
	out := make([][]int, len(query))
	require.True(t, index.Search(query, out))
	for i, found := range out {
		want := []int{30}
		if i%2 != 0 {
			want = append(want, 31)
		}
		require.Equal(t, want, found)
	}
}
