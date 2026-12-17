# Historical Lossy design alternatives

These sketches predate the [streaming implementation](../lossy-index.md).
They are retained for design history and do not describe the current API.

## Build-time planning

Representation selection belongs in `Build` and has three conceptual phases:

```text
Analyze -> Plan -> Materialize
```

Analysis collects only the data needed to plan, such as item count, distinct
values, distribution, bounds, and estimated exact memory. Planning chooses
exact or lossy mode, a strategy, granularity, and expected memory. Materialize
then constructs the chosen index. The build must not require a complete exact
index merely to discover that it exceeds the budget.

Strategy selection depends on both operator semantics and value type. For
example, equality over strings may use prefix, hash, or Bloom-like grouping,
while numeric ranges may use ordered physical keys and time ranges may use temporal
segments. Equality and range rules for the same Go type need not share a
representation.

Select a specialized search function once during `Build`, using an internal
registry or type switch. Search must not repeatedly inspect the dynamic type.

## Canonical encodings

Lossy grouping must be based on the value's semantics, not the first bits of a
Go value's memory. A general `unsafe` encoding is invalid for strings,
`time.Time`, structs, pointer-containing types, and other values whose memory
layout is not a canonical value representation. A local `unsafe` optimization
may be considered only for a specific encoder after benchmarks establish its
value and tests establish identical semantics.

For ordered scalar values, investigate an internal mapping:

```text
OrderedKey(T) uint64
a < b implies OrderedKey(a) < OrderedKey(b)
```

Signed and unsigned integers, floating-point values, and `time.Time` could then
share a physical key or shift-based range index. The design must explicitly cover
integer widths and signs, floating-point negative zero, infinities and NaNs,
and time normalization. Boundary and property tests must verify monotonicity.

## Automatic granularity and strategies

Ruleix should derive prefixes, bit counts, shifts, and segment sizes from the
memory budget, observed data, operator, and value type. Callers should not tune
these implementation details.

Potential experiments include:

| Rule and value shape | Candidate representation |
| --- | --- |
| String equality | canonical prefix, grouped hash, or Bloom-like structure |
| UUID equality | canonical prefix bits |
| Integer equality | bit-prefix or grouped values |
| Numeric range | monotonic-key physical keys |
| Time range | monotonic-key or temporal segments |

These are experiments rather than commitments. Any selected representation
must satisfy the result-superset invariant for wildcard, missing-query,
exclusion, open-bound, and comparison-operator semantics as applicable.

## Superseded budget allocation

A policy wrapped
around `All` first computes every leaf's exact accounted size. If their sum
fits, every leaf remains exact. Otherwise it first reserves each leaf's minimum
viable representation, then divides the remaining bytes in proportion to each
leaf's exact-size headroom. Since representation granularity can leave a share
unused, the allocator reclaims those bytes and applies the smallest affordable
upgrade, breaking ties by schema order, until no child can improve within the
pool. The build fails only when the sum of minimum viable representations
exceeds the limit. Nested `All` groups use the same flattened leaf allocation
while retaining their search structure.
