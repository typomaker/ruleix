package ruleix

import (
	"cmp"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestBetweenDenseUnionMatchesIndependentPredicate(t *testing.T) {
	for _, dir := range []direction{greaterThan, lessThan} {
		rule := newOrderedRule(func(v int) (int, bool) { return v, true }, cmp.Compare[int], dir, true)
		rule.index = newOrderedIndex(cmp.Compare[int])
		for value := range 256 {
			for id := range 32 {
				rule.index.insert(value, uint32(value+id*256))
			}
		}
		rule.wildcard = roaring.BitmapOf(9000)
		rule.index.prepareSearch()
		used := false
		for query := -1; query <= 256; query++ {
			dst := roaring.BitmapOf(9999)
			side := betweenSearchSide[int, int]{rule: rule, value: optionalValue[int]{value: query, ok: true}}
			if !addBetweenDenseUnion(side, dst) {
				continue
			}
			used = true
			want := roaring.BitmapOf(9000, 9999)
			for value := range 256 {
				if dir == greaterThan && value <= query || dir == lessThan && value >= query {
					for id := range 32 {
						want.Add(uint32(value + id*256))
					}
				}
			}
			require.True(t, want.Equals(dst), "direction=%v query=%v", dir, query)
			want.Remove(9999)
			empty := roaring.New()
			require.True(t, addBetweenDenseUnion(side, empty))
			require.True(t, want.Equals(empty))
		}
		require.True(t, used)
		for value := range 256 {
			require.Equal(t, uint64(32), rule.index.exact(value).GetCardinality())
		}
		require.False(t, addBetweenDenseUnion(betweenSearchSide[int, int]{rule: rule}, roaring.New()))
		rule.wildcard.Add(betweenDenseWords * 64)
		require.False(t, addBetweenDenseUnion(betweenSearchSide[int, int]{
			rule: rule, value: optionalValue[int]{value: 100, ok: true},
		}, roaring.New()))
	}
}

func TestBetweenDenseUnionDeclinesEmptyIndex(t *testing.T) {
	rule := newOrderedRule(func(v int) (int, bool) { return v, true }, cmp.Compare[int], greaterThan, true)
	require.False(t, addBetweenDenseUnion(betweenSearchSide[int, int]{
		rule: rule, value: optionalValue[int]{ok: true},
	}, roaring.New()))
}
