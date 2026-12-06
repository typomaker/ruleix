package ruleix

import (
	"bytes"
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOrderedCaptureNonComparableValue(t *testing.T) {
	type row struct {
		group int
		value []byte
	}
	rows := make([]row, 1024)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = row{group: 2, value: []byte{byte(i >> 8), byte(i)}}
		if i < 8 {
			rows[i].group = 1
		}
		ids[i] = i
	}
	reads := 0
	get := func(v row) ([]byte, bool) { reads++; return v.value, v.value != nil }
	schema := All(Include(func(v row) (int, bool) { return v.group, true }), GreaterOrEqual(get, bytes.Compare))
	index, err := New[row, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	reads = 0
	query := row{group: 1, value: []byte{7, 208}}
	found := [][]int{{-7}}
	require.True(t, index.Search([]row{query}, found))
	require.Equal(t, append([]int{-7}, ids[:8]...), found[0])
	require.Equal(t, 1, reads)
	require.Equal(t, []byte{7, 208}, query.value)
}

func TestOrderedCaptureExclusionsAndInspectorFallback(t *testing.T) {
	type row = orderedCaptureRow[[0]uint64]
	rows, ids := orderedCaptureRows[[0]uint64]("native", "hit", 8)
	for i := range rows {
		rows[i].gate = i % 2
	}
	reads := 0
	get := func(v row) (int, bool) { reads++; return v.value, v.present }
	var inspector Inspector
	schema := Inspect(&inspector, All(
		Include(func(v row) (int, bool) { return v.group, true }),
		GreaterOrEqual(get, cmp.Compare[int]),
		Exclude(func(v row) (int, bool) { return v.gate, true }),
	))
	index, err := New[row, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	query := row{group: 1, value: 2000, present: true}
	for _, ordinal := range []uint64{63, 64} {
		index.localTelemetry.Store(ordinal)
		reads = 0
		found := [][]int{{-7}}
		require.True(t, index.Search([]row{query}, found))
		require.Equal(t, []int{-7, ids[1], ids[3], ids[5], ids[7]}, found[0])
		if ordinal == 63 {
			require.Equal(t, 4, reads)
		} else {
			require.Equal(t, 1, reads)
		}
	}
}

func TestOrderedCaptureNativePostingAndSiblingWildcard(t *testing.T) {
	type row = orderedCaptureRow[[0]uint64]
	rows, ids := orderedCaptureRows[[0]uint64]("native", "hit", 4)
	for i := range rows {
		rows[i].gate = i / 2
	}
	rows[0].group = 0
	reads := 0
	get := func(v row) (int, bool) { reads++; return v.value, v.present }
	schema := All(
		Include(func(v row) (int, bool) { return v.group, v.group != 0 }),
		Include(func(v row) (int, bool) { return v.gate, true }),
		GreaterOrEqual(get, cmp.Compare[int]),
	)
	index, err := New[row, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	require.True(t, index.native)
	for gate := range 3 {
		reads = 0
		query := row{group: 1, gate: gate, value: 2000, present: true}
		found := [][]int{{-7}}
		matched := index.Search([]row{query}, found)
		if gate < 2 {
			require.True(t, matched)
			require.Equal(t, []int{-7, ids[gate*2], ids[gate*2+1]}, found[0])
			require.Equal(t, 1, reads)
		} else {
			require.False(t, matched)
			require.Equal(t, []int{-7}, found[0])
			require.Zero(t, reads)
		}
	}
}
