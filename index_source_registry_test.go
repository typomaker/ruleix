package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func checkIndexSourceRegistry(t *testing.T, ix *Index[syncConstraint, int]) {
	t.Helper()
	registry := ix.sourceRegistry
	require.NotNil(t, registry)
	byID := make(map[physicalSourceID]*roaring.Bitmap)
	for _, entry := range registry.canonical {
		require.Nil(t, byID[entry.id])
		byID[entry.id] = entry.bits
	}
	for _, bucket := range registry.collisions {
		for _, entry := range bucket {
			require.Nil(t, byID[entry.id])
			byID[entry.id] = entry.bits
		}
	}
	live := make(map[*roaring.Bitmap]bool)
	require.NoError(t, visitPostingOwners(ix.writeRoot, func(rule Rule[syncConstraint]) error {
		if equality, ok := rule.(*eqRule[syncConstraint, int, int]); ok {
			require.Same(t, equality.wildcard, byID[equality.wildcardSource])
			live[equality.wildcard] = true
			equality.values.visitBitmapSets(func(set *equalitySet) {
				require.Same(t, set.bits, byID[set.source])
				live[set.bits] = true
			})
		}
		return nil
	}))
	require.Len(t, byID, len(live))
}

func TestIndexSourceRegistryPreservesAliasesAndIndependentSearch(t *testing.T) {
	schema := All(Include(syncA), Include(syncB))
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	const count = 3 * 512
	ids, rows := make([]int, count), make([][]syncConstraint, count)
	for n := range count {
		ids[n] = n
		rows[n] = []syncConstraint{{a: n % 3, b: n % 3}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	checkIndexSourceRegistry(t, ix)
	root := ix.writeRoot.(*allRule[syncConstraint])
	first := root.children[0].(*eqRule[syncConstraint, int, int])
	fixedID := first.values.get(2).source
	queries := []syncConstraint{{a: 0, b: 0}, {a: 1, b: 2}, {a: 2, b: 2}, {missingA: true, missingB: true}}
	for step := range 12 {
		rows[0] = []syncConstraint{{a: step % 2, b: step % 3}}
		require.NoError(t, ix.Upsert(ids[:1], rows[:1]))
		require.Equal(t, fixedID, first.values.get(2).source)
		checkIndexSourceRegistry(t, ix)
		reference, _, err := buildIndex[syncConstraint, int](schema, func(yield func(syncConstraint, int) bool) {
			for n := range rows {
				if !yield(rows[n][0], ids[n]) {
					return
				}
			}
		}, false, nil)
		require.NoError(t, err)
		require.Equal(t, searchSync(t, reference, queries), searchSync(t, ix, queries))
	}
	require.NoError(t, ix.Sync())
	require.NoError(t, ix.Sync())
	require.Empty(t, ix.sourceRegistry.canonical)
	require.Nil(t, ix.sourceRegistry.free)
}

func TestIndexSourceRegistrySkipsFitting(t *testing.T) {
	ix, err := New[syncConstraint, int](Lossy(Include(syncA), MemoryLimit(100000))).Build()
	require.NoError(t, err)
	require.Nil(t, ix.sourceRegistry)
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 1}}}))
	require.Nil(t, ix.sourceRegistry)
	require.NoError(t, ix.Sync())
	require.Nil(t, ix.sourceRegistry)
}

func TestIndexSourceRegistryRebindsHiddenEqualityAfterRevival(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 512), make([][]syncConstraint, 512)
	for n := range ids {
		ids[n] = n
		rows[n] = []syncConstraint{{a: 1}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	checkIndexSourceRegistry(t, ix)
	for n := range rows {
		rows[n] = []syncConstraint{{missingA: true}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	require.Empty(t, ix.sourceRegistry.canonical)
	rows[0] = []syncConstraint{{a: 2}}
	require.NoError(t, ix.Upsert(ids[:1], rows[:1]))
	checkIndexSourceRegistry(t, ix)
	found := searchSync(t, ix, []syncConstraint{{a: 1}, {a: 2}})
	require.Len(t, found[0], 511)
	require.NotContains(t, found[0], 0)
	require.Len(t, found[1], 512)
}
