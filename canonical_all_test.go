package ruleix

import (
	"cmp"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

type canonicalConstraint struct {
	value    int
	until    int
	operator Operator
}

func canonicalEntries() ([]canonicalConstraint, []int) {
	return []canonicalConstraint{
		{value: 1, until: 5, operator: OperatorGTE},
		{value: 2, until: 6, operator: OperatorLTE},
		{value: 3, until: 7, operator: OperatorEQ},
	}, []int{10, 20, 30}
}

func TestBuildCanonicalizesRepeatedExactAllChildren(t *testing.T) {
	constructors := []struct {
		name string
		rule func() Rule[canonicalConstraint]
	}{
		{"Equality", func() Rule[canonicalConstraint] {
			return Include(func(v canonicalConstraint) (int, bool) { return v.value, true })
		}},
		{"Ordered", func() Rule[canonicalConstraint] {
			return GreaterOrEqual(func(v canonicalConstraint) (int, bool) { return v.value, true }, cmp.Compare[int])
		}},
		{"Between", func() Rule[canonicalConstraint] {
			return Between(
				func(v canonicalConstraint) (int, bool) { return v.value, true },
				func(v canonicalConstraint) (int, bool) { return v.until, true },
				cmp.Compare[int],
			)
		}},
		{"CompareBy", func() Rule[canonicalConstraint] {
			return CompareBy(
				func(v canonicalConstraint) (int, bool) { return v.value, true },
				func(v canonicalConstraint) (Operator, bool) { return v.operator, true },
				cmp.Compare[int],
			)
		}},
	}
	constraints, ids := canonicalEntries()
	for _, constructor := range constructors {
		t.Run(constructor.name, func(t *testing.T) {
			for _, aliases := range []int{2, 4, 8} {
				t.Run(fmt.Sprint(aliases), func(t *testing.T) {
					shared := constructor.rule()
					children := make([]Rule[canonicalConstraint], aliases)
					for i := range children {
						children[i] = shared
					}
					index, err := New[canonicalConstraint, int](All(children...)).Build(Zip(constraints, ids))
					require.NoError(t, err)
					require.Equal(t, 1, index.nodes)
					_, remainsAll := index.root.(*allRule[canonicalConstraint])
					require.False(t, remainsAll)

					var want, got []int
					single, err := New[canonicalConstraint, int](shared).Build(Zip(constraints, ids))
					require.NoError(t, err)
					wantRows := [][]int{want}
					single.Search([]canonicalConstraint{constraints[1]}, wantRows)
					want = wantRows[0]
					gotRows := [][]int{got}
					index.Search([]canonicalConstraint{constraints[1]}, gotRows)
					got = gotRows[0]
					require.Equal(t, want, got)
				})
			}
		})
	}
}

func TestCanonicalRangeOperationIDsContainCompletePolicy(t *testing.T) {
	getter := func(v canonicalConstraint) (int, bool) { return v.value, true }
	until := func(v canonicalConstraint) (int, bool) { return v.until, true }

	ordered := Greater(getter, cmp.Compare[int]).(*orderedRule[canonicalConstraint, int])
	orderedDescriptor := ordered.canonicalDescriptor()
	require.Equal(t, uint8(1), orderedDescriptor.operationCount)
	require.Equal(t, canonicalOperationID{
		representation: canonicalOrdered,
		owner:          ordered, queryBound: ordered, role: canonicalWholeValue,
		direction: greaterThan, inclusive: false,
		wildcard: canonicalMissingStoredMatches, comparator: canonicalOpaqueComparator,
	}, orderedDescriptor.operations[0])

	between := Between(getter, until, cmp.Compare[int]).(*betweenRule[canonicalConstraint, int])
	betweenDescriptor := between.canonicalDescriptor()
	require.Equal(t, uint8(2), betweenDescriptor.operationCount)
	require.Equal(t, canonicalLowerBound, betweenDescriptor.operations[0].role)
	require.Equal(t, canonicalBetween, betweenDescriptor.operations[0].representation)
	require.Equal(t, greaterThan, betweenDescriptor.operations[0].direction)
	require.True(t, betweenDescriptor.operations[0].inclusive)
	require.Same(t, between.from, betweenDescriptor.operations[0].queryBound)
	require.Equal(t, canonicalUpperBound, betweenDescriptor.operations[1].role)
	require.Equal(t, canonicalBetween, betweenDescriptor.operations[1].representation)
	require.Equal(t, lessThan, betweenDescriptor.operations[1].direction)
	require.True(t, betweenDescriptor.operations[1].inclusive)
	require.Same(t, between.until, betweenDescriptor.operations[1].queryBound)

	compareBy := CompareBy(
		getter,
		func(v canonicalConstraint) (Operator, bool) { return v.operator, true },
		cmp.Compare[int],
	).(*compareByRule[canonicalConstraint, int])
	compareDescriptor := compareBy.canonicalDescriptor()
	require.Equal(t, uint8(5), compareDescriptor.operationCount)
	for operator := OperatorEQ; operator <= OperatorGTE; operator++ {
		require.Equal(t, canonicalCompareBy, compareDescriptor.operations[operator].representation)
		require.Equal(t, operator, compareDescriptor.operations[operator].operator)
		require.Equal(t, canonicalStoredOperator, compareDescriptor.operations[operator].role)
		require.Same(t, compareBy, compareDescriptor.operations[operator].owner)
		require.Same(t, compareBy, compareDescriptor.operations[operator].queryBound)
	}
}

func TestCanonicalOperationIDsNeverAliasIndependentOpaqueRules(t *testing.T) {
	getter := func(v canonicalConstraint) (int, bool) { return v.value, true }
	first := GreaterOrEqual(getter, cmp.Compare[int]).(*orderedRule[canonicalConstraint, int])
	second := GreaterOrEqual(getter, cmp.Compare[int]).(*orderedRule[canonicalConstraint, int])
	require.NotEqual(t, first.canonicalDescriptor(), second.canonicalDescriptor())
}

func TestBuildCanonicalizesRepeatedChildrenThroughNestedAll(t *testing.T) {
	shared := Include(func(v canonicalConstraint) (int, bool) { return v.value, true })
	constraints, ids := canonicalEntries()
	index, err := New[canonicalConstraint, int](All(All(shared, shared), shared)).Build(Zip(constraints, ids))
	require.NoError(t, err)
	require.Equal(t, 1, index.nodes)
	_, remainsAll := index.root.(*allRule[canonicalConstraint])
	require.False(t, remainsAll)
}

func TestBuildDoesNotCanonicalizeSimilarIndependentRules(t *testing.T) {
	getter := func(v canonicalConstraint) (int, bool) { return v.value, true }
	constraints, ids := canonicalEntries()
	index, err := New[canonicalConstraint, int](All(Include(getter), Include(getter))).Build(Zip(constraints, ids))
	require.NoError(t, err)
	require.Equal(t, 2, index.nodes)
	require.IsType(t, &allRule[canonicalConstraint]{}, index.root)
}

func TestBuildCanonicalizationPreservesSeparateInspectSites(t *testing.T) {
	shared := Include(func(v canonicalConstraint) (int, bool) { return v.value, true })
	var first, second Inspector
	constraints, ids := canonicalEntries()
	index, err := New[canonicalConstraint, int](All(
		Inspect(&first, shared),
		Inspect(&second, shared),
	)).Build(Zip(constraints, ids))
	require.NoError(t, err)
	require.Equal(t, 1, index.nodes)
	require.Equal(t, uint64(len(constraints)), first.Snapshot().EntryCount())
	require.Equal(t, uint64(len(constraints)), second.Snapshot().EntryCount())
	require.Len(t, index.root.(*allRule[canonicalConstraint]).children, 1)
	observed := index.observedRoot.(*allRule[canonicalConstraint]).children[0].(*inspectedRuntimeRule[canonicalConstraint])
	require.Len(t, observed.aliases, 1)

	index.localTelemetry.Store(63)
	var matchesRows [1][]int
	index.Search([]canonicalConstraint{constraints[0]}, matchesRows[:])
	require.Equal(t, []int{10}, matchesRows[0])
	require.Equal(t, first.Snapshot().ResultCardinality(), second.Snapshot().ResultCardinality())
	require.Equal(t, uint64(1), first.Snapshot().ResultCardinality().One)
}

func TestIdentityABRetainsBaselineAndCompilesIntegratedAliases(t *testing.T) {
	shared := Include(func(v canonicalConstraint) (int, bool) { return v.value, true })
	constraints, ids := canonicalEntries()
	var inspectors [4]Inspector
	schema := All(
		Inspect(&inspectors[0], shared), Inspect(&inspectors[1], shared),
		Inspect(&inspectors[2], shared), Inspect(&inspectors[3], shared),
	)
	baseline := buildIdentityABIndex(t, identityBaseline, schema, constraints, ids)
	integrated := buildIdentityABIndex(t, identityIntegrated, schema, constraints, ids)
	require.Len(t, baseline.index.root.(*allRule[canonicalConstraint]).children, 4)
	require.Len(t, integrated.index.root.(*allRule[canonicalConstraint]).children, 1)

	var baselineMatchesRows, integratedMatchesRows [1][]int
	baseline.index.Search([]canonicalConstraint{constraints[0]}, baselineMatchesRows[:])
	integrated.index.Search([]canonicalConstraint{constraints[0]}, integratedMatchesRows[:])
	baselineMatches, integratedMatches := baselineMatchesRows[0], integratedMatchesRows[0]
	require.Equal(t, baselineMatches, integratedMatches)
}
