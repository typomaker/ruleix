package ruleix

import (
	"math"
	"testing"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func checkEqualityHandles[K comparable](t *testing.T, index *equalityIndex[K],
	owner *postingComponent,
) map[K]postingHandle {
	t.Helper()
	if owner == nil {
		require.Zero(t, index.sets.Len())
		return map[K]postingHandle{}
	}
	found := make(map[K]postingHandle)
	unique := make(map[postingHandle]bool)
	index.visit(func(key K, set *equalitySet) {
		require.NotZero(t, set.handle)
		require.False(t, unique[set.handle])
		unique[set.handle] = true
		position, live := owner.handles.position(set.handle)
		require.True(t, live)
		require.Same(t, set, index.sets.at(position))
		found[key] = set.handle
	})
	require.Equal(t, uint64(len(found)), owner.handles.live)
	return found
}

func TestEqualityHandlesFollowLiveIndexAndSync(t *testing.T) {
	ix, err := New[int, int](Include(func(value int) (int, bool) { return value, true })).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{10, 20, 30, 40}, [][]int{{1, 2}, {3}, {4}, {1}}))
	rule := ix.writeRoot.(*eqRule[int, int, int])
	owner := ix.postingOwners[postingOwnerKey{node: rule.nodeID}]
	initial := checkEqualityHandles(t, &rule.values, owner)
	require.NoError(t, ix.Sync())
	require.NoError(t, ix.Upsert([]int{10, 20}, [][]int{{1, 5}, {3}}))
	after := checkEqualityHandles(t, &rule.values, owner)
	for _, key := range []int{1, 3, 4} {
		require.Equal(t, initial[key], after[key])
	}
	require.Equal(t, initial[2], after[5])
	require.NoError(t, ix.Upsert([]int{10}, [][]int{nil}))
	checkEqualityHandles(t, &rule.values, owner)
	require.NoError(t, ix.Upsert([]int{40, 60}, [][]int{{1}, {6}}))
	require.Equal(t, initial[2], checkEqualityHandles(t, &rule.values, owner)[6])
	// Start an independent cycle and retain only ID 40.
	require.NoError(t, ix.Sync())
	require.NoError(t, ix.Upsert([]int{40}, [][]int{{1}}))
	require.NoError(t, ix.Sync())
	require.Equal(t, map[int]postingHandle{1: initial[1]}, checkEqualityHandles(t, &rule.values, owner))
	require.NoError(t, ix.Sync())
	require.Empty(t, checkEqualityHandles(t, &rule.values, owner))
	require.Equal(t, postingHandles{}, owner.handles)
	require.NoError(t, ix.Upsert([]int{70}, [][]int{{7}}))
	require.Equal(t, postingHandle(1), checkEqualityHandles(t, &rule.values, owner)[7])
}

func TestExcludeHandlesAndWildcardDoNotRetainUserKeys(t *testing.T) {
	ix, err := New[int, int](Exclude(func(value int) (int, bool) { return value, value != 0 })).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1, 2}, [][]int{{10, 20, 0}, {20}}))
	rule := ix.writeRoot.(*notRule[int, int])
	owner := ix.postingOwners[postingOwnerKey{node: rule.nodeID}]
	before := checkEqualityHandles(t, &rule.values, owner)
	require.NoError(t, ix.Upsert([]int{1}, [][]int{{30}}))
	after := checkEqualityHandles(t, &rule.values, owner)
	require.Equal(t, before[20], after[20])
	require.Equal(t, before[10], after[30])
	require.NoError(t, ix.Upsert([]int{1, 2}, [][]int{nil, nil}))
	require.Empty(t, checkEqualityHandles(t, &rule.values, owner))
}

func TestEqualityHandlePreflightRollbackRestoresAllOwners(t *testing.T) {
	ruleA := Include(func(value [2]int) (int, bool) { return value[0], true })
	ruleB := Include(func(value [2]int) (int, bool) { return value[1], true })
	ix, err := New[[2]int, int](All(ruleA, ruleB)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1, 2}, [][][2]int{{{1, 99}, {2, 99}}, {{3, 99}}}))
	root := ix.writeRoot.(*allRule[[2]int])
	a := root.children[0].(*eqRule[[2]int, int, int])
	b := root.children[1].(*eqRule[[2]int, int, int])
	oa, ob := ix.postingOwners[postingOwnerKey{node: a.nodeID}], ix.postingOwners[postingOwnerKey{node: b.nodeID}]
	beforeA, beforeB := checkEqualityHandles(t, &a.values, oa), checkEqualityHandles(t, &b.values, ob)
	previousNext := ob.handles.next
	ob.handles.next = uint64(math.MaxUint32) + 1
	generation := ix.syncedGeneration
	err = ix.Upsert([]int{1}, [][][2]int{{{4, 100}}})
	require.ErrorContains(t, err, "posting handle space exhausted")
	require.Equal(t, beforeA, checkEqualityHandles(t, &a.values, oa))
	require.Equal(t, beforeB, checkEqualityHandles(t, &b.values, ob))
	require.Equal(t, generation, ix.syncedGeneration)
	matches := [][]int{nil, nil}
	ix.Search([][2]int{{1, 99}, {4, 100}}, matches)
	require.Equal(t, [][]int{{1}, nil}, matches)
	ob.handles.next = previousNext
	require.NoError(t, ix.Upsert([]int{1}, [][][2]int{{{4, 100}}}))
	checkEqualityHandles(t, &a.values, oa)
	checkEqualityHandles(t, &b.values, ob)
}

func TestEqualityHandlePlanPrecisionAndValidation(t *testing.T) {
	index := newEqualityIndex[int](0)
	index.add(10, 1)
	index.add(20, 2)
	key := postingOwnerKey{node: 9}
	owners := make(map[postingOwnerKey]*postingComponent)
	plan, err := planEqualityHandles(&index, key, 0, owners)
	require.NoError(t, err)
	require.Zero(t, index.sets.get(uint32(0)).handle)
	plan.apply()
	owners[key] = plan.owner
	checkEqualityHandles(t, &index, plan.owner)
	// Coarsening may create a new key domain. Reset the old component identity.
	plan, err = planEqualityHandles(&index, key, 2, owners)
	require.NoError(t, err)
	require.Zero(t, plan.owner.precision)
	plan.apply()
	require.Equal(t, uint32(2), plan.owner.precision)
	checkEqualityHandles(t, &index, plan.owner)
	index.sets.mutable(uint32(0)).handle = 9999
	_, err = planEqualityHandles(&index, key, 2, owners)
	require.ErrorContains(t, err, "inconsistent equality posting handle")
	index.sets.mutable(uint32(0)).handle = index.sets.get(uint32(1)).handle
	_, err = planEqualityHandles(&index, key, 2, owners)
	require.ErrorContains(t, err, "inconsistent equality posting handle")
}

func TestEqualityPostingHandleUses64BitPadding(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("64-bit posting layout invariant")
	}
	type previous struct {
		single uint32
		small  []uint32
		bits   *roaring.Bitmap
		source physicalSourceID
		class  uint32
	}
	var before previous
	var after equalitySet
	require.Equal(t, unsafe.Sizeof(before), unsafe.Sizeof(after))
	require.Equal(t, unsafe.Offsetof(before.small), unsafe.Offsetof(after.small))
	require.Equal(t, unsafe.Offsetof(before.bits), unsafe.Offsetof(after.bits))
	require.Equal(t, unsafe.Offsetof(before.source), unsafe.Offsetof(after.source))
	require.Equal(t, unsafe.Offsetof(before.class), unsafe.Offsetof(after.class))
}

func TestEqualityHandlesSurviveSlotCompaction(t *testing.T) {
	ix, err := New[int, int](Include(func(value int) (int, bool) { return value, true })).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 130), make([][]int, 130)
	for i := range ids {
		ids[i] = i
		rows[i] = []int{i}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	rule := ix.writeRoot.(*eqRule[int, int, int])
	owner := ix.postingOwners[postingOwnerKey{node: rule.nodeID}]
	handle := checkEqualityHandles(t, &rule.values, owner)[129]
	require.NoError(t, ix.Sync())
	require.NoError(t, ix.Upsert([]int{129}, [][]int{{129}}))
	require.NoError(t, ix.Sync())
	require.Equal(t, 1, ix.values.Len())
	require.Equal(t, uint32(0), ix.slots[129])
	require.Equal(t, map[int]postingHandle{129: handle}, checkEqualityHandles(t, &rule.values, owner))
	require.NoError(t, ix.Sync())
	require.Equal(t, postingHandles{}, owner.handles)
}
