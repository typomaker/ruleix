package ruleix

import (
	"cmp"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func orderedSelectionFixture(t *testing.T) (*Index[syncConstraint, int], *orderedRule[syncConstraint, int]) {
	t.Helper()
	ix, err := New[syncConstraint, int](GreaterOrEqual(syncA, cmp.Compare[int])).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 301), make([][]syncConstraint, 301)
	for i := range 300 {
		ids[i] = i
		rows[i] = []syncConstraint{{a: i}, {a: i + 1000}, {a: i}}
	}
	ids[300], rows[300] = 999, []syncConstraint{{missingA: true}}
	require.NoError(t, ix.Upsert(ids, rows))
	return ix, ix.writeRoot.(*orderedRule[syncConstraint, int])
}

func orderedSelectionMutation(ix *Index[syncConstraint, int], ids ...int) *indexMutation[syncConstraint] {
	removed := roaring.New()
	for _, id := range ids {
		removed.Add(ix.slots[id])
	}
	return &indexMutation[syncConstraint]{removed: removed,
		fingerprints: make(map[*roaring.Bitmap]bitmapFingerprint),
		inverse:      &inverseMutationSource{columns: ix.inverseColumns, owners: ix.postingOwners, valid: true}}
}

func TestOrderedSelectionMatchesNativeMemberships(t *testing.T) {
	ix, rule := orderedSelectionFixture(t)
	m := orderedSelectionMutation(ix, 1, 100, 299, 999)
	selected := selectOrderedMemberships(m, postingOwnerKey{node: rule.nodeID}, &rule.index)
	require.NotNil(t, selected)
	require.EqualValues(t, 6, selected.memberships)
	require.Equal(t, countOrderedMemberships(&rule.index, m.removed), selected.memberships)
	for bi, block := range rule.index.blocks {
		for pos, item := range block.items {
			require.Equal(t, item.bits.Intersects(m.removed), selected.includes(bi, pos))
		}
	}
	require.True(t, m.inverse.valid)
	_, _, noop, err := ix.planUpsert([]int{1, 299, 999}, [][]syncConstraint{
		{{a: 1}, {a: 1001}, {a: 1}}, {{a: 299}, {a: 1299}}, {{missingA: true}},
	})
	require.NoError(t, err)
	noop.prepare(ix.writeRoot)
	require.False(t, noop.changed)
	require.True(t, noop.inverse.valid)
}

func TestOrderedSelectionUnavailableAndEmpty(t *testing.T) {
	ix, rule := orderedSelectionFixture(t)
	key := postingOwnerKey{node: rule.nodeID}
	for _, mode := range []string{"nil-source", "invalid", "fitting"} {
		t.Run(mode, func(t *testing.T) {
			m := orderedSelectionMutation(ix, 1)
			switch mode {
			case "nil-source":
				m.inverse = nil
			case "invalid":
				m.inverse.valid = false
			case "fitting":
				m.fingerprints = nil
			}
			require.Nil(t, selectOrderedMemberships(m, key, &rule.index))
		})
	}
	m := orderedSelectionMutation(ix, 999)
	require.Zero(t, selectOrderedMemberships(m, key, (*orderedIndex[int])(nil)).memberships)
	empty := newOrderedIndex(cmp.Compare[int])
	emptyKey := postingOwnerKey{node: 1 << 20}
	m.inverse.columns[emptyKey] = membershipColumn{}
	m.inverse.owners[emptyKey] = &postingComponent{}
	require.Zero(t, selectOrderedMemberships(m, emptyKey, &empty).memberships)
	require.True(t, m.inverse.valid)
	delete(m.inverse.columns, emptyKey)
	delete(m.inverse.owners, emptyKey)
}

func TestOrderedSelectionRejectsInvalidBindings(t *testing.T) {
	for _, mode := range []string{
		"missing-column", "missing-owner", "missing-starts", "wrong-start", "wrong-end",
		"wrong-span", "dead-handle", "wrong-offset", "wrong-handle", "wrong-slot",
	} {
		t.Run(mode, func(t *testing.T) {
			ix, rule := orderedSelectionFixture(t)
			key := postingOwnerKey{node: rule.nodeID}
			owner := ix.postingOwners[key]
			column := ix.inverseColumns[key]
			slot := ix.slots[1]
			handle := column.appendSlot(nil, slot)[0]
			offset, _ := owner.handles.position(handle)
			switch mode {
			case "missing-column":
				delete(ix.inverseColumns, key)
			case "missing-owner":
				delete(ix.postingOwners, key)
			case "missing-starts":
				owner.blockStarts = nil
			case "wrong-start":
				owner.blockStarts[0] = 1
			case "wrong-end":
				owner.blockStarts[len(owner.blockStarts)-1]++
			case "wrong-span":
				owner.blockStarts[1]++
			case "dead-handle":
				owner.handles.release(handle)
			case "wrong-offset":
				owner.handles.move(handle, uint32(len(owner.ordered)))
			case "wrong-handle":
				owner.ordered[offset] = 0
			case "wrong-slot":
				pending, err := column.prepare(map[uint32][]postingHandle{slot: {owner.ordered[0]}})
				require.NoError(t, err)
				column.publish(pending)
				ix.inverseColumns[key] = column
			}
			m := orderedSelectionMutation(ix, 1)
			require.Nil(t, selectOrderedMemberships(m, key, &rule.index))
			require.False(t, m.inverse.valid)
		})
	}
}

func TestOrderedSelectionCountsIDsSharingOnePosting(t *testing.T) {
	ix, rule := orderedSelectionFixture(t)
	values := [][]syncConstraint{{{a: 7}, {a: 70}, {a: 7}}, {{a: 7}, {a: 70}}}
	require.NoError(t, ix.Upsert([]int{0, 1}, values))
	m := orderedSelectionMutation(ix, 0, 1)
	selected := selectOrderedMemberships(m, postingOwnerKey{node: rule.nodeID}, &rule.index)
	require.NotNil(t, selected)
	require.EqualValues(t, 4, selected.memberships)
	require.Equal(t, countOrderedMemberships(&rule.index, m.removed), selected.memberships)
	_, _, noop, err := ix.planUpsert([]int{0, 1}, values)
	require.NoError(t, err)
	noop.prepare(ix.writeRoot)
	require.False(t, noop.changed)
	require.True(t, noop.inverse.valid)
}
