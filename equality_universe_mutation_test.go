package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"

	"github.com/stretchr/testify/require"
)

func TestEqualityUniverseTracksDistinctMembershipDeltas(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	rule := ix.writeRoot.(*eqRule[syncConstraint, int, int])
	model := make(map[int][]syncConstraint)
	check := func() {
		var want uint64
		for _, values := range model {
			concrete := make(map[int]bool)
			wildcard := false
			for _, value := range values {
				if value.missingA {
					wildcard = true
				} else {
					concrete[value.a] = true
				}
			}
			want += uint64(len(concrete))
			if wildcard {
				want++
			}
		}
		require.True(t, rule.universeReady)
		require.Equal(t, want, rule.equalityUniverseCardinality())
		require.Equal(t, want, rule.universeCount)
	}
	apply := func(ids []int, rows [][]syncConstraint) {
		require.NoError(t, ix.Upsert(ids, rows))
		for n, id := range ids {
			if len(rows[n]) == 0 {
				delete(model, id)
			} else {
				model[id] = rows[n]
			}
		}
		check()
	}
	apply([]int{1, 2}, [][]syncConstraint{
		{{a: 1}, {a: 1}, {a: 2}, {missingA: true}, {missingA: true}}, {{a: 2}},
	})
	apply([]int{1, 1, 3}, [][]syncConstraint{{{a: 99}}, {{a: 3}, {a: 4}}, {{missingA: true}}})
	apply([]int{2}, [][]syncConstraint{nil})
	require.NoError(t, ix.Sync())
	check()
	apply([]int{3}, [][]syncConstraint{{{missingA: true}, {a: 8}}})
	require.NoError(t, ix.Sync())
	delete(model, 1)
	check()
	require.NoError(t, ix.Sync())
	clear(model)
	check()
}

func TestEqualityUniversePreparationAndRollback(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1, 2}, [][]syncConstraint{{{a: 1}, {missingA: true}}, {{a: 2}}}))
	rule := ix.writeRoot.(*eqRule[syncConstraint, int, int])
	require.EqualValues(t, 3, rule.universeCount)
	_, _, m, err := ix.planUpsert([]int{1, 3}, [][]syncConstraint{{{a: 3}, {a: 4}}, {{missingA: true}}})
	require.NoError(t, err)
	m.prepare(ix.writeRoot)
	require.EqualValues(t, 3, rule.universeCount)
	require.True(t, rule.universeReady)
	m.visit(ix.writeRoot)
	require.EqualValues(t, 4, rule.equalityUniverseCardinality())
	m.rollback()
	require.True(t, rule.universeReady)
	require.EqualValues(t, 3, rule.equalityUniverseCardinality())
	require.ElementsMatch(t, []int{1}, searchSync(t, ix, []syncConstraint{{a: 1}})[0])
}

func TestEqualityUniverseNativeInsertionInvalidatesCache(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 1}}}))
	rule := ix.writeRoot.(*eqRule[syncConstraint, int, int])
	require.True(t, rule.universeReady)
	rule.insert(syncConstraint{a: 2}, 4)
	require.False(t, rule.universeReady)
	require.EqualValues(t, 2, rule.equalityUniverseCardinality())
}

func TestEqualityUniverseInvalidatesAfterLossyMembershipMerging(t *testing.T) {
	for _, prepared := range []bool{false, true} {
		t.Run(map[bool]string{false: "direct", true: "prepared"}[prepared], func(t *testing.T) {
			rule := &eqRule[streamingOrderedFixture, int, uint64]{
				wildcard: roaring.BitmapOf(9), quantizer: newEqualityQuantizer(15),
				coarsen: coarsenEqualityHash, less: lessEqualityHash,
				universeReady: true, universeCount: 7,
				values: testEqualityValues(map[uint64]*roaring.Bitmap{
					0: roaring.BitmapOf(0, 1), 1 << 62: roaring.BitmapOf(0),
					2 << 62: roaring.BitmapOf(2), 3 << 62: roaring.BitmapOf(2, 3),
				}),
			}
			if prepared {
				_, apply, ok := rule.prepareStreamingNext()
				require.True(t, ok)
				require.True(t, rule.universeReady)
				require.EqualValues(t, 7, rule.equalityUniverseCardinality())
				apply()
			} else {
				rule.rebuildEqualityNext()
			}
			require.False(t, rule.universeReady)
			require.EqualValues(t, 5, rule.equalityUniverseCardinality())
		})
	}
}
