package ruleix

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

type syncConstraint struct {
	a, b               int
	missingA, missingB bool
	op                 Operator
}

func syncA(c syncConstraint) (int, bool)       { return c.a, !c.missingA }
func syncB(c syncConstraint) (int, bool)       { return c.b, !c.missingB }
func syncOp(c syncConstraint) (Operator, bool) { return c.op, true }

func syncSchemas() []Rule[syncConstraint] {
	eq := Include(syncA)
	return []Rule[syncConstraint]{
		eq, Exclude(syncA), Greater(syncA, cmp.Compare[int]), GreaterOrEqual(syncA, cmp.Compare[int]),
		Less(syncA, cmp.Compare[int]), LessOrEqual(syncA, cmp.Compare[int]),
		Between(syncA, syncB, cmp.Compare[int]), CompareBy(syncA, syncOp, cmp.Compare[int]),
		All[syncConstraint](), All(eq, eq, Include(syncB), Exclude(syncB)),
		All(Include(syncB), Between(syncA, syncB, cmp.Compare[int]), CompareBy(syncA, syncOp, cmp.Compare[int])),
	}
}

func searchSync(t *testing.T, ix *Index[syncConstraint, int], queries []syncConstraint) [][]int {
	t.Helper()
	dst := make([][]int, len(queries))
	ix.Search(queries, dst)
	return dst
}

//nolint:gocognit // Keep the model operation and independent oracle adjacent.
func TestMutableIndexAgainstIndependentBuild(t *testing.T) {
	for schemaNumber, schema := range syncSchemas() {
		t.Run(fmt.Sprint(schemaNumber), func(t *testing.T) {
			ix, err := New[syncConstraint, int](schema).Build()
			require.NoError(t, err)
			rng := rand.New(rand.NewPCG(123, 456))
			model := map[int][]syncConstraint{}
			marked := map[int]bool{}
			var order []int
			queries := make([]syncConstraint, 40)
			randomValue := func() syncConstraint {
				return syncConstraint{a: rng.IntN(24), b: rng.IntN(24),
					missingA: rng.IntN(5) == 0, missingB: rng.IntN(5) == 0, op: Operator(rng.IntN(5))}
			}
			for i := range queries {
				queries[i] = randomValue()
			}
			for step := 0; step < 120; step++ {
				if step%11 == 10 {
					require.NoError(t, ix.Sync())
					order = slices.DeleteFunc(order, func(id int) bool {
						if !marked[id] {
							delete(model, id)
							return true
						}
						return false
					})
					clear(marked)
				} else {
					size := rng.IntN(10)
					ids := make([]int, size)
					values := make([][]syncConstraint, size)
					for row := range ids {
						id := rng.IntN(28)
						ids[row] = id
						count := rng.IntN(4)
						for j := 0; j < count; j++ {
							values[row] = append(values[row], randomValue())
						}
						if count == 0 {
							delete(model, id)
							delete(marked, id)
							order = slices.DeleteFunc(order, func(x int) bool { return x == id })
							continue
						}
						if _, exists := model[id]; !exists {
							order = append(order, id)
						}
						model[id] = values[row]
						marked[id] = true
					}
					require.NoError(t, ix.Upsert(ids, values))
				}
				checkMutablePostingDirectories(t, ix)
				reference, _, err := buildIndex[syncConstraint, int](schema, func(yield func(syncConstraint, int) bool) {
					for _, id := range order {
						for _, value := range model[id] {
							if !yield(value, id) {
								return
							}
						}
					}
				}, false, nil)
				require.NoError(t, err)
				require.Equal(t, searchSync(t, reference, queries), searchSync(t, ix, queries), "step %d", step)
			}
		})
	}
}

func TestUpsertDeletionGenerationsAndOrder(t *testing.T) {
	ix, err := New[int, string](All[int]()).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]string{"a", "b", "c"}, [][]int{{1}, {2}, {3}}))
	require.NoError(t, ix.Sync())
	require.NoError(t, ix.Upsert([]string{"a", "b", "b", "c", "absent"}, [][]int{{4}, nil, {5}, {}, nil}))
	found := make([][]string, 1)
	ix.Search([]int{0}, found)
	require.Equal(t, []string{"a", "b"}, found[0])
	require.NoError(t, ix.Sync())
	found[0] = nil
	ix.Search([]int{0}, found)
	require.Equal(t, []string{"a", "b"}, found[0])
	require.NoError(t, ix.Sync())
	found[0] = nil
	require.False(t, ix.Search([]int{0}, found))
	require.Empty(t, found[0])
	require.NoError(t, ix.Upsert(nil, nil))
	require.Error(t, ix.Upsert([]string{"bad"}, nil))
}

func TestUpsertValidationLeavesWholeBatchUnchanged(t *testing.T) {
	schema := CompareBy(syncA, syncOp, cmp.Compare[int])
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1, 2}, [][]syncConstraint{{{a: 1, op: OperatorEQ}}, {{a: 2, op: OperatorEQ}}}))
	before := searchSync(t, ix, []syncConstraint{{a: 1}, {a: 2}, {a: 3}})
	require.Error(t, ix.Upsert([]int{1, 2, 3}, [][]syncConstraint{nil, {{a: 3}}, {{op: 255}}}))
	require.Equal(t, before, searchSync(t, ix, []syncConstraint{{a: 1}, {a: 2}, {a: 3}}))
	require.NoError(t, ix.Sync())
	require.Equal(t, 2, int(ix.live.GetCardinality()))
}

func TestConcurrentPublicSearchAndUpdates(t *testing.T) {
	schema := All(Include(syncA), GreaterOrEqual(syncB, cmp.Compare[int]))
	t.Run("equality", func(t *testing.T) { runConcurrentSync(t, Include(syncA)) })
	t.Run("exact", func(t *testing.T) { runConcurrentSync(t, schema) })
	t.Run("lossy", func(t *testing.T) { runConcurrentSync(t, Lossy(schema, MemoryLimit(1<<20))) })
}

func runConcurrentSync(t *testing.T, schema Rule[syncConstraint]) {
	t.Helper()
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	var wg sync.WaitGroup
	for worker := 0; worker < 5; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for n := 0; n < 40; n++ {
				id := worker*100 + n
				require.NoError(t, ix.Upsert([]int{id}, [][]syncConstraint{{{a: worker, b: n}}}))
				if worker == 0 && n%7 == 0 {
					require.NoError(t, ix.Sync())
				}
				size := 20
				if n%2 == 0 {
					size = 1
				}
				found := make([][]int, size)
				ix.Search(make([]syncConstraint, size), found)
			}
		}(worker)
	}
	wg.Wait()
	require.NoError(t, ix.Sync())
}

func TestGenerationOverflowAndHistoricalSlotReclamation(t *testing.T) {
	ix, err := New[int, int](Include(func(v int) (int, bool) { return v, true })).Build()
	require.NoError(t, err)
	for cycle := 0; cycle < 6; cycle++ {
		ids := make([]int, 200)
		values := make([][]int, 200)
		for i := range ids {
			ids[i] = cycle*200 + i
			values[i] = []int{i}
		}
		require.NoError(t, ix.Upsert(ids, values))
		require.NoError(t, ix.Sync())
		require.LessOrEqual(t, ix.values.Len(), 400)
		found := make([][]int, 1)
		ix.Search([]int{199}, found)
		require.Equal(t, []int{cycle*200 + 199}, found[0])
	}
	ix.syncedGeneration = math.MaxUint64
	require.NoError(t, ix.Upsert([]int{9999}, [][]int{{42}}))
	require.NoError(t, ix.Sync())
	require.Equal(t, 1, int(ix.live.GetCardinality()))
	require.NoError(t, ix.Sync())
	require.Zero(t, int(ix.live.GetCardinality()))
	require.LessOrEqual(t, ix.values.Len(), 64)
}
