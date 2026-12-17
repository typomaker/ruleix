//nolint:lll // Migration examples keep legacy pointer getters inline.
package ruleix_test

import (
	"cmp"
	"fmt"

	"github.com/typomaker/ruleix"
)

func Example_multiColumnRules() {
	type targetingConstraint struct {
		country         *string
		tier            *string
		minimumTotal    *int
		excludedChannel *string
	}

	schema := ruleix.All(
		ruleix.Include(ruleix.GetterFromPointer(func(c targetingConstraint) *string { return c.country })),
		ruleix.Include(ruleix.GetterFromPointer(func(c targetingConstraint) *string { return c.tier })),
		ruleix.GreaterOrEqual(ruleix.GetterFromPointer(func(c targetingConstraint) *int { return c.minimumTotal }), cmp.Compare[int]),
		ruleix.Exclude(ruleix.GetterFromPointer(func(c targetingConstraint) *string { return c.excludedChannel })),
	)

	countryDE := "DE"
	tierGold := "gold"
	minimum100 := 100
	marketplace := "marketplace"
	constraints := []targetingConstraint{
		{
			country:         &countryDE,
			tier:            &tierGold,
			minimumTotal:    &minimum100,
			excludedChannel: &marketplace,
		},
		{country: &countryDE},
		{},
	}
	ids := []string{"gold-de", "all-de", "global"}

	entries := ruleix.Zip(constraints, ids)
	index, err := ruleix.New[targetingConstraint, string](schema).Build(entries)
	if err != nil {
		panic(err)
	}

	minimum150 := 150
	web := "web"
	query := targetingConstraint{
		country:         &countryDE,
		tier:            &tierGold,
		minimumTotal:    &minimum150,
		excludedChannel: &web,
	}
	found := make([][]string, 1)
	index.Search([]targetingConstraint{query}, found)
	matches := found[0]
	fmt.Println(matches)

	// Output: [gold-de all-de global]
}

func ExampleIndex_Search() {
	type constraint struct {
		store  *int
		region *int
	}
	pointer := func(value int) *int { return &value }

	entries := ruleix.Zip(
		[]constraint{
			{},
			{store: pointer(10)},
			{store: pointer(10), region: pointer(20)},
			{store: pointer(10), region: pointer(30)},
		},
		[]string{"global", "store", "region-20", "region-30"},
	)
	index, err := ruleix.New[constraint, string](ruleix.All(
		ruleix.Include(ruleix.GetterFromPointer(func(c constraint) *int { return c.store })),
		ruleix.Include(ruleix.GetterFromPointer(func(c constraint) *int { return c.region })),
	)).Build(entries)
	if err != nil {
		panic(err)
	}

	conditions := []constraint{
		{store: pointer(10), region: pointer(20)},
		{store: pointer(10), region: pointer(30)},
	}
	found := make([][]string, len(conditions))
	index.Search(conditions, found)
	for _, matches := range found {
		fmt.Println(matches)
	}

	// Output:
	// [global store region-20]
	// [global store region-30]
}

func ExampleSchema_NewBuilder() {
	rule := ruleix.Include(func(n int) (int, bool) { return n, true })
	schema := ruleix.New[int, string](rule)
	b := schema.NewBuilder(ruleix.WithSizeHint(1))
	if err := b.Add(42, "answer"); err != nil {
		panic(err)
	}
	index, err := b.Build()
	if err != nil {
		panic(err)
	}
	found := make([][]string, 1)
	index.Search([]int{42}, found)
	fmt.Println(found[0])
	// Output: [answer]
}

func ExampleAll_repeatedIDs() {
	type row struct{ country, currency string }
	rule := ruleix.All(
		ruleix.Include(func(r row) (string, bool) { return r.country, true }),
		ruleix.Include(func(r row) (string, bool) { return r.currency, true }),
	)
	rows := []row{{"DE", "EUR"}, {"US", "USD"}}
	index, err := ruleix.New[row, int](rule).Build(ruleix.Zip(rows, []int{7, 7}))
	if err != nil {
		panic(err)
	}
	// Each field can match a different row of the same ID.
	found := make([][]int, 1)
	index.Search([]row{{"DE", "USD"}}, found)
	fmt.Println(found[0])
	// Output: [7]
}
