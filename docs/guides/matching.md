# Matching rules

Start with the [runnable order example](../../README.md#quick-start).
Both sides use the same Go type. The getter decides which fields are present.
For pointer fields, adapt a getter with
`ruleix.GetterFromPointer(func(o Order) *int { return o.Total })`.
A nil pointer is absent. A pointer to zero is present.

## Missing values

| Stored | Query | Positive filter | Exclude |
| --- | --- | --- | --- |
| Missing | Missing or present | Matches | No veto |
| Present | Missing | No match | No veto |
| Present | Present | Apply the predicate | Veto on equality |

For `Between`, evaluate each side independently. The stored lower bound
must be ≤ the query lower bound and the stored upper bound ≥ the query upper
bound. This tests coverage. Overlap alone is insufficient. A missing query
endpoint requires a wildcard on that side. Validate interval order in the
caller if inverted intervals are invalid in your domain.

`CompareBy` reads the operator only from stored rows. Given a stored value of
5 and a query of 7, `OperatorGT` and `OperatorGTE` match. `OperatorEQ`,
`OperatorLT` and `OperatorLTE` fail. Build rejects an absent or unsupported
operator for a concrete value. It ignores the operator for a wildcard.

## When rows share an ID

Each positive field in `All` can match a different row for the same ID.

| ID | Country | Currency | Blocked channel |
| --- | --- | --- | --- |
| 7 | DE | EUR | mobile |
| 7 | US | USD | missing |

With two Include filters and an Exclude on channel, a query for DE, USD and
web returns 7. A mobile query with the same country and currency returns
nothing. The missing exclusion in the second row cannot cancel the first.

An ID with intervals [0, 5] and [15, 20] matches [10, 10]. The lower bound
comes from the first row and the upper bound from the second. In contrast,
[geographic search](geography.md) keeps each center paired with its radius.

To preserve row identity, index a distinct row ID and translate hits to
business IDs after search. Deduplicate after translation if needed.
If a veto must span several row IDs, apply that business rule explicitly.

See the [executable example](../../example_test.go) and
[interval regression test](../../range_aggregate_test.go).
