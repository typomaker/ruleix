package ruleix

import (
	"cmp"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func checkMembershipProjection(t *testing.T, ix *Index[syncConstraint, int], rows map[int][]syncConstraint) {
	t.Helper()
	var slots []uint32
	var added []mutationEntry[syncConstraint]
	for id, values := range rows {
		slot, live := ix.slots[id]
		if !live {
			continue
		}
		slots = append(slots, slot)
		for _, value := range values {
			added = append(added, mutationEntry[syncConstraint]{value: value, id: slot})
		}
	}
	// Explicitly clear a deleted/unallocated slot in every component.
	slots = append(slots, uint32(ix.values.Len()+3))
	projection, err := projectMembershipChanges(ix.writeRoot, ix.postingOwners, slots, added)
	require.NoError(t, err)
	native, err := buildMembershipColumns(ix.writeRoot, ix.postingOwners)
	require.NoError(t, err)
	require.Len(t, projection, len(native))
	for key, changes := range projection {
		column := native[key]
		for _, slot := range slots {
			actual := changes[slot]
			slices.Sort(actual)
			actual = slices.Compact(actual)
			require.Equal(t, column.appendSlot(nil, slot), actual)
		}
	}
}

func TestMembershipProjectionMatchesNativeAcrossUpdatesAndCompaction(t *testing.T) {
	schemas := append(syncSchemas(), Lossy(All(Include(syncA), Between(syncA, syncB, cmp.Compare[int]),
		CompareBy(syncA, syncOp, cmp.Compare[int])), MemoryLimit(12000)))
	for _, schema := range schemas {
		ix, err := New[syncConstraint, int](schema).Build()
		require.NoError(t, err)
		inputs := make(map[int][]syncConstraint)
		ids, rows := make([]int, 512), make([][]syncConstraint, 512)
		for i := range ids {
			ids[i] = i
			rows[i] = []syncConstraint{{a: i, b: i + 2000, op: Operator(i % 5), missingA: i%7 == 0},
				{a: i % 11, b: 3000 + i%13, op: Operator((i + 1) % 5), missingB: i%9 == 0}}
			inputs[i] = rows[i]
		}
		require.NoError(t, ix.Upsert(ids, rows))
		checkMembershipProjection(t, ix, inputs)
		require.NoError(t, ix.Sync())
		require.NoError(t, ix.Upsert(ids[500:], rows[500:]))
		require.NoError(t, ix.Sync())
		checkMembershipProjection(t, ix, inputs)
	}
}

func TestMembershipProjectionReadsOnlyIncomingValues(t *testing.T) {
	calls := 0
	getter := func(value syncConstraint) (int, bool) { calls++; return value.a, true }
	ix, err := New[syncConstraint, int](Include(getter)).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 4096), make([][]syncConstraint, 4096)
	for i := range ids {
		ids[i], rows[i] = i, []syncConstraint{{a: i}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	calls = 0
	projection, err := projectMembershipChanges(ix.writeRoot, ix.postingOwners, []uint32{1, 2000},
		[]mutationEntry[syncConstraint]{{value: rows[1][0], id: 1}, {value: rows[2000][0], id: 2000}})
	require.NoError(t, err)
	require.Len(t, projection, 1)
	require.Equal(t, 2, calls)
}

func TestMembershipProjectionRejectsUnpreparedDirectories(t *testing.T) {
	var equality equalityIndex[int]
	_, err := equalityMembershipHandle(&equality, 1)
	require.ErrorContains(t, err, "not prepared")
	index := newOrderedIndex(cmp.Compare[int])
	_, err = orderedMembershipHandle(&index, nil, 1, lessThan, false)
	require.ErrorContains(t, err, "not prepared")
	index.insert(1, 0)
	_, err = orderedMembershipHandle(&index, &postingComponent{}, 2, lessThan, false)
	require.ErrorContains(t, err, "key is absent")
	_, err = orderedMembershipHandle(&index, &postingComponent{}, 1, lessThan, false)
	require.ErrorContains(t, err, "directory is not prepared")
	_, err = orderedMembershipHandle(&index, &postingComponent{blockStarts: []uint32{0}}, 1, lessThan, false)
	require.ErrorContains(t, err, "handle is not prepared")

	ix, err := New[syncConstraint, int](All(Include(syncA), GreaterOrEqual(syncA, cmp.Compare[int]))).Build()
	require.NoError(t, err)
	projection, err := projectMembershipChanges(ix.writeRoot, ix.postingOwners, []uint32{0},
		[]mutationEntry[syncConstraint]{{value: syncConstraint{a: 1}, id: 0}})
	require.Error(t, err)
	require.Nil(t, projection)
}
