package ruleix

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

//nolint:gocognit // Operations and the independent uncompressed oracle stay adjacent.
func TestPackedMutationSequencesAgainstUncompressedOracle(t *testing.T) {
	schema := All(Include(func(c syncConstraint) (Operator, bool) { return c.op, true }),
		Between(syncA, syncB, cmp.Compare[int]))
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	model := map[int][]syncConstraint{}
	marked := map[int]bool{}
	order := make([]int, 1600)
	initial := make([][]syncConstraint, len(order))
	for i := range order {
		order[i] = i
		initial[i] = []syncConstraint{{a: i, b: 10000 + i, op: Operator(i % 5)}}
		model[i] = initial[i]
	}
	require.NoError(t, ix.Upsert(order, initial))
	require.NoError(t, ix.Sync())
	rng := rand.New(rand.NewPCG(871, 912))
	queries := make([]syncConstraint, 100)
	for i := range queries {
		queries[i] = syncConstraint{a: rng.IntN(2000), b: 10000 + rng.IntN(2000), op: Operator(i % 5)}
	}
	for step := 0; step < 40; step++ {
		if step%7 == 6 {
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
			ids := make([]int, 32)
			values := make([][]syncConstraint, len(ids))
			for row := range ids {
				id := rng.IntN(1800)
				ids[row] = id
				for n := rng.IntN(3); n > 0; n-- {
					values[row] = append(values[row], syncConstraint{
						a: rng.IntN(2000), b: 10000 + rng.IntN(2000), op: Operator(rng.IntN(5)),
						missingA: rng.IntN(4) == 0, missingB: rng.IntN(4) == 0})
				}
				if len(values[row]) == 0 {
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
		oracle, _, err := buildIndexPhysicalAliases[syncConstraint, int](schema, func(yield func(syncConstraint, int) bool) {
			for _, id := range order {
				for _, value := range model[id] {
					if !yield(value, id) {
						return
					}
				}
			}
		}, false, nil, buildOptions{compilePhysicalAliases: true,
			compileStrictAntonyms: true, disableBetweenCompaction: true})
		require.NoError(t, err)
		require.Equal(t, searchSync(t, oracle, queries), searchSync(t, ix, queries), "step %d", step)
	}
}
