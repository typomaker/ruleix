# Ruleix index architecture

For observable behavior start with [matching rules](guides/matching.md).
Ruleix translates external IDs to dense uint32 ordinals. The first occurrence
assigns the ordinal and appends the external ID to the reverse lookup vector.
Subsequent rows for the same ID add postings independently at each node.
Enumerating surviving ordinals in ascending order restores insertion order.

## Ownership

| Object | Lifetime and responsibility |
| --- | --- |
| Schema | Reusable rule tree and smoothed size forecasts |
| Builder | One mutable build, ID lookup, postings and memory checks |
| Rule | Sealed predicate with validation, insertion and query operations |
| Index | Immutable compiled tree, external IDs, exclusions and scratch pool |
| Private localContext | Cache state for one nonempty batch |
| Inspector | Build metadata and sampled telemetry for an observed node |

```text
Rule schema + stream (constraint, external ID)
                    |
                    v
          Schema.Build -> NewBuilder -> Add* -> Build
                    |
        +-----------+------------+
        |                        |
        v                        v
 compiled Rule tree       []external ID
 postings over uint32     dense ID -> ID
        |
        +--> extracted Exclude rules
        +--> immutable/interned bitmaps
        |
        v
 Index.Search(conditions, found)
        |
        v
 candidate planning -> bitmap intersection or ID scan -> exclusions
        |
        v
 external IDs in insertion order
```

## Building the index

1. Schema.Build rejects nil input, creates a builder and consumes the iterator
   until completion or the first error. Builder setup validates policies before
   iteration, assigns node numbers and reserves capacity using
   [size forecasts](build-and-local-lookup.md#build-sizing).
2. Add validates each entry, resolves its ID and inserts it immediately.
   [Streaming pressure](lossy-index.md) may replace a posting generation.
3. Build enforces final hard limits, captures statistics, simplifies the tree
   and separates plain execution from sampled [inspection](inspect-api.md).
   It clears build-only precision state before publication.
4. Extract exclusions, intern identical immutable bitmaps and identify
   equivalent equality results. [Complementary wildcards](strict-equality-antonyms.md)
   can share a component with a copy-on-write seed.
5. Prepare ordered routing, aggregates, batch descriptors and immutable
   postings. Only successful builds update forecasts and inspector snapshots.

Access to a schema, including finalization, must be serialized. Builders
can interleave. Readers can continue searching previous indexes with
independent destinations. See [replacement guidance](guides/building.md).

Geographic compilation consumes contiguous circles. Unknown-size builds flatten full chunks once. Grid and group permutations borrow the link field before ID chains are installed. One-based links use 32 bits with native-width chains above the link limit.

Large temporary ID tables store ordinals and check the actual external keys in the output vector. A bounded probe falls back to a normal map.

Large equality rebuilds can recycle duplicate arrays in disjoint windows after exact comparison. Non-nil data with zero capacity marks both owners read-only during insertion. A new ID detaches the list or promotes it to a bitmap. Without streaming memory accounting, previously empty fields can accumulate a contiguous wildcard prefix until input ends or diverges. All scratch belongs to one Build. See the [rebuild decisions](performance/memory-decisions.md#rebuild-allocation-optimization-accepted).

See [release reservations](releases/release-0.11.0.md#reservations) for staged
equality allocation and promotion of the ID lookup table.

## Physical representations

### Equality (`Include`)

A missing query matches the wildcard alone. A present key adds its posting.
Up to three keys use inline slots. Cold insertion of the second key reserves
space for all three postings. The fourth promotes lookup to a map of
keys to uint32 offsets. A singleton stores its ID directly. A short list
stores 2–32 sorted distinct IDs through a GC-visible typed pointer and byte
length and capacity. Only Build uses spare capacity. Larger lists use Roaring.
The descriptor occupies 32 bytes on 64-bit targets. During final interning,
four exact matches in a 128-key prefix admit a 4,096-slot scratch table.
Only equal short lists share storage. Collisions evict candidates, preserving
independent descriptors, ordinals and logical counts. The table dies before
publication. Query lookup and external IDs need no global interning.

### Exclusion (`Exclude`)

An equality index stores forbidden values. Missing values contribute no
veto. For small candidate sets the executor checks each ID directly.
Otherwise it removes the matching forbidden postings from the result.

### Ordered comparisons

Ordered filters group sorted values into blocks of 64. Postings for values
and aggregate blocks support range walks. The boundary block is inspected
individually. Prefix counts estimate cardinality. Eligible scalar types and
time.Time can route directly to a logical block.

Eligible 1–8-slot ordered and single-operator CompareBy leaves use [direct native consumers](native-ordered-search.md), subject to shared-owner memory and ordered-layout gates; other leaves and Between retain their established layouts. The earlier [bitmap adapter](ordered-small-postings.md) remains rejected.

### `Between`

The intersection of two ordered indexes implements coverage. The lower
side checks stored.from ≤ query.from and the upper side checks query.until
≤ stored.until. Each wildcard applies only to its own side.

See [compact Between bounds](between-compact-bounds.md) for the optional layout.

### `CompareBy`

Each stored operator selects one of up to five ordered indexes. Search
unions the matching EQ, LT, LTE, GT and GTE ranges with the wildcard posting.
The query-side operator is ignored.

### WithinRadiusBy

[Circle geometry](geo-radius.md) defines the final distance check. Build
chooses among [grids](geo-grid.md), [Exact cell keys](geo-exact.md),
[independent levels](independent-levels.md) and [bounded fallback](geo-cover.md).
[Shared postings](geo-postings.md) can refine a circle once per point.
[Batch reuse](shared-geo-search.md) preserves ID order across mask chunks.

### All and query execution

The planner orders children by cached, cheap or estimated cardinality.
It deduplicates equivalent equality results, checks narrow candidate sets
by ID and can stop at an empty intersection or disjoint bitmap ranges.
A full posting alone cannot force individual ID validation.
After positive checks, exclusions remove vetoed IDs. Search appends the
remaining external IDs to each corresponding output.

- [Child operations and candidate selection](query-execution.md)
- [Sorted, dense and Roaring intersections](all-intersections.md)
- [Batch execution and multiword groups](search-batch.md)
- [Prepared projections](prepared-groups.md) and [group order](all-batch-order.md)
- [Avoiding premature direct checks](releases/release-0.11.0.md#full-postings)

## Temporary memory and batch contexts

`Index.Search(conditions, found) bool` is the sole public search entry point. Its return value reports whether this call appended any match, excluding preexisting results; flags propagate through all chunks without early termination. It
validates equal outer lengths, then owns one private `localContext` for the
whole request. The former single-condition kernel remains private for short
batches and fallback. See [API migration](batch-api-migration.md).

Every cacheable filter miss is admitted immediately. Cached query results are
cleared when Search returns; reusable per-node storage and learned child orders
return to the owning Index's pool. Retained storage can scale with cardinality,
schema size and simultaneous calls. Published postings remain immutable.
The old shared scratch pool remains an internal kernel control, not a public
alternative with a different retention policy.

Every admitted `All` result keeps compact internal IDs, including wide results,
so an exact query-key hit can append output without ranking, bitmap copying, or
Roaring iteration. Local scratch bitmaps are also reusable regardless of size.
The result is addressed by a collision-safe tuple of original query-side values;
physical keys are intentionally not cache keys because rehashing them costs more
than comparing their semantic values. Ordinary and grouped query-key validation
use separate lookup loops. [Empty-plan guards](local-zero-plan.md) skip impossible plan lookups. [Early empty checks](local-early-empty.md) prepare cheap traversal and key-absence probes, then recheck a rejecting root operand through the cold result path using existing Local scratch. Once an `All` result plan exists, ordinary validation
reads the immutable prepared execution slots directly instead of rechecking their
availability for every child of every cache slot. See [Local candidate masks](local-candidate-structural-trials.md#implementation), [narrow execution](local-interval-and-narrow-trials.md), and [Include projection](local-predicate-projection-trials.md#selected-projection) for small exact candidate sets. [Portable prepared ranges](local-between-go.md) reuse existing scratch for prepared sets of 9–16 IDs. [Batch search](search-batch.md) reuses these Build descriptors, groups related offers by exact posting identity and applies shared candidate masks; unsupported shapes use the private single-condition kernel. [Further planning](batch-planner.md) evaluates five ideas and adds a bounded short-batch source stored in existing descriptor padding.

The private context release clears query identity and result state,
returns reusable storage to the owning Index, and publishes sampled telemetry.
The public API never exposes the context or requires an explicit Close.

## Exact and approximate representations

[Lossy](lossy-index.md) controls construction. Exact and approximate indexes
share search operations. [Key transitions and the coverage proof](architecture/keys.md)
explain why approximation can add candidates but cannot drop a true match.

## Source map

| Concern | Entry points |
| --- | --- |
| Schema and construction | [builder.go](../builder.go), [incremental.go](../incremental.go), [finalization](../build_finalize.go) |
| Rule operations | [rule.go](../rule.go), [all.go](../all.go), [exclusions](../not.go) |
| Batch execution | [search_batch.go](../search_batch.go), [typed dispatch](../batch_typed.go) |
| Memory policy | [lossy.go](../lossy.go), [policy compilation](../lossy_policy.go) |
| Observability | [inspect.go](../inspect.go), [runtime metrics](../inspect_runtime_metrics.go) |
