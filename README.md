# ruleix

`ruleix` is a strongly typed, in-memory rule index for Go. It solves the
inverse lookup problem: given one concrete value, find every stored rule whose
optional constraints match it.

It is useful for pricing, feature flags, promotions, routing, and audience
targeting when the same rule schema is searched repeatedly.

```sql
SELECT * FROM rules
WHERE (store_id = $1 OR store_id IS NULL)
  AND (region_id = $2 OR region_id IS NULL);
```

In a stored rule, a missing value acts as a wildcard. Ruleix compiles these
rules into a mutable index and combines precomputed candidate sets instead
of scanning every rule for every query.

## Features

- Generic, strongly typed API without runtime reflection in search.
- Equality, exclusion, ordered, interval, and stored-operator filters.
- Conjunctions with `All`, including direct access to nested fields.
- Unique results in first-insertion order.
- Concurrent search and in-place updates without rebuilding the complete index.
- Batch search with one internally managed cache context per request.
- Memory-bounded conservative indexes through `Lossy`.
- Opt-in build and sampled runtime diagnostics through `Inspect`.

Ruleix requires Go 1.24 or newer.

## Installation

```sh
go get github.com/typomaker/ruleix
```

## Quick start

Define one struct type for both stored constraints and concrete queries. Every
getter returns `(value, ok)`: `ok == false` means that the field is missing.

```go
package main

import (
	"cmp"
	"fmt"

	"github.com/typomaker/ruleix"
)

type Constraint struct {
	Country      *string
	MinimumTotal *int
}

func main() {
	schema := ruleix.All(
		ruleix.Include(ruleix.GetterFromPointer(
			func(c Constraint) *string { return c.Country },
		)),
		ruleix.GreaterOrEqual(ruleix.GetterFromPointer(
			func(c Constraint) *int { return c.MinimumTotal },
		), cmp.Compare[int]),
	)

	countryDE, minimum100 := "DE", 100
	constraints := []Constraint{
		{Country: &countryDE, MinimumTotal: &minimum100},
		{Country: &countryDE},
		{},
	}
	ids := []string{"de-orders-over-100", "all-de", "global"}

	index, err := ruleix.New[Constraint, string](schema).Build()
	if err != nil {
		panic(err)
	}

 batches := make([][]Constraint, len(constraints))
 for i, constraint := range constraints { batches[i] = []Constraint{constraint} }
 if err := index.Upsert(ids, batches); err != nil { panic(err) }
 if err := index.Sync(); err != nil { panic(err) }

	minimum150 := 150
	query := Constraint{Country: &countryDE, MinimumTotal: &minimum150}
	found := make([][]string, 1)
	index.Search([]Constraint{query}, found)
	matches := found[0]
	fmt.Println(matches)
	// Output: [de-orders-over-100 all-de global]
}
```

Runnable examples cover [multiple columns](examples/multiple_columns),
[repeated local searches](examples/local_search), and
[`Between` with `CompareBy`](examples/between_and_gt).

## Matching semantics

| Filter | A stored constraint matches when |
| --- | --- |
| `Include` | The query value equals the stored value. |
| `Exclude` | The query value does not equal the stored forbidden value. |
| `GreaterOrEqual` | The query value is greater than or equal to the stored value. |
| `LessOrEqual` | The query value is less than or equal to the stored value. |
| `Greater` | The query value is greater than the stored value. |
| `Less` | The query value is less than the stored value. |
| `Between` | The stored interval fully covers the query interval. |
| `CompareBy` | The comparison operator stored with the constraint evaluates to true. |
| `All` | Every child rule matches. |

For ordinary filters, a missing stored value is a wildcard and matches every
concrete query value. A missing query value matches only stored wildcards. Zero
values remain concrete when returned with `ok == true`.

For `Exclude`, a missing stored value forbids nothing. `Between` evaluates:

```text
stored.from <= query.from AND query.until <= stored.until
```

Either stored bound may be a wildcard. `CompareBy` supports `OperatorEQ`,
`OperatorLT`, `OperatorLTE`, `OperatorGT`, and `OperatorGTE`. Its query-side
operator is ignored; the operator belongs to each stored constraint.

## Building an index

`New` returns a reusable schema builder. `Build()` validates the schema and
creates an independent empty index. Initial population and later updates use
the same methods:

```go
index, err := ruleix.New[Constraint, string](schema).Build()
if err != nil { return err }

if err := index.Upsert(ids, constraintSets); err != nil { return err }
if err := index.Sync(); err != nil { return err }
```

`Upsert(ids, constraintSets)` accepts one complete constraint set per ID. It
immediately inserts or replaces each ID; an empty or nil set deletes that ID.
Repeated IDs are processed in order, with the last operation winning. Input
lengths must match. A failed batch leaves indexed contents unchanged.

Every nonempty entry is marked with the next synchronization generation.
`Sync()` removes all IDs not upserted since the preceding synchronization and
advances that generation. Calling `Sync()` twice without intervening upserts
clears the index. Do not call it after an incomplete or failed source read.
Already applied updates and explicit deletions remain visible after a source
failure; there is no whole-cycle rollback.

Concurrent `Upsert`, `Sync`, and `Search` calls are synchronized internally.
Wait for all loading workers and check their errors before calling `Sync()`.
An upsert applied after synchronization belongs to the next generation.
Replacement preserves insertion order; deletion followed by insertion moves an
ID to the end. See [the complete synchronization contract](docs/incremental-sync.md).

## Searching

`Index.Search(conditions, found)` appends matches for `conditions[i]` to
`found[i]`, preserving first-insertion ID order. The outer slices must have
identical lengths; a mismatch panics before changing any result.

```go
conditions := []Constraint{query, nextQuery}
found := make([][]string, len(conditions))
index.Search(conditions, found)

// Reset each destination before the next request if old results are not needed.
for i := range found {
    found[i] = found[i][:0]
}
index.Search(conditions, found)
```

For one condition, pass a one-element slice. Search returns `true` if this call
appends at least one match across the batch, and `false` otherwise, including
empty batches. Existing destination contents do not count. Every condition is
processed even after a match. Inner destination backing arrays must not overlap.

An `Index` supports concurrent searches and updates with independent outputs.
One Search call holds a read lock across its complete batch.
Each call acquires one private cache context and releases it on return; there is
no public `Local` lifecycle. Related conditions can share postings and checks.
See [batch search](docs/search-batch.md) for execution and fallback details and
[API migration](docs/batch-api-migration.md) for the breaking change from v0.9.0
and the experimental `SearchBatch` API.

## Memory-bounded indexes

`Lossy` puts a retained-memory limit around one supported rule or a complete
`All` subtree:

```go
bounded := ruleix.Lossy(
	ruleix.All(
		ruleix.Include(customerID),
		ruleix.GreaterOrEqual(minimumTotal, cmp.Compare[int]),
	),
	ruleix.MemoryLimit(20<<20),
)
```

The exact representation is retained when it fits. Under pressure, Ruleix
selects a coarser conservative representation: search may return false
positives but never omit an exact match. `MemoryLimit` applies to Ruleix's
deterministic retained accounting, not transient heap use or process RSS. Upsert
returns an error when no supported representation can satisfy the limit; Build
rejects invalid policies and impossible empty representations.

See [the Lossy index contract](docs/lossy-index.md) for supported value types,
nested limits, accounting, and precision behavior.

## Diagnostics

Wrap a rule with `Inspect` to observe the current indexed representation:

```go
var inspector ruleix.Inspector
observed := ruleix.Inspect(&inspector, bounded)
index, err := ruleix.New[Constraint, string](observed).Build()
snapshot := inspector.Snapshot()
```

Snapshots describe the latest successful operation and low-priority sampled runtime
metrics. They are diagnostics, not exact workload accounting. Shared `Index`
searches use the plain search tree unless their internal context is sampled. See the
[inspection API contract](docs/inspect-api.md) for availability and sampling
semantics.

## Documentation

- [Index architecture](docs/index-architecture.md)
- [Lossy index contract](docs/lossy-index.md)
- [Inspection API](docs/inspect-api.md)
- [Optimization decisions](docs/optimization-decisions.md)
- [Performance history](docs/performance-history.md)
- [Changelog](CHANGELOG.md)
- [Roadmap](ROADMAP.md)

## Development

```sh
go test ./...
go test -race ./...
make lint
```
