package ruleix

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func checkAttachedInverse(t *testing.T, ix *Index[syncConstraint, int], slots int) {
	t.Helper()
	require.NotNil(t, ix.inverseColumns)
	expected, err := buildMembershipColumns(ix.writeRoot, ix.postingOwners)
	require.NoError(t, err)
	require.Len(t, ix.inverseColumns, len(expected))
	for key, column := range expected {
		actual := ix.inverseColumns[key]
		for slot := range slots {
			require.Equal(t, column.appendSlot(nil, uint32(slot)), actual.appendSlot(nil, uint32(slot)),
				"component %v slot %d", key, slot)
		}
	}
}

func TestAttachedInverseMatchesNativeThroughUpdatesAndSync(t *testing.T) {
	for number, schema := range syncSchemas() {
		t.Run(fmt.Sprint(number), func(t *testing.T) {
			ix, err := New[syncConstraint, int](schema).Build()
			require.NoError(t, err)
			rng := rand.New(rand.NewPCG(41, 59))
			maxSlots := 0
			for step := 0; step < 24; step++ {
				ids, rows := make([]int, 10), make([][]syncConstraint, 10)
				for i := range ids {
					ids[i] = rng.IntN(32)
					for range rng.IntN(4) {
						rows[i] = append(rows[i], syncConstraint{a: rng.IntN(8), b: 20 + rng.IntN(8), op: Operator(rng.IntN(5)),
							missingA: rng.IntN(4) == 0, missingB: rng.IntN(4) == 0})
					}
				}
				require.NoError(t, ix.Upsert(ids, rows))
				maxSlots = max(maxSlots, ix.values.Len())
				checkAttachedInverse(t, ix, maxSlots+3)
				if step%5 == 4 {
					require.NoError(t, ix.Sync())
					checkAttachedInverse(t, ix, maxSlots+3)
				}
			}
			require.NoError(t, ix.Sync())
			require.NoError(t, ix.Sync())
			checkAttachedInverse(t, ix, maxSlots+3)
			for _, column := range ix.inverseColumns {
				require.Empty(t, column.pages)
				require.Empty(t, column.pool)
			}
		})
	}
}

func TestAttachedInverseCompactionBulkAndEviction(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	ids, rows := make([]int, inversePatchIDs+1), make([][]syncConstraint, inversePatchIDs+1)
	for i := range ids {
		ids[i], rows[i] = i, []syncConstraint{{a: i % 3}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	require.NoError(t, ix.Sync())
	for i := range rows {
		rows[i] = []syncConstraint{{a: 10 + i%3}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	checkAttachedInverse(t, ix, len(ids)+3)
	require.NoError(t, ix.Upsert(ids[:len(ids)-1], make([][]syncConstraint, len(ids)-1)))
	require.Equal(t, 1, ix.values.Len())
	checkAttachedInverse(t, ix, len(ids)+3)
	ix.inverseColumns = nil // Eviction must not change native mutation correctness.
	require.NoError(t, ix.Upsert([]int{ids[len(ids)-1]}, [][]syncConstraint{{{a: 99}}}))
	checkAttachedInverse(t, ix, 4)
	require.Equal(t, [][]int{{ids[len(ids)-1]}}, searchSync(t, ix, []syncConstraint{{a: 99}}))
}

func TestInvalidInverseBindingFallsBackAndRepairsUnchangedBatch(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 7}}}))
	var key postingOwnerKey
	for k := range ix.inverseColumns {
		key = k
	}
	column := ix.inverseColumns[key]
	pending, err := column.prepare(map[uint32][]postingHandle{0: {999999}})
	require.NoError(t, err)
	column.publish(pending)
	ix.inverseColumns[key] = column
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 7}}}))
	checkAttachedInverse(t, ix, 3)
	require.Equal(t, [][]int{{1}}, searchSync(t, ix, []syncConstraint{{a: 7}}))
}

func TestInverseProjectionFailureEvictsOnlyAcceleration(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 7}}}))
	// This projection intentionally disagrees with the successfully published
	// native state, fault-injecting an internal maintenance failure.
	ix.maintainInverse(roaring.New(), []mutationEntry[syncConstraint]{{value: syncConstraint{a: 999}, id: 0}}, false)
	require.Nil(t, ix.inverseColumns)
	require.Equal(t, [][]int{{1}}, searchSync(t, ix, []syncConstraint{{a: 7}}))
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 9}}}))
	checkAttachedInverse(t, ix, 3)
}

func TestInverseEncodingFailureEvictsOnlyAcceleration(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 7}}}))
	// Fault-inject an invalid numeric record in untouched slots. Projecting slot
	// zero succeeds, but rebuilding its page must reject the zero handle.
	for _, column := range ix.inverseColumns {
		for _, reference := range column.pages {
			reference.page = &membershipPage{base: 1, multi: true, present: membershipPageSize,
				records: []uint32{0}, data: []byte{2, 0, 1}}
		}
	}
	ix.maintainInverse(roaring.New(), []mutationEntry[syncConstraint]{{value: syncConstraint{a: 7}, id: 0}}, false)
	require.Nil(t, ix.inverseColumns)
	require.Equal(t, [][]int{{1}}, searchSync(t, ix, []syncConstraint{{a: 7}}))
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 9}}}))
	checkAttachedInverse(t, ix, 3)
}

func TestInverseRebuildFailureAndStaleComponentReclamation(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 7}}}))
	rule := ix.writeRoot.(*eqRule[syncConstraint, int, int])
	source := rule.values.get(7)
	handle := source.handle
	source.handle = 0 // Simulate an inconsistent native numeric source.
	ix.rebuildInverse()
	require.Nil(t, ix.inverseColumns)
	require.Equal(t, [][]int{{1}}, searchSync(t, ix, []syncConstraint{{a: 7}}))
	source.handle = handle
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 7}}}))
	checkAttachedInverse(t, ix, 3)
	stale := postingOwnerKey{node: 1 << 20, part: 99}
	ix.inverseColumns[stale] = membershipColumn{}
	ix.rebuildInverse()
	require.NotContains(t, ix.inverseColumns, stale)
	for key := range ix.inverseColumns {
		delete(ix.inverseColumns, key)
	}
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 7}}}))
	checkAttachedInverse(t, ix, 3)
}
