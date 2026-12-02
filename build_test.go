//nolint:lll // Migration coverage keeps legacy pointer getters inline.
package ruleix_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

type buildConstraint struct {
	value    int
	operator *ruleix.Operator
}

func buildSchema() ruleix.Rule[buildConstraint] {
	return ruleix.CompareBy(ruleix.GetterFromPointer(func(v buildConstraint) *int { return &v.value }), ruleix.GetterFromPointer(func(v buildConstraint) *ruleix.Operator { return v.operator }), func(a, b int) int { return a - b })
}

func TestUpsertRejectsDifferentLengths(t *testing.T) {
	ix, err := ruleix.New[int, string](ruleix.Include(func(v int) (int, bool) { return v, true })).Build()
	require.NoError(t, err)
	require.Error(t, ix.Upsert([]string{"one"}, [][]int{{1}, {2}}))
}

func TestBuilderCreatesIndependentIndexes(t *testing.T) {
	builder := ruleix.New[buildConstraint, string](buildSchema())

	firstEntries := zipFixture(
		[]buildConstraint{{value: 10, operator: ptr(ruleix.OperatorGTE)}},
		[]string{"first"},
	)
	first, err := buildFixture(builder, firstEntries)
	require.NoError(t, err)

	secondEntries := zipFixture(
		[]buildConstraint{{value: 20, operator: ptr(ruleix.OperatorGTE)}},
		[]string{"second"},
	)
	second, err := buildFixture(builder, secondEntries)
	require.NoError(t, err)

	var got []string
	first.SearchOne(buildConstraint{value: 20, operator: ptr(ruleix.OperatorGTE)}, &got)
	require.Equal(t, []string{"first"}, got)
	got = got[:0]
	second.SearchOne(buildConstraint{value: 10, operator: ptr(ruleix.OperatorGTE)}, &got)
	require.Empty(t, got)
	got = got[:0]
	second.SearchOne(buildConstraint{value: 20, operator: ptr(ruleix.OperatorGTE)}, &got)
	require.Equal(t, []string{"second"}, got)
}

func TestSchemaBuildsIndependentIndexes(t *testing.T) {
	schema := ruleix.All(
		ruleix.Include(ruleix.GetterFromPointer(func(v buildConstraint) *int { return &v.value })),
		buildSchema(),
	)

	firstEntries := zipFixture(
		[]buildConstraint{{value: 10, operator: ptr(ruleix.OperatorEQ)}},
		[]string{"first"},
	)
	first, err := buildFixture(ruleix.New[buildConstraint, string](schema), firstEntries)
	require.NoError(t, err)

	secondEntries := zipFixture(
		[]buildConstraint{{value: 20, operator: ptr(ruleix.OperatorEQ)}},
		[]string{"second"},
	)
	second, err := buildFixture(ruleix.New[buildConstraint, string](schema), secondEntries)
	require.NoError(t, err)

	var got []string
	first.SearchOne(buildConstraint{value: 10}, &got)
	require.Equal(t, []string{"first"}, got)
	got = got[:0]
	first.SearchOne(buildConstraint{value: 20}, &got)
	require.Empty(t, got, "the later build must not mutate the first index")

	got = got[:0]
	second.SearchOne(buildConstraint{value: 20}, &got)
	require.Equal(t, []string{"second"}, got)
	got = got[:0]
	second.SearchOne(buildConstraint{value: 10}, &got)
	require.Empty(t, got, "indexes must not share mutable posting lists")
}

func TestBuiltIndexSupportsConcurrentSearch(t *testing.T) {
	entries := zipFixture([]buildConstraint{{value: 10, operator: ptr(ruleix.OperatorGTE)}}, []int{1})
	ix, err := buildFixture(ruleix.New[buildConstraint, int](buildSchema()), entries)
	require.NoError(t, err)

	var wg sync.WaitGroup
	for n := 0; n < 16; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var got []int
			for i := 0; i < 100; i++ {
				got = got[:0]
				ix.SearchOne(buildConstraint{value: 20, operator: ptr(ruleix.OperatorGTE)}, &got)
				require.Equal(t, []int{1}, got)
			}
		}()
	}
	wg.Wait()
}

func TestGroupedFixtureAssignsStableIDs(t *testing.T) {
	schema := ruleix.Include(func(v int) (int, bool) { return v, true })
	consumed := 0
	entries := func(yield func(int, string) bool) {
		for _, entry := range []struct {
			constraint int
			id         string
		}{{10, "first"}, {20, "second"}, {30, "first"}} {
			consumed++
			if !yield(entry.constraint, entry.id) {
				return
			}
		}
	}

	index, err := buildFixture(ruleix.New[int, string](schema), entries)
	require.NoError(t, err)
	require.Equal(t, 3, consumed, "fixture must consume the input exactly once")

	var got []string
	index.SearchOne(30, &got)
	require.Equal(t, []string{"first"}, got, "Build must preserve assigned internal IDs")
}

func TestUpsertExtractsConstraintDataBeforeReturning(t *testing.T) {
	type mutableConstraint struct{ value int }
	get := func(v *mutableConstraint) (int, bool) { return v.value, true }
	ix, err := ruleix.New[*mutableConstraint, int](ruleix.Lossy(ruleix.Include(get), ruleix.MemoryLimit(1<<20))).Build()
	require.NoError(t, err)
	reused := &mutableConstraint{}
	for value := 1; value <= 3; value++ {
		reused.value = value
		require.NoError(t, ix.Upsert([]int{value}, [][]*mutableConstraint{{reused}}))
	}
	for value := 1; value <= 3; value++ {
		var got []int
		ix.SearchOne(&mutableConstraint{value: value}, &got)
		require.Equal(t, []int{value}, got)
	}
}

func TestConcurrentEmptyBuildsAreIndependent(t *testing.T) {
	builder := ruleix.New[int, int](ruleix.Include(func(v int) (int, bool) { return v, true }))
	indexes := make([]*ruleix.Index[int, int], 8)
	var wg sync.WaitGroup
	for n := range indexes {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			ix, err := builder.Build()
			require.NoError(t, err)
			require.NoError(t, ix.Upsert([]int{n}, [][]int{{n}}))
			indexes[n] = ix
		}(n)
	}
	wg.Wait()
	for n, ix := range indexes {
		found := make([][]int, 1)
		ix.Search([]int{n}, found)
		require.Equal(t, []int{n}, found[0])
	}
}
