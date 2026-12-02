package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

type observedRule struct {
	name           string
	cardinalityFor func(int) uint64
	order          *[]string
}

func (*observedRule) rule()                                                   {}
func (r *observedRule) newState(*nodeIDAllocator, *buildStatistics) Rule[int] { return r }
func (*observedRule) validate(int) error                                      { return nil }
func (*observedRule) insert(int, uint32)                                      {}
func (r *observedRule) cardinality(value int, _ *bitmapPool) uint64 {
	return r.cardinalityFor(value)
}
func (r *observedRule) estimateCardinality(value int) uint64 {
	return r.cardinalityFor(value)
}
func (r *observedRule) search(_ int, dst *roaring.Bitmap, _ *bitmapPool) {
	*r.order = append(*r.order, r.name)
	dst.Add(0)
}
func (*observedRule) exclude(int, *roaring.Bitmap, *bitmapPool)    {}
func (*observedRule) collectBuildStatistics([]nodeBuildStatistics) {}

func TestAllMaterializesFiltersInEstimatedCardinalityOrder(t *testing.T) {
	var order []string
	left := &observedRule{
		name: "left",
		cardinalityFor: func(value int) uint64 {
			if value == 1 {
				return 100
			}
			return 1
		},
		order: &order,
	}
	right := &observedRule{
		name: "right",
		cardinalityFor: func(value int) uint64 {
			if value == 1 {
				return 1
			}
			return 100
		},
		order: &order,
	}
	entries := zipFixture([]int{0}, []string{"match"})
	ix, err := buildFixture(New[int, string](All[int](left, right)), entries)
	require.NoError(t, err)

	var dst []string
	ix.SearchOne(1, &dst)
	require.Equal(t, []string{"right", "left"}, order)

	order = nil
	dst = dst[:0]
	ix.SearchOne(2, &dst)
	require.Equal(t, []string{"left", "right"}, order)
}
