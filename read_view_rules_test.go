package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestReadRuleClonerKeepsTransparentWrappersAndDropsPendingApply(t *testing.T) {
	bits := roaring.BitmapOf(1, 2)
	preparePrivatePosting(bits)
	leaf := newMatchAllRule[int](bits, true)
	sources := []Rule[int]{
		&lossyRule[int]{child: leaf, limit: 1000},
		&inspectRule[int]{child: leaf, dst: &inspectorState{}},
		&streamingAdaptiveLeaf[int]{child: leaf, nextUsage: 100, nextUsagePrepared: true,
			nextUsageOK: true, approximate: true, nextApply: func() { t.Fatal("writer callback ran") }},
	}
	cloner := &ruleReadCloner[int]{}
	require.Nil(t, cloner.clone(nil))
	for _, source := range sources {
		clone := cloner.clone(source)
		require.NotSame(t, source, clone)
		result := roaring.New()
		clone.search(0, result, newBitmapPool())
		require.Equal(t, []uint32{1, 2}, result.ToArray())
		require.Same(t, clone, cloner.clone(source))
	}
	adaptive := cloner.clone(sources[2]).(*streamingAdaptiveLeaf[int])
	require.Nil(t, adaptive.nextApply)
	require.False(t, adaptive.nextUsagePrepared)
	require.True(t, adaptive.approximate)
	require.NotSame(t, leaf, adaptive.child)
	require.Same(t, cloner.clone(leaf), adaptive.child)
}

func TestReadViewExecutionAndDuplicateProvidersUseFrozenLeaves(t *testing.T) {
	getter := func(value int) (int, bool) { return value, value != 0 }
	ids := &nodeIDAllocator{}
	left := Include(getter).newState(ids, nil).(*eqRule[int, int, int])
	right := Include(getter).newState(ids, nil).(*eqRule[int, int, int])
	for id := range uint32(64) {
		left.insert(1, id)
		right.insert(1, id)
	}
	left.insert(0, 100)
	right.insert(0, 100)
	interner := newBitmapInterner()
	left.internBitmaps(interner)
	right.internBitmaps(interner)
	source := &allRule[int]{children: []Rule[int]{left, right}}
	source.prepareSearch()
	require.NotNil(t, source.duplicateEquality)
	clone := (&ruleReadCloner[int]{}).clone(source).(*allRule[int])
	require.NotSame(t, left, clone.children[0])
	require.Same(t, clone.children[0], clone.execution[0].directID)
	require.Same(t, clone.children[0], clone.duplicateEquality.providers[0])
	install := prepareEqualityMutation(&left.values, roaring.BitmapOf(0), nil, nil)
	undo := install()
	old, current := roaring.New(), roaring.New()
	clone.search(1, old, newBitmapPool())
	source.search(1, current, newBitmapPool())
	require.True(t, old.Contains(0))
	require.False(t, current.Contains(0))
	require.Equal(t, uint64(65), old.GetCardinality())
	require.Equal(t, uint64(64), current.GetCardinality())
	undo()
}
