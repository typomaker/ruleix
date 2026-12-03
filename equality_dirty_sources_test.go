package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestUnchangedEqualityDoesNotReinternOrReprepare(t *testing.T) {
	ix, err := New[int, int](Include(func(value int) (int, bool) { return value, true })).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 1024), make([][]int, 1024)
	for n := range ids {
		ids[n] = n
		rows[n] = []int{n % 2}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	rule := ix.writeRoot.(*eqRule[int, int, int])
	interner := newBitmapInterner()
	interner.useRegistry(ix.sourceRegistry)
	// Disable publication tables while keeping the established leaf bindings and
	// owner certificate. With no dirty data, no new registration may occur.
	interner.canonical = nil
	interner.registry.canonical = nil
	require.NotPanics(t, func() { rule.internBitmaps(interner) })
	// A nil done map similarly rejects accidental COW preparation of old sources.
	prepared := &bitmapSearchPreparation{registry: ix.sourceRegistry, reuse: true}
	require.NotPanics(t, func() { rule.prepareSearchWith(prepared) })
	require.Nil(t, prepared.done)
}

func TestDirtyEqualitySourcesTrackPackingAndRollback(t *testing.T) {
	index := newEqualityIndex[int](0)
	for key := range 8 {
		for n := range uint32(40) {
			index.add(key, uint32(key)*40+n)
		}
	}
	interner := newBitmapInterner()
	index.internSources(interner, false)
	prepared := &bitmapSearchPreparation{done: make(map[*roaring.Bitmap]struct{})}
	index.prepareSources(prepared, false)
	require.Nil(t, index.dirtyBitmaps)
	removed := roaring.New()
	removed.AddRange(0, 40)
	plan := planEqualityMutation(&index, removed, map[int][]uint32{7: {500}}, []int{7})
	undo := plan.apply()
	offset, found := equalityMutationOffset(&index, 7)
	require.True(t, found)
	require.Equal(t, uint32(0), offset)
	require.Equal(t, []uint32{0}, index.dirtyBitmaps.ToArray())
	seen := 0
	index.visitDirtyBitmapSets(func(set *equalitySet) { seen++; require.True(t, set.contains(500)) })
	require.Equal(t, 1, seen)
	undo()
	require.Nil(t, index.dirtyBitmaps)
	checkEqualityBitmapOffsets(t, &index)
}

func TestDirtyEqualityPreservesSingletonOwnershipCensus(t *testing.T) {
	rule := &eqRule[int, int, int]{values: newEqualityIndex[int](0), wildcard: roaring.BitmapOf(7)}
	rule.values.addBitmap(3, 7)
	first := newBitmapInterner()
	first.useRegistry(nil)
	first.singletonRefs = make([]uint32, 9)
	first.preparation = &bitmapSearchPreparation{registry: first.registry, done: make(map[*roaring.Bitmap]struct{})}
	rule.internBitmaps(first)
	rule.prepareSearchWith(first.preparation)
	require.Equal(t, uint32(2), first.singletonRefs[7])
	registry := first.finishRegistry()
	registry.owners = map[any]struct{}{rule: {}}
	next := newBitmapInterner()
	next.useRegistry(registry)
	next.singletonRefs = make([]uint32, 9)
	next.preparation = &bitmapSearchPreparation{registry: registry, reuse: true, done: make(map[*roaring.Bitmap]struct{})}
	rule.internBitmaps(next)
	require.Equal(t, uint32(2), next.singletonRefs[7])
	offset, _ := equalityMutationOffset(&rule.values, 3)
	rule.values.storeSet(offset, equalitySet{bits: roaring.BitmapOf(7, 8)})
	require.Nil(t, rule.values.singleBitmaps)
	latest := newBitmapInterner()
	latest.useRegistry(next.finishRegistry())
	latest.singletonRefs = make([]uint32, 9)
	rule.internBitmaps(latest)
	require.Equal(t, uint32(1), latest.singletonRefs[7])
}

func TestWildcardSourceInvalidationRollsBack(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1, 2}, [][]syncConstraint{{{a: 1}}, {{missingA: true}}}))
	rule := ix.writeRoot.(*eqRule[syncConstraint, int, int])
	previous := rule.wildcardSource
	_, _, mutation, err := ix.planUpsert([]int{1}, [][]syncConstraint{{{missingA: true}}})
	require.NoError(t, err)
	mutation.prepare(ix.writeRoot)
	ix.mu.Lock()
	mutation.visit(ix.writeRoot)
	require.Zero(t, rule.wildcardSource)
	mutation.rollback()
	ix.restorePostingHandles()
	ix.mu.Unlock()
	require.Equal(t, previous, rule.wildcardSource)
	require.Nil(t, rule.values.dirtyBitmaps)
}
