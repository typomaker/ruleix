# Batch search

[Direct and cell plans](geo-cover.md) keep the point mask on the stack and preserve per-ID checks. [Independent Exact levels](independent-levels.md) contribute to the same per-point ID set before residual filtering. [Shared geographic search](shared-geo-search.md) reuses one point across the request or groups mixed points in 512-row windows. [Shared radius postings](geo-postings.md) describe exact partitions.

[Adaptive equality intersections](all-intersections.md) apply to candidate masks and whole bitmap operations.

## Contract and status

`Index.Search(conditions []T, found [][]ID) bool` appends each condition's
matches to `found[i]`, preserving first-insertion ID order and existing results.
Outer lengths must agree; a mismatch panics before any result changes. Empty
batches [return false before executor setup](release-0.11.0.md#empty-requests-and-release-check). The result is true iff this call appends any match;
existing destination contents do not count and all conditions are processed.
Inner destinations must have independent backing storage
and must not overlap input storage. Getters and comparators must be stable;
callers must not concurrently mutate inputs or destinations.

The Index remains concurrently shareable with independent destinations. This is
now the only public search API; public Local and SearchBatch have been removed.
See [API migration](batch-api-migration.md) for replacements and verification.
Test-only strategy and legacy-kernel bridges are absent from ordinary builds.
Historical measurements below were collected before the API rename at acaa3db:
the reference was one public Local per request with a loop of Local.Search.

A [fresh direct v0.8.2 Local comparison](production-v082-batch-comparison.md)
measures the current API with the same full index, including five explicit
miss cohorts, independent scalar correctness checks and ordered query digests.

## Selected execution

The planner reuses the execution descriptors and physical representations
already prepared by Build. Eligible geographic roots can retain an immutable
[posting projection](prepared-groups.md) in the index. A rule's
own optional getter values and comparator semantics define its query keys.

1. Validate outer lengths. The call owns a stack-allocated private context using
   the established pool acquisition, observation and release protocol.
   Calls with fewer than five conditions use it directly. For 5–15 conditions a proved short anchor takes priority. Compiled ranges and geography may also use a measured multiword posting. The owned context and destination pointers
   are valid, so this path invokes the same internal search core without
   repeating per-condition open-context and nil-pointer checks.
2. Require Build's existing native-mask capability for the All root. This
   covers two to eight equality, compiled Between and geographic operands;
   other shapes retain Local execution before batch analysis. Choose a selective
   exact equality operand without wildcard rows. A missing key is a complete empty-result proof. A leading
   posting outside the admitted range keeps Local execution.
3. Resolve anchor postings over at most 128 offers at a time. Repeated exact
   values reuse one lookup. Group actual offers by immutable posting identity;
   missing postings drop only their associated offers. Each subgroup preserves
   its original destination index. Check every later subgroup against its own capacity.
4. For single-word groups, before decoding more than 16 candidates for a subgroup of at most four
   offers, test whether every offer has an exact global empty proof. This
   avoids wide mask preparation for very short out-of-range calls. Otherwise
   maintain a uint64 candidate mask for each offer. Start with the [adaptive group order](all-batch-order.md)
   when admitted and stop once every mask in a subgroup is empty.
5. Equality uses immutable concrete-posting identity plus its wildcard mask.
   Compiled Between uses exact boundary-position pairs from the Build dictionary,
   including presence and wildcard semantics. Equal physical result keys reuse
   one mask. This computes shared subgroup intersections without constructing
   speculative combinations or caching every unique query value.
6. Unsupported roots, ordinary ordered/uncompiled-Between matchers, absent safe
   anchors and sampled observed contexts retain Local execution. The generic
   experiment controls can still exercise direct matchers independently.
   Apply exclusions per surviving ID and append each offer's ordered results.

The 64-candidate bound is the capacity of one mask word. The 128-offer chunk bounds
analysis storage and contains the supplied 100-offer request; larger calls are
processed in chunks without changing result association. These are capacity
limits, not inferred customer semantics. Chunking does not release the owned
Local, so a call still has at most one Local context.

## Multiword groups

For an exact anchor of 65–2,048 IDs, require a compiled Between or
WithinRadiusBy operand. Equality-only intersections keep the bitmap path.
A short request without a proven short anchor must also pass the multiword
test on its first posting. An oversized leading posting takes the whole
chunk to Local. A later oversized posting sends only its group to Local.

The 2,048 limit bounds per-group ID storage to 32 words per mask and 8 KiB for
decoded IDs. This is the upper end of the measured range.

* **Direct** streams an isolated two-child compiled Between group from its bitmap.
* **Chunked Typed** runs a block of at most 64 IDs through all remaining
  predicates. Empty blocks skip the rest of the chain.
* **Wide Typed** runs one predicate across all live words, stopping on
  extinction. Use it with at least two rows and two residual predicates.
  Reuse the leading mask if its prepared key repeats, including when a
  point changes. A single residual predicate has no reusable prefix apart
  from the complete result, which both kernels already reuse.

The existing pool owns posting groups. Stack scratch belongs to one group,
independent of row count. No pointers to a query or index survive the call.
Reuse prepared IDs or decode once in increasing internal ID order. Keep the last
partial word masked. Resolve each remaining posting, compiled boundary
pair and unit vector once per row. Equality leads the fallback order. Missing values
retain the individual wildcard semantics of each operand. A disjoint
bitmap pair above the direct geographic threshold can skip all words if
the secondary equality has no wildcards. Equal prepared keys within a group
allow copying just the appended suffix to an independent destination.
Exclusions disable this route at Build. No public selector is added.

## Alternatives and diagnosis

All alternatives remain internal experiment controls and are selectable only
through test methods. They are not supported public policy flags.

| Control | Analysis and execution |
| --- | --- |
| Local | One Local and independent public Local.Search calls |
| Common | Share common operands; evaluate varying operands per offer |
| Full | Classify every operand before any candidate pruning |
| Staged | Classify and cache only the currently surviving offers per operand |
| Lazy | Offer-first execution with a last semantic key/result per operand |
| Subgroups | Staged execution inside actual anchor-posting subgroups |
| Candidates | Candidate-first direct checks broadcast to semantic offer classes |
| Typed / Auto | Staged subgroups using posting and compiled-boundary identities |

Initial full/lazy analysis allocated a fixed plan for every operand. Allocation
profiles identified that plan slab and boxed Between keys; CPU profiles showed
repeated key comparisons and getter/comparator work. Mitigations recycle and
clear Full plans, bound Lazy to a last-key entry, order Candidates cheap-first,
and avoid redundant Common mask evaluations. Full analysis still resolves
values for offers that earlier operands would reject. Typed execution avoids
boxed query keys and compares exact physical result identities instead.

The first Typed version passed local arrays through an interface, allocating
rows, masks and candidate storage once per subgroup. The allocation profile
attributed the dominant unrelated-batch allocation to searchBatchChunk. Recycling
representation-only scratch removed that per-subgroup allocation. All posting
references are cleared before recycling; no input values or originating Index
are retained by the scratch pool. Concurrent calls borrow separate scratch.

The stack-owned handle avoids allocating a public context handle. Historical
comparisons below used the former public Local lifecycle as a control.
Cold pool/state acquisition and caller output growth can still allocate.

Short controls exposed anchor-selection overhead: a two-offer missing key
and a four-offer wide fallback could cost more than the Local loop. The original
conservative dispatch floor was 16 offers, where the measured native shapes
amortized preparation. The later [planning study](batch-planner.md) adds a Build-proved short source; value-reuse candidates remain experimental. This leaves some possible wins for three/four positive
offers unused. Short subgroups inside a larger batch still use native masks
and exact empty proofs. The floor is a workload-derived policy, not a universal
optimality claim.

The synthetic 32-candidate case exposed a separate capability cliff: that
Build used ordinary Between matchers, so the first dispatcher repeated ordered
index walks per ID while Local materialized/cached unique ranges. Focused CPU
profiles attributed 87.6% of sampled batch execution to ordered matchesID.
The dispatcher now requires Build's existing native-mask capability before
selecting the batch engine. This preserves Local execution for the ordinary
representation while retaining the compiled 64-candidate specialization.

Forward/reverse screens use two samples per strategy; values are median means in µs.

| Strategy | Mixed | Rotated | Unrelated | Mixed B/op | Mixed allocations |
| --- | ---: | ---: | ---: | ---: | ---: |
| Local | 31.640 | 35.614 | 173.824 | 809 | 11 |
| Common | 42.280 | 58.761 | 175.742 | 1375 | 35 |
| Full | 103.961 | 118.448 | 179.798 | 2528 | 53 |
| Staged | 27.353 | 42.618 | 176.907 | 1375 | 35 |
| Lazy | 28.700 | 46.998 | 176.541 | 1717 | 42 |
| Subgroups | 26.934 | 42.605 | 80.147 | 1375 | 35 |
| Candidates | 33.725 | 53.367 | 120.420 | 1375 | 35 |
| Typed | 12.486 | 14.284 | 60.924 | 3 | 0 |

The final experiment bridge uses a switch, not a freshly constructed strategy map; strategy-selection allocations are absent from these comparisons. Typed and Auto execute the same policy.

## Comparable production measurements

The baseline release is v0.9.0, d47c5a0ce9ec9ad22e26cc1962b506bdf9029eb0.
The candidate adds four batch source files to that production tree;
existing production source and dependencies are unchanged. Exact file hashes,
shared fixtures and raw logs are archived in
[the experiment bundle](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/search-batch/README.md).

Environment: Apple M1 Max, darwin/arm64, macOS 26.6.2, Go 1.27.3,
GOMAXPROCS=1. The supplied schema and 96,630 dump rows are unchanged; dump SHA-256
is `ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
The main generator supplies 64 customer requests. Tiny/medium/broad cohorts
contain 16/28/13 customers and mean 1–3/5–8/9–16 initial candidates respectively.
A primary request contains 100 offers; the source generator changes 1–3
store/slot properties between adjacent offers while customer properties stay
fixed. Rotated offers deliberately disturb adjacency. Partial and unrelated
controls deliberately mix four or many customers and are separate stress cases.

Each strategy receives the same independent per-offer output buffers, reused
and length-reset between requests. The entire call is timed, including analysis,
Local lifecycle, exclusions and appends. Go ns/op also includes the common
output-length reset, clock and sample bookkeeping; percentile samples surround
the complete search helper. Thus these values should not be
compared directly with older studies that reused one temporary output buffer
across all offers. Index.Search is not a production timing baseline here.

Final primary runs interleave Local/Auto/Auto/Local/Local/Auto, 40,000 requests per
cohort per run. Tables use medians of each run's metrics; percentiles are not
pooled. Short controls use the same order at 20,000 operations. Alternative
screens run forward and reverse strategy orders at 3,000 operations; their
small-sample tails are not acceptance evidence. Compatibility controls compare
released Local with candidate Local in old/new/new/old order at 20,000 requests.

All times are µs per complete 100-offer request. Byte/allocation values are per request.

| Case | Mean Local → Batch | p99 Local → Batch | p99.9 Local → Batch | B/op Local → Batch | Allocations Local → Batch |
| --- | ---: | ---: | ---: | ---: | ---: |
| Mixed | 31.841 → 12.385 | 56.125 → 22.959 | 69.792 → 29.709 | 807 → 0 | 11 → 0 |
| Missing customer | 6.158 → 1.493 | 6.667 → 1.541 | 13.625 → 1.708 | 24 → 0 | 1 → 0 |
| Missing store | 6.028 → 1.553 | 6.542 → 1.625 | 14.084 → 2.041 | 24 → 0 | 1 → 0 |
| Missing slot type | 4.696 → 1.422 | 5.083 → 1.459 | 11.792 → 1.625 | 24 → 0 | 1 → 0 |
| Existing keys, empty intersection | 19.174 → 4.268 | 43.500 → 4.667 | 59.792 → 13.583 | 786 → 0 | 10 → 0 |
| Alternating missing/present customer | 23.414 → 10.768 | 35.500 → 19.209 | 55.833 → 25.375 | 794 → 0 | 10 → 0 |
| 1–3 customer candidates | 19.090 → 7.163 | 24.917 → 9.250 | 46.000 → 20.917 | 760 → 0 | 9 → 0 |
| 5–8 customer candidates | 32.141 → 13.374 | 46.333 → 16.958 | 65.666 → 28.500 | 776 → 0 | 10 → 0 |
| 9–16 customer candidates | 46.263 → 15.898 | 59.041 → 22.541 | 81.417 → 34.125 | 957 → 0 | 17 → 0 |
| Rotated offers | 36.165 → 14.164 | 57.125 → 25.375 | 79.625 → 34.000 | 807 → 0 | 11 → 0 |
| Identical offers | 39.719 → 16.993 | 60.750 → 20.709 | 77.667 → 35.792 | 807 → 0 | 11 → 0 |
| Unrelated offers | 174.262 → 60.939 | 249.916 → 76.959 | 345.375 → 103.042 | 17125 → 0 | 302 → 0 |
| Four-customer partial groups | 114.505 → 25.513 | 161.166 → 36.625 | 189.708 → 57.708 | 1171 → 0 | 30 → 0 |

Short mean times are µs per whole call; all short results remain in the archived summaries. Instrumentation contributes a shared clock/sampling floor, especially for empty calls.

| Case | Offers | Mean Local → Batch | Allocations Local → Batch |
| --- | ---: | ---: | ---: |
| Mixed | 0 | 0.229 → 0.059 | 1 → 0 |
| Mixed | 1 | 2.124 → 2.120 | 11 → 10 |
| Mixed | 2 | 2.726 → 2.740 | 11 → 10 |
| Mixed | 3 | 3.512 → 3.486 | 11 → 10 |
| Mixed | 4 | 3.892 → 3.859 | 11 → 10 |
| Mixed | 16 | 7.748 → 4.154 | 11 → 0 |
| Missing customer | 0 | 0.229 → 0.059 | 1 → 0 |
| Missing customer | 1 | 0.301 → 0.294 | 1 → 0 |
| Missing customer | 2 | 0.362 → 0.355 | 1 → 0 |
| Missing customer | 3 | 0.426 → 0.410 | 1 → 0 |
| Missing customer | 4 | 0.492 → 0.473 | 1 → 0 |
| Missing customer | 16 | 1.214 → 0.506 | 1 → 0 |
| Unrelated offers | 0 | 0.228 → 0.058 | 1 → 0 |
| Unrelated offers | 1 | 2.113 → 2.097 | 11 → 10 |
| Unrelated offers | 2 | 3.876 → 3.826 | 14 → 13 |
| Unrelated offers | 3 | 6.102 → 5.975 | 19 → 18 |
| Unrelated offers | 4 | 8.118 → 8.218 | 25 → 24 |
| Unrelated offers | 16 | 32.794 → 10.938 | 85 → 0 |

The unchanged public Local implementation is separately checked against the release:

| Case | Release Local mean µs | Candidate Local mean µs |
| --- | ---: | ---: |
| Mixed | 31.777 | 31.649 |
| Missing customer | 6.194 | 6.236 |
| Unrelated offers | 175.365 | 174.351 |

Release/candidate Local allocation metrics agree. These two-sample controls check compatibility, not a new release tail claim.

## Synthetic capability controls

Interleaved Local/Auto/Auto/Local shape screens use 2,000 operations per
candidate-count/offer-count case and verify results before timing. The final
32-candidate ordinary-Between fallback takes 34.810 → 34.758 µs for 100 offers,
replacing the original 359.042 µs repeated-ID path (Local 42.465 µs under
profiling). Compiled 64-candidate execution takes 42.276 → 31.389 µs.
Four empty offers with 64 candidates use the short path: 0.626 → 0.603 µs;
the formerly exposed wide fallback at 4096 candidates takes 0.610 → 0.600 µs.

Two short fallback outliers in the initial two-sample screen did not reproduce
in focused Local/Auto/Auto/Local/Local/Auto confirmation at 40,000 operations:
32-candidate four/sixteen-offer medians were 5.654/20.988 → 5.613/20.782 µs.
The [raw confirmation](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/search-batch/fallback-verify-1-Local.txt)
and remaining runs are archived. These controls separate a verified capability
cliff from short-run drift; they are not a claim of universal optimality.

## Work and memory

One representative mixed request exposes executor work, outside the latency acceptance loop:

| Strategy | Boxed keys | Semantic-key validations | Mask evaluations | Direct ID checks | Declared scratch B |
| --- | ---: | ---: | ---: | ---: | ---: |
| Common | 25 | 250 | 107 | 0 | 7688 |
| Full | 52 | 1957 | 52 | 0 | 37312 |
| Staged | 25 | 250 | 25 | 0 | 7688 |
| Lazy | 25 | 111 | 25 | 0 | 3712 |
| Subgroups | 25 | 250 | 25 | 0 | 7688 |
| Candidates | 25 | 250 | 0 | 25 | 4232 |
| Typed | 0 | 0 | 25 | 0 | 5504 |

Key counters count calls to generic semantic-key providers, not every machine comparison; Typed still compares posting pointers and integer boundary keys. Direct-check counters exclude Local fallback work and global cardinality proofs. Scratch totals describe fixed capacities, excluding the owned handle, slice headers, input/output storage and full Go stack frames. The one-operation work log is cold and is not an allocation/latency acceptance measurement.

The selected shared scratch is 3,456 bytes per borrowed object on this host,
plus bounded operand-local arrays. The work metric reports declared scratch
capacity, not a measured full Go stack or whole-process RSS. Scratch is borrowed
from a GC-discardable pool across index types and cleared before reuse. A cold
pool may allocate one object per simultaneously active chunk; the reported
zero steady allocations exclude neither cold acquisition nor initial output
growth, but amortize them over the fixed run length. They are not a guarantee
of zero allocation on a cold call. The fallback still uses
one Local for its entire call. Input slices and required output storage are
caller-owned and identical across the paired benchmark strategies.

On this workload, final warmed Auto runs report 0 B/op and 0 allocations/op in every 100-offer cohort, including unrelated requests. The same Local output-buffer baseline reports 807 B/11 allocations for mixed and 17,125 B/302 allocations for unrelated. Allocation profiles confirm that per-group escaping arrays and per-call Local handle allocation are gone; pool/bitmap state can still allocate on cold acquisition. Caller output growth is included and amortized, not forbidden.

## Verification and limits

Correctness compares ordered per-offer results against Local for every retained
strategy, append prefixes, length mismatches, empty batches, 129/300-offer calls,
0/1/64 and wide candidate sets, duplicate external IDs, wildcard and absent
values, non-comparable comparator values, Lossy, exclusions, nested schemas,
opaque/no-query-key test rules, many operands, observed contexts and concurrent
calls. The new batch oracles use Local.Search; existing project tests continue to
cover the legacy APIs independently.

Both release and candidate produce the same Local/Auto digest over 697 requests,
69,700 offers and 11,470 returned matches:
`d3b9ad65d45b8d15577575f445011a672c480c21cf7431a67fb884be3d17c7f6`.
The separate differential fixture also exercises all retained strategies.

`go test ./...` with the full dump and `go test -race ./...` passed. Final focused batch race tests, including concurrent calls, native wildcards and per-offer exclusions, passed after the additional fixtures and dispatch-floor change. golangci-lint v2.12.2 reports zero issues with Go 1.26.0 (its importer cannot decode Go 1.27 export data). New production coverage is 369/374 statements (98.7%); all production changes are new files, so this is diff coverage. The focused [coverage blocks](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/search-batch/coverage-new.txt) exclude unmodified source. Python runners pass Ruff and `git diff --check` passes. All changed files stay within 500 lines.

Results describe this dump-derived workload on a development laptop. Wide
anchors and schemas without a safe exact equality anchor deliberately retain
Local execution. The adaptive planner uses proven representation capabilities,
not a universally optimal cost model. The complete API migration remains a
separate decision after production-like validation of this experimental method.

The [current dispatch audit](batch-dispatch-audit.md) distinguishes hard guards
from cost heuristics and test-only strategies, with inline source rationale,
17 paired ablations and explicit suitable/unsuitable workloads. It identifies
unique-key reuse, small-native, empty-exclusion and conservative eligibility
counterexamples without changing production dispatch or overriding this study's
ordinary-Between regression evidence.
## Multiword measurements

Apple M1 Max, macOS 26.6.2 arm64, Go 1.27.3, GOMAXPROCS=1, GOGC=100.
Baseline ccae5495. Use SHA-256 of
`git diff ccae5495 -- '*.go' ':!*test.go'` for production source identity.
The initial sweep used unchanged public dispatch with forced kernels
(batch_wide.go SHA-256
`566507328261c3f71626445c281caf29feb9fffb8c99ad9ee1639213047fa4a4`).
The adaptive holdout used production diff
`5d21fd00a537c4f243928f2ad131c28c30052c376177654cc1e0cf52a8c1ca2e`.
The final pass also preserves narrow trailing chunks of long requests and
streams a singleton compiled interval directly from its bitmap. Measured
production diff SHA-256
`82435e2c743dff56c86baf51bdcdc21a6e4d11bfc4ead92b64fc3be89d0cc01a`.
The final lint cleanup flattened the singleton guard and applied De Morgan’s
law to two conditions. Its production diff SHA-256 is
`7da7af42845e14bce53ad6254ea40525f4c65b1da6b7b2255b7926e397c52c66`.

Run `go test -run '^$' -bench '^BenchmarkWideMatrix$' -benchtime=1x -v .`
with the environment above, first with seed 11, then with
`RULEIX_WIDE_HOLDOUT=1` for seed 7919. Each sweep has 28,740 cells.
Use `RULEIX_WIDE_SHAPE=B` to repeat just the interval cases. Each CELL line
lists shape, K, width, group size, survival, pattern, five times in ns/call
and five first-round process byte deltas per call. Columns are Direct,
Current, Chunked, Wide and Adaptive. Verify ordered results and counts
before timing. Use the median of three rotated rounds with reused outputs.
Short samples are for screening. GC can evict pooled contexts between
modes. Use focused benchmem and warmed allocation tests for allocation claims.

The anchor is Include. E adds Include, B adds a compiled Between, G adds
WithinRadiusBy. EG and BG combine them in that order. Shuffle internal IDs.
Reserve two padding groups to keep E broader than the anchor. Cap group
count at min(128, floor(16384/K) − 2) for the compact interval dictionary.
Skip cells requiring more distinct groups. Use each feasible combination of
K = 1/8/16/32/63/64/65/96/128/192/256/384/512/1024/2048,
width = 1/5/15/16/50/100/128, group = 1/2/4/8/16/32/64/100 and
0/10/50/100% survivors rounded to whole IDs. Patterns 0/1/2 are varying,
repeated and mixed inputs. Different raw bounds can resolve to the same
boundary key. The initial E control has a fixed tag. Holdout E rotates
membership by tag. EG varies points with a stable equality prefix.

Direct scans the known gate row by row with prepared predicates, valid
points and no wildcards. Current uses public Search in the initial run.
For the holdout it uses the unchanged narrow route or the prior Local
fallback with the initial anchor lookup at width ≥16. Each cell has
uniform K. Forced kernels include grouping even below normal admission.
The initial sweep used a linear grouping loop, then the holdout matched
the production grouping helper. Compare modes **within** a sweep.

### Selection and profiles

At K > 64 and W ≥ 5 the initial 3,120 cells per shape gave median
Chunked/Current and Wide/Current time ratios of 1.79/1.75 for E, 0.14/0.14
for B, 0.49/0.49 for G, 0.59/0.25 for EG and 0.01/0.01 for BG.
The large BG ratio reflects expensive bitmap materialization on this dense
synthetic dataset. It is not a forecast for sparse real-world circles.
For K ≤ 512 in this range, holdout EG had Wide/Chunked 0.99 for singletons
and 0.59 for larger groups. BG gave 0.99 and 0.73. G and B were within
2% with just one residual predicate. Reuse requires a second row and a
suffix. Extra per-word population thresholds were unnecessary.

For focused profiles run the indicated subbenchmarks separately with
`-run '^$' -benchmem -cpuprofile cpu.out -memprofile mem.out` in task
scratch. Inspect CPU and alloc_space with `go tool pprof -top`.
All timings below include the search context and output reset.

* **Keep bitmap intersection for E.** BenchmarkWideFocus/E/K65/G1,
  W=100, 10% survival, 1s per mode. Current took 176.56 µs (52,890 B,
  712 allocations, including result storage and Roaring clones). Forced
  Wide took 289.25 µs (0 allocations), with 64% flat CPU in Roaring binary
  search. Reusing the previous appended suffix and improving grouping
  gave 172.70/280.50 µs and left 61% in binary search. A sorted merge
  trial decoded the secondary posting into a second 2,048-ID buffer
  when it fit, then advanced both cursors. This replaced binary search
  with repeated secondary decoding, taking 368.82 µs versus 168.71 µs
  for Current. The merge accounted for 79% cumulative CPU, including
  31% flat in the ID copy callback. The trial added no hot allocation
  but loses on a broad secondary posting per singleton. Trial batch_wide.go
  SHA-256 `4dbb8d56f4655fd6e7c1827c146cc9355a936bc83ba48af5c6ff74fbffd443aa`.
* **Stream isolated intervals.** BenchmarkWideSingleton/K96, W=16, all
  distinct gates, repeated bounds, zero matches. Two interleaved pairs
  at 120ms gave 10.63 µs for Current, 11.49 µs for Chunked and 8.27 µs
  after streaming. Current allocated 5,128 B and 41 objects, both new
  paths zero. Separate 700ms profiles showed 13% in ID copying and 27%
  in the mask filter before streaming. Both disappeared from the new
  profile. The retained operation was the dictionary check (41%).
* **Skip disjoint postings before decoding.** Holdout EG at K=2,048,
  W=5, G=1 and zero survival initially took 96.92 µs for varying points
  versus 86.46 µs in Current. Deferring ID expansion until after the
  bitmap intersection proof gave 80.08 versus 83.50 µs on repeat.
  The intermediate streaming and deferred-decode diff SHA-256 was
  `2aea01dbc06f338560b1cf3f1c4754d8b2cc7982f49bc7cd1efe46169c36b917`.
* **Dense interval words.** At 50% survival in BenchmarkWideControls/B/K512/W100,
  G=4, repeated raw bounds, Current took 140.81 µs, versus 167.98 µs
  for per-bit checks and 67.59 µs for dense prefix checks. These are
  two interleaved pairs at 300ms. Current allocated 94,900 B and 193
  objects versus 0 B and 0 objects for the final path. At 800ms, CPU
  profiles showed matchesBounds plus filterBounds at 63% flat before
  and filterBounds at 27% after. For a contiguous low mask without
  wildcards, test three unsigned differences per packed pair. Ordinals
  and limits fit in nine bits, so underflow sets bit 31. Sparse words
  and wildcards retain individual checks. Tests exhaust every query
  boundary combination against representative endpoint pairs.

### Holdout and public controls

Median of per-cell ratios to Current, 3,120 cells per row with K > 64
and W ≥ 5. The table uses the independent sweep with the focused B and
EG repeats after their respective fixes. BG predates the dense interval
change, so that row measures the earlier sparse-bit loop. Current is always 1.00.
Ratios below one mean faster execution.

| After Include | Direct | Chunked | Wide | Adaptive |
| --- | ---: | ---: | ---: | ---: |
| Include | 4.30 | 2.39 | 2.33 | 1.01 |
| Between | 0.33 | 0.086 | 0.085 | 0.088 |
| Geo | 0.65 | 0.48 | 0.48 | 0.48 |
| Include + Geo | 0.72 | 0.57 | 0.23 | 0.23 |
| Between + Geo | 0.019 | 0.011 | 0.009 | 0.009 |

The E row reuses the same Local algorithm as Current. The test control
bypasses some public dispatch. For each of the other four shapes the
warmed public path had zero allocations in TestWidePublicAllocations
at K=65/256/512/1024/2048, W=100, G=32. The matrix recorded 0 B/call
for Adaptive throughout those four rows. Both mask kernels use existing
pooled grouping storage plus stack arrays. They add no per-index cache.

Cross-check separate binaries built from ccae5495 and final, ABBA twice,
median ns/call. Run BenchmarkCost in docs/experiments/geo/cost_test.go with
`-bench '^BenchmarkCost$/^(GateGeo|GateEqGeo|GateEqGTEGeo|GateEq)$/^K(1|8|16|32|64|65|256)$/^W(1|100)$' -benchtime=100ms -benchmem -run '^$'`.
The following W=100 rows had 0 B/op and 0 allocs/op on both versions.

| Shape | K | Current | Adaptive |
| --- | ---: | ---: | ---: |
| GateGeo | 65 | 151,306 | 101,205 |
| GateGeo | 256 | 462,170 | 239,889 |
| GateEqGeo | 65 | 384,459 | 289,198 |
| GateEqGeo | 256 | 985,274 | 551,409 |

GateEqGTEGeo/K65/W100 includes CompareBy and stays on Local, 13.19 →
13.32 ms with 3,255 allocations on both. With RULEIX_PRODUCTION_DUMP
pointing to the private 96,630-row fixture, use
`-bench '^BenchmarkProductionBatch$/^Fresh$/^(mixed|tiny|broad|zero)$/^100$' -benchtime=10000x -benchmem -run '^$'`.
Mixed measured 13,740 → 13,641 ns, tiny 9,074 → 8,994 ns, broad
17,087 → 17,165 ns and zero 1,393 → 1,376 ns. All reported 0 allocs/op
and 0–1 B/op. These small differences do not establish an overall gain.
For the first ABBA also run BenchmarkProductionDump(Build|Retained)Probe
at 12x. Build measured 120.40 → 114.81 ms, 2,744,254 → 2,742,412 B/op
and 25,447 allocations on both. Retained bytes/index were 1,858,749 →
1,857,838. Build and index layout did not change.

Two 300ms interleaved pairs of BenchmarkWideControls also checked G/K192
at W=5 and W=15. The final adaptive medians were 12.64 and about 20 µs,
versus 23.82 and 61.54 µs for Current. For disjoint EG/K2048/W5 the
same control was noisy (53.74 → 59.21 µs despite the earlier improvement).
Three further interleaved 400ms runs gave 56.36 → 55.19 µs, 20,946 →
0 B/op and 14 → 0 allocs/op. At 1s the Roaring intersection proof
accounted for 95% cumulative CPU. Swapping the two immutable operands
took 53.85 µs versus 54.08 µs for its control, with 92% still in the same
proof. The short disjoint case has no established latency advantage.

For the 14 public controls with an initial slowdown above 5%, repeat each
affected shape and width at 300ms, ABBA twice. The largest remaining
differences were GateGeo/K64/W100 and GateEqGeo/K16/W100. Four more
interleaved pairs at 2,500x gave 162.10 → 170.78 and 119.67 → 121.83 µs.
For GateGeo/K64/W100 alone, six final interleaved pairs at 10,000x
(ABBA BAAB ABBA) gave 148.65 → 152.89 µs, 0 B/op and 0 allocs/op.
Each binary won three pairs. Times spanned 95.64–161.95 and
102.26–165.32 µs. Separate 20,000x profiles measured 99.26 → 128.23 µs
with 92% of CPU in searchBatchGroup on both sides. The largest change
was in unchanged geoTree.matches. Neither profile reached multiword
processing. The runs do not establish parity or a consistent slowdown
at 64. Recheck that boundary on a dedicated host before treating small
differences as reliable.
