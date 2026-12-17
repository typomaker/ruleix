# Key transitions and match preservation

[Build](../index-architecture.md) publishes the same search algorithms for
exact and approximate leaves. A build-only controller records whether a
transition occurred. It transfers mode and granularity to inspection metadata
before discarding mutable state. Search never infers mode from a key type.

## Equality

The generic eqRule uses the original comparable value V at level zero.
Exact lookup does not need a codec. For a bounded leaf, Build validates
whether it can compile a semantic hash. It handles named scalars, fixed byte
arrays, recursive arrays and comparable structs. Field offsets skip padding.
Pointers and channels compare by identity. Strings use a stable tagged FNV
hash. Dynamic interface values cannot use this compiled path.

The first downgrade keeps the upper 16 hash bits in a uint64. Levels 2–17
clear one more retained bit each, ending at zero. Each step can derive its
next key from the current one. Rebuild sorts keys for deterministic merging
and unions postings on collision. A concrete zero remains distinct from
absence. Wildcard postings never enter the quantizer.

The replacement generation has independent storage and checked accounting.
A failed rebuild cannot partially replace the live generation. Later inserts
and lookups apply the same transformation. Query caches compare original
values to preserve semantic identity.

## Ordered envelopes

For a stored key s in a merged class [lo, hi], the following necessary
conditions preserve every exact match. An approximate lookup may include
additional candidates.

| Exact test | Conservative condition |
| --- | --- |
| q > s | q > lo |
| q ≥ s | q ≥ lo |
| q < s | q < hi |
| q ≤ s | q ≤ hi |
| q = s | q belongs to the class, located by its upper boundary |

Merging adjacent classes can only decrease lo or increase hi. By induction
every subsequent merge preserves the implication. Between uses the lower
edge for the stored start and upper edge for the end. Missing query bounds
still require the corresponding wildcard. CompareBy operates independently
on each operator, with EQ using a ceiling lookup after coarsening.

The ordered index has no precision counter. A transition selects one adjacent
pair with the smallest union cardinality, breaking ties by posting footprint
and position. Interior late inserts use the outward boundary. New extremes
remain distinct. Build can reuse cleared scratch from the previous generation
and removes it before preparing routing, prefix sums and aggregates.

## Composition and verification

Intersection preserves the superset guarantee when every positive operand
is conservative. Exclusions must remain exact. [Policy accounting](../lossy-index.md)
describes the soft checkpoints, hard limits and nested budgets.

At 97c9e00 on 2026-09-01, differential checks covered identity equivalence
and conservative downgrades across comparisons, wildcards, repeated IDs and
CompareBy operators. See [performance history](../performance-history.md).
On 2026-09-03 the shared equality implementation passed the full, race and
coverage suites (`go test ./...`, `go test -race ./...` and
`go test -count=1 -coverprofile=... ./...`). Statement coverage was 90.8% overall and 91/94
(96.8%) for changed production statements. That gate measured no performance.
