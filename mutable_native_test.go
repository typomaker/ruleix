package ruleix

import (
	"cmp"
	"fmt"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestCompactMutationMaterializesOnlyTouchedBlocks(t *testing.T) {
	schema := All(Include(syncA), Between(syncA, syncB, cmp.Compare[int]))
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	ids := make([]int, 4096)
	values := make([][]syncConstraint, len(ids))
	for i := range ids {
		ids[i] = i
		values[i] = []syncConstraint{{a: i, b: 10000 + i}}
	}
	require.NoError(t, ix.Upsert(ids, values))
	require.NoError(t, ix.Sync())
	raw := ix.writeRoot.(*allRule[syncConstraint]).children[1].(*betweenRule[syncConstraint, int])
	require.NotNil(t, raw.compact)
	m := &indexMutation[syncConstraint]{removed: roaring.BitmapOf(1),
		added: []mutationEntry[syncConstraint]{{value: syncConstraint{a: 50000, b: 60000}, id: 1}},
		seen:  make(map[Rule[syncConstraint]]Rule[syncConstraint])}
	m.visit(ix.writeRoot)
	materialized := 0
	for _, side := range []*orderedRule[syncConstraint, int]{raw.from, raw.until} {
		for _, block := range side.index.blocks {
			for _, item := range block.items {
				if item.bits != nil {
					materialized++
				}
			}
		}
	}
	require.LessOrEqual(t, materialized, 8*orderedBlockSize)
	m.rollback()
	require.Equal(t, []int{1}, searchSync(t, ix, []syncConstraint{{a: 1, b: 10001}})[0])
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 50000, b: 60000}}}))
	require.Equal(t, []int{1}, searchSync(t, ix, []syncConstraint{{a: 50000, b: 60000}})[0])
}

func TestUnchangedLossyReplacementPreservesSearchResults(t *testing.T) {
	schemas := []Rule[syncConstraint]{GreaterOrEqual(syncA, cmp.Compare[int]), LessOrEqual(syncA, cmp.Compare[int]),
		Between(syncA, syncB, cmp.Compare[int]), CompareBy(syncA, syncOp, cmp.Compare[int])}
	for n, schema := range schemas {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			ix, err := New[syncConstraint, int](Lossy(schema, MemoryLimit(8000))).Build()
			require.NoError(t, err)
			ids := make([]int, 1024)
			values := make([][]syncConstraint, len(ids))
			for i := range ids {
				ids[i] = i
				values[i] = []syncConstraint{{a: i, b: 2000 + i, op: Operator(i % 5)}}
			}
			require.NoError(t, ix.Upsert(ids, values))
			require.NoError(t, ix.Sync())
			queries := make([]syncConstraint, 25)
			for i := range queries {
				queries[i] = syncConstraint{a: i * 41, b: 2000 + i*41}
			}
			before := searchSync(t, ix, queries)
			require.NoError(t, ix.Upsert(ids, values))
			require.NoError(t, ix.Sync())
			checkMutablePostingDirectories(t, ix)
			require.Equal(t, before, searchSync(t, ix, queries))
		})
	}
}

func TestLossyFittingSupportsPartiallyPackedBetween(t *testing.T) {
	schema := All(Include(syncA), Lossy(Between(syncA, syncB, cmp.Compare[int]), MemoryLimit(150000)))
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	ids := make([]int, 2400)
	values := make([][]syncConstraint, len(ids))
	for i := range ids {
		ids[i] = i
		values[i] = []syncConstraint{{a: i, b: 10000 + i}}
	}
	require.NoError(t, ix.Upsert(ids[:1600], values[:1600]))
	require.NoError(t, ix.Sync())
	require.NoError(t, ix.Upsert(ids[1600:], values[1600:]))
	queries := make([]syncConstraint, 80)
	for i := range queries {
		queries[i] = syncConstraint{a: i * 29, b: 10000 + i*29}
	}
	found := searchSync(t, ix, queries)
	for i, row := range found {
		require.Equal(t, []int{i * 29}, row)
	}
	require.NoError(t, ix.Upsert(ids[:1600], values[:1600]))
	require.NoError(t, ix.Sync())
	require.Equal(t, found, searchSync(t, ix, queries))
}

func TestEmptyLossyPopulationRestartsAtExactPrecision(t *testing.T) {
	schemas := []Rule[syncConstraint]{Include(syncA), GreaterOrEqual(syncA, cmp.Compare[int]),
		Between(syncA, syncB, cmp.Compare[int]), CompareBy(syncA, syncOp, cmp.Compare[int])}
	for n, schema := range schemas {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var inspector Inspector
			ix, err := New[syncConstraint, int](Inspect(&inspector, Lossy(schema, MemoryLimit(20000)))).Build()
			require.NoError(t, err)
			ids := make([]int, 2048)
			values := make([][]syncConstraint, len(ids))
			for i := range ids {
				ids[i] = i
				values[i] = []syncConstraint{{a: i, b: 10000 + i, op: Operator(i % 5)}}
			}
			require.NoError(t, ix.Upsert(ids, values))
			require.NoError(t, ix.Sync())
			require.Equal(t, RuleModeLossy, inspector.Snapshot().Mode())
			require.NoError(t, ix.Upsert(ids, make([][]syncConstraint, len(ids))))
			require.Equal(t, RuleModeExact, inspector.Snapshot().Mode())
			freshIDs := []int{9000, 9001}
			fresh := [][]syncConstraint{{{a: 1, b: 10, op: OperatorEQ}}, {{a: 3, b: 30, op: OperatorEQ}}}
			require.NoError(t, ix.Upsert(freshIDs, fresh))
			require.NoError(t, ix.Sync())
			reference, err := New[syncConstraint, int](schema).Build()
			require.NoError(t, err)
			require.NoError(t, reference.Upsert(freshIDs, fresh))
			queries := []syncConstraint{{a: 0, b: 20}, {a: 1, b: 20}, {a: 2, b: 20}, {a: 3, b: 20}, {a: 4, b: 20}}
			require.Equal(t, searchSync(t, reference, queries), searchSync(t, ix, queries))
			require.Equal(t, RuleModeExact, inspector.Snapshot().Mode())
		})
	}
}

func TestPackedBoundsReleaseMetadataAfterSharedSingletonCollapse(t *testing.T) {
	schema := All(Include(syncA), Between(syncA, syncB, cmp.Compare[int]))
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	ids := make([]int, 1025)
	values := make([][]syncConstraint, len(ids))
	for i := 0; i < 1024; i++ {
		ids[i] = i + 100
		values[i] = []syncConstraint{{a: i, b: 10000 + i}}
	}
	ids[1024] = 2
	for i := 0; i < 1024; i++ {
		values[1024] = append(values[1024], syncConstraint{a: 10000 + i, b: 20000 + i})
	}
	require.NoError(t, ix.Upsert(ids, values))
	require.NoError(t, ix.Sync())
	raw := ix.writeRoot.(*allRule[syncConstraint]).children[1].(*betweenRule[syncConstraint, int])
	require.NotNil(t, raw.compact)
	require.NoError(t, ix.Upsert([]int{2}, [][]syncConstraint{values[1024]}))
	require.NoError(t, ix.Sync())
	require.Nil(t, raw.compact, "one shared singleton is cheaper than an arena for repeated bounds")
	require.Empty(t, raw.from.index.singletons)
	require.Empty(t, raw.until.index.singletons)
	require.Equal(t, []int{2}, searchSync(t, ix, []syncConstraint{{a: 10000, b: 20000}})[0])
}
