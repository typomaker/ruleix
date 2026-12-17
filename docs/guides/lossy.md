# Bounding index memory

Use Lossy when downstream code can validate extra candidates. Exact results
are always a subset of the returned IDs. If every hit must be authoritative
and you cannot recheck it, use an exact index.

```go
bounded := ruleix.Lossy(
	ruleix.Include(customerID),
	ruleix.MemoryLimit(20<<20),
)
rule := ruleix.All(bounded, ruleix.Exclude(blockedChannel))
```

This budgets 20 MiB for the customer filter. The exclusion remains exact and
outside that limit. Supply exactly one positive byte limit per wrapper.

| Scope | Behavior |
| --- | --- |
| Include | Supports scalar and composite keys with a supported codec. Interface keys are unsupported. |
| Ordered, Between, CompareBy | Uses the supplied total order. |
| All | Shares the budget among supported children. Nested limits still apply. |
| Exclude, WithinRadiusBy | Keep outside the bounded subtree. Build rejects these inside it. |

The builder starts exact. Under pressure it can merge keys. The hard limit
covers [accounted storage](../lossy-index.md#budget-contract). Allow additional
memory for temporary allocations, other rules, output and concurrent readers.
If Build fails, check the reported policy path, supported key types and budget.
A failed build leaves an earlier index usable.

Use [Inspect](inspection.md) to check the published mode. To measure extra
candidates, compare a sample against an exact index with the same ID semantics.
