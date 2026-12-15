//nolint:lll // Test schemas keep focused pointer getters inline.
package ruleix_test

import (
	"cmp"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

func TestBatchSearchRepeatsEqualityNodesWithoutChangingResults(t *testing.T) {
	type pair struct{ store, region *int }
	ix := buildZip(t, ruleix.All(
		ruleix.Include(ruleix.GetterFromPointer(func(v pair) *int { return v.store })),
		ruleix.Include(ruleix.GetterFromPointer(func(v pair) *int { return v.region })),
	), []pair{
		{},
		{store: ptr(10)},
		{store: ptr(10), region: ptr(20)},
		{store: ptr(10), region: ptr(30)},
		{store: ptr(11), region: ptr(20)},
	}, []string{"global", "store", "region-20", "region-30", "other-store"})
	queries := []pair{
		{store: ptr(10), region: ptr(20)},
		{store: ptr(10), region: ptr(30)},
		{},
		{store: ptr(10), region: ptr(20)},
	}
	found := make([][]string, len(queries))
	ix.Search(queries, found)
	require.Equal(t, [][]string{
		{"global", "store", "region-20"},
		{"global", "store", "region-30"},
		{"global"},
		{"global", "store", "region-20"},
	}, found)
}

func TestSearchRejectsMissingDestinationRow(t *testing.T) {
	ix := buildZip(t, ruleix.Include(ruleix.GetterFromPointer(func(v benchmarkEquality) *int { return v.optional })),
		[]benchmarkEquality{{optional: ptr(1)}}, []int{1})
	require.PanicsWithValue(t, "ruleix: batch destination length differs from conditions", func() {
		ix.Search([]benchmarkEquality{{optional: ptr(1)}}, nil)
	})
}

func TestBatchSearchRepeatsOrderedNodesWithoutChangingResults(t *testing.T) {
	ix := buildZip(t, ruleix.GreaterOrEqual(ruleix.GetterFromPointer(func(v benchmarkRange) *int { return v.value }), cmp.Compare[int]), []benchmarkRange{
		{},
		{value: ptr(5)},
		{value: ptr(10)},
		{value: ptr(15)},
	}, []string{"wildcard", "five", "ten", "fifteen"})
	queries := []benchmarkRange{
		{value: ptr(10)},
		{value: ptr(15)},
		{},
		{value: ptr(10)},
	}
	found := make([][]string, len(queries))
	ix.Search(queries, found)
	require.Equal(t, [][]string{
		{"wildcard", "five", "ten"},
		{"wildcard", "five", "ten", "fifteen"},
		{"wildcard"},
		{"wildcard", "five", "ten"},
	}, found)
}

func TestBatchSearchCompareBy(t *testing.T) {
	ix := buildZip(t, ruleix.CompareBy(ruleix.GetterFromPointer(func(v benchmarkRange) *int { return v.value }), ruleix.GetterFromPointer(func(v benchmarkRange) *ruleix.Operator { return v.operator }), cmp.Compare[int]), []benchmarkRange{
		{},
		{operator: ptr(ruleix.OperatorEQ), value: ptr(10)},
		{operator: ptr(ruleix.OperatorGTE), value: ptr(5)},
		{operator: ptr(ruleix.OperatorLTE), value: ptr(15)},
	}, []string{"wildcard", "ten", "five", "fifteen"})
	queries := []benchmarkRange{
		{operator: ptr(ruleix.OperatorGTE), value: ptr(10)},
		{operator: ptr(ruleix.OperatorLTE), value: ptr(10)},
		{operator: ptr(ruleix.OperatorGTE)},
		{},
	}
	found := make([][]string, len(queries))
	ix.Search(queries, found)
	require.Equal(t, [][]string{
		{"wildcard", "ten", "five", "fifteen"},
		{"wildcard", "ten", "five", "fifteen"},
		{"wildcard"},
		{"wildcard"},
	}, found)
}

func TestBatchSearchRepeatsBetweenNodesWithoutChangingResults(t *testing.T) {
	ix := buildZip(t, ruleix.Between(ruleix.GetterFromPointer(func(v benchmarkInterval) *int { return v.from }), ruleix.GetterFromPointer(func(v benchmarkInterval) *int { return v.until }), cmp.Compare[int]), []benchmarkInterval{
		{},
		{from: ptr(0), until: ptr(20)},
		{from: ptr(5), until: ptr(15)},
		{from: ptr(10), until: ptr(30)},
	}, []string{"wildcard", "wide", "middle", "late"})
	queries := []benchmarkInterval{
		{from: ptr(10), until: ptr(15)},
		{from: ptr(15), until: ptr(25)},
		{},
		{from: ptr(10), until: ptr(15)},
	}
	found := make([][]string, len(queries))
	ix.Search(queries, found)
	require.Equal(t, [][]string{
		{"wildcard", "wide", "middle", "late"},
		{"wildcard", "late"},
		{"wildcard"},
		{"wildcard", "wide", "middle", "late"},
	}, found)
}

func TestBatchSearchRepeatsExclusionsWithoutChangingResults(t *testing.T) {
	type platformConstraint struct{ platform *string }
	ix := buildZip(t, ruleix.Exclude(ruleix.GetterFromPointer(func(v platformConstraint) *string { return v.platform })),
		[]platformConstraint{
			{},
			{platform: ptr("android")},
			{platform: ptr("ios")},
			{platform: ptr("ios")},
		}, []string{"wildcard", "both", "both", "ios-only"})
	queries := []platformConstraint{
		{platform: ptr("android")},
		{platform: ptr("ios")},
		{},
		{platform: ptr("android")},
	}
	found := make([][]string, len(queries))
	ix.Search(queries, found)
	require.Equal(t, [][]string{
		{"wildcard", "ios-only"},
		{"wildcard"},
		{"wildcard", "both", "ios-only"},
		{"wildcard", "ios-only"},
	}, found)
}

func TestConcurrentSearchWithSeparateDestinations(t *testing.T) {
	ix := buildZip(t, ruleix.All(
		ruleix.Include(ruleix.GetterFromPointer(func(v benchmarkAllValue) *int { return v.a })),
		ruleix.GreaterOrEqual(ruleix.GetterFromPointer(func(v benchmarkAllValue) *int { return v.b }), cmp.Compare[int]),
	), []benchmarkAllValue{
		{a: ptr(1), b: ptr(1)},
		{a: ptr(1), b: ptr(2)},
		{a: ptr(2), b: ptr(1)},
	}, []int{1, 2, 3})

	var wg sync.WaitGroup
	results := make(chan []int, 20*50)
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			queries := []benchmarkAllValue{{a: ptr(1), b: ptr(2)}}
			var found [1][]int
			for range 50 {
				found[0] = found[0][:0]
				ix.Search(queries, found[:])
				results <- append([]int(nil), found[0]...)
			}
		}()
	}
	wg.Wait()
	close(results)
	for got := range results {
		require.Equal(t, []int{1, 2}, got)
	}
}

func TestNestedAllBatchMatchesIndividualSearch(t *testing.T) {
	type mixed struct {
		country   *string
		minimum   *int
		excluded  *string
		operator  *ruleix.Operator
		threshold *int
	}
	schema := ruleix.All(
		ruleix.Include(ruleix.GetterFromPointer(func(v mixed) *string { return v.country })),
		ruleix.All(
			ruleix.GreaterOrEqual(ruleix.GetterFromPointer(func(v mixed) *int { return v.minimum }), cmp.Compare[int]),
			ruleix.Exclude(ruleix.GetterFromPointer(func(v mixed) *string { return v.excluded })),
		),
		ruleix.CompareBy(ruleix.GetterFromPointer(func(v mixed) *int { return v.threshold }), ruleix.GetterFromPointer(func(v mixed) *ruleix.Operator { return v.operator }), cmp.Compare[int]),
	)
	ix := buildZip(t, schema, []mixed{
		{},
		{
			country: ptr("DE"), minimum: ptr(10), excluded: ptr("marketplace"),
			operator: ptr(ruleix.OperatorGTE), threshold: ptr(5),
		},
		{
			country: ptr("DE"), minimum: ptr(20), excluded: ptr("retail"),
			operator: ptr(ruleix.OperatorLTE), threshold: ptr(30),
		},
		{country: ptr("FR"), minimum: ptr(10), operator: ptr(ruleix.OperatorEQ), threshold: ptr(15)},
	}, []string{"global", "de-minimum", "de-upper", "fr-exact"})
	queries := []mixed{
		{
			country: ptr("DE"), minimum: ptr(15), excluded: ptr("web"),
			operator: ptr(ruleix.OperatorGTE), threshold: ptr(10),
		},
		{
			country: ptr("DE"), minimum: ptr(25), excluded: ptr("retail"),
			operator: ptr(ruleix.OperatorLTE), threshold: ptr(20),
		},
		{
			country: ptr("FR"), minimum: ptr(15), excluded: ptr("web"),
			operator: ptr(ruleix.OperatorEQ), threshold: ptr(15),
		},
	}
	batch := slices.Repeat(queries, 3)
	found := make([][]string, len(batch))
	ix.Search(batch, found)
	for i, query := range batch {
		require.Equal(t, search(ix, query), found[i])
	}
}
