package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOrderedSelectionRepairsBadColumnAfterNativeFallback(t *testing.T) {
	ix, rule := orderedSelectionFixture(t)
	key := postingOwnerKey{node: rule.nodeID}
	column := ix.inverseColumns[key]
	slot := ix.slots[1]
	wrong := ix.postingOwners[key].ordered[0]
	pending, err := column.prepare(map[uint32][]postingHandle{slot: {wrong}})
	require.NoError(t, err)
	column.publish(pending)
	ix.inverseColumns[key] = column
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 9000}}}))
	require.False(t, rule.index.exact(1) != nil && rule.index.exact(1).Contains(slot))
	require.False(t, rule.index.exact(1001) != nil && rule.index.exact(1001).Contains(slot))
	require.True(t, rule.index.exact(9000).Contains(slot))
	checkAttachedInverse(t, ix, ix.values.Len()+1)
}

func TestOrderedSelectionPackedBetween(t *testing.T) {
	ix, err := New[syncConstraint, int](All(Include(syncOp), Between(syncA, syncB, cmp.Compare[int]))).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 1600), make([][]syncConstraint, 1600)
	for i := range ids {
		ids[i] = i
		rows[i] = []syncConstraint{{a: i, b: 10000 + i, op: Operator(i % 5)}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	rule := ix.writeRoot.(*allRule[syncConstraint]).children[1].(*betweenRule[syncConstraint, int])
	require.True(t, rule.hasCompactPostings())
	m := orderedSelectionMutation(ix, 0, 129, 1599)
	for part, side := range []*orderedRule[syncConstraint, int]{rule.from, rule.until} {
		key := postingOwnerKey{node: rule.nodeID, part: uint8(part)}
		selected := selectOrderedMemberships(m, key, &side.index)
		require.NotNil(t, selected)
		require.EqualValues(t, 3, selected.memberships)
		owner := ix.postingOwners[key]
		column := ix.inverseColumns[key]
		handle := column.appendSlot(nil, ix.slots[129])[0]
		_, _, ok := selectedOrderedPosition(&side.index, owner, handle, ix.slots[129])
		require.True(t, ok)
		_, _, ok = selectedOrderedPosition(&side.index, owner, handle, 90000)
		require.False(t, ok)
	}
	updates := [][]syncConstraint{{{a: -1, b: 20000}}, nil, {{a: 2, b: 30000}}}
	_, _, prepared, err := ix.planUpsert([]int{0, 129, 1599}, updates)
	require.NoError(t, err)
	prepared.prepare(ix.writeRoot)
	require.True(t, prepared.inverse.valid)
	require.NoError(t, ix.Upsert([]int{0, 129, 1599}, updates))
	checkAttachedInverse(t, ix, ix.values.Len()+1)
}

// Both preparations read the same published payloads; the independent native
// traversal is the semantic control for the inverse-selected block masks.
func TestSelectedOrderedMutationMatchesNativeTraversal(t *testing.T) {
	ix, rule := orderedSelectionFixture(t)
	for step := range 20 {
		id := step * 13
		m := orderedSelectionMutation(ix, id, 999)
		selected := selectOrderedMemberships(m, postingOwnerKey{node: rule.nodeID}, &rule.index)
		require.NotNil(t, selected)
		additions := []orderedAddition[int]{{-100 - step, ix.slots[id]}, {2000 + step, ix.slots[id]}}
		native, accelerated := rule.index, rule.index
		undoNative := mutateOrdered(&native, m.removed, additions, rule.dir, false)
		undoSelected := mutateSelectedOrdered(&accelerated, m.removed, additions, rule.dir, false, selected)
		require.Len(t, accelerated.blocks, len(native.blocks))
		for bi, block := range native.blocks {
			actual := accelerated.blocks[bi]
			require.True(t, block.bits.Equals(actual.bits))
			require.Len(t, actual.items, len(block.items))
			for pos, item := range block.items {
				require.Equal(t, item.value, actual.items[pos].value)
				require.True(t, item.bits.Equals(actual.items[pos].bits))
			}
		}
		undoNative()
		undoSelected()
		require.Same(t, rule.index.blocks[0].bits, native.blocks[0].bits)
		require.Same(t, rule.index.blocks[0].bits, accelerated.blocks[0].bits)
		require.NoError(t, ix.Upsert([]int{id, 999}, [][]syncConstraint{
			{{a: additions[0].value}, {a: additions[1].value}}, {{missingA: true}},
		}))
		checkAttachedInverse(t, ix, ix.values.Len()+1)
	}
}

func TestOrderedSelectionCompareByOperatorComponents(t *testing.T) {
	ix, err := New[syncConstraint, int](CompareBy(syncA, syncOp, cmp.Compare[int])).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 31), make([][]syncConstraint, 31)
	for i := range 30 {
		ids[i] = i
		rows[i] = []syncConstraint{{a: i + 20, op: Operator(i % 5)}, {a: i + 2000, op: Operator((i + 2) % 5)}}
	}
	ids[30], rows[30] = 999, []syncConstraint{{missingA: true}}
	require.NoError(t, ix.Upsert(ids, rows))
	rule := ix.writeRoot.(*compareByRule[syncConstraint, int])
	m := orderedSelectionMutation(ix, 1, 7, 12, 999)
	var count uint64
	for op, index := range rule.indexes {
		selected := selectOrderedMemberships(m, postingOwnerKey{node: rule.nodeID, part: uint8(op)}, index)
		require.NotNil(t, selected)
		count += selected.memberships
	}
	require.EqualValues(t, 6, count)
	_, _, noop, err := ix.planUpsert([]int{1, 7, 12, 999}, [][]syncConstraint{rows[1], rows[7], rows[12], rows[30]})
	require.NoError(t, err)
	noop.prepare(ix.writeRoot)
	require.False(t, noop.changed)
	require.True(t, noop.inverse.valid)
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 9999, op: OperatorEQ}}}))
	checkAttachedInverse(t, ix, ix.values.Len()+1)
}
