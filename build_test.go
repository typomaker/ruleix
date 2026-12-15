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

func TestZipPanicsForDifferentLengths(t *testing.T) {
	require.PanicsWithValue(t, "ruleix: cannot zip 2 constraints with 1 IDs", func() {
		ruleix.Zip([]int{1, 2}, []string{"one"})
	})
}

func TestBuilderCreatesIndependentIndexes(t *testing.T) {
	builder := ruleix.New[buildConstraint, string](buildSchema())

	firstEntries := ruleix.Zip(
		[]buildConstraint{{value: 10, operator: ptr(ruleix.OperatorGTE)}},
		[]string{"first"},
	)
	first, err := builder.Build(firstEntries)
	require.NoError(t, err)

	secondEntries := ruleix.Zip(
		[]buildConstraint{{value: 20, operator: ptr(ruleix.OperatorGTE)}},
		[]string{"second"},
	)
	second, err := builder.Build(secondEntries)
	require.NoError(t, err)

	var gotRows [1][]string
	first.Search([]buildConstraint{{value: 20, operator: ptr(ruleix.OperatorGTE)}}, gotRows[:])
	require.Equal(t, []string{"first"}, gotRows[0])
	gotRows[0] = gotRows[0][:0]
	second.Search([]buildConstraint{{value: 10, operator: ptr(ruleix.OperatorGTE)}}, gotRows[:])
	require.Empty(t, gotRows[0])
	gotRows[0] = gotRows[0][:0]
	second.Search([]buildConstraint{{value: 20, operator: ptr(ruleix.OperatorGTE)}}, gotRows[:])
	require.Equal(t, []string{"second"}, gotRows[0])
}

func TestSchemaBuildsIndependentIndexes(t *testing.T) {
	schema := ruleix.All(
		ruleix.Include(ruleix.GetterFromPointer(func(v buildConstraint) *int { return &v.value })),
		buildSchema(),
	)

	firstEntries := ruleix.Zip(
		[]buildConstraint{{value: 10, operator: ptr(ruleix.OperatorEQ)}},
		[]string{"first"},
	)
	first, err := ruleix.New[buildConstraint, string](schema).Build(firstEntries)
	require.NoError(t, err)

	secondEntries := ruleix.Zip(
		[]buildConstraint{{value: 20, operator: ptr(ruleix.OperatorEQ)}},
		[]string{"second"},
	)
	second, err := ruleix.New[buildConstraint, string](schema).Build(secondEntries)
	require.NoError(t, err)

	var gotRows [1][]string
	first.Search([]buildConstraint{{value: 10}}, gotRows[:])
	require.Equal(t, []string{"first"}, gotRows[0])
	gotRows[0] = gotRows[0][:0]
	first.Search([]buildConstraint{{value: 20}}, gotRows[:])
	require.Empty(t, gotRows[0], "the later build must not mutate the first index")

	gotRows[0] = gotRows[0][:0]
	second.Search([]buildConstraint{{value: 20}}, gotRows[:])
	require.Equal(t, []string{"second"}, gotRows[0])
	gotRows[0] = gotRows[0][:0]
	second.Search([]buildConstraint{{value: 10}}, gotRows[:])
	require.Empty(t, gotRows[0], "indexes must not share mutable posting lists")
}

func TestBuiltIndexSupportsConcurrentSearch(t *testing.T) {
	entries := ruleix.Zip([]buildConstraint{{value: 10, operator: ptr(ruleix.OperatorGTE)}}, []int{1})
	ix, err := ruleix.New[buildConstraint, int](buildSchema()).Build(entries)
	require.NoError(t, err)

	var wg sync.WaitGroup
	for n := 0; n < 16; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var got []int
			for i := 0; i < 100; i++ {
				got = got[:0]
				gotRows := [][]int{got}
				ix.Search([]buildConstraint{{value: 20, operator: ptr(ruleix.OperatorGTE)}}, gotRows)
				got = gotRows[0]
				require.Equal(t, []int{1}, got)
			}
		}()
	}
	wg.Wait()
}

func TestBuildConsumesInputOnceAndAssignsStableIDs(t *testing.T) {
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

	index, err := ruleix.New[int, string](schema).Build(entries)
	require.NoError(t, err)
	require.Equal(t, 3, consumed, "Build must consume the input exactly once")

	var gotRows [1][]string
	index.Search([]int{30}, gotRows[:])
	got := gotRows[0]
	require.Equal(t, []string{"first"}, got, "Build must preserve assigned internal IDs")
}

func TestBuildDoesNotRetainConstraintsUntilInputIsConsumed(t *testing.T) {
	type mutableConstraint struct{ value int }
	get := func(v *mutableConstraint) (int, bool) { return v.value, true }
	reused := &mutableConstraint{}
	entries := func(yield func(*mutableConstraint, int) bool) {
		for value := 1; value <= 3; value++ {
			reused.value = value
			if !yield(reused, value) {
				return
			}
		}
	}

	index, err := ruleix.New[*mutableConstraint, int](
		ruleix.Lossy(ruleix.Include(get), ruleix.MemoryLimit(1<<20)),
	).Build(entries)
	require.NoError(t, err)

	for value := 1; value <= 3; value++ {
		var gotRows [1][]int
		index.Search([]*mutableConstraint{&mutableConstraint{value: value}}, gotRows[:])
		got := gotRows[0]
		require.Equal(t, []int{value}, got)
	}
}
