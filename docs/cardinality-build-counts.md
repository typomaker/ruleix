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

## First measurements and cache-miss experiment

M1 Max, Go 1.27.3, GOMAXPROCS=1, GOGC=100. Six interleaved samples per
variant, 500,000 calls, common fixture hashes in the prepared metadata:
`360933d` versus `42b14cf` refresh planning: 118.35 -> 92.53 ns (-21.82%),
zero allocations. This is a private planner diagnostic, not end-to-end search.
The 200,000-call six-sample public short review found mixed/1 +0.76% and
unrelated/5 +0.66% exploratory signals. Paired CPU/allocation profiles were
collected. Extra fresh-slot clearing and layout are hypotheses; mitigation
continues. The first source is not accepted as a final release.

Ordered and Between use the same bitmap cache for their cached cardinality.
A new capability skips a second lookup after a proven bitmap miss. CompareBy
keeps the existing native count-only fallback. Getter counter tests use an
existing empty cache, since an absent ordered cache returns before the getter.
Targeted refresh, miss-count and wildcard batch correctness checks pass.

The first mitigation clears rejected-plan slots only after a reuse failure,
not on every fresh child. Fresh inline buffers and returned pooled buffers
are already clear. Targeted planning, Local, native and batch checks pass.
The cache-miss parent pair (`42b14cf` to `60661b9`) measures Between miss ranking
611.55 -> 601.4 ns (-1.66%) in the same six-sample private protocol; getter
counter tests establish removal of the repeated cache query separately.

## Immutable count candidate

Equality bitmap postings store an encoded count in their unused singleton word
at interning, reusing the existing fingerprint count. Equality and ordered
wildcard counts occupy former node-ID alignment padding and are filled by
final search preparation. Counts too large for the encoding retain exact
Roaring counting. Build mutation invalidates cached metadata; cloning clears
publication identity. No per-posting map or duplicated native count is added.
Layout tests compare against the original field layouts for scalar, string
and UUID-sized types. Targeted immutable, range, Local and batch tests pass.
The real dump's IDs fit one Roaring container; large multi-container gains
must not be described as measured production gains.

The `0160c16` -> `523108e` six-sample count diagnostics measure 532.15 ->
2.2955 ns for 512-container equality, 2.9315 -> 2.2915 ns for one-container
equality, and about 552 -> 3.62 ns for the wildcard count diagnostics. All
remain allocation-free. Build: 607,619 B and 3,976 allocations on both sides;
retained bytes/index 104,553 -> 104,554 (16 indexes/process, six samples).
Build time +0.57% is unresolved. These are isolated diagnostics.

## Boundary prefix candidate

Monotone native ordered blocks already retain logical-value prefix counts.
Planning now uses their difference, avoiding a descriptor loop. Native blocks
without a prefix and bitmap blocks keep exact leaf summation, with the storage
representation resolved once per boundary rather than once per leaf. No new
prefix array is allocated. Boundary tests exhaust both directions and strict /
inclusive edges for all three representations, including out-of-domain values.
The ordinary bitmap prefix idea requires additional retained metadata; assess
its storage explicitly before considering an additional index.

`523108e` -> `15952ff` boundary diagnostics: native 105.4 -> 26.62 ns
(-74.74%), bitmap 1,452.5 -> 1,349 ns (-7.13%), Between miss ranking
601.55 -> 402.65 ns (-33.06%). No metadata storage is added by this change.
Small untouched diagnostic differences still need final public controls.
The immutable short review has an exploratory mixed/5 p99.9 signal (+11.9%)
with nearly unchanged mean; repeat with one million requests before acceptance.

## Minimum-only ordering experiment

A candidate selects only the minimum narrow source for unobserved one-condition
native requests, keeping full sorting for other modes. The new public fixture
has a four-ID equality source, descending broad filters, a late eight-ID filter
and a native CompareBy operand. Positive and rejecting variants verify that
Search results remain correct. One-call runs validate fixture routing only;
comparable latency and profiles are still required. Remaining operand order
can change rejection work, so minimum-only ordering is not assumed beneficial.

`15952ff` -> `cd16758`, six interleaved million-call samples, public minimum
fixture: positive 1,840.5 -> 1,709.5 ns (-7.12%), rejecting 1,109.5 ->
1,483 ns (+33.66%). Paired CPU profiles show Contains cumulative samples
0.34 -> 0.83 s while ranking falls 0.68 -> 0.56 s across both fixture cases;
allocation profiles are preserved. Minimum-only planning performs extra
validation in schema order. It is not accepted as a final implementation.

The correction lazily extracts the next smallest operand only when an ID
reaches it, retaining that sorted prefix for subsequent IDs. This preserves
the original stable cardinality order. A counter test has two source IDs:
the rejecting child is checked twice and the broad child once, rather than
checking the broad child for the already rejected ID. The marker fits ranked
buffer padding; a layout test verifies no growth. Targeted Local, batch,
immutable, native correctness and one-call public fixture checks pass.

The million-call repeat of the immutable mixed/5 tail signal does not confirm
a slowdown: mean 2,790.5 -> 2,779.5 ns, p99 4,417 -> 4,437.5 ns, p99.9
8,229 -> 8,375.5 ns; six samples per version. Final controls remain necessary.

The fully lazy `ea77218` correction improves rejection but adds overhead when
all operands are reached and for tiny native groups. Against `cd16758`, six
million-call samples: positive +12.04%, rejecting -30.20%; six 200,000-call
native controls show AllEQ +5.00%, AllAlias +3.01%, WideAllEQ +2.19%.
Both minimum and native paired CPU/allocation profiles are preserved.

The next correction keeps groups below eight on the established full sort.
Wide groups select the first remaining filter; if any ID passes it, the rest
is sorted once. Rejection still avoids unused sorting, while positive cases
avoid repeated selection. Deduplicated groups with at most two operands use
the established native kernel. Targeted checks and compatible v2.14 lint pass.
The shared wide fixture now also runs as a normal public correctness test.

A separate test-only bitmap prefix model records the additional allocation and
retention needed for a newly allocated boundary prefix. It is not integrated
into production. The native-prefix correction above reuses existing storage.

The `ea77218` -> `9c314dc` adaptive candidate restores small native controls
(AllEQ -4.39%, AllAlias -3.25%), but the wide positive fixture remains slower
(+2.65% against the already slower parent). Paired profiles are retained.
A further correction filters all small source IDs against the first remaining
operand before sorting any tail. Survivors then use a plain validation loop
with no per-operand sorting-state branch. The caller dispatches directly to
this kernel, avoiding a second ordinary-kernel frame and argument forwarding.
Targeted tests cover public fixtures, native wildcard postings, unsupported
source fallback, stable output and selective rejection. Compatible lint passes.

`24bdba9` still slows the positive fixture versus `15952ff` by 4.91%, while
rejecting improves 9.27%. Paired profiles and bounded assembly were collected.
The two-bool ranked record keeps Sizeof 32 but changes aggregate argument /
swap lowering: the candidate has separate ownership/deferred byte moves and
bulk temporary/write-barrier moves in the inlined tail sort. The correction
packs both markers into the original ownership byte. Owned materialization
replaces the native marker; borrowed deferred postings must never be released.
Full tests/examples and compatible lint pass; ownership, byte offset and size
invariants are checked. Measurement is required before attributing the full
time difference to this lowering change.

The bitmap prefix model now shares routing, comparator calls and block-prefix
arithmetic between both lanes and checks the scalar count. Storage accounting
isolates the additional backing array; the model has no private production
input and is not an implemented Index feature.

`2d414be` reduces the positive minimum-fixture penalty versus `15952ff` to
0.85%, while rejecting improves 8.29%; WideAllEQ still shows +2.81%. Both
parent/original comparisons and paired profiles are retained. The final
ordering correction skips selecting/copying an already sorted group, avoids
self-copy when the source is first, and reuses the existing single-native
admission predicate. Deferred ordering is limited to already cheap narrow
bounds, so broad estimation cannot pay for an extra minimum scan.

## Captured query facts

The earlier bitmap-miss capability removes a repeated cache search but still
reads ordered getters twice and Between getters twice per side. A combined
observational probe now captures each getter once and returns a borrowed
bitmap or its bound for that captured query. Equality, ordered, Between and
CompareBy implement the probe; inspection wrappers retain hit/cardinality
observations. Native count-only facts are preserved, and a native cache miss
must not admit an entry. Counter, alias-observer, empty-cache and native-cache
miss tests pass; the obsolete miss marker is removed. Ordinary uncached
estimators retain their established paths. No new Index state is added.
