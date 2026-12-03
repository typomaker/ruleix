package ruleix

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestUnchangedUpsertDoesNotWaitForSearchAndMarksGeneration(t *testing.T) {
	for number, schema := range syncSchemas() {
		t.Run(fmt.Sprint(number), func(t *testing.T) {
			ix, err := New[syncConstraint, int](schema).Build()
			require.NoError(t, err)
			row := []syncConstraint{{a: 2, b: 8, op: OperatorEQ}, {a: 4, b: 9, op: OperatorGT}, {missingA: true, missingB: true}}
			require.NoError(t, ix.Upsert([]int{1, 2}, [][]syncConstraint{row, row}))
			require.NoError(t, ix.Sync())
			ix.syncedGeneration = math.MaxUint64
			before := searchSync(t, ix, row)
			ix.mu.RLock()
			done := make(chan error, 1)
			go func() { done <- ix.Upsert([]int{1, 99, 1}, [][]syncConstraint{row, nil, row}) }()
			// Always release the simulated long-running Search before failing.
			var updateErr error
			completed := false
			select {
			case updateErr = <-done:
				completed = true
			case <-time.After(5 * time.Second):
			}
			ix.mu.RUnlock()
			if !completed {
				updateErr = <-done
			}
			require.True(t, completed, "unchanged batch waited for the Search write lock")
			require.NoError(t, updateErr)
			require.Zero(t, ix.syncedGeneration)
			require.Equal(t, before, searchSync(t, ix, row))
			require.NoError(t, ix.Sync())
			require.Len(t, ix.slots, 1)
			require.Contains(t, ix.slots, 1)
			require.NoError(t, ix.Sync())
			require.Empty(t, ix.slots)
		})
	}
}

func TestUnchangedUpsertKeepsInspectorAndCountsChanges(t *testing.T) {
	var inspector Inspector
	ix, err := New[syncConstraint, int](Inspect(&inspector, Include(syncA))).Build()
	require.NoError(t, err)
	row := []syncConstraint{{a: 3}}
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{row}))
	before := inspector.Snapshot()
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{row}))
	require.Equal(t, before.EntryCount(), inspector.Snapshot().EntryCount())
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 3}, {a: 3}}}))
	require.EqualValues(t, 2, inspector.Snapshot().EntryCount())
	require.NoError(t, ix.Upsert([]int{1, 1}, [][]syncConstraint{nil, row}))
	require.EqualValues(t, 1, inspector.Snapshot().EntryCount())
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{nil}))
	require.Zero(t, inspector.Snapshot().EntryCount())
}

func TestPreparedMutationDirtySignalsMatchSearchChanges(t *testing.T) {
	for number, schema := range syncSchemas() {
		t.Run(fmt.Sprint(number), func(t *testing.T) {
			ix, err := New[syncConstraint, int](schema).Build()
			require.NoError(t, err)
			row := []syncConstraint{{a: 2, b: 8, op: OperatorEQ}}
			require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{row}))
			_, _, same, err := ix.planUpsert([]int{1}, [][]syncConstraint{row})
			require.NoError(t, err)
			same.prepare(ix.writeRoot)
			require.False(t, same.changed)
			_, _, changed, err := ix.planUpsert([]int{1}, [][]syncConstraint{{{a: 40, b: 80, op: OperatorLT}}})
			require.NoError(t, err)
			changed.prepare(ix.writeRoot)
			if number != 8 {
				require.True(t, changed.changed)
			} // The empty All has no physical postings.
			require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 40, b: 80, op: OperatorLT}}}))
			updated := syncConstraint{a: 40, b: 80, op: OperatorLT}
			reference, _, err := buildIndex[syncConstraint, int](schema, func(yield func(syncConstraint, int) bool) {
				yield(updated, 1)
			}, false, nil)
			require.NoError(t, err)
			queries := []syncConstraint{updated, {a: 2, b: 8}, {missingA: true, missingB: true}}
			require.Equal(t, searchSync(t, reference, queries), searchSync(t, ix, queries))
		})
	}
}

func TestUnchangedLargePostingsDoNotPrepareFingerprints(t *testing.T) {
	for number, schema := range syncSchemas() {
		t.Run(fmt.Sprint(number), func(t *testing.T) {
			ix, err := New[syncConstraint, int](schema).Build()
			require.NoError(t, err)
			row := []syncConstraint{{a: 2, b: 8, op: OperatorEQ}, {missingA: true, missingB: true}}
			ids, rows := make([]int, 1024), make([][]syncConstraint, 1024)
			for i := range ids {
				ids[i], rows[i] = i, row
			}
			require.NoError(t, ix.Upsert(ids, rows))
			_, _, same, err := ix.planUpsert(ids[:16], rows[:16])
			require.NoError(t, err)
			same.prepare(ix.writeRoot)
			require.False(t, same.changed)
			require.NotNil(t, same.fingerprints)
			require.Empty(t, same.fingerprints, "unchanged batches must not checksum large sources")
		})
	}
}
