package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRedundantBetweenPreviousResultPreservesMasks(t *testing.T) {
	data, external := betweenCaptureRows(512, false)
	for i := range data {
		data[i].lower = 4 * (i % 32)
		data[i].upper = 100 + 4*(i%32)
		data[i].missing = 0
	}
	data[510].missing = 3
	index, err := New[betweenCaptureValue, int](betweenCaptureSchema(false)).Build(Zip(data, external))
	require.NoError(t, err)
	r := prepareSmallBetweenChild(index.root).(*smallBetweenRule[betweenCaptureValue, int])
	ids := make([]uint32, 64)
	for i := range ids {
		ids[i] = uint32(i)
	}
	ids[31], ids[63] = 99999, 510
	values := make([]betweenCaptureValue, 128)
	rows := make([]int, len(values))
	masks := make([]uint64, len(values))
	patterns := []uint64{0, 1, 1 << 63, 3, 1 << 31, ^uint64(0)}
	for i := range values {
		q := betweenCaptureValue{lower: 8, upper: 100}
		switch (i / 4) % 5 {
		case 1:
			q.lower, q.upper = 16, 104
		case 2:
			q.lower, q.upper = 8, 100
		case 3:
			q.missing = 3
		case 4:
			q.missing = uint8(1 + i%2)
		}
		values[i] = q
		rows[i] = i
		masks[i] = patterns[i%len(patterns)]
	}
	want := append([]uint64(nil), masks...)
	for i, q := range values {
		var matches uint64
		for slot, id := range ids {
			if int(id) >= len(data) {
				continue
			}
			stored := data[id]
			if (stored.missing&1 != 0 || q.missing&1 == 0 && stored.lower <= q.lower) &&
				(stored.missing&2 != 0 || q.missing&2 == 0 && q.upper <= stored.upper) {
				matches |= 1 << slot
			}
		}
		want[i] &= matches
	}
	r.applyBatchMasks(values, rows, ids, masks, nil)
	require.Equal(t, want, masks)
}
