# Optimization registry

This document is the canonical registry of Ruleix performance work. It records
outcomes and supporting measurements. [Full postings](release-0.11.0.md#full-postings) skip replanning after identity intersections. [Release reservations](release-0.11.0.md#reservations) avoid repeated map and slice growth during the confirmation sample. [Build sizing](build-and-local-lookup.md#build-sizing) supersedes two-sample equality growth with asymmetric forecasts and bounded reservations. It compares contiguous and segmented circles, compact links, delayed ID tables and forecast policies.
[Independent Exact levels](independent-levels.md) are accepted for mixed scales under a byte budget. [Bounded geographic directories and Direct](geo-cover.md) replace production BVH. Retain the single grid and test-only tree. Center caching stays experimental. [Shared shape Exact](shared-geo-search.md) with early refinement, byte-based interning and bounded point classes is accepted. Late modifier checks revisit distant shapes. Owner-list pooling remains open. [Adaptive radius postings](geo-postings.md) are accepted for repeated geometry. Global IDs and signed residuals cover large caps. [Adaptive All intersections](all-intersections.md) are accepted. The radius plan trades 1,376 allocated Build bytes for lower Search latency and 1,732 fewer retained bytes. Forced scratch And and unconditional projections remain controls. [Geographic execution](geo-radius.md#candidate-and-batch-execution), [adaptive group selection](geo-radius.md#adaptive-geographic-groups) and [multiword All groups](search-batch.md#multiword-groups) are accepted. [Build-time group selection](prepared-groups.md) funds projections from the remaining directory budget and spare circle storage. It retains the bitmap and limits block bounds to spatially separated blocks. [Adaptive All order](all-batch-order.md) retains cheap prefixes and exploits verified common predicates. [Adaptive spatial indexing](geo-grid.md) budgets grid directories and references against the historical tree size and preserves prepared equality groups. [Late radius refinement](geo-exact.md) remains experimental. The reference tree is test-only.

Statuses are **accepted**, **rejected**, or **open**. Numbers are measurements
only when an entry identifies a baseline and candidate; otherwise the entry is
a design conclusion or hypothesis.

## Direct native ordered consumers (2026-12-05)

[Design, exact checkpoints, matched controls and profiles](native-ordered-search.md)
accept direct 1–8-slot consumers with a shared-owner memory gate, bounded All
posting views, and ready-aggregate boundary compatibility. Mixed operators,
scattered ranges, inspected indexes and unprofitable sharing retain Roaring;
Between specializations remain unchanged. The five-million-distinct-value packing
control retained 980.51 to 335.51 MB, with Search 1.360 to 1.072 us at that
checkpoint. Build allocated 11.7% more transient bytes and took 4.1% longer.
Final cache/dispatch corrections are measured separately and do not change
packing. Production-shaped large postings show no native-memory benefit.

## Compact ordered leaves: rejected adapter (2026-12-04)

[Exact source, matched controls, CPU/allocation/live-heap profiles and corrections](ordered-small-postings.md)
reject feeding native 1–32-slot ordered/CompareBy leaves into the existing bitmap
executor. EQ-eight retained memory fell 14%, but Search rose 198.9 to 349.0 ns
with 0 to 3 reported allocations after AddMany/AndAny mitigation. Preserving ready
bitmaps restored zero allocations while increasing retained memory 37%.
Production-shaped CompareBy postings are large, including at 5M rows, so no
production benefit is claimed. Released production code remains unchanged;
The later [direct-consumer experiment](native-ordered-search.md) evaluates a different executor and automatic eligibility policy.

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

## Cardinality planning and repeated work (2026-12-05)

The [cardinality audit](cardinality-work-audit.md) records reuse of cache
probe results, immediate empty-operand termination, and singleton planning
with preserved cache/boundary empty proofs. The initial singleton shortcut
regressed late-empty searches and was corrected after paired CPU profiles
localized unnecessary candidate acquisition. Global cardinality alone does
not establish conditional overlap; no speculative overlap heuristic is added.

The final candidate also reuses loaded Between caches and skips plans that
cannot be reused by an eligible one-condition native request. Local padding
absorbs the transient flag; retained-memory controls remain neutral. Single
native conjunction controls improve 32–45% and fall from four allocations to
zero. Long isolated reviews do not establish search regressions; short matrix
noise and unavailable real production dumps remain explicit limitations.

## Public production measurement contract (2026-12-05)

The [public harness](production-public-benchmark.md) measures one public Search
per unique 100-offer request, with generation outside timing and a scalar oracle.
The original 96,630-row / 1,447-ID snapshot is recovered and verified. Repeated
workloads remain separate. Million-call controls show almost neutral throughput.

Real-data controls exposed 1–2% regressions after one-condition plan avoidance.
`083d951` shares the existing execution byte between native-batch/single-query
modes, initializes request mode in context acquisition and avoids redundant false
writes. This removes confirmed regressions in reviewed cases while preserving
single-query allocation savings, pool size and plan admission. Paired profiles,
intermediate corrections and unresolved layout attribution are preserved; no
inherent regression is accepted on an unproven explanation. Changed executable
coverage is 11/11 (100%); raw production data stays outside Git.

## Immutable cardinality counts and planning work (2026-12-05)

The [count and planning report](cardinality-build-counts.md) compares `360933d`
with `8f5b64d` using the common `da37b20` harness and the original production
snapshot. Immutable equality/wildcard counts reuse existing words or padding;
native boundary counts reuse existing prefixes. Query-dependent All, Between
and Local intersections remain query-time work. No new boundary-prefix array
or per-posting cardinality map is retained.

Captured probes remove repeated getter/cache reads; refreshed plans retain
already acquired immutable facts. Minimum-only ordering loses useful rejection
order and is corrected by gated first-filter/deferred-tail execution. Shared
ranked flags, sorted/self-copy checks, native root dispatch facts and captured
native cache keys remove measured overhead before acceptance. Intermediate
profiles and failed variants remain documented; unresolved compiler-layout
explanations are not treated as conclusive rejection evidence.

Six million-call samples per variant keep the primary public production search
neutral (15.230 -> 15.2295 microseconds, zero allocations). Focused planning and
native paths improve; raw mean/tail, Build, retained-memory and profile evidence
remain separate. A 576-byte/block bitmap-prefix model is not enabled; the final
native approach adds no prefix backing array. Exploratory short signals are
rechecked against the baseline and parent rather than accepted as regressions
or dismissed without measurement.

## Current Typed versus ordinary fallback (2026-12-05)

The [current route ablation](batch-route-verification.md) compares public Search
at the same production revision `70d89aa`, changing only its strategy constant
in an isolated Local build. Both routes use one context/request, identical fresh
inputs and the `da37b20` public harness, with no timed bridge or diagnostic map.
Six interleaved 20,000-call samples give 36.671 -> 15.6155 microseconds per mixed
100-condition request: Typed is 2.35x faster, with 771 -> 0 B and 9 -> 0 allocations.
All 16 fresh/repeated hundred-condition cohort means improve. Short controls,
scalar/result digests, untimed counters and paired profiles remain separate.

Typed remains the existing production default. The ordinary fallback remains
necessary for unsupported/observed/wide cases and common small-call execution;
this aggregate comparison does not justify removing its guards or prove every
individual threshold optimal. The user reduced the million-call target; 20,000
calls resolve the large difference, while p99.9 remains exploratory. No runtime
selection or algorithm is changed by this verification.

## Search branch audit (2026-12-06)

The [dispatch audit](batch-dispatch-audit.md) classifies public routes, hard
correctness/ownership proofs, cost heuristics and test-only strategies. Seventeen
archived ablations at `78c08691` / common fixture `f9ece41` use scalar oracles,
adaptive counts capped at 20,000, six interleaved samples and focused profiles.
Eq/boundary result-class reuse loses on sufficiently diverse keys but benefits
repeated queries; globally disabling Eq reuse regresses fresh production.
Local's eight-child mask proof is overly conservative for some batch roots;
short widths 2–4 and small native queries expose other heuristic counterexamples.
Empty exclusion helper calls are redundant on surviving mask IDs. Generic Typed
operand fallback is currently unreachable under public Build proofs; six legacy
strategies are test-selected, not automatic production choices. Their isolation
is follow-up cleanup, not a measured runtime necessity. Findings remain targeted
follow-up work, with no global experiment rejected from latency alone.
Production edits add rationale comments only; executable tokens and compiler
directives remain equivalent. The maintained report includes suitable/unsuitable
cases, evidence limits, paired results and source/verification identities.

## Skip empty batch exclusions (2026-12-06)

Accepted an explicit empty-slice short-circuit before the per-ID exclusion helper. Six paired adaptive controls reproduce targeted mask gains without an established mixed-production speedup. Exclusions, observation, output order and context lifetime remain unchanged; full tests/vet/lint pass and changed executable coverage is 100%.
See the [candidate report](dispatch-candidates.md) for source identities, measurements, limits and verification.

## Isolate six historical batch strategies (2026-12-06)

Accepted test-only isolation of Common/Full/Staged/Lazy/Subgroups/Candidates while retaining the two established Typed/Local core policies. Initial policy-parameter removal regressed tiny empty groups; paired profiles and corrective trials led to a safe two-policy kernel selector with the original call flow. The final mean screen has no significant slower case; short-tail medians remain exploratory and are reported without a neutrality guarantee. Full tests/vet/lint pass and added executable coverage is 1/1 (100%).
See the [candidate report](dispatch-candidates.md) for source identities, measurements, limits and verification.

## Remove unreachable Typed generic operand execution (2026-12-06)

Accepted existing Local and specialized-batch capability checks before publishing narrow/short eligibility. Query validation fails explicitly on an invalid internal caller, with the generic algorithm retained only in tests. A first intersection-interface variant had a reproduced native response whose exact cause remains unresolved; paired profiles and disassembly are preserved, and a conservative capability-check variant avoids it. No retained fields are added; full tests/vet/lint pass and changed executable coverage is 6/6 (100%).
See the [candidate report](dispatch-candidates.md) for source identities, measurements, limits and verification.

## Captured native preparation and bounded direct results (2026-12-06)

Accepted after compacting the standalone interface result to remove a reproduced single-request regression. Native cache misses now share one typed key and cardinality estimate with output; bounded results use the existing eight-ID context scratch, zero bounds skip emission work, and native CompareBy materialization reuses its captured value. Build stores the optional single-fragment capability in existing padding; original ranked/query-only and broad bitmap cache paths retain their distinct contracts. Six paired public native samples show 33–46% lower small-batch time and 72–80% lower empty/zero time, without a significant slower control. Broad/distinct queries are neutral and no production acceleration is established. Source identities, scalar/work-count/concurrency checks, full dump/example tests, coverage and paired CPU/memory/assembly evidence are retained in the candidate report.
See the [candidate report](dispatch-candidates.md) for source identities, measurements, limits and verification.

## Lazy ordered candidate preparation in All (2026-12-06)

Accepted lazy typed-key and boundary preparation for reached direct ordered operands on bounded All candidate sets. Active masks preserve the established operand order and early rejection; arbitrary query values stay in concrete frames with no boxing/closure or retained scratch. One metadata byte in existing All padding identifies source versus remaining ordered operands, including an exact multiple/overflow fallback. Source-only queries keep the original scanned/native kernels. A reproduced 5–13% source-control regression was corrected by refining admission, removing redundant counts and restoring legacy inlining; paired CPU/allocation/assembly evidence records the mechanism and corrections. Final public controls demonstrate 22–39% lower native single-query time, 34–39% lower eight-ID batch time and 36–42% lower distinct-key 16-ID time; no production gain or persistent slower control is established. Full original-dump/example tests, vet/lint and focused race pass; changed executable coverage is 157/158 (99.4%), allocations and retained storage do not grow in the controls.
See [contracts, source identities and paired controls](all-ordered-capture.md).

## Between work reduction: captured-final (2026-12-06)

Reuse typed optional Between bounds from cache lookup through side ranking and ordinary emission. Preserve cache admission, filter order and the remaining per-ID validator. Six paired public Search samples found a reproducible small standalone single-query improvement with unchanged allocations and no resolved regression; production Typed controls do not execute this kernel.
See [contracts, source identities and paired controls](between-optimizations.md).

## Between work reduction: prepared-count-first (2026-12-06)

Prepare each reached Between side once across bounded candidate IDs, with lazy wildcard and rejection behavior. Reuse typed endpoint values for compact representations and ordered numeric ranges otherwise; preserve the single-ID validator and existing All source-only, observation and cardinality guards. Move the cardinality rejection ahead of capture-capability checks, avoiding unnecessary singleton work identified during comparison. Six paired public Search confirmations found 9.1%/26.1% improvements for ordinary 2/8-ID groups, equal singleton precision and unchanged allocation counts. Preliminary short control slowdowns, profiles, corrective admissions and all follow-up measurements are retained in the focused report.
See [contracts, source identities and paired controls](between-optimizations.md).

## Between work reduction: typed-group (2026-12-06)

Use endpoint-relative Typed validation for source groups of one or two IDs, preserving adjacent equal-query mask reuse and immutable endpoint ownership. Retain the complete original boundary-class kernel for larger groups and select once per group, avoiding per-operand checks and frame growth measured in intermediate prototypes. Build proves the tiny non-equality capability. Six paired final controls confirm 35–56% improvements for distinct tiny requests, 3–4% for repeated tiny requests, unchanged allocations and no statistically resolved final regression. Production remains neutral because this lane reaches only 39 of 1,031 reached offers per range in the observed mixed bank. Normalize benchmark heap setup before timing; preserve all prototype regressions, profiles, source hashes and corrective controls.
See [contracts, source identities and paired controls](between-optimizations.md).

## Adaptive Between: group-bounded (2026-12-06)

Accept bounded union-two routing with one condition snapshot and no replayed operands. Preserve global boundary-class reuse for wider unions: threshold eight adds 500 comparisons and reproducibly slows the small-condition shared-class control. Conservative admission and early bounded proof remove that regression; production effect remains modest and not consistently resolved. The per-row candidate follows separately.
See [contracts, source identities and paired controls](adaptive-between.md).

## Adaptive Between: rows-runfunc (2026-12-06)

Accept sparse two-ID singleton checks with one-read typed lookahead and complete shared masks for repeated values. Preserve wide boundary-class reuse: larger thresholds and the partial-known cache have measured comparator-work regressions. Use one routing word and the bounded union proof; do not classify all rows in another pass. Final full/cumulative controls have no reproduced search regressions, and changed executable-line coverage is 98.6%.
See [contracts, source identities and paired controls](adaptive-between.md).

## Production path candidate 1 (2026-12-07)

Accept a bounded initial Eq run cache in a free helper. Preserve the existing loop for short or initially differing runs, consume mismatches once and retain complete posting masks. Negative large-key variants, route proofs, no-match controls and all corrections are archived. Changed production coverage meets the 90% gate.
See [evidence and controls](production-path-experiments.md).

## Production path candidate 4 (2026-12-07)

Accept direct reuse of the previous complete Between source mask for equal captured endpoints. Preserve class-key lookup for different raws. Untimed class comparisons fall 1464 -> 136 in the returning-class control, with unchanged getter and mask-evaluation budgets. Initial mean flags receive longer paired confirmation; all required checks pass.
See [evidence and controls](production-path-experiments.md).

## Production path candidate 3 (2026-12-07)

Accept bounded stable posting grouping after the recorded linked-row, metadata and uint8-mark corrections. Return empty chunks before grouping; reuse first-group rows and fuse mark assignment with collection; preserve the bool-marked fused loop for remaining low-diversity groups; hash at width64+ only after an exact four-distinct prefix or sixteen-distinct spread proof. Keep posting identity, group and row order, getter budgets, collision resolution and per-group Local fallback. Temporary row-end tags are removed before filtering; no Index or pool growth. All required checks pass. A two-collision prefix limit and four-collision spread limit keep dense samples on the ordinary loop; captured-reference return removes a caller save but does not reduce the overall ABI frame. Supplemental hit/miss collision controls and late-collision correctness are checked separately from the identical production bank.
See [evidence and controls](production-path-experiments.md).

## Skip uninitialized node caches (2026-12-08)

Accept an all-nil guard before the node cache reset array and type-test loop. Preserve the existing reset path for every populated or typed-nil cache interface, with unchanged objects, observers, epochs, pooling and retained layouts. Two declared source relocations demonstrate the early-miss path's sensitivity to placement after the 368-byte helper insertion; exact hardware-event attribution is unmeasured. Remove redundant cleanup work while retaining adaptive Between: independent parent/fix zero/1 improves 35.30% and Fresh mixed/100 5.46%. Full 52/106-case screens, independent repeats of all 16 initial tail increases above 10% and both main mean increases above 1%, scalar digests, tests/vet/v2 lint/race and 2/2 changed-line coverage pass. No new Index/context fields or query work.
See [cause, correction, caveats and raw evidence](production-miss-cause.md).
On 2026-12-15 accept the [inlined caller check](production-miss-cause.md#inline-the-empty-node-check-2026-12-15) at 8252ccec. This skips the non-inlined reset call on empty nodes. Reset on 25 empty nodes fell from 64.31 to 32.38 ns (v0.10.14 measured 52.20 ns). All nine direct miss controls improved on both tested Go versions with no extra state.

## Count physical equality sources during interning (2026-12-08)

Accept fused source counting into the existing final interning traversal. Reuse the insertion-capacity hint after its construction lifetime; reserve only visited physical pairs, including wildcards, while dense sources retain full reservation. Avoid a second source scan and new Index fields. Original-dump allocation falls about872768 bytes per Build (8.48% cold,20.92% rebuild), with unchanged post-GC retention. All106 Search cases,32 independent confirmations and a fixed12-process-per-variant broad/5 check show no confirmed regression; Build repeats are unresolved. Full tests/vet/v2 lint/race and6/6 changed-line coverage pass. Initial second-scan positive means and the falsified relocation hypothesis remain evidence, without asserting a resolved microarchitectural cause. See [measurements, ownership and raw evidence](build-heap-experiments.md).

## Reuse replaced equality buffers within Build (2026-12-08)

Accept one Build-local workspace, five 32-entry capacity bins, and lazy allocation of the 4096-byte bin slab after 1024 eligible releases. Return only replaced arrays after copying IDs; final postings retain ownership. Mutable wrappers disappear before publication, preserving Eq layouts and standalone state behavior. Relative to d50a1060, original-dump allocation falls 268304 bytes per Build, with about 12 KB lower post-GC retention and no surviving bin slab. All 106 Search cases, 12 selected independent confirmations and a fixed 24-process Fresh broad/100 tail check are retained: an exploratory +3.46% p99.9 signal becomes +0.082%, p=.660, without changing source or pooling samples. Warm Build confirmation is +0.33%, p=.589; no resolved slowdown or speedup is claimed. Full tests/vet/v2 lint/race and 85/85 changed-line coverage pass. Document lightweight small-Build overhead, larger test binary, workload-dependent reuse, excluded foreign-Go overlap, RSS terminal-zero correction and finite measurement limits. See [measurements, ownership and raw evidence](build-heap-experiments.md).

## Release only completed optimization checkpoints (2026-12-08)

Group retained optimization work with its necessary corrections before tagging. v0.10.2-v0.10.14 select 13 accepted source checkpoints rather than every intermediate commit: skip the reverted Sync lineage, minimum-only ordering and still-regressing request/adaptive states. Each complete root production file set is byte-matched to the candidate side of its archived accepted manifest; final release documentation preserves9293b67b source exactly. Retain all workload and measurement limits, including documented native-packing Build tradeoffs under the owner-prioritized Search policy. This publication changes no production code and makes no new timing claim. See [release selection, identities and publication checks](optimization-release-checkpoints.md).

## Equality memory optimization (accepted)

Start from main at 14c31d2f. Target 20–30% less retained heap if supported by evidence. Preserve the API, Exact and Lossy results, Build performance and every Search path including Local and Batch. Track peak heap, allocation traffic and GC separately from index-only retention. Run comparisons serially against the previous accepted state, profile and address regressions before deciding. Require correctness checks and at least 90% changed-line coverage.

| Stage | Experiment or check | Status |
| --- | --- | --- |
| 0 | Measure original dump Build, Search and streamed 10M baseline | Measured |
| 1 | Count posting sizes, distinct contents and duplicate payload | Measured |
| 2 | Reduce equalitySet descriptor size | Accepted |
| 3 | Pack short ID arrays into shared storage | Measured alternative |
| 4 | Share identical short postings safely after insertion | Accepted |
| 5 | Choose layout per field from measured distributions | Accepted |
| 6 | Evaluate unique.Handle for repeated comparable keys | Modeled and measured |
| 7 | Verify cumulative changes on 10M rows and all public search routes | Checked |

Select experiments using measured distributions. Keep comparable checkpoints in [performance history](performance-history.md). Record each decision here.

At 14c31d2f, group the [original dump](production-public-benchmark.md) by customer UUID, assign first-seen modifier ordinals and compare sorted sets of distinct ordinals exactly. Of 25,911 keys, 7,215 have one ID, 18,696 have 2–20 and none have more. There are 6,275 distinct sets including 5,688 distinct multi-ID lists. Short lists contain 357,660 bytes of uint32 payload, of which 240,048 bytes repeat. Rounding each capacity to a power of two models 102,228 more spare bytes. Of 29 store keys, 16 have short lists and none repeat. Three day keys and one type key all use bitmap postings. For the [10M stream](ten-million-index-memory.md), the 47,110-row tail contributes 87,112 repeated customer bytes and 28,320 modeled spare bytes. With 103 full copies this gives 24,812,056 repeated bytes and 10,557,804 modeled spare bytes before allocator rounding. These are payload estimates, not measurements of recoverable heap.

### Comparable key control

On the [checkpoint host](performance-history.md#equality-memory-checkpoints-2026-12-15) at 49377d83, compare a standalone map keyed by two uint64 words (i, 31i) with one keyed by unique.Make of those same words. Both use uint32 offsets, preallocate 25,911 entries per map and keep the input alive. Median incremental HeapAlloc after two GCs in three fresh processes per case, including live interning state, was 0.836 vs 5.677 MB for one map and 6.953 vs 9.799 MB for eight maps sharing all keys. For cyclic hits over three and 25,911 keys, five 300ms samples of direct lookup vs Make plus lookup gave 9.58 vs 24.96 and 13.92 vs 54.73 ns/op, all zero allocations. This isolated key model does not measure Ruleix Search. The original schema has disjoint UUID roles and four inline category keys. No production Handle conversion is proposed. A Handle of a pointer would compare identity, and slices are not comparable.

### Short posting experiments

At the [checkpoint settings](performance-history.md#equality-memory-checkpoints-2026-12-15),
compare 49377d83 (compact), f1499d99 (disjoint spare tails) and e0af9614
(bounded exact sharing). Rotate the order over three processes per variant.
Original dump Build/Retained probes at 8x and ProductionBatch/Fresh at 5000x,
medians below. These screening runs used the full test binary for compact
and focused fixtures for the other two. They guide layout selection only.

| Variant | Retained B/index | Build ms | Build B/op | Allocations | Mixed / broad ns |
| --- | ---: | ---: | ---: | ---: | ---: |
| Compact | 2,125,956 | 149.68 | 3,112,764 | 25,595 | 13,332 / 16,514 |
| Pack tails | 2,071,480 | 150.57 | 3,112,756 | 25,594 | 13,484 / 16,771 |
| Share lists | 1,869,122 | 150.68 | 3,112,741 | 25,594 | 13,425 / 16,643 |

Tail packing needs disjoint slack of the right size. Sharing recovers about
4.7 times as many bytes on this input without requiring spare capacity.
Keep packing as an alternative for low-repetition fields. Candidate 20d3f42e
samples a prefix to avoid initializing 16 KiB of scratch for sparse or
uniformly unique fields. The sample is a heuristic. Full ID comparison
protects correctness on collisions and skew. No search-time sampling occurs.

At 14c31d2f vs 49377d83 four 120ms Eq/LowCardinality/Miss runs suggested
35.85 → 38.86 ns. Ten alternating 500ms pairs gave 34.31 → 34.53 ns
with no allocations. Paired 3s CPU profiles show map lookup and pool work
on this miss, which never reads a short list. The initial gap did not
reproduce. BuildProbe CPU and allocation profiles (16x) attribute 19.06 →
14.41 MiB of sampled allocation to UUID equality index reservation. Mixed
Fresh CPU profiles used 60,000 requests per variant.

### Search and allocation controls

Under the same host settings, a preliminary mismatched test linkage (full
baseline plus scale tests vs adaptive without scale tests) gave 2,195.5 vs
2,386 ns for ProductionBatch/Repeated/broad/5 in six alternating 25,000x
pairs. Do not attribute this to sharing. With the scale tests linked on both
sides, four 10,000x rounds alternating forward and reverse order measured
2,209.5 / 2,203.5 / 2,206.5 / 2,034 ns for 14c31d2f, 49377d83, 20d3f42e
and 5002d9ed. The corresponding broad/15 medians were 3,341 / 3,312 /
3,341 / 3,145.5 ns. A focused fixture independently measured broad/5 at
2,185 / 2,242 / 2,189.5 / 2,016 ns. Empty wildcard masks stay zero, so
5002d9ed skips the redundant Contains loop. Matched CPU and allocation
profiles at 1,000,000x recorded 2,139 → 1,982 ns, zero allocations. CPU
sampling was dominated by runtime.kevent and cannot explain the earlier
linkage sensitivity. Six matched 25,000x pairs confirmed 2,172 → 2,012 ns
against the baseline. Single-row results varied and require separate checks.

BuildEqualityCardinality/IDsPerValue at 1,000x with CPU and allocation
profiles reproduced extra bytes for 16 and 32 IDs. At 313 descriptors Go
grew capacity to 575 instead of 341, and at 625 to 1,023 instead of 682.
Cumulative array payload rose by 5,344 bytes in both cases. At the second
key 5db63d04 reserves space for the remaining inline keys together.
Baseline / 5002d9ed / 5db63d04 allocated 1,197,301 / 1,202,695 / 1,191,784
B/op at 16 IDs and 1,157,679 / 1,163,071 / 1,157,663 at 32 IDs. Flat sampled
allocation at equalityIndex.addWithBuffers was 150.56 / 157.79 / 136.29 MiB.
These growth boundaries are runtime-specific.

### Final checks against 14c31d2f

Accept 5db63d04 with the [measured limits](performance-history.md#equality-memory-checkpoints-2026-12-15). Use the same full fixtures including the scale tests. Four alternating pairs covered 112 cases including Build. ProductionBatch 2,000x Fresh/mixed/100 was 13,362 → 13,282 ns. Run Eq, AllSkewedEquality, LocalEqualityReuse, LocalExcludeReuse, AllWithExclusions, LocalAllCardinalityReuse, ProductionShape{,Lossy,EqualityOnly}Search and BuildEqualityCardinality at 200ms. Six alternating 1,000x pairs for 16/32 IDs showed +0.46/+0.47% Build time, with 1,197,287 → 1,191,768 and 1,157,680 → 1,157,664 B/op.

Six alternating 30,000x Repeated pairs across eleven modes at 0/1/5/15 rows measured broad/5 at 2,173.5 → 2,026.5 ns. Repeat alternating, identical, mixed, rotate and unrelated at 120,000x for 0/1 rows. All ten median differences were within 2%. LegacyProductionDumpFreshLocal100 at 10,000x was 31,925.5 → 31,690.5 ns. LocalExcludeReuse/HotWithInterlopers/Local at 600ms was 3,465 → 3,450 ns. Eq/HighCardinality/Miss initially measured 30.39 → 33.07 ns. Thirty independent alternating 300ms pairs gave 31.04 → 31.145 ns, zero allocations, paired mean difference +0.48 ns (approximate 95% t interval −0.25 to +1.22 ns). Three-second CPU profiles showed map lookup and pool work. No reproducible regression established. These samples cannot exclude smaller effects.

Full tests including the dump, race, vet, diff check and 90/90 changed executable lines passed. Use golangci-lint v2.14.0 for Go 1.27.3 export data. The pinned v2.12.2 could not decode it. No public API or lossy precision policy changed.

## Rebuild allocation optimization (accepted)

Start at 736f5693. Target 215–225 MB or less per clean 10M rebuild and at most 2 MB more retained Builder memory. The [checkpoint and method](performance-history.md#rebuild-allocation-checkpoints-2026-12-15) cover all five cumulative candidates. Each row is one fresh process with a live old index. Decimal MB, sampled peak above the fixture. GC timing affects peaks.

| Revision | Change | Allocated MB | Allocations | Retained index MB | Peak MB |
| --- | --- | ---: | ---: | ---: | ---: |
| 736f5693 | Baseline | 246.396 | 2,220,034 | 205.785 | 457.856 |
| 95d0d6c9 | Per-field history | 246.397 | 2,220,034 | 205.784 | 455.478 |
| 7abf4962 | Overflow bins | 243.140 | 1,981,581 | 205.737 | 454.638 |
| 0defbea3 | Early sharing | 226.085 | 1,166,454 | 205.201 | 435.806 |
| 341a6381 | External IDs | 221.564 | 1,165,955 | 205.201 | 433.668 |
| cb7d27ea | Wildcard ranges | 219.872 | 1,165,190 | 205.201 | 434.221 |
| 18e8dcd0 | Headroom and packed history | 219.871 | 1,165,190 | 205.201 | 434.220 |
| e69db7da | Compact scratch and iterator progress | 219.868 | 1,165,189 | 205.201 | 430.882 |

1. Keep two successful equality counts in the original 64-bit slot. At 65,536 keys or more, reserve the last positive delta plus 1%, bounded to 5–25%. A single observation, stable counts or a reversal use 5%. An unexpected reversal can leave unused capacity. On 9 → 10 → 11 dump copies the history step alone reduced 39.205 to 28.810 MB.
2. Keep the 32-entry bins. When a large field is expected and a bin overflows, allocate space for up to 2,048 extra pointers per affected size. No pool crosses a Build boundary.
3. At each 8,192 new keys, inspect one disjoint window two windows behind insertion. Four exact repeats in the first 128 admit a 4,096-slot table. Compare full sorted IDs, recycle only the redundant buffer and mark both postings shared. A late distinct ID copies or promotes, a duplicate leaves ownership intact. The lag predicts reuse without retaining per-key history. Final interning stays enabled. Sampled allocation in buffer acquisition fell from 4.26 to 2.86 MiB versus the preceding step.
4. For ID capacity hints from 65,536 through 2²⁹, hash to a temporary power-of-two ordinal table. Check actual keys in the output vector. After 16 probes, use the normal map. Slots never move or disappear, so a key in overflow cannot be hidden by a later insertion. The 150,006-ID stream uses 262,144 slots.
5. Roaring v2.26.0 exposes no per-container reserve. For previously empty equality fields after at least 1,024 IDs, track the observed contiguous wildcard prefix. Emit AddRange at completion or replay ordinary Add once on divergence. Streaming memory policies disable deferral. Sampled array-container growth fell from 1.20 to 0.34 MiB on the ten-copy probe. No guessed ID enters the bitmap.

### Stable headroom correction

After two identical builds, 95d0d6c9 tried 2% spare. On ten identical copies this saved 0.245 MB. For a single integer Include field, build keys and IDs 0–99,999 twice, copy the builder before each timed rebuild and insert 0–102,999. Run 25x in baseline, history, final, final, history, baseline order. Allocated MB/op were 8.942, 12.931 and 7.626 respectively. CPU and allocation profiles at 50x showed flat allocation at equalityIndex.addWithBuffers of 164.63, 363.36 and 164.76 MiB. Crossing the reserved slice length copied the descriptor vector. Restoring 5% headroom eliminated the extra growth. The ID table accounts for additional savings in the combined version.

### Cold build and search controls

Four alternating pairs against 736f5693 exposed about 40 extra bytes per small Build at 18e8dcd0. Profile BuildEqualityCardinality/IDsPerValue/8 at 10x with CPU and memory profiling, MemProfileRate=1. Across 11 calls including calibration, node allocation rose from 264 to 352 bytes and the iterator closure from 1,056 to 1,232. The equality workspace grew by another 16 bytes per call. Move prefix tracking and overflow into the optional slab, store typed pointers for all capacities, retain direct map access for small inputs and group entry count and error in one closure capture. At e69db7da the node and closure measurements returned to baseline, and slab allocation dropped from 44 to 16.5 KiB. Profiles include instrumentation and cannot establish latency.

For the external ID step, profile both 0defbea3 and 341a6381 with the 10M clean-rebuild probe, CPU and alloc_space at MemProfileRate=65,536. Profiles include the initial Build. Sampling attributed 0.40 s cumulative to resolveID in the candidate. The unprofiled rebuild-only difference was 4.52 MB. This step does not apply to the ten-copy stream, which has too few IDs.

Use the full test binary with -test.run=^$ and -test.benchmem. Four alternating pairs covered 112 cases including the [original dump probes](performance-history.md#rebuild-allocation-checkpoints-2026-12-15), ProductionBatch at 2,000x, both LegacyProductionDump diagnostics at 500x, and Eq, LocalEqualityReuse, AllSkewedEquality, BuildEqualityCardinality, ProductionShape{,Lossy,EqualityOnly}Search, LocalExcludeReuse, AllWithExclusions and LocalAllCardinalityReuse at 200ms. Across 1–100 IDs per value, Build times differed by less than 1%. At eight IDs, 1,262,780 → 1,260,221 B/op with 12,444 allocs/op on both.

Repeat six interleaved pairs. Repeated mixed, medium and intersectzero at 5/15 rows (30,000x) moved by −2.76% to −1.43%. LocalExcludeReuse/HotWithInterlopers/Local at 600ms moved from 3,467.5 to 3,448 ns. Fresh mixed, zero, storezero, slotzero and intersectzero at 10,000x reported 0 B and 0 allocs/op across both revisions, with mixed/100 at 13,305 → 13,236 ns. Repeat all 13 Repeated modes at 0/1 rows (120,000x). No one-row median slowed by more than 2%. Empty calls varied by label, including rotate +3.01% and identical −6.35%. All return before reading any index data. Averaging the 13 identical empty paths per process gave 61.51 → 61.25 ns, paired mean change −0.25 ns (approximate 95% t interval −0.87 to +0.36). No reproducible Search regression established. Small effects remain possible.

Full tests with the private dump, race, vet, golangci-lint v2.14.0, diff check and 154/155 changed executable lines passed. The uncovered line reports the external ID limit. No public API or Lossy precision policy changed.
