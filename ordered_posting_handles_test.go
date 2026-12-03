package ruleix

import (
	"cmp"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func checkOrderedHandles[V any](t *testing.T, index *orderedIndex[V], owner *postingComponent) {
	t.Helper()
	if owner == nil {
		if index != nil {
			require.Empty(t, index.blocks)
		}
		return
	}
	var offset uint32
	seen := make(map[postingHandle]bool)
	if index != nil {
		for blockNumber, block := range index.blocks {
			require.Equal(t, offset, owner.blockStarts[blockNumber])
			for range block.items {
				require.Less(t, int(offset), len(owner.ordered))
				handle := owner.ordered[offset]
				require.NotZero(t, handle)
				require.False(t, seen[handle])
				seen[handle] = true
				position, live := owner.handles.position(handle)
				require.True(t, live)
				require.Equal(t, offset, position)
				offset++
			}
		}
	}
	require.Len(t, owner.ordered, int(offset))
	require.Equal(t, uint64(offset), owner.handles.live)
	if offset == 0 {
		require.Empty(t, owner.blockStarts)
	} else {
		require.Equal(t, offset, owner.blockStarts[len(owner.blockStarts)-1])
	}
}

func orderedHandleValues[V comparable](index *orderedIndex[V], owner *postingComponent) map[V]postingHandle {
	result := make(map[V]postingHandle)
	var offset int
	for _, block := range index.blocks {
		for _, item := range block.items {
			result[item.value] = owner.ordered[offset]
			offset++
		}
	}
	return result
}

func TestOrderedHandlesKeepKeysAcrossBlockMovement(t *testing.T) {
	ix, err := New[syncConstraint, int](GreaterOrEqual(syncA, cmp.Compare[int])).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 300), make([][]syncConstraint, 300)
	for i := range ids {
		ids[i] = i
		rows[i] = []syncConstraint{{a: i}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	rule := ix.writeRoot.(*orderedRule[syncConstraint, int])
	owner := ix.postingOwners[postingOwnerKey{node: rule.nodeID}]
	checkOrderedHandles(t, &rule.index, owner)
	before := orderedHandleValues(&rule.index, owner)
	require.NoError(t, ix.Upsert([]int{0, 128, 299}, [][]syncConstraint{{{a: 512}}, {{a: 128}}, {{a: -1}}}))
	checkOrderedHandles(t, &rule.index, owner)
	after := orderedHandleValues(&rule.index, owner)
	for key, handle := range before {
		if key != 0 && key != 299 {
			require.Equal(t, handle, after[key])
		}
	}
	require.NoError(t, ix.Sync())
	require.NoError(t, ix.Upsert([]int{128}, [][]syncConstraint{{{a: 128}}}))
	require.NoError(t, ix.Sync())
	checkOrderedHandles(t, &rule.index, owner)
	require.Equal(t, map[int]postingHandle{128: before[128]}, orderedHandleValues(&rule.index, owner))
	require.NoError(t, ix.Sync())
	checkOrderedHandles(t, &rule.index, owner)
	require.Equal(t, postingHandles{}, owner.handles)
}

func TestBetweenHandlesCoverBothPackedSides(t *testing.T) {
	ix, err := New[syncConstraint, int](Between(syncA, syncB, cmp.Compare[int])).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 160), make([][]syncConstraint, 160)
	for i := range ids {
		ids[i] = i
		rows[i] = []syncConstraint{{a: i, b: i + 1000}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	rule := ix.writeRoot.(*betweenRule[syncConstraint, int])
	from := ix.postingOwners[postingOwnerKey{node: rule.nodeID}]
	until := ix.postingOwners[postingOwnerKey{node: rule.nodeID, part: 1}]
	require.NotSame(t, from, until)
	checkOrderedHandles(t, &rule.from.index, from)
	checkOrderedHandles(t, &rule.until.index, until)
	beforeFrom, beforeUntil := orderedHandleValues(&rule.from.index, from), orderedHandleValues(&rule.until.index, until)
	require.NoError(t, ix.Upsert([]int{0}, [][]syncConstraint{{{a: -10, b: 2000}}}))
	checkOrderedHandles(t, &rule.from.index, from)
	checkOrderedHandles(t, &rule.until.index, until)
	require.Equal(t, beforeFrom[100], orderedHandleValues(&rule.from.index, from)[100])
	require.Equal(t, beforeUntil[1100], orderedHandleValues(&rule.until.index, until)[1100])
}

func TestCompareByHandlesCoverOperatorChangesAndEmptyIndexes(t *testing.T) {
	ix, err := New[syncConstraint, int](CompareBy(syncA, syncOp, cmp.Compare[int])).Build()
	require.NoError(t, err)
	for op := range 5 {
		require.NoError(t, ix.Upsert([]int{op}, [][]syncConstraint{{{a: 10, op: Operator(op)}}}))
	}
	rule := ix.writeRoot.(*compareByRule[syncConstraint, int])
	for op, index := range rule.indexes {
		checkOrderedHandles(t, index, ix.postingOwners[postingOwnerKey{node: rule.nodeID, part: uint8(op)}])
	}
	require.NoError(t, ix.Upsert([]int{0}, [][]syncConstraint{{{a: 20, op: OperatorGTE}}}))
	for op, index := range rule.indexes {
		checkOrderedHandles(t, index, ix.postingOwners[postingOwnerKey{node: rule.nodeID, part: uint8(op)}])
	}
	for op := range 5 {
		require.NoError(t, ix.Upsert([]int{op}, [][]syncConstraint{nil}))
	}
	for op, index := range rule.indexes {
		owner := ix.postingOwners[postingOwnerKey{node: rule.nodeID, part: uint8(op)}]
		checkOrderedHandles(t, index, owner)
		require.Equal(t, postingHandles{}, owner.handles)
	}
}

func TestOrderedHandleCapacityFailureRollsBack(t *testing.T) {
	ix, err := New[syncConstraint, int](GreaterOrEqual(syncA, cmp.Compare[int])).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{0, 1}, [][]syncConstraint{{{a: 10}}, {{a: 10}}}))
	rule := ix.writeRoot.(*orderedRule[syncConstraint, int])
	owner := ix.postingOwners[postingOwnerKey{node: rule.nodeID}]
	before := orderedHandleValues(&rule.index, owner)
	previousNext := owner.handles.next
	owner.handles.next = uint64(math.MaxUint32) + 1
	err = ix.Upsert([]int{0}, [][]syncConstraint{{{a: 20}}})
	require.ErrorContains(t, err, "posting handle space exhausted")
	checkOrderedHandles(t, &rule.index, owner)
	require.Equal(t, before, orderedHandleValues(&rule.index, owner))
	owner.handles.next = previousNext
	require.NoError(t, ix.Upsert([]int{0}, [][]syncConstraint{{{a: 20}}}))
	checkOrderedHandles(t, &rule.index, owner)
}

func TestOrderedHandleSnapshotValidation(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	index.insert(10, 0)
	index.insert(20, 1)
	key := postingOwnerKey{node: 9}
	owners := make(map[postingOwnerKey]*postingComponent)
	plan, err := planOrderedHandles(&index, key, owners, nil)
	require.NoError(t, err)
	plan.apply()
	owners[key] = plan.owner
	_, err = planOrderedHandles(&index, key, owners, nil)
	require.ErrorContains(t, err, "missing ordered posting snapshot")
	_, err = planOrderedHandles(&index, key, owners, map[postingOwnerKey]any{key: (*orderedIndex[int])(nil)})
	require.ErrorContains(t, err, "inconsistent ordered posting handles")
	old := snapshotOrderedHandleIndex(&index)
	snapshots := map[postingOwnerKey]any{key: old}
	_, err = planOrderedHandles(&index, key, owners, snapshots)
	require.NoError(t, err)
	plan.owner.ordered[0] = 9999
	_, err = planOrderedHandles(&index, key, owners, snapshots)
	require.ErrorContains(t, err, "inconsistent ordered posting handles")
	plan.owner.ordered[0] = plan.owner.ordered[1]
	_, err = planOrderedHandles(&index, key, owners, snapshots)
	require.ErrorContains(t, err, "inconsistent ordered posting handles")
	require.ErrorContains(t, matchOrderedHandles(&index, old, nil,
		func(uint32, postingHandle) {}), "inconsistent ordered posting handles")
}
