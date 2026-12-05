# Cardinality work and immutable counts

## Scope and baseline

Approved baseline: `360933d`. Work continues without a worktree on
`codex/cardinality-build-counts`. Unrelated staged Roaring changes are preserved.
This is an active investigation; no unmeasured speedup is claimed.

## Inventory

| Path | Current work | Build-time opportunity |
| --- | --- | --- |
| Equality singleton/list | One / slice length | Already constant time |
| Equality bitmap | Sum Roaring container sizes | Frozen count in unused singleton storage |
| Wildcard | Sum container sizes | Constant after final Build; storage cost needs measurement |
| Ordered block interior | Existing block-prefix difference | Already precomputed |
| Ordered boundary | Binary search then sum qualifying leaf sizes | Native prefixes already exist; bitmap prefix has memory cost |
| CompareBy | Operator-dependent ordered estimates / native cache | Keep native cardinality-only cache facts |
| Between | Minimum of endpoint estimates | Query-dependent bound, not an exact intersection count |
| Nested All | Minimum of child estimates | Query-dependent; cannot precompute one answer |
| Local result bitmap | Cache lookup plus container count | Depends on query and cache replacement |
| Temporary intersection | Count after filtering | Changes during execution; never freeze at Build |

## Plan refresh experiment

`reuseLocalPlan` acquires cached operands in addition to validating a plan.
Simply deleting its call after refresh would change operand acquisition.
The candidate instead preserves Local acquisition and skips repeated immutable
posting lookups and validation of the just-written plan. Fresh ranking clears
slots because a failed reused order can leave slots in another child order.
Counter tests exercise an invalidated plan and observed/non-observed acquisition.

## Acceptance

Compare independent changes against their production parent and the baseline.
Use identical public Search fixtures, original dump identity and independent
oracle; measure fresh/repeated widths 1/5/15/100, million-call 100-condition
controls, all latency units, allocations, Build cost and retained memory.
Record profiles and reasonable fixes for reproduced regressions. Run tests,
vet/lint, >=90% changed executable line coverage, whitespace and file limits.
Evidence and final conclusions will replace this investigation checkpoint.
