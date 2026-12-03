package ruleix

import (
	"math"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestEqualityHandleDeltaPackingAndReuse(t *testing.T) {
	for _, count := range []int{1, 3, 4, 8, 32} {
		t.Run(string(rune('A'+count)), func(t *testing.T) {
			for _, drop := range []int{0, count / 2, count - 1} {
				index := newEqualityIndex[int](0)
				for key := range count {
					index.add(key, uint32(key*2))
					index.add(key, uint32(key*2+1))
				}
				key := postingOwnerKey{}
				owners := make(map[postingOwnerKey]*postingComponent)
				update, err := planEqualityHandles(&index, key, 0, owners)
				require.NoError(t, err)
				update.apply()
				owners[key] = update.owner
				before := checkEqualityHandles(t, &index, update.owner)
				removed := roaring.BitmapOf(uint32(drop*2), uint32(drop*2+1))
				plan := planEqualityMutation(&index, removed, map[int][]uint32{100: {500}}, []int{100})
				m := &indexMutation[int]{fingerprints: make(map[*roaring.Bitmap]bitmapFingerprint),
					inverse: &inverseMutationSource{owners: owners, valid: true}}
				prepareEqualityHandleDelta(m, key, &index, 0, plan)
				require.Contains(t, m.handleDeltas, key)
				require.True(t, m.stablePostingLayouts()[key])
				plan.apply()
				deltas := m.appendHandleDeltas(nil)
				require.Len(t, deltas, 1)
				deltas[0].apply()
				after := checkEqualityHandles(t, &index, update.owner)
				require.Equal(t, before[drop], after[100])
				for key, handle := range before {
					if key != drop {
						require.Equal(t, handle, after[key])
					}
				}
				called := false
				m.finishHandleDeltas(func() { called = true })()
				require.True(t, called)
				m.inverse.valid = false
				require.Empty(t, m.appendHandleDeltas(nil))
				require.Nil(t, m.stablePostingLayouts())
			}
		})
	}
}

func TestEqualityHandleDeltaCapacityFallback(t *testing.T) {
	index := newEqualityIndex[int](0)
	index.add(0, 0)
	key := postingOwnerKey{}
	owners := make(map[postingOwnerKey]*postingComponent)
	update, err := planEqualityHandles(&index, key, 0, owners)
	require.NoError(t, err)
	update.apply()
	owners[key] = update.owner
	update.owner.handles.next = math.MaxUint32 + 1
	plan := planEqualityMutation(&index, roaring.New(), map[int][]uint32{1: {1}}, []int{1})
	m := &indexMutation[int]{fingerprints: make(map[*roaring.Bitmap]bitmapFingerprint),
		inverse: &inverseMutationSource{owners: owners, valid: true}}
	prepareEqualityHandleDelta(m, key, &index, 0, plan)
	require.Empty(t, m.handleDeltas)
}

func TestEqualityHandleDeltaRejectsInconsistentSources(t *testing.T) {
	for _, damage := range []func(*indexMutation[int], *equalityMutationPlan[int], *postingComponent){
		func(m *indexMutation[int], _ *equalityMutationPlan[int], _ *postingComponent) { m.inverse = nil },
		func(_ *indexMutation[int], _ *equalityMutationPlan[int], owner *postingComponent) { owner.precision++ },
		func(_ *indexMutation[int], _ *equalityMutationPlan[int], owner *postingComponent) {
			owner.handles.live++
		},
		func(_ *indexMutation[int], p *equalityMutationPlan[int], _ *postingComponent) {
			p.entries[0].before.handle = 0
		},
		func(_ *indexMutation[int], p *equalityMutationPlan[int], owner *postingComponent) {
			owner.handles.move(p.index.sets.get(p.moves[0].from).handle, 0)
		},
	} {
		index := newEqualityIndex[int](0)
		for key := range 8 {
			index.add(key, uint32(key))
		}
		key := postingOwnerKey{}
		owners := make(map[postingOwnerKey]*postingComponent)
		update, err := planEqualityHandles(&index, key, 0, owners)
		require.NoError(t, err)
		update.apply()
		owners[key] = update.owner
		plan := planEqualityMutation(&index, roaring.BitmapOf(0), nil, nil)
		require.NotEmpty(t, plan.moves)
		m := &indexMutation[int]{fingerprints: make(map[*roaring.Bitmap]bitmapFingerprint),
			inverse: &inverseMutationSource{owners: owners, valid: true}}
		damage(m, &plan, update.owner)
		prepareEqualityHandleDelta(m, key, &index, 0, plan)
		require.Empty(t, m.handleDeltas)
	}
	m := &indexMutation[int]{}
	called := false
	m.finishHandleDeltas(func() { called = true })()
	require.True(t, called)
}

func TestEqualityHandleDeltaChurnAndRollback(t *testing.T) {
	index := newEqualityIndex[int](0)
	for key := range 8 {
		index.add(key, uint32(key))
	}
	key := postingOwnerKey{}
	owners := make(map[postingOwnerKey]*postingComponent)
	update, err := planEqualityHandles(&index, key, 0, owners)
	require.NoError(t, err)
	update.apply()
	owners[key] = update.owner
	currentID := uint32(0)
	for step := range 100 {
		nextID := uint32(100 + step)
		plan := planEqualityMutation(&index, roaring.BitmapOf(currentID),
			map[int][]uint32{int(nextID): {nextID}}, []int{int(nextID)})
		m := &indexMutation[int]{fingerprints: make(map[*roaring.Bitmap]bitmapFingerprint),
			inverse: &inverseMutationSource{owners: owners, valid: true}}
		prepareEqualityHandleDelta(m, key, &index, 0, plan)
		require.Contains(t, m.handleDeltas, key)
		undo := plan.apply()
		if step%17 == 0 {
			undo()
			restoreEqualityHandlePositions(&index, update.owner)
		} else {
			m.handleDeltas[key].apply()
			currentID = nextID
		}
		checkEqualityHandles(t, &index, update.owner)
		require.Equal(t, uint64(8), update.owner.handles.live)
		require.LessOrEqual(t, update.owner.handles.next, uint64(9))
	}
	removed := roaring.New()
	for _, set := range index.sets.all() {
		removed.Add(set.single)
	}
	plan := planEqualityMutation(&index, removed, nil, nil)
	m := &indexMutation[int]{fingerprints: make(map[*roaring.Bitmap]bitmapFingerprint),
		inverse: &inverseMutationSource{owners: owners, valid: true}}
	prepareEqualityHandleDelta(m, key, &index, 0, plan)
	require.Contains(t, m.handleDeltas, key)
	plan.apply()
	m.handleDeltas[key].apply()
	require.Zero(t, index.sets.Len())
	require.Equal(t, postingHandles{}, update.owner.handles)
}
