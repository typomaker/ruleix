package ruleix

import (
	"cmp"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

type finalizedOrderedFixture struct {
	value    int
	operator Operator
}

func finalizedOrderedValue(value finalizedOrderedFixture) (int, bool) { return value.value, true }

func TestMutableIndexRetainsOrderedPrecisionControllerState(t *testing.T) {
	constraints := make([]finalizedOrderedFixture, 128)
	ids := make([]int, len(constraints))
	for i := range constraints {
		constraints[i].value = i
		ids[i] = i
	}

	exact, err := buildFixture(New[finalizedOrderedFixture, int](
		GreaterOrEqual(finalizedOrderedValue, cmp.Compare[int]),
	), zipFixture(constraints, ids))
	require.NoError(t, err)
	require.True(t, exact.root.(*orderedRule[finalizedOrderedFixture, int]).build.mutable)

	approximate, err := buildFixture(New[finalizedOrderedFixture, int](Lossy(
		GreaterOrEqual(finalizedOrderedValue, cmp.Compare[int]), MemoryLimit(1024),
	)), zipFixture(constraints, ids))
	require.NoError(t, err)
	require.True(t, approximate.root.(*orderedRule[finalizedOrderedFixture, int]).build.mutable)
}

func TestMutableIndexRetainsBetweenAndCompareByPrecisionState(t *testing.T) {
	constraints := make([]finalizedOrderedFixture, 128)
	ids := make([]int, len(constraints))
	for i := range constraints {
		constraints[i] = finalizedOrderedFixture{value: i, operator: OperatorEQ}
		ids[i] = i
	}

	betweenIndex, err := buildFixture(New[finalizedOrderedFixture, int](Lossy(
		Between(finalizedOrderedValue, finalizedOrderedValue, cmp.Compare[int]), MemoryLimit(2048),
	)), zipFixture(constraints, ids))
	require.NoError(t, err)
	between := betweenIndex.root.(*betweenRule[finalizedOrderedFixture, int])
	require.True(t, between.from.build.mutable)
	require.True(t, between.until.build.mutable)

	compareIndex, err := buildFixture(New[finalizedOrderedFixture, int](Lossy(CompareBy(
		finalizedOrderedValue,
		func(value finalizedOrderedFixture) (Operator, bool) { return value.operator, true },
		cmp.Compare[int],
	), MemoryLimit(1024))), zipFixture(constraints, ids))
	require.NoError(t, err)
	comparison := compareIndex.root.(*compareByRule[finalizedOrderedFixture, int])
	require.True(t, comparison.build.mutable)
	require.NotNil(t, comparison.equalityLookup)

	var matches []int
	compareIndex.SearchOne(finalizedOrderedFixture{value: 63}, &matches)
	require.Contains(t, matches, 63)
}

func TestBuildHelpersDefaultToExactWithoutTemporaryState(t *testing.T) {
	require.Nil(t, cloneOrderedRuleBuildState(nil))
	index := newOrderedIndex(cmp.Compare[int])
	index.insertPosting(7, roaring.BitmapOf(3))
	rule := &compareByRule[finalizedOrderedFixture, int]{}
	rule.indexes[OperatorEQ] = &index
	require.Same(t, index.exact(7), rule.equalityBits(7))
}

func TestOrderedFamiliesDoNotExposeBuildMode(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	index.insert(7, 1)
	ordered := &orderedRule[int, int]{
		compare: cmp.Compare[int], wildcard: roaring.New(), index: index,
		build: &orderedRuleBuildState{quantized: true},
	}
	_, orderedSelectsMode := any(ordered).(inspectionModeProvider)
	require.False(t, orderedSelectsMode)

	comparison := &compareByRule[int, int]{build: &compareByBuildState{}}
	comparison.build.quantized[OperatorEQ] = true
	_, comparisonSelectsMode := any(comparison).(inspectionModeProvider)
	require.False(t, comparisonSelectsMode)

	between := &betweenRule[int, int]{from: ordered, until: ordered}
	_, betweenSelectsMode := any(between).(inspectionModeProvider)
	require.False(t, betweenSelectsMode)

	policy := &streamingAdaptiveLeaf[int]{child: ordered, approximate: true}
	require.Equal(t, RuleModeLossy, policy.inspectionMode())
	details := policy.refreshedStreamingDetails(inspectionDetails{})
	require.True(t, details.GranularityAvailable)
	require.Equal(t, details.DistinctValues, details.GranularityValue)

	wrapped := wrapStreamingLossyLeaves[int](ordered)
	wrappedPolicy, ok := wrapped.(*streamingAdaptiveLeaf[int])
	require.True(t, ok)
	require.True(t, wrappedPolicy.approximate)
}

func TestOrderedFinalizeBuildReleasesRebuildScratch(t *testing.T) {
	rule := &orderedRule[int, int]{
		build:         &orderedRuleBuildState{},
		rebuildBlocks: make([]orderedBlock[int], 0, 4),
	}
	rule.finalizeBuild()
	require.Nil(t, rule.build)
	require.Nil(t, rule.rebuildBlocks)
}
