# Ruleix

[Go API](https://pkg.go.dev/github.com/typomaker/ruleix) · [Guides](docs/README.md) · [Examples](examples/) · [Changelog](CHANGELOG.md)

Ruleix is a strongly typed, in-memory rule index for Go. Given an order,
customer or location, it finds the stored rules that apply. For example,
a pricing rule can target a store, a region, both or neither.

```sql
SELECT * FROM rules
WHERE (store_id = $1 OR store_id IS NULL)
  AND (region_id = $2 OR region_id IS NULL);
```

Build an immutable index once and search it concurrently. Ruleix combines
precomputed candidate sets and checks the remaining constraints. This suits
repeated lookups for pricing, feature flags, routing and audience targeting.

Consider another approach if every row update must be immediately visible,
you need arbitrary user-defined predicates, or you need built-in ranking.
Updates require a new index. Results follow first insertion order.

## Installation

Use Go 1.24 or newer.

```sh
go get github.com/typomaker/ruleix
```

## Quick start

Use the same type for stored rules and queries. A getter returns a value and
a presence flag. Here a German order worth 150 matches all three rules.

```go
package main

import (
	"cmp"
	"fmt"

	"github.com/typomaker/ruleix"
)

type Order struct {
	Country    string
	HasCountry bool
	Total      int
	HasTotal   bool
}

func main() {
	rule := ruleix.All(
		ruleix.Include(func(o Order) (string, bool) {
			return o.Country, o.HasCountry
		}),
		ruleix.GreaterOrEqual(func(o Order) (int, bool) {
			return o.Total, o.HasTotal
		}, cmp.Compare[int]),
	)
	rows := []Order{
		{Country: "DE", HasCountry: true, Total: 100, HasTotal: true},
		{Country: "DE", HasCountry: true},
		{},
	}
	ids := []string{"de-100-plus", "all-de", "global"}
	schema := ruleix.New[Order, string](rule)
	index, err := schema.Build(ruleix.Zip(rows, ids))
	if err != nil {
		panic(err)
	}

	query := Order{Country: "DE", HasCountry: true, Total: 150, HasTotal: true}
	found := make([][]string, 1)
	index.Search([]Order{query}, found)
	fmt.Println(found[0])
	// Output: [de-100-plus all-de global]
}
```

Run [multiple columns](examples/multiple_columns) or
[intervals and stored comparisons](examples/between_and_gt) from a checkout.

## Matching semantics

Read comparisons from the query's perspective. The last column indicates
whether the operator can be inside a memory-bounded `Lossy` tree.

| Operator | Match for present values | Lossy |
| --- | --- | --- |
| `Include` | Query equals stored value | Supported keys |
| `Exclude` | A forbidden match vetoes the ID | No |
| `Greater`, `GreaterOrEqual` | Query > or ≥ stored value | Yes |
| `Less`, `LessOrEqual` | Query < or ≤ stored value | Yes |
| `Between` | Stored bounds cover both query bounds | Yes |
| `CompareBy` | Stored operator compares query with stored value | Yes |
| `WithinRadiusBy` | Query point is inside or on the stored circle | No |
| `All` | Every positive child matches and no exclusion applies | All children must qualify |

### Wildcards and missing values

A missing stored value is a wildcard. A missing query value matches only
stored wildcards for that field. For `Between`, apply this independently to
each endpoint. A zero value with `ok == true` is concrete.

`Exclude` is different. A missing stored value forbids nothing and a missing
query value triggers no exclusion. A concrete forbidden match removes the
entire ID, even if another row with that ID would match.

### Repeated IDs

Ruleix combines constraints by ID. With two `Include` fields, rows
`(DE, EUR)` and `(US, USD)` for ID 7 also match `(DE, USD)`. Likewise,
`Between` can take its lower and upper bounds from different rows.

**Use a unique ID per row when fields must match together.** Map these IDs
back to business IDs after search. See [matching examples](docs/guides/matching.md).

## Building an index

`Schema.Build` reads an iterator once. `Zip` panics on unequal slice lengths.
For streaming input, use one builder per new index.

```go
b := schema.NewBuilder(ruleix.WithSizeHint(len(rows)))
for row, id := range ruleix.Zip(rows, ids) {
	if err := b.Add(row, id); err != nil {
		return err
	}
}
index, err := b.Build()
```

The optional estimate counts additions, including duplicates. Serialize
access to a shared schema, including finalization. Discard failed builders.
See [building and replacing indexes](docs/guides/building.md) and
[building two indexes in one pass](examples/split_build).

## Searching

`Search` appends unique matches per condition in first-insertion order.
The return value reports whether this call added any matches across the batch.
An empty batch returns false. Use a one-element batch for a single query.

```go
conditions := []Order{query, {Country: "DE", HasCountry: true}}
found := make([][]string, len(conditions))
index.Search(conditions, found)

// Clear each result before reusing its capacity.
for i := range found {
	found[i] = found[i][:0]
}
index.Search(conditions, found)
```

Unequal outer lengths panic before any writes. Keep output buffers independent
of each other and the input. Concurrent searches can share an index with
separate outputs. Getters must be stable and comparators must define a stable
total order. See [batch search](docs/guides/searching.md) and its
[runnable example](examples/batch_search).

## Memory limits and diagnostics

[Lossy](docs/guides/lossy.md) can trade precision for accounted index memory.
It preserves every exact match. Validate candidates downstream if false
positives matter. The limit excludes transient heap use and process RSS.
Build fails if no supported representation fits.

[Inspect](docs/guides/inspection.md) reports build decisions and sampled
runtime metrics. Use it to check whether a bounded rule stayed exact.

## Performance

Selected v0.11.0 measurements on an Apple M1 Max, Go 1.27.3, one Go processor,
96,630 stored constraints. Results depend on data, query shape and hardware.

| Operation | Measured result |
| --- | ---: |
| Cold build, median | 158.70 ms |
| Heap retained above inputs after cold build | 1.857 MB |
| One alternating miss, loop average including indexing | 117.526 ns |
| Fresh mixed batch of 100, mean | 11.830 µs |
| Same batch, p99 | 18.271 µs |

See [release measurements](docs/releases/release-0.11.0.md#measurements) for baselines,
allocation counts, workload definitions and reproduction commands.

## Documentation

- [User guides, internals and experiments](docs/README.md)
- [Geographic queries](docs/guides/geography.md)
- [Migration from v0.9](docs/batch-api-migration.md) and [v0.10](docs/releases/release-0.11.0.md)
- [Architecture](docs/index-architecture.md) and [performance history](docs/performance-history.md)
- [Roadmap](ROADMAP.md)

## Development

```sh
go test ./...
go test -race ./...
make docs
GOTOOLCHAIN=go1.24.0 make lint
```

Tests requiring private data skip when `RULEIX_PRODUCTION_DUMP` is unset.
See [development checks](docs/README.md#development-checks) for setup.

## License

[MIT](LICENSE)
