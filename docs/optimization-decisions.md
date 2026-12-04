# Optimization registry

This document is the canonical registry of Ruleix performance work. It records
outcomes rather than chronological working notes. Detailed patches, profiles,
and removed benchmark harnesses remain available in Git.

Statuses are **accepted**, **rejected**, or **open**. Numbers are measurements
only when an entry identifies a baseline and candidate; otherwise the entry is
a design conclusion or hypothesis.

## Accepted optimizations

| Date | Name | Area | Decision and evidence |
| --- | --- | --- | --- |
| 2026-11-18 | Bounded Short-Batch Source | Build and Search | Prepare an exact source whose postings fit native masks, store its one-based index in existing All padding, and use that source for 5–15 conditions. Preserve early exact-key miss proofs. See [planning study](batch-planner.md) for comparisons and capacity tests. |
| 2026-11-18 | Batch Masks | Batch Search | Initially add a separately named batch API using Build-prepared native-mask eligibility, exact posting/boundary identities, staged subgroup pruning and a stack-owned Local context. The [API migration](batch-api-migration.md) makes it the sole public Search entry point and keeps fallback private. Full semantic preanalysis and candidate-first alternatives remain internal controls; profiles and mitigations are in [the batch study](search-batch.md). |
| 2026-11-18 | Prepared Early Empty Checks | Build and Local | Prepare cheap traversal and exact key-absence support; remember a rejecting operand in existing Local scratch and recheck its value. Versus 5f6e63e, 100-offer missing-customer/store/slot means improved 12.411/20.133/24.325 → 6.323/6.037/4.670 µs; nonempty means stayed within about 0.6%, with unchanged traffic. See [all three experiments and combinations](local-early-empty.md). |
| 2026-11-17 | Empty Local Plan Guards | All planning | Skip impossible reuse and result-cache lookups while the plan map is nil. Missing-customer mean improved 11.612 → 10.514 µs versus bf89413, matching v0.8.2 at 10.552 µs. Quiet nonempty means stayed within about 1%, with unchanged allocation traffic and layouts. See [cause and controls](local-zero-plan.md). |
| 2026-11-17 | Portable Prepared Between Bounds | Local broad execution | Cache one non-wildcard operand in existing scratch and skip impossible wildcard checks for other non-wildcard ranges. Broad mean improved 49.145 → 44.170 µs and mixed mean 31.867 → 31.005 µs against db3ae77. Replaces the owner-retired assembly implementation. See [portable controls](local-between-go.md). |
| 2026-11-17 | Narrow Include Projection | All execution | Prepare a mask on a repeated exact posting. Reuse the existing intersection scratch and bypass projection for unstable keys. Full-dump mean and p99.9 moved from 35.59 to 31.92 µs and 85.79 to 80.38 µs. See [measurements](local-predicate-projection-trials.md#selected-projection). |
| 2026-11-17 | Prepared Narrow Candidate Masks | All execution | Compile support and equality order at Build for masks of up to eight candidates. Use separate dispatch for the narrow path. Mixed p99.9 improved from 99.83 to 85.38 µs and narrow p99.9 from 97.88 to 74.79 µs. See [measurements](local-interval-and-narrow-trials.md#selected-execution). |
| 2026-11-17 | Local Candidate Mask and Between Positions | All execution | Reuse a verified leading posting of 9–16 IDs and filter it in a word-sized mask. Resolve Between endpoint positions once per offer against the existing build dictionary. Full-dump p99.9 moved from 119.58 to 97.42 µs and allocations from 17 to 12 per request. See [measurements](local-candidate-structural-trials.md). |
| 2026-11-17 | Duplicate Ordered Inserts and Small Between Interning | Build | Skip redundant aggregate updates for existing IDs and trim only newly interned endpoint postings. The full-dump Build improved by 8.5% with roughly 92 fewer transient allocations. See [experiment results](build-and-local-lookup.md). |
| 2026-11-17 | Local Candidate Preparation | All execution | Resolve reached Include postings once and defer child cache lookups after a small ready leading posting. The dump p99 improved from 97.04 to 88.88 µs with 17 allocations per request. See [measurements](local-candidate-validation.md). |
| 2026-11-17 | Small Between Endpoint Dictionary | Compound ranges | Compile one byte per ID for bound pairs in eligible exact All operands. On the full dump, p99 fell from 139.38 to 97.13 µs with 17 allocations per request, comparable Build time, and a smaller retained index. See [measurements](between-small-bounds.md). |
| 2026-11-17 | Local Posting Pair Reuse | All execution | Keep one selective pair of ready postings in the reusable Local pool. The full dump p99 improved from 151.42 to 139.42 µs with 17 allocations and 921 B per request on both revisions. See [measurements](performance-history.md#reusing-one-intersection-across-local-searches). |
| 2026-11-17 | Direct Validation of Ready Local Candidates | All execution | Validate 9–16 candidate IDs into the result bitmap when the leading posting already exists and all operands support direct validation. The full dump p99.9 improved from 255.46 to 168.25 µs and allocations fell from 63 to 17 per request. See [measurements](performance-history.md#direct-validation-of-ready-local-candidates). |
| 2026-11-17 | Ordered Between Cache Overflow | Local cache | Keep two inline range entries and search long overflow by comparator order. A fixed 1,024-range working set improved from 1,274 to 127 ns/op with equal allocations, while short Local and complete dump request gates remained comparable. See [measurements](performance-history.md#comparator-ordered-between-cache-overflow). |
| 2026-11-17 | Compact Between Bounds | Compound ranges | Use direct endpoint positions for eligible All operands after compacting singleton postings. The [checkpoint measurements](between-compact-bounds.md) record more than 20x faster narrow Index searches and lower retained heap, with broad search controls. |
| 2026-09-12 | Unbounded Immediate Local Cache | Local cache | Cache every cacheable miss immediately and retain all distinct child and exact `All` results until `Local.Close`; keep two inline entries as a fast physical layout and use unbounded overflow plus hash lookup for comparable keys. `Index.Search` remains the one-off controlled-memory path. Against `d0e6daa` on Apple M1 Max with Go 1.26, exact production cache hits remained allocation-free and comparable at about 190-192 ns/op, while a 1,024-value `Between` Local working set remained faster than Index search (about 1.22 versus 2.53 us/op). The maintained 100-query reflected Cartesian benchmark measured warm batches at 237 us versus 1.156 ms on `d0e6daa` and 1.186 ms on `v0.8.4`; retained memory intentionally rose from 151 to 241 KiB/Local. |
| 2026-09-08 | Prepared-Key Fast Path | Local cache | Split grouped query validation from ordinary prepared-slot lookup (`a89b6de`). Against `v0.8.3`, warm production `Local.Search` recovered from 230.1 to 220.4 ns/op; the `v0.8.2` control was 221.1 ns/op. |
| 2026-09-07 | Wide Local Reuse | Local cache | Treat `Local.Search` as the memory-for-speed path: retain wide exact results by entry count and reuse wide scratch bitmaps, while `Index.Search` keeps its 64 KiB pool cap (`9a206c2`). A 250,000-match query changed from 798 to 132 us/op and 124,921 to 0 B/op; retained memory intentionally changed from 2,344 to 1,076,008 B/Local. |
| 2026-09-07 | Selective Antonym Intersection | Equality antonyms | Compile strict wildcard-complement equality components and order intersections by selectivity (`f0b0d68`, `66a7c64`, `e69c83a`). The merged-main 4x4 early-empty case changed from 9,588 to 7,829 ns/op; broader gates were neutral. The maintained design is in [strict-equality-antonyms.md](strict-equality-antonyms.md). |
| 2026-09-03 | Atomic Adjacent Compaction | Lossy ordered build | Use one least-populated adjacent-pair merge and globally choose the smallest release (`49f0827`). Against `f10fca5`, production candidates changed from 3,802 to 358, Index search from 126.7 to 32.3 us/op, and Local search from 12.1 to 1.59 us/op. The owner accepted the measured build cost: 25.0 to 798.6 ms and 12.57 to 118.34 MB/op. |
| 2026-09-03 | Direct Block Selection | Lossy ordered build | Scan ordered blocks directly when selecting a merge instead of allocating a flattened item slice (`2f12a7f`). Focused build traffic fell by about 89%: 283.5 to 30.7 MB/op for two children and 745.7 to 80.0 MB/op for four. |
| 2026-09-03 | Build-Scoped Block Reuse | Lossy ordered build | Reuse build-scoped ordered block backing arrays and use typed value accounting (`75da29d`). Against `e03fbc7`, the two-child case changed from 30.7 to 13.9 MB/op and 789,089 to 248,655 allocs/op; search gates remained comparable. |
| 2026-09-03 | Precision-State Finalization | Ordered state | Finalize and discard build-only ordered precision state (`50f5696`). Exact and lossy focused search controls remained effectively unchanged at about 68.5 and 97.3 ns/op with zero allocations. |
| 2026-09-02 | Roaring 2.26 Foundation | Dependency | Upgrade Roaring to v2.26.0 (`94ad57f`). Correctness and race suites passed. No performance claim was made for the dependency update alone. |
| 2026-09-02 | Wide Range Aggregation | Lossy ranges | Add one aggregate level for wide lossy ordered postings (`0598735`). A focused 1,024-leaf range changed from 269,577 to 60,737 ns/op and 6,160 to 3,856 B/op; production search allocation classes were preserved. |
| 2026-09-02 | Fused Compound Range Layout | Compound ranges | Move `Between` and `CompareBy` to selective fused comparator-key layouts (`eb7a3dd`). This retained common ordered primitives while avoiding the rejected generic rule layout. Correctness, no-false-negative, race, and production gates passed after follow-up fixes. |
| 2026-09-01 | Unified Ordered Search | Ordered layout | Share the standalone ordered search layout between Exact and Lossy (`9be762a`). Against `a791a30`, selective adaptive and unknown-estimate paths improved 15.0% and 12.2% with unchanged allocation classes. |
| 2026-09-01 | Unified Equality Postings | Equality layout | Share posting and lookup primitives between Exact and Lossy (`a791a30`, later completed by `cae0d03` and `d1082cf`). Exact keeps comparable level-0 keys; lossy generations use compiled hashed keys. |
| 2026-09-01 | Compiled Equality Codecs | Equality codecs | Compile scalar, named-array, recursive-array, struct, complex, pointer, and time codecs during build (`59f8b73`, `e23a37c`). Focused warm Local measurements remained allocation-free and showed no search regression. |
| 2026-09-01 | Streaming Generation Pressure | Streaming Lossy build | Replace static representation ladders with generation-based streaming pressure and shared rebuild primitives (`3e739e4` through `0b73376`). The maintained design is in [lossy-index.md](lossy-index.md). |
| 2026-08-31 | Quaternary Equality Cutover | Equality lookup | Specialize equality rules with up to four fixed values (`d81c9ca`). The cutover was chosen from comparable string-miss measurements; larger fixed shapes lost to map lookup. |
| 2026-08-29 | Physical Source Executor | All execution | Canonicalize equivalent `All` aliases, compile and reuse physical bitmap sources, and gate direct-ID filtering to small candidates (`3863de3`, `7a77d53` through `72d496c`, `57ad985`). First/second cold physical-identity controls changed from 5.00/4.55 to 1.51/1.17 us; stable warm Local was within 0.7%. |
| 2026-08-29 | Exact Result Short Circuit | Local exact results | Cache bounded exact `All` intersections, retain compact internal IDs, and validate semantic query keys before child lookup (`3f121bf`, `7052118`, `6381837`, `562f1a3`, `8d82a44`). The original compact-ID step changed warm Local from 546.8 to 407.4 ns/op; early query validation changed it from 404.5 to 228.1 ns/op. Later `9a206c2` intentionally replaced byte limits with fixed entry counts. |
| 2026-08-29 | Costed All Executor | All execution | Compile cached capabilities and choose sources, filters, and direct checks by cardinality and measured work (`4e18b0e`, `5e2858d` through `f006194`, `57ad985`). The capability step improved warm and parallel Local by 5.2% and 5.4%; the broader executor gate is included in the `v0.8.1` to `v0.8.2` release comparison. |
| 2026-08-25 | Equality Identity Deduplication | Equality identity | Deduplicate equality results and shared wildcard materialization by immutable physical identity (`caff3cb`, `7235523`, `af878fd`). The later physical-source compiler subsumed this representation while retaining the behavior. |
| 2026-08-24 | Adaptive Candidate Narrowing | All planning | Reuse cardinality estimates, propagate empty checks, replan after narrowing, and stop on disjoint bitmap ranges (`8e0578c`, `c51c08b`, `05154e6`, `a99f92f`, `8f9b958`). Filter ordered, `Between`, and `CompareBy` children through existing candidates (`e3169c1`, `ffd7a32`, `4f6ad11`). These paths remain in the adaptive executor described by [index-architecture.md](index-architecture.md). |
| 2026-08-24 | Routed Ordered Aggregates | Ordered search | Use 64-item blocks, logical block routing, and bounded aggregates for wide ranges (`a384977`, `f50d22b`, `6086669`). These choices remain in `orderedIndex`; the historical focused and production controls are preserved at the named commits. |
| 2026-08-24 | Exact All Flattening | Compilation | Flatten exact nested `All` nodes while preserving inspected and Lossy boundaries (`7dd464d`). This removes intermediate intersections and is covered by the rule and differential correctness suites. |
| 2026-08-24 | Recyclable Adaptive Locals | Local lifecycle | Adapt node caches from two to four entries, recycle admitted bitmaps and cleared Local contexts, and reuse learned per-context plans (`9b14ecf`, `2446e00`, `36639b6`, `6c9c6fb`). Warm search retains zero measured allocations for supported cached paths. |
| 2026-08-24 | Sampled Inspector Isolation | Inspection | Move runtime observations off ordinary searches and sample explicitly inspected Local contexts (`6499b0b`, released in `v0.8.0`). The maintained contract is in [inspect-api.md](inspect-api.md). |
| 2026-08-24 | Cardinality-Aware Decoding | Result decoding | Avoid an allocating iterator for small `All` results and batch wide results (`6b14c9a`, building on `00493bd`). The current cutover is 4,096 IDs. |
| 2026-08-19 | Inline Equality Leaves | Equality lookup | Replace map-backed leaves with unary and binary immutable forms when possible (`e899deb`, released in `v0.5.1`). Focused lookup improved 5.1-6.2% and retained rule memory fell 26.3-35.7%; broad end-to-end search remained neutral because output enumeration dominated. |
| 2026-08-19 | Compact COW Search Core | Core search layout | Use direct optional getters, compact postings, build-time bitmap interning, extracted exclusions, and copy-on-write scratch bitmaps (`0c1a447`, `9e86574`, `e8b9828`, `3e00ba5`, `a2c857f`, `483ddec`, released in `v0.5.0`). Against `v0.4.2`, Index/Local search improved 19.6%/81.2%, search B/op fell 48.0%/95.0%, and Build improved 25.4% with 69.6% less B/op. |

## Rejected optimizations

| Date | Area | Rejection and evidence |
| --- | --- | --- |
| 2026-11-18 | Batch sampling and common-property preanalysis | Sampled operand order, sampled anchor choice and common intersections were not selected on the supplied workload. Paired profiles locate duplicated mask/key preparation and getter scans; empty-proof/group guards and lookup combinations did not remove the ordinary-workload cost. These implementation-specific decisions are in the [planning study](batch-planner.md). |
| 2026-11-17 | ARM64 NEON execution | Retired 46d315f at the owner’s explicit request to simplify maintenance. Portable prepared ranges retain most of the end-to-end benefit. The [assembly study](local-neon-trials.md) preserves the historical measurements. |
| 2026-09-14 | Local value cache | Reject sharing `lookup` and observational `peek` through one generic `find` helper. On Apple M1 Max, Go `darwin/arm64`, baseline `6a3dbb8` and the working-tree candidate were measured with focused `go test -run '^$' -bench ... -benchmem -count=5` runs. Candidate medians were within noise (`LocalOrderedReuse/Repeat/Local` 17,967 to 18,167 ns/op, `LocalCompareByReuse/Repeat/Local` 18,525 to 18,134 ns/op, and `LocalEqualityReuse/Local` 43.21 to 43.55 ns/op) with unchanged allocations. Compiler diagnostics from `go test -run '^$' -gcflags='all=-m=2'` conclusively identified the added work: the generic-shape `find` cost 121 against the inlining budget of 80, so every non-comparable Local hit gained a call. Splitting entry matching did inline but could not make the traversal helper inline. The candidate was removed; the two small specialized loops remain to protect the search path. |
| 2026-09-07 | ID chunking | Remove global contiguous ID chunks (`a78b647`). They saved at most 15.8% posting memory, amplified candidates up to 9.9x, slowed search up to 3.4x, and introduced a separate 36.3% warm Local regression through per-ID slice copying. |
| 2026-09-07 | Lossy directory | Reject linear directory, intermediate ladder, and adaptive sharding variants (`9fd0263`, `b858f32`, `c425a8c`). They did not preserve the required search, allocation, and retained-memory gates. |
| 2026-09-07 | Equality antonym tree | Revert the adaptive antonym tree model (`18ff564` through `be3df36`). The simpler component model supplied the measurable benefit without speculative semantics. |
| 2026-09-03 | Equality lookup | Reject `index+1` map sentinels and manually unrolled string hashing (`b621693`). Interleaved tests were neutral or 1–1.5% slower; profiles showed no net CPU gain. |
| 2026-09-03 | Local equality cache | Reject a per-Local semantic-to-physical-key cache and unrestricted wide-result reuse (`4126439`). The first regressed repeated/rotating paths by 2.4%/4.2% and retained an extra wrapper per leaf; the second was neutral and added a special path. |
| 2026-09-03 | Frozen equality lookup | Reject the tested frozen lookup prototype (`d62908c`). It did not establish a mode-independent retained-layout benefit sufficient to replace the map contract. |
| 2026-09-02 | Bitmap-only ranges | Reject materializing `Between` and `CompareBy` unions before intersection (`884cfd1`). Attempts reduced some latency but increased production allocation traffic to as much as 71,433 B/op and 34 allocs/op. |
| 2026-09-02 | Generic compound ordered rule | Reject the first common `Between`/`CompareBy` ordered-rule prototype (`328a45e`). It reduced candidates but regressed uncached production latency from 26,075 to 76,379 ns/op; profiles localized extra range-container searches. |
| 2026-09-02 | Range alternatives | Reject a second aggregate level and bitmap-only/fused scratch retries (`23364f9`, `94ad57f` era experiments). They failed the no-search-regression or allocation gates. |
| 2026-09-02 | Lossy quality planners | Reject posting-mass splitting, dense ordered items, build-selected equality salts, a static Pareto frontier, and greedy quality scoring (`480995e`, `2e3ae79`, `8e356c2`). None improved the complete production gate without unacceptable build or search costs. |
| 2026-08-29 | Duplicate bitmap scan | Reject per-query scans for duplicate cached equality bitmaps (`8de84ba`). Build-time physical identity already removed redundant work more cheaply. |
| 2026-08-23 | Shared planner profiles | Remove cross-query `All` planner profiles (`v0.8.2`). They did not demonstrate a cold-start benefit; deterministic per-Local planning remained. |

## Open optimization opportunities

These are hypotheses, not performance claims:

- Incremental Between masks over 9–16 candidates have a measured
  [opportunity and prototype study](local-between-delta-trials.md).
  Direct event updates slowed the broad path. Rebuild-on-change improved
  broad mean by about 5% after dispatcher isolation, but repeated p99.9
  samples overlapped. The cursor added work on distant jumps. Simplified
  variants remain open pending repeatable tail-latency benefit.

- Build-time Local combination tables stopped at the feasibility gate on
  `3e0fe2c`. The held-out buyer split shared no leading postings. At an
  optimistic 128 KiB the best index-only full table covered about a quarter
  of broad offers and a two-operand version covered about half. Revisit with
  a cheaper state classifier or a representative repeat-customer trace.
  See the [coverage and layout study](local-combination-table-trials.md).

- Revisit within-block cardinality prefixes if workload profiles identify range estimation as a bottleneck. The [first trials](between-small-bounds.md#within-block-cardinality-prefixes) improved a focused estimator and showed mixed-request timings comparable to the baseline.
- Revisit [interval mask reuse](local-interval-and-narrow-trials.md) when an offer sequence has stable non-time keys and interval guard checking costs less than direct candidate validation. The resolved-posting mitigation improved the grouped mean against the cache-disabled variant and increased its rotating p99.9.
- Revisit [dense Include columns](local-candidate-structural-trials.md#combined-and-memory-controls) if their retained index cost can be removed and they improve the whole request beyond projecting Between positions. The widest columns materially helped the 9–16 ID control. Packing them down to four bits approached the no-column result on the mixed workload and introduced more work during Build.
- Revisit [last Include planning keys](build-and-local-lookup.md#include-planning-lookup) if a design preserves fresh Local allocations and the dump p99.9. The eight-slot prototype improved mean latency but its tail gate regressed. The one-slot follow-up also slowed mixed and rotating requests.
- Improve `All` plan refresh for short-lived Locals. The [plan refresh trials](performance-history.md#all-plan-refresh-experiment) expose a tradeoff between lookup time on the production dump and direct candidate validation on the cold joined workload.
- Define one stable aggregate release benchmark before publishing benchmark
  results in every changelog entry. It must cover production-shaped Index and
  Local search, parallel Local search, Build, allocations, retained index
  memory, and retained Local memory on fixed data and hardware.
- Reduce remaining Roaring clone/container traffic during lossy generation
  rebuild without pooling objects beyond a build lifetime.
- Consider a frozen equality container only if it releases the mutable map,
  preserves the common Exact/Lossy rule shape, and improves retained memory as
  well as lookup time.
- Revisit allocation-free fused range intersection only if the destination
  bitmap can remain caller-owned and all public search paths remain neutral or
  better.
- Measure post-exclusion exact-result reuse for `Local.Search`. Query-key hits
  are currently bypassed whenever extracted exclusions exist, even though the
  later bitmap-result cache can still be reused before applying exclusions.
  A candidate must include exclusion query identity in the collision-safe key
  or prove that the cached value is post-exclusion, and must account for the
  retained IDs and keys.
- Profile the small-root `All` `roaring.FastAnd` result allocation against a
  caller-owned pooled intersection. The current up-to-eight-child path returns
  a fresh bitmap, while the larger-child path already uses a pooled bitmap.
  Earlier sequential-intersection experiments were rejected, so this should be
  retried only with the exact current physical-source and cardinality shapes.

## Recording a decision

Add one row with the date, area, status, baseline and candidate revisions,
environment, comparable command, time/allocation/retained-memory result, and
rationale. Keep raw output outside the repository; Git preserves removed
harnesses and historical reports. A hypothesis must be labelled as such.

## Repository audit 2026-09-08

The historical cleanup removed 36 files and 6,469 lines consisting of focused
benchmark harnesses, root-level benchmark reports, dated measurements, and
experiment diaries. Unique outcomes were consolidated into this registry and
[performance-history.md](performance-history.md).

Three `_benchmark_test.go` files remain because ordinary correctness tests use
their shared schemas and fixtures: `benchmark_test.go`,
`lossy_all_benchmark_test.go`, and `production_shape_benchmark_test.go`.
Separating those fixtures is deferred until an aggregate release benchmark is
designed; deleting them now would duplicate or weaken the correctness suite.

Verification: local Markdown links resolve, `go test ./...` and
`go test -race ./...` pass, and `git diff --check` passes. `make lint` still
reports 30 pre-existing findings in unchanged files; the cleanup introduces no
new lint findings.

## Registry verification 2026-09-09

The accepted table was checked against current source ownership with `git log`,
`git blame`, and the named revisions. Every accepted implementation remains on
`main`; none is present only in a reverted commit. The audit corrected the
physical-source row, which previously cited A/B harness commit `7ca6dee` as if
it were the implementation, and restored separately measurable accepted work
that the 2026-09-08 history consolidation had folded into broad release rows.

The three new opportunities above are static code observations, not measured
performance claims. No production code or benchmark was changed for this
audit. Verification for this documentation-only change: Markdown links,
`go test ./...`, `go test -race ./...`, `make lint`, and `git diff --check`.

Each accepted entry received a unique, mechanism-focused name on 2026-09-09.
The names are labels only and do not alter the recorded decisions or evidence.

## Batch value reuse under investigation

The [planning study](batch-planner.md) tested raw-value lookup reuse and multiple
size/order/dispatch guards. Mean gains on the main workload were repeatable,
but the partial-group p99.9 difference was not localized conclusively. The
experiment remains unselected; no new value-reuse code is shipped. This is not
a conclusive rejection of all implementations of that idea. Frozen candidates,
paired profiles and the failed mitigations remain available for investigation.


## In-place index synchronization (2026-12-02)

The approved lifecycle replaces iterator Build with empty Build, batch Upsert,
and generation cleanup through Sync. Search uses RWMutex read locking instead
of retaining old index snapshots. Mutations journal affected postings, preserve
schema nodes, and refresh derived search representations. External IDs are
resolved using a temporary batch map and a live-slot scan; touched-generation
marks use a bitmap and per-ID counts are allocated only for Inspect.
[The synchronization design and evidence](incremental-sync.md) records the
contracts, remaining global metadata scans, validation, and measurements.

Paired profiles removed two avoidable memory costs: a persistent ID lookup and
whole-leaf compact-bound hydration. The final design keeps generation bitmaps,
uses a temporary batch lookup, filters packed removals, and hydrates only
insertion blocks. Wide-result materialization writes decoded chunks into reused
destinations to reduce per-ID append checks on the ordered Search path.
[Comparable measurements and corrections](incremental-sync-evidence.md) include
initial-fill costs, peak heap, retained heap, and Search validation.

Cold single equality queries with no wildcard read complete postings under the
reader lock, avoiding scratch/cache copying. The wide-result chunk writer is
retained. A separate small-result pre-extension experiment added captured-offset
tracking and regressed long controls; restoring ordinary Iterate/append removed
that cost in both default-GC and GC-disabled comparisons. No search regression
is intentionally accepted by this lifecycle change.

## Restored ID-to-slot lookup (2026-12-03)

The owner approved a persistent ID-to-slot map to remove the Upsert live-ID scan.
This supersedes the earlier lookup-removal decision. The map stores no posting
payloads; atomic publication and slot compaction preserve its invariants.
[Validation and measured memory cost](id-slot-lookup.md) records the tradeoff.

## Small-batch update contention (2026-12-03)

[Public contention measurements](upsert-contention.md) compare c3b68bd and
85e2b96 on up to 1,048,576 IDs. ID lookup removes the read-plan scan, but global
search metadata preparation still blocks readers. Input-only and serialized
read-plan preparation showed no useful gain and are not adopted. Paired profiles
identify repeated canonical-bitmap checksums as the dominant remaining work.
The accepted pass-local fingerprint cache reduces largest composite Upsert p50
from 15.466 to 10.748ms; paired diagnostic mean blocked RLock wait changes from
15.999 to 11.716ms. It adds temporary metadata, retains no index generation, and
leaves Search code unchanged. [Independent controls](upsert-contention-controls.md)
record search and memory evidence. Full leaf-delta preparation, component masks
and resource locks remain a [proposal](incremental-locking-plan.md); moving the
current ID plan alone cannot deliver that behavior.

## Resource update foundations (2026-12-03, implementation checkpoint)

The approved Search-pause redesign is tracked in
[resource update implementation](resource-update-implementation.md). Initial
5M production-shaped input has 40,152,508 concrete memberships and about 304MB
retained index heap; raw uint32 reverse links alone would add about 161MB.
Packed per-component code payload has an optimistic 22.45MB lower bound, which
excludes masks/ranges/capacity and is not an implemented memory result. Initial
uninstrumented and direct-lock controls establish long critical sections.
Stable-handle directory and read-only-source bitmap snapshot primitives pass
unit/race checks, but are not yet integrated into Upsert. No pause improvement,
reverse-link representation or additional retained-memory budget is accepted at
this checkpoint. Integration and final interleaved acceptance remain open.

## Mutable posting identities (implementation checkpoint)

[Posting identity integration](posting-identity-integration.md) now connects
component-local handles to all mutable leaf families, with atomic capacity
preflight and directory restoration after rollback. Equality preserves its
48-byte layout on 64-bit targets; OrderedItem layout is unchanged. Initial
5M directory overhead is about 25.9KB, excluding unconnected inverse columns.
[Evidence](posting-identity-evidence.md) records all controls, sampled peaks,
CPU/allocation profiles and a small unresolved Search timing investigation.
No regression or pause-reduction claim is accepted at this checkpoint. The
writer mutex permits validation/ID planning before the Search mutex, but heavy
mutation and compilation still hold it. Packed numeric column pages are tested
prototypes with a native-posting streaming producer. Three 5M samples retain
2.54MB for regular slots or 39.88MB with deterministic shuffled slots, including
maps/headers; numeric capacities are 1.13/30.09MB. Construction takes 1.69/2.01s
and is reserved for initial/exceptional use. Incremental attachment, integrated
peak budgets, dirty dependencies and short publication remain required by the
active full goal.

## Detached payload preparation (active implementation)

Upsert now prepares touched equality/wildcard postings and private ordered
block metadata before the Search write lock. It preserves raw rule addresses,
source bitmap COW ownership, whole-batch visibility and fitting/capacity rollback.
Equality deletion packing resolves tail keys outside the lock, retaining no
permanent reverse-key dictionary. Unchanged equality/wildcard payloads are reused.
[The contract and checks](prepared-payload-updates.md) record full tests/race,
zero lint issues and 98.62% changed executable-line coverage against 6dcd734.
This connects real update work, but dictionary publication, fitting, global
compilation, slot maintenance and handle publication remain locked. Numeric
inverse attachment and dirty metadata are still required by the active goal.
No speedup, Search regression or final memory budget is accepted without the
paired production and isolated Search controls.

## Private COW snapshot normalization

[Prepared payload evidence](prepared-payload-evidence.md) records paired 6dcd734
and 8889 results: patch16/5M diagnostic hold p50 decreases 60.8ms to 51.4ms, with
full global compilation still locked. Short idle Search timing changes remain
under investigation; the full performance gate is open. Retained 4k indexes
initially increase about 992B. Comparable live heap profiles and source inspection
localize additional directory/array storage to the new snapshot construction.
Normalize only its private destination to COW and clone that private header;
published source flags remain untouched. Repeated retained controls have
overlapping ranges (medians 262731/262722 B), and repeated profiles remove the
extra array clones. This corrects the observed memory increase on the fixture;
it does not accept a Search regression or complete integrated 5M memory gates.
CPU profiles identify Checksum as the remaining dominant locked work. Source-only
fingerprint preparation, dirty metadata and numeric inverse attachment stay
required by the active full goal.

[Fingerprint preparation evidence](fingerprint-preparation-evidence.md) compares
4ef75ab and fc53938 on 5M constraints, patch16: diagnostic hold p50 decreases
51.380 to 2.228ms; public busy Search p99 decreases 58.720 to 24.642ms. Observed
maxima remain noisy (58.440/63.681ms). Bounded no-GC controls and paired profiles
separate publication from runtime pressure; no-GC results are diagnostic only.
Idle long rechecks do not reproduce the short apparent slowdowns. Full dirty
metadata, inverse integration, maintenance and final Search/memory gates remain
open. No retained fingerprint cache is added.

[Incremental entry accounting](incremental-entry-accounting.md) removes the full
slot-count sum from inspected Upsert/Sync preparation. Update only committed
ID deltas; preserve totals through duplicate IDs, rollback and slot compaction.
One int per Index replaces repeated traversal; no per-ID memory is added.
This complexity improvement has no separate measured latency claim and does
not complete dirty compilation or the final Search and memory gates.

[Unchanged Upsert](unchanged-upsert.md) uses native mutation dirty signals to
skip Search publication and fingerprint checksums for physically identical
unobserved, unlimited batches. Writer serialization still protects generation
marks. Inspect and MemoryLimit publication remain coarse to preserve their
contracts. Structural changes and dirty memberships use the existing atomic
path. This is a staged implementation; inverse attachment, dirty compilation
and final production latency/memory acceptance remain open.

[Unchanged-batch evidence](unchanged-upsert-evidence.md) compares 6b66d1f and
6cf60f1 on 5M constraints. Patch16 isolated Upsert p50 decreases 51.380 to
0.07373ms; busy Search p99 decreases 28.312 to 6.160ms. All three patch sizes
are measured. A short changed-update tail increase is not reproduced by three
100-update interleaved pairs; paired CPU/alloc profiles still show old large
checksums dominating changed-update CPU. Idle long rechecks do not establish
stable causal regressions. The small extra transient source traversal is kept
within the approved Search priority, with no retained user-data copy. Full
Search, attached-inverse memory, dirty compilation and maintenance gates stay
open. No Search regression is intentionally accepted.

[Equality publication plans](equality-publication-plan.md) now carry native
physical offsets and write existing after-images before tail packing. This
removes repeated key lookups for existing replacements under the Search lock
without retaining another key dictionary. Packing and rollback tests plus
full tests/race and 46/46 changed-line coverage pass. No separate measured
latency gain is claimed. Inverse attachment and dirty compilation remain
required by the active full goal.

[Attached inverse columns](inverse-column-integration.md) now select old
equality postings through numeric handles. All native concrete components are
maintained in compact columns; Search does not read them. Writer serialization
protects post-publication page maintenance, with native fallback and cache
eviction on projection/encoding failure or panic. Full tests/race, zero lint
issues and 139/139 changed-line coverage pass. Actual integrated 5M footprint
and performance remain unaccepted pending paired measurements. Keyless old
handling, ordered selectors and incremental global metadata stay unfinished.

[Numeric equality preparation](equality-numeric-preparation.md) removes the
native key-map walk for surviving postings, including numeric rollback; erasure
still resolves keys outside publication. A one-posting preparation control at
1K/100K/1M keys changes from 10.501/840.842/10,283.413us to
0.2160/0.2266/0.2092us, with 192/136 B and 5/3 allocations. This isolated
result is not a whole-Upsert or lock-hold claim. Full tests/race, focused final
race, lint and 64/64 changed-line coverage pass. Integrated inverse
[evidence](inverse-column-evidence.md) records real Index memory: +2.536MB
regular, +39.870MB shuffled at 5M constraints, and open Search/initial-fill
investigations. No final performance acceptance or Search-regression allowance
is implied. Ordered selection and dirty compilation remain active goal work.

[Live writer fingerprints](live-fingerprint-cache.md) retain only current large
native sources and reclaim retired pointers after Search publication. Three
5M/patch16/100-write pairs reduce isolated Upsert p50 61.866 to 13.369ms;
paired CPU profiles reduce Checksum samples 4.06 to 0.09 seconds. The actual
whole-Index footprint adds about 54.6KB; filtering adds about 111KB/update.
Equal 10Hz arrivals show Search p99 20.972/18.350ms and observed maxima
55.418/41.430ms, while small throughput differences also occur in idle controls.
These are checkpoint observations, not final Search acceptance. Tests/race/lint
and 27/27 changed-line coverage pass. Integrated inverse reader CPU profiles do
not establish added GC CPU as the cause of earlier tail differences. Locked
bitmap preparation still repeats Roaring directory clones, about 4MB/update;
contextual reuse is the next concrete publication target. Ordered selectors,
global dirty metadata, initial-fill investigation and final gates stay open.

[Bitmap preparation reuse](bitmap-preparation-reuse.md) skips only explicitly
certified immutable sources, retaining hashes independently from COW readiness.
Source records remain 16 bytes, including full 2^32 cardinality support. An
optimized-out wildcard leaf revival test prevents treating a hash or root COW
flag as a readiness certificate. Initial 5M/patch16 comparisons save about
4.17MB and 12,093 allocations/update. Correct cumulative-counter diagnostics
reduce contended hold p50 2.228/1.376ms and p99 4.325/1.573ms. Initial public
kept-input Search tails remain under investigation; longer comparisons, profiles
and released-input controls are recorded without substituting an easier gate.
Full tests/race, focused final race, zero lint and 120/130 changed-line coverage
pass. The remaining global metadata, ordered consumers and full-goal gates
remain open; no Search regression is intentionally accepted.

[Ordered aggregate deltas](ordered-aggregate-deltas.md) avoid unioning every
surviving posting when complete ID removal is a block-level set difference.
At 5M constraints/patch16, three matching-harness pairs reduce isolated Upsert
p50 12.845/3.342ms and allocation 6,286,666/820,739 B/op. Three pairs of
1,000 writes at 40Hz measure Search p99 28.836/25.690ms, p999
65.012/55.575ms and throughput 432.7/466.2 calls/s. Profiles attribute the
removed allocation to ordered aggregate reconstruction. This is detached
preparation savings; it is not an additional writer-hold measurement. Full
functional tests, zero lint and 6/6 changed-line coverage pass. Global dirty
metadata, ordered inverse consumers and the complete goal gates remain open.
Full race passes. Primed reader-only allocation and released-input live heap
are materially unchanged; kept-input p50/p99/throughput differences remain
under investigation with paired profiles, while released-input tails improve.
Neither the latter nor contention improvement substitutes for that open gate.

[Ordered inverse selection](ordered-inverse-selection.md) consumes existing
numeric columns for ordered/Between/operator memberships, skips unrelated
payload probes, and reuses successful exact handle preflight instead of matching
all keys twice. No retained Index fields or raw constraint copies are added.
[Search delay traces](search-writer-delay-trace.md) localize about 80% of the
slowest 1% Search wall time to RLock acquisition, chiefly runnable delay after
reader wakeup. A writer-only scheduling yield reduces that delay in both paired
trace comparisons. Two public series improve p99/p999, but external CPU load
varies and p50/extreme-tail controls remain open. No Search regression is
intentionally accepted and the complete dirty-compilation goal remains active.
Full tests (14.699s), race (161.367s), zero lint and combined 138/144 changed-line
coverage pass. The diagnostic overlay is absent from production; normal Search
retains its existing acquisition path. Quiet-environment and broad Search/
memory/maintenance gates are still required.

[Ordered metadata dependency preparation](ordered-derived-metadata.md) prepares
routing/prefix/range work off the Search lock and reuses equal aggregate payloads.
Equality-universe membership deltas remove repeated full-posting cardinality
scans in strict-antonym compilation; rollback and precision invalidation retain
their contracts. The scalar sits after the dictionary, preserving every old
hot-field offset (representative header 152/160 bytes, eight per-leaf bytes).
Three paired 5M/patch16 probes reduce hold p50 1.376/0.9994ms and p99
1.606/1.245ms. Nested traces localize the reduction to classes/antonym preparation
(0.4345/0.0681ms); interning remains about 0.70ms and is the next dirty-dependency
target. Normal Search p99/p999 and extreme/idle controls remain under
investigation, not accepted regressions. Matched CPU/allocation/valid traces and
all paired samples are preserved, including failed diagnostic nesting and its
correction. Full tests (15.000s), race (161.670s), zero lint and 159/163 changed executable
line coverage pass. The complete global dirty compiler and broad Search/memory gates remain
active; this intermediate checkpoint is not completion or release acceptance.

[Interner source identity](interner-source-identity.md) consults immutable cached
cardinality before walking containers and skips deep Equals for identical
canonical pointers. Distinct pointers still receive collision-checked equality;
no Index field or retained-data allocation is added. Three paired 5M/patch16
probes reduce hold p50 0.983/0.426ms and p99 1.180/0.5734ms. Ordinary 40Hz
Search has equal p50, p99 23.069/21.496ms and p999 32.506/31.457ms; idle
maximum/throughput and broader gates remain open. The focused alias benchmark
is allocation-free, but its much larger speedup is not attributed to all Upsert.
Full tests (14.168s), race (163.178s), zero lint and 6/6 changed-line coverage
pass. Global dictionary/class/alias/execution traversal remains unfinished in
the active complete redesign; no Search regression is intentionally accepted and
no whole-goal completion is claimed.

[Equality bitmap source directories](equality-bitmap-directory.md) avoid scanning
inline equality sets in bitmap compilation and size temporary class maps by
actual bitmap sources. At one million inline values per dictionary, focused
compilation changes from 24.92ms/111.84MB to 0.641us/1,216 bytes. This is not a
whole-Upsert claim: 5M/patch16 production hold is 0.4178/0.4260ms. Ordinary
Search p99 improves, p999 is equal, but its maximum worsens; reproduction and
profiling remain required. No regression is accepted. Functional/race/lint and
136/141 changed-line coverage pass. Numeric directory memory, global handle
updates and class/alias/execution dependencies remain open in the full goal.

[Equality layout certificates](equality-layout-certificates.md) preserve checked
handle positions for layout-preserving exact patches. Three paired 5M/patch16
controls reduce hold p50 0.4260/0.3686ms; adverse probe/idle Search signals
remain under investigation. Structural updates use the separate delta path.

[Equality handle publication deltas](equality-handle-deltas.md) reuse native
prepared erasure relocations and the mutation journal to preflight numeric
retire/move/reserve edits. Free-directory compaction follows Search unlock.
The focused controls below exclude concurrent Search; separate public reader
measurements and remaining gates are linked after them.

Three paired structural replacement controls at 100k/1M/5M unique inline keys
now establish mean hold 2.893ms/11.015us, 42.376ms/27.934us and
245.080ms/39.585us, respectively. Total 5M Upsert remains 100.261ms because
read-only map resolution stays outside publication. Functional (18.076s), race
(174.635s), zero lint and 99/100 changed-line coverage pass. These focused
controls contain no concurrent readers; broad Search/metadata/memory gates
remain open and no complete redesign acceptance is claimed.

[Unique-key Search controls](equality-replacement-search.md) at 5M/2Hz show
median run maximum 247.595/3.590ms and throughput 6.088/11.564M searches/s.
Adverse 1M p99/idle throughput signals remain open; no broad acceptance is claimed.

[Fingerprint delta overlays](fingerprint-delta-overlay.md) remove the global
copy of unchanged fingerprints from exact preparation. The interner resolves
immutable published sources directly; writer-only reclamation merges only
current native references. COW readiness remains independent. Functional tests
pass (13.397s), race passes (175.960s), lint is clean and changed-line coverage
is 15/15. Three paired 5M/patch16 controls reduce isolated Upsert from
0.8894/0.8002ms and 796,323/685,589 B/op; hold p50 is 0.3768/0.3686ms.
Adverse public p99/throughput and idle p50/extreme signals remain open.
The later source-registry work is excluded from these frozen controls.

[Stable source identities](bitmap-source-registry.md) are integrated for exact
mutable publications. Functional/race/lint and changed-line checks pass; actual
retained growth is 77,008 bytes on the 5M fixture. Hold p50 improves, while hold
and public p99 signals remain adverse/open; no broad acceptance is claimed.

[Class reuse](equality-class-reuse.md) lowers hold p50/p99 10.0%/7.9%; [trace](dirty-source-search-profiles.md) Search gates stay open.
The approved [immutable publication trial](immutable-publication-plan.md) has standalone [vectors](immutable-vector.md)
and [key dictionaries](immutable-offsets.md); [atomic Search](atomic-search-publication.md) passes functional checks. [Unique-key controls](atomic-dictionary-search.md) improve at 1M/5M; [retained Index](paged-storage-census.md) grows 0.2846%. [One-query filtering](atomic-released-input-controls.md) reduces reproduced p99 from 7.078 to 2.163ms. [Bounded dense unions](atomic-dictionary-search.md) correct all18 public leaves; [final controls](atomic-publication-validation.md) improve all9 update-reader p99 cases. Retained Index +0.2838%; initial fill +5.75% is a profiled Search-priority trade-off. Large compaction temporary heap is higher; no near1x peak promise. Final functional/race/lint and97.31% cumulative changed-line coverage pass;20 source snapshots reconstruct exactly. [Comparison with release v0.10.1](release-sync-comparison.md) finds no general full-refresh RAM/time saving: current retains2.29–2.37x the released state and complete refresh is slower. Prior+0.2838% is relative to mutable099. Search and partial-update benefits must be assessed separately; no production change is made by this comparison.
