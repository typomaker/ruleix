package ruleix

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

//nolint:gocognit // Keep the independent generation model adjacent to each operation.
func TestMutableEntryCountMatchesIndependentModel(t *testing.T) {
	for schemaNumber, schema := range syncSchemas() {
		t.Run(fmt.Sprint(schemaNumber), func(t *testing.T) {
			var inspector Inspector
			ix, err := New[syncConstraint, int](Inspect(&inspector, schema)).Build()
			require.NoError(t, err)
			model, touched := map[int]int{}, map[int]bool{}
			rng := rand.New(rand.NewPCG(19, 37))
			for step := 0; step < 100; step++ {
				if step%9 == 8 {
					require.NoError(t, ix.Sync())
					for id := range model {
						if !touched[id] {
							delete(model, id)
						}
					}
					clear(touched)
				} else {
					ids, rows := make([]int, 16), make([][]syncConstraint, 16)
					for i := range ids {
						id, count := rng.IntN(96), rng.IntN(4)
						ids[i], rows[i] = id, make([]syncConstraint, count)
						for j := range rows[i] {
							rows[i][j] = syncConstraint{a: id % 7, b: id + 100}
						}
						if count == 0 {
							delete(model, id)
							delete(touched, id)
						} else {
							model[id], touched[id] = count, true
						}
					}
					require.NoError(t, ix.Upsert(ids, rows))
				}
				total := 0
				for _, count := range model {
					total += count
				}
				require.Equal(t, total, ix.entryCount)
				require.EqualValues(t, total, inspector.Snapshot().EntryCount())
				require.EqualValues(t, len(model), inspector.Snapshot().RuleCount())
			}
			require.NoError(t, ix.Sync())
			require.NoError(t, ix.Sync())
			require.Zero(t, ix.entryCount)
			require.Zero(t, inspector.Snapshot().EntryCount())
		})
	}
}

func TestMutableEntryCountSurvivesCompactionAndFailedUpdate(t *testing.T) {
	var inspector Inspector
	ix, err := New[syncConstraint, int](Inspect(&inspector, Include(syncA))).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 1024), make([][]syncConstraint, 1024)
	for i := range ids {
		ids[i], rows[i] = i, []syncConstraint{{a: i % 8}, {a: i % 8}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	require.NoError(t, ix.Sync())
	require.NoError(t, ix.Upsert([]int{1023}, [][]syncConstraint{{{a: 9}, {a: 10}, {a: 11}}}))
	require.NoError(t, ix.Sync())
	require.Equal(t, 1, ix.values.Len())
	require.Equal(t, 3, ix.entryCount)
	require.EqualValues(t, 3, inspector.Snapshot().EntryCount())
	require.Error(t, ix.Upsert([]int{1}, nil))
	require.Equal(t, 3, ix.entryCount)
	require.NoError(t, ix.Upsert([]int{1023, 1023, 1023}, [][]syncConstraint{nil, {{a: 4}}, {{a: 5}, {a: 6}}}))
	require.Equal(t, 2, ix.entryCount)
	require.EqualValues(t, 2, inspector.Snapshot().EntryCount())
	unobserved, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	require.NoError(t, unobserved.Upsert([]int{1}, [][]syncConstraint{{{a: 1}}}))
	require.NoError(t, unobserved.Sync())
	require.Zero(t, unobserved.entryCount)
	require.Nil(t, unobserved.counts)
}
