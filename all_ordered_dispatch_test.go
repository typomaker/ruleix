package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOrderedCaptureAdmissionExcludesOnlySource(t *testing.T) {
	type row = orderedCaptureRow[[0]uint64]
	rows, ids := orderedCaptureRows[[0]uint64]("native", "hit", 8)
	group := Include(func(v row) (int, bool) { return v.group, true })
	ordered := GreaterOrEqual(orderedCaptureGet[[0]uint64], cmp.Compare[int])
	for _, orderedFirst := range []bool{false, true} {
		children := []Rule[row]{group, ordered}
		orderedAt := 1
		if orderedFirst {
			children[0], children[1] = children[1], children[0]
			orderedAt = 0
		}
		index, err := New[row, int](All(children...)).Build(Zip(rows, ids))
		require.NoError(t, err)
		root := index.root.(*allRule[row])
		require.Equal(t, uint8(orderedAt+1), root.orderedCandidates)
		require.False(t, root.orderedCandidatesAfter(orderedAt))
		require.True(t, root.orderedCandidatesAfter(1-orderedAt))
		require.False(t, root.orderedCandidatesIn([]rankedBitmap{{childIdx: 1 - orderedAt}}))
		require.True(t, root.orderedCandidatesIn([]rankedBitmap{{childIdx: orderedAt}}))
	}
}

func TestOrderedCaptureMultipleAndWideAdmission(t *testing.T) {
	type row = orderedCaptureRow[[0]uint64]
	rows, ids := orderedCaptureRows[[0]uint64]("native", "hit", 8)
	group := Include(func(v row) (int, bool) { return v.group, true })
	index, err := New[row, int](All(
		GreaterOrEqual(orderedCaptureGet[[0]uint64], cmp.Compare[int]),
		LessOrEqual(orderedCaptureGet[[0]uint64], cmp.Compare[int]), group,
	)).Build(Zip(rows, ids))
	require.NoError(t, err)
	root := index.root.(*allRule[row])
	require.Equal(t, multipleOrderedCandidates, root.orderedCandidates)
	require.True(t, root.orderedCandidatesAfter(0))
	require.True(t, root.orderedCandidatesIn([]rankedBitmap{{childIdx: 1}}))
	require.False(t, root.orderedCandidatesIn([]rankedBitmap{{childIdx: 2}}))

	// The overflow sentinel must inspect real capabilities, never wrap a wide
	// source ordinal into "none" or assume another ordered operand exists.
	wide := &allRule[row]{children: make([]Rule[row], 255), orderedCandidates: multipleOrderedCandidates}
	for i := range wide.children {
		wide.children[i] = root.children[2]
	}
	wide.children[254] = root.children[0]
	require.False(t, wide.orderedCandidatesAfter(254))
	require.True(t, wide.orderedCandidatesAfter(0))
	require.False(t, wide.orderedCandidatesIn([]rankedBitmap{{childIdx: 0}}))
	require.True(t, wide.orderedCandidatesIn([]rankedBitmap{{childIdx: 254}}))

	none := &allRule[row]{}
	require.False(t, none.orderedCandidatesAfter(0))
	require.False(t, none.orderedCandidatesIn([]rankedBitmap{{childIdx: 0}}))
}

func TestOrderedCaptureStillAppliesAfterOrderedSource(t *testing.T) {
	type row = orderedCaptureRow[[0]uint64]
	rows, ids := orderedCaptureRows[[0]uint64]("native", "hit", 8)
	for i := range rows {
		rows[i].gate = i
	}
	reads := 0
	get := func(v row) (int, bool) { reads++; return v.value, v.present }
	schema := All(GreaterOrEqual(get, cmp.Compare[int]),
		LessOrEqual(func(v row) (int, bool) { return v.gate, true }, cmp.Compare[int]))
	index, err := New[row, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	require.Equal(t, multipleOrderedCandidates, index.root.(*allRule[row]).orderedCandidates)
	reads = 0
	query := row{value: 2000, present: true, gate: 1016}
	found := [][]int{{-7}}
	require.True(t, index.Search([]row{query}, found))
	require.Equal(t, append([]int{-7}, ids[1016:]...), found[0])
	// One existing planning read and one lazy read for all eight survivors.
	require.Equal(t, 2, reads)
}
