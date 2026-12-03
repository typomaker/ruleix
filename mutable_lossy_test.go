package ruleix

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

//nolint:gocognit // Keep the model operation and independent oracle adjacent.
func TestMutableLossyCyclesPreserveSupersetAndRemoveOldIDs(t *testing.T) {
	schemas := []Rule[syncConstraint]{Include(syncA), GreaterOrEqual(syncA, cmp.Compare[int]),
		Between(syncA, syncB, cmp.Compare[int]), CompareBy(syncA, syncOp, cmp.Compare[int]),
		All(Include(syncB), GreaterOrEqual(syncA, cmp.Compare[int])),
		All(Lossy(Include(syncB), MemoryLimit(4096)), GreaterOrEqual(syncA, cmp.Compare[int])),
	}
	for n, schema := range schemas {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var inspector Inspector
			ix, err := New[syncConstraint, int](Inspect(&inspector, Lossy(schema, MemoryLimit(10000)))).Build()
			require.NoError(t, err)
			current := make(map[int][]syncConstraint)
			queries := make([]syncConstraint, 40)
			for q := range queries {
				queries[q] = syncConstraint{a: q * 31, b: q*31 + 20}
			}
			for cycle := 0; cycle < 4; cycle++ {
				ids := make([]int, 400)
				values := make([][]syncConstraint, 400)
				for i := range ids {
					ids[i] = cycle*200 + i
					values[i] = []syncConstraint{{a: i + cycle*300, b: i + cycle*300 + 30, op: Operator(i % 5)}}
					current[ids[i]] = values[i]
				}
				require.NoError(t, ix.Upsert(ids, values))
				require.NoError(t, ix.Sync())
				checkMutablePostingDirectories(t, ix)
				for id := range current {
					if id < cycle*200 {
						delete(current, id)
					}
				}
				// Explicit deletion must work even when several original keys share one
				// lossy physical posting, and must be visible before the next Sync.
				require.NoError(t, ix.Upsert([]int{ids[1], ids[2]}, [][]syncConstraint{nil, {}}))
				checkMutablePostingDirectories(t, ix)
				delete(current, ids[1])
				delete(current, ids[2])
				order := make([]int, 0, len(current))
				for id := range current {
					order = append(order, id)
				}
				slices.Sort(order)
				reference, _, err := buildIndex[syncConstraint, int](
					exactSyncSchema(schema), func(yield func(syncConstraint, int) bool) {
						for _, id := range order {
							for _, value := range current[id] {
								if !yield(value, id) {
									return
								}
							}
						}
					}, false, nil)
				require.NoError(t, err)
				expected, actual := searchSync(t, reference, queries), searchSync(t, ix, queries)
				for q := range queries {
					for _, id := range expected[q] {
						require.Contains(t, actual[q], id, "cycle %d query %d", cycle, q)
					}
					for _, id := range actual[q] {
						_, live := current[id]
						require.True(t, live, "deleted ID %d", id)
					}
				}
				usage, available := inspector.Snapshot().MemoryUsage()
				require.True(t, available)
				require.LessOrEqual(t, usage, uint64(10000))
			}
		})
	}
}

func exactSyncSchema[C any](rule Rule[C]) Rule[C] {
	switch r := rule.(type) {
	case *lossyRule[C]:
		return exactSyncSchema(r.child)
	case *allRule[C]:
		children := make([]Rule[C], len(r.children))
		for i, child := range r.children {
			children[i] = exactSyncSchema(child)
		}
		return All(children...)
	default:
		return rule
	}
}

func TestUpsertHardLimitFailureRestoresContentsAndInspector(t *testing.T) {
	schemas := []Rule[syncConstraint]{Include(syncA), GreaterOrEqual(syncA, cmp.Compare[int]),
		Between(syncA, syncB, cmp.Compare[int]), CompareBy(syncA, syncOp, cmp.Compare[int])}
	for n, schema := range schemas {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var inspector Inspector
			ix, err := New[syncConstraint, int](Inspect(&inspector, Lossy(schema, MemoryLimit(512)))).Build()
			require.NoError(t, err)
			require.NoError(t, ix.Upsert([]int{7}, [][]syncConstraint{{{a: 7, b: 9, op: OperatorEQ}}}))
			queries := []syncConstraint{{a: 7, b: 8}, {a: 100, b: 100}}
			before := searchSync(t, ix, queries)
			snapshot := inspector.Snapshot()
			ids := make([]int, 2000)
			values := make([][]syncConstraint, len(ids))
			for i := range ids {
				ids[i] = i + 100
				values[i] = []syncConstraint{{a: i, b: i + 10, op: Operator(i % 5)}}
			}
			err = ix.Upsert(ids, values)
			require.Error(t, err)
			require.Contains(t, err.Error(), "cannot fit")
			require.Equal(t, before, searchSync(t, ix, queries))
			require.Equal(t, snapshot.RuleCount(), inspector.Snapshot().RuleCount())
			require.Equal(t, snapshot.EntryCount(), inspector.Snapshot().EntryCount())
			require.Equal(t, 1, ix.entryCount)
			require.Equal(t, 1, int(ix.live.GetCardinality()))
			require.NoError(t, ix.Upsert([]int{8}, [][]syncConstraint{{{a: 8, b: 10, op: OperatorEQ}}}))
			require.NoError(t, ix.Sync())
			require.Equal(t, 2, int(ix.live.GetCardinality()))
		})
	}
}

func TestCompactBetweenCanBeUpdatedAndCompacted(t *testing.T) {
	schema := All(Include(syncA), Between(syncA, syncB, cmp.Compare[int]))
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	ids := make([]int, 1600)
	values := make([][]syncConstraint, len(ids))
	for i := range ids {
		ids[i] = i
		values[i] = []syncConstraint{{a: i, b: i + 20}}
	}
	require.NoError(t, ix.Upsert(ids, values))
	require.NoError(t, ix.Sync())
	require.NoError(t, ix.Upsert([]int{1400}, [][]syncConstraint{{{a: 4000, b: 4020}}}))
	found := searchSync(t, ix, []syncConstraint{{a: 4000, b: 4010}, {a: 1400, b: 1410}})
	require.Equal(t, []int{1400}, found[0])
	require.Empty(t, found[1])
	require.NoError(t, ix.Sync())
	require.Equal(t, 1, int(ix.live.GetCardinality()))
	require.Equal(t, 1, ix.values.Len())
	require.Equal(t, []int{1400}, searchSync(t, ix, []syncConstraint{{a: 4000, b: 4010}})[0])
}

func TestPublishedLossyIndexReleasesSpeculativeGenerations(t *testing.T) {
	schema := Lossy(All(Include(syncA), GreaterOrEqual(syncB, cmp.Compare[int])), MemoryLimit(20000))
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	ids := make([]int, 2000)
	values := make([][]syncConstraint, len(ids))
	for i := range ids {
		ids[i] = i
		values[i] = []syncConstraint{{a: i, b: i}}
	}
	require.NoError(t, ix.Upsert(ids, values))
	var check func(Rule[syncConstraint])
	check = func(rule Rule[syncConstraint]) {
		switch r := rule.(type) {
		case *allRule[syncConstraint]:
			for _, child := range r.children {
				check(child)
			}
		case *inspectionDetailsRule[syncConstraint]:
			check(r.child)
		case *streamingAdaptiveLeaf[syncConstraint]:
			require.Nil(t, r.nextApply, "an unselected future must not retain another posting generation")
			require.False(t, r.nextUsagePrepared)
			check(r.child)
		}
	}
	check(ix.writeRoot)
	require.NoError(t, ix.Sync())
	check(ix.writeRoot)
}

func TestMutableSearchPreservesLossyOptimizationEligibility(t *testing.T) {
	schema := Lossy(All(Include(syncA), Between(syncA, syncB, cmp.Compare[int])), MemoryLimit(1<<20))
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	ids := make([]int, 512)
	values := make([][]syncConstraint, len(ids))
	for i := range ids {
		ids[i] = i
		values[i] = []syncConstraint{{a: i % 16, b: 20 + i%16}}
	}
	require.NoError(t, ix.Upsert(ids, values))
	require.NoError(t, ix.Sync())
	// The immutable pipeline excludes policy-owned trees from narrow-mask and
	// small-bound compilation, including when their current leaves remain exact.
	require.False(t, ix.root.(*allRule[syncConstraint]).narrowMaskPrepared)
}
