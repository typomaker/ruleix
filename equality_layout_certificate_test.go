package ruleix

import (
	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestEqualityLayoutCertificate(t *testing.T) {
	ix, err := New[int, int](Include(func(v int) (int, bool) { return v, true })).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1, 2, 3}, [][]int{{7}, {7}, {8}}))
	rule := ix.writeRoot.(*eqRule[int, int, int])
	key := rule.equalityPostingOwner()
	_, _, m, err := ix.planUpsert([]int{1}, [][]int{{8, 8}})
	require.NoError(t, err)
	m.prepare(ix.writeRoot)
	require.True(t, m.stablePostingLayouts()[key])
	updates, err := planPostingHandles(ix.writeRoot, ix.postingOwners, nil, m.stablePostingLayouts())
	require.NoError(t, err)
	require.Empty(t, updates)
	m.inverse.valid = false
	require.Nil(t, m.stablePostingLayouts())
	updates, err = planPostingHandles(ix.writeRoot, ix.postingOwners, nil, m.stablePostingLayouts())
	require.NoError(t, err)
	require.Len(t, updates, 1)

	for _, constraints := range [][][]int{{{9}}, {nil, nil}} {
		ids := []int{1}
		if len(constraints) == 2 {
			ids = []int{1, 2}
		}
		_, _, m, err = ix.planUpsert(ids, constraints)
		require.NoError(t, err)
		m.prepare(ix.writeRoot)
		require.False(t, m.stableLayouts[key])
		require.Contains(t, m.handleDeltas, key)
	}
}

func TestEqualityLayoutCertificateGuards(t *testing.T) {
	index := newEqualityIndex[int](0)
	index.add(7, 1)
	key := postingOwnerKey{}
	owners := make(map[postingOwnerKey]*postingComponent)
	update, err := planEqualityHandles(&index, key, 0, owners)
	require.NoError(t, err)
	update.apply()
	owners[key] = update.owner
	entry := equalityMutationEntry[int]{key: 7, offset: 0, existed: true,
		before: index.sets.get(0), after: index.sets.get(0)}
	plan := equalityMutationPlan[int]{index: &index, entries: []equalityMutationEntry[int]{entry}}
	fresh := func() *indexMutation[int] {
		return &indexMutation[int]{
			fingerprints: make(map[*roaring.Bitmap]bitmapFingerprint),
			inverse:      &inverseMutationSource{owners: owners, valid: true},
		}
	}
	for _, damage := range []func(*indexMutation[int], *equalityMutationPlan[int]){
		func(m *indexMutation[int], _ *equalityMutationPlan[int]) { m.fingerprints = nil },
		func(m *indexMutation[int], _ *equalityMutationPlan[int]) { m.inverse = nil },
		func(m *indexMutation[int], _ *equalityMutationPlan[int]) { m.inverse.valid = false },
		func(m *indexMutation[int], _ *equalityMutationPlan[int]) { m.inverse.owners = nil },
		func(_ *indexMutation[int], p *equalityMutationPlan[int]) { p.entries[0].before.handle = 0 },
		func(_ *indexMutation[int], p *equalityMutationPlan[int]) { p.entries[0].offset = 1 },
		func(_ *indexMutation[int], p *equalityMutationPlan[int]) { p.entries[0].after.handle++ },
	} {
		m := fresh()
		p := plan
		p.entries = append([]equalityMutationEntry[int](nil), plan.entries...)
		damage(m, &p)
		certifyEqualityLayout(m, key, &index, 0, p)
		require.Empty(t, m.stablePostingLayouts())
	}
	m := fresh()
	certifyEqualityLayout(m, key, &index, 1, plan)
	require.Empty(t, m.stablePostingLayouts())
	owners[key].handles.live++
	m = fresh()
	certifyEqualityLayout(m, key, &index, 0, plan)
	require.Empty(t, m.stablePostingLayouts())
}
