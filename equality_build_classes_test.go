package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestEqualitySourceCountMatchesVisitedSources(t *testing.T) {
	for _, test := range []struct {
		name    string
		sources []physicalSourceID
	}{
		{"empty", nil}, {"inline", []physicalSourceID{0, 0, 0}},
		{"mixed", []physicalSourceID{0, 2, 0, 3}}, {"shared", []physicalSourceID{2, 2, 0, 2}},
	} {
		t.Run(test.name, func(t *testing.T) {
			rule := &eqRule[int, int, int]{wildcardSource: 1, wildcard: roaring.New()}
			for _, source := range test.sources {
				set := equalitySet{}
				if source != 0 {
					set.bits = roaring.BitmapOf(uint32(source))
				}
				rule.values.sets = append(rule.values.sets, set)
			}
			rule.internBitmaps(newBitmapInterner())
			var visited []equalitySourcePair
			rule.visitEqualitySources(func(pair equalitySourcePair) { visited = append(visited, pair) })
			require.Equal(t, len(visited), rule.equalitySourceCount())
			rule.internBitmaps(newBitmapInterner())
			require.Equal(t, len(visited), rule.equalitySourceCount())
			require.Equal(t, equalitySourcePair{wildcard: rule.wildcardSource}, visited[0])
			for _, pair := range visited[1:] {
				require.NotZero(t, pair.posting)
			}
		})
	}
}

func TestEqualitySourceCountRetainsDenseReservation(t *testing.T) {
	rule := &eqRule[int, int, int]{wildcardSource: 1, wildcard: roaring.New()}
	for source := physicalSourceID(2); source < 4098; source++ {
		set := equalitySet{}
		if source != 0 {
			set.bits = roaring.BitmapOf(uint32(source))
		}
		rule.values.sets = append(rule.values.sets, set)
	}
	rule.internBitmaps(newBitmapInterner())
	require.Equal(t, 4097, rule.equalitySourceCount())
}

func TestEqualityClassAssignmentSkipsInlineSources(t *testing.T) {
	rule := &eqRule[int, int, int]{
		wildcardSource: 1,
		values:         equalityIndex[int]{sets: []equalitySet{{}, {source: 2}, {source: 3}}},
	}
	rule.assignEqualityClasses(map[equalitySourcePair]uint32{
		{wildcard: 1}: 7, {wildcard: 1, posting: 2}: 11,
	})
	require.Equal(t, uint32(7), rule.wildcardClass)
	require.Zero(t, rule.values.sets[0].class)
	require.Equal(t, uint32(11), rule.values.sets[1].class)
	require.Zero(t, rule.values.sets[2].class)
}

func TestEqualitySourceCountReusesConstructionHintAfterInterning(t *testing.T) {
	rule := &eqRule[int, int, int]{wildcard: roaring.New(), values: newEqualityIndex[int](100)}
	require.Equal(t, 100, rule.values.hint)
	rule.values.add(1, 0)
	rule.values.add(2, 1)
	rule.values.sets[1].bits = roaring.BitmapOf(1, 2, 3)
	rule.internBitmaps(newBitmapInterner())
	require.Equal(t, 2, rule.equalitySourceCount())
	require.Equal(t, 2, len(rule.values.sets))
	require.GreaterOrEqual(t, cap(rule.values.sets), 100)
}
