# Between work reduction

## Scope and contracts

This audit follows [ordered All capture](all-ordered-capture.md). Three
candidates are evaluated independently: reuse ordinary query bounds, prepare
bounded candidate validation lazily, and compare tiny Typed candidate groups
against their own endpoints. Each completed candidate has its own commit.
Filter order and cache admission policy remain unchanged.

Stored intervals cover query intervals. Missing stored bounds are wildcards;
missing query bounds match only wildcards on that side. Duplicate stored IDs
combine each side independently. Inspector observations and exclusions must
retain their public behavior. Query state must remain local to each search.

The original production dump contains 96,630 rows and 1,447 IDs. Its SHA256 is
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
Raw rows are never archived with experiment evidence.

## Measurement method

Public `Index.Search` is the timed entry point. Production fixtures and the
synthetic scalar oracle are byte-identical between immutable binaries. Each
comparison records source hashes, common harness identity, input identity,
calibrated iteration counts and six interleaved samples. Generation, builds
and independent scalar validation are outside timing. Go workloads run
sequentially under the shared benchmark lock on Apple M1 Max, Go 1.27.3,
GOMAXPROCS=1 and GOGC=100. Iterations are calibrated to the case rather than
running a million requests by default.

Synthetic cases include large query values, ordinary and small dictionaries,
source-only and remaining-operand shapes, repeated/distinct values, missing
bounds, duplicate IDs and batches of 1, 16 and 100. Existing production,
Inspector and exclusion tests provide additional behavioral controls.

## Candidate 1: captured ordinary bounds

The ordinary cache lookup already reads both bounds. Previously a cache miss
read them again for side construction and again for cardinality ranking.
The executor now carries those typed optional values into ranking and emission.
Uncached execution captures once too. Cache hits, admission, reset and overflow
ordering retain their established behavior.

This change does not remove per-ID reads in the remaining-side scan; that is
candidate 2. Typed batches already read each bound once per reached row, so
this candidate does not predict an improvement for production Typed batches.

Parent: `d9aabc82a5d87dde500e40d8723c053511faf425`. The common production
harness is pinned at `104e74c604e855b02b955d379a9b59d09899a3ca`;
`prepared.json` records every actual fixture hash, both complete production
source identities and the lossless candidate patch. The synthetic fixture is
archived verbatim separately from whitespace-normalized text evidence.

Six paired samples: standalone N64 repeated single queries improved from
2,736.5 to 2,687.5 ns/request (1.8%). Production repeated mixed single
queries improved from 2,096 to 2,013.5 ns/request (3.9%). The other synthetic
controls ranged from -1.7% to +1.9%; no statistically resolved slowdown was
observed. Distinct N512 batches of 100 were effectively unchanged (-0.2%).
Fresh production mixed/broad batches measured -2.7%/-0.5%, respectively;
these Typed routes do not execute the modified ordinary kernel, so those
movements are controls, not evidence that captured ordinary bounds accelerate
Typed execution. Allocation counts and bytes were unchanged in every case.

The untimed getter contract checks cold public Search and a pool without Local
state: bitmap execution reads each bound once rather than three/two times,
respectively. Existing cache-hit observation checks still require exactly one
hit and no admission or miss. The per-ID scan is deliberately unchanged here.

Final formatting-only source identity was rebuilt and the full 11-case short
control set repeated (six pairs, 1,000 requests/case), plus 20,000-request
single-query confirmations. Standalone N64 confirmed 2,779 -> 2,719 ns (-2.2%).
The initial production single-query improvement did not reproduce (2,037 ->
2,042 ns, +0.25%); production is therefore treated as neutral. All final
latency slowdowns were statistically unresolved, and allocations stayed equal.
The initial failed lint output is retained; the final source fixes line lengths
and documents the intentional test cross-product.

Candidate 1 verification: original-dump and example tests, vet, lint and targeted
race tests passed. Changed executable-line coverage is 7/7 (100%). Paired CPU
and allocation profiles are retained with the final standalone control.
Evidence: [initial comparison](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/captured/pair/prepared.json),
[final source identity](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/captured-final/pair/prepared.json),
[final samples](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/captured-final/pair/final-controls/run-summary.json),
[single-query confirmation](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/captured-final/pair/final-single/run-summary.json),
and [coverage](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/captured-final/diff-coverage.txt).

## Candidate 2: lazy bounded validation

The standalone small-candidate scan now reuses the captured other side rather
than reading its getter for every ID. It prepares the numeric ordered range
only if a non-wildcard candidate reaches it. Compact stored endpoints are
compared directly against the captured typed value.

Between implements the existing optional bounded All operand capability. Build
records its exact child ordinal using the existing byte of All padding; this
adds no retained query state or per-index field. The established source-only
admission guard still excludes a Between source with no ordered tail. Inspector
wrappers retain their observational lane. No changes are made inside the legacy
inlined bitmap materializer.

For several remaining IDs, an ordinary Between filters the lower side, then
only survivors reach the upper side. Each ordered boundary is prepared once.
Compact Between uses its per-ID endpoint positions, with one lazy getter per
reached side. Small packed Between retains per-ID lower/upper short-circuiting
while sharing captured bounds. Wildcard-only candidates do not read getters;
complete lower rejection does not read the upper getter. One active ID retains
the established direct validator, which already performs one necessary read.

This path benefits repeated preparation across multiple IDs. It need not improve
compact validation where endpoint lookup was already constant-time, or a single
ID with no repeated preparation. Typed batches use their existing separate
operand methods; this candidate does not change their boundary-class caches.

Parent: `501c02486e8058c2f481ae0cf479fb782bc8757d`. The final immutable
source identity is `prepared-count-first/pair/prepared.json` in the evidence
archive. Native admission remains bounded at 8 IDs; the existing bitmap
collector permits at most 16. The change does not broaden these limits.

Six paired final confirmations (100,000 calls/case):

| Public All case | Baseline ns | Candidate ns | Change |
| --- | ---: | ---: | ---: |
| Ordinary, 2 candidate IDs | 1056.5 | 960.05 | -9.1% |
| Ordinary, 8 candidate IDs | 2469.5 | 1824.5 | -26.1% |
| 16-ID control | 5825.5 | 5851 | +0.4%, unresolved |
| Compact, 2 IDs | 851.55 | 861.2 | +1.1%, unresolved |
| Between-source control | 3608.5 | 3623 | +0.4%, unresolved |

A dedicated six-pair singleton confirmation used 500,000 calls/case to resolve
a roughly 2% preliminary signal: 835.9 -> 835.8 ns (-0.01%). Allocation counts
remain unchanged. The compact 8-ID batch of 100 improved about 10% initially;
standalone small scans improved about 6% beyond candidate 1. These benefits are
specific to the measured shapes, not a claim that every 8-ID query accelerates.

The prototype admitted Between to the All capture capability, then checked
observer/tail eligibility before rejecting a singleton. This introduced real
unnecessary checks even though the timing signal was initially unresolved.
Paired CPU and allocation profiles were collected; short CPU samples alone
could not attribute a 2% difference. Source/disassembly inspection identified
the late cardinality guard. Moving it before the observation/tail checks and
then before capability inspection removes those checks for singletons; the
long confirmation restored equal latency. The original bitmap materializer
remains unchanged. The now-unreferenced getter-per-ID `matchesSide` helper
was removed; compact direct-ID behavior remains in the required validators.

Short 1,000-call controls also flagged compact 2-ID and 16-ID cases in separate
iterations. The predetermined longer 100,000-call confirmations did not
reproduce those slowdowns. Initial production mixed +4.3% likewise was not a
resolved regression; its separate longer confirmation was +2.0%, unresolved,
while broad was -0.15% and single mixed -2.0%. All raw positive and negative
samples, profiles and failed lint output remain archived rather than omitted.
No Typed batch kernel is changed by candidate 2.

Candidate 2 verification: original-dump and example tests, vet and lint passed;
changed executable coverage is 77/78 (98.7%). The public concurrent test checks
ordinary and packed schemas at widths 1/16/100 against an independent known
result under the race detector. No index fields or retained query state were
added, and all measured allocation counts stayed equal.
Evidence: [prototype](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/prepared/pair/prepared.json),
[final source](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/prepared-count-first/pair/prepared.json),
[long singleton control](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/prepared-count-first/pair/singleton-precision/run-summary.json),
[group confirmations](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/prepared-count-first/pair/final-single/run-summary.json),
and [coverage](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/prepared-count-first/diff-coverage.txt).

## Candidate 3: tiny Typed Between groups

The new Typed lane applies only to a source group of one or two IDs. It borrows
pointers to their immutable stored endpoint values, then compares each reached
query directly against those endpoints. This avoids two binary searches over
the entire boundary dictionary and a result-class scan. Pointer descriptors
also avoid copying arbitrary large endpoint types into the preparation frame.

Adjacent equal raw query values reuse the complete source-group mask. That mask
is intersected with each incoming survivor mask; differing earlier rejections
cannot reintroduce an ID. Missing queries, stored wildcards and independent
minimum/maximum endpoints for duplicate IDs retain their established semantics.
No values are boxed and no query-dependent state is retained between calls.

The other necessary lanes remain:

- Equality operands use posting-identity masks at every group size. The endpoint
  capability is irrelevant to equality lookup and is never selected for it.
- Small Between source groups of 1–2 IDs use endpoint-relative comparisons.
  They benefit most from distinct raw values, including values sharing a global
  boundary class. Exact adjacent repetition retains its existing cheap reuse.
- Between groups of 3 or more IDs keep the original global boundary-class
  kernel. It amortizes one result over multiple IDs and reuses equal boundary
  pairs even when raw query values differ. Four-ID extension was not enabled:
  the crossover for extending the new lane has not been established.
- Ordinary/unsupported/observed/excluded search continues its existing dispatch.
  Candidate 3 changes neither its ordering nor its Local boundary caches.

Build explicitly proves the tiny capability for admitted non-equality mask
operands. Both public Typed entries share this proof. A test-only prospective
operand with ordinary batch masks but no tiny masks is conservatively rejected;
Eq and small Between are still the same admitted production implementations.
This prevents adding an unchecked alternate execution path for a future type.

Parent: `16d2cdca20f482bdce064042d5ef8441b9ecfa09`. Intermediate dispatch source:
`typed-dispatch/pair/prepared.json`. Its six paired 100,000-call controls measured:

| Batch of 100 | Baseline ns | Candidate ns | Change |
| --- | ---: | ---: | ---: |
| 1 ID, adjacent repeated query | 3636 | 3498.5 | -3.8% |
| 2 IDs, adjacent repeated query | 3744 | 3576 | -4.5% |
| 4 IDs, distinct values, original lane | 8793 | 8792.5 | -0.01% |
| 8 IDs, distinct values, original lane | 8964 | 8963.5 | -0.01% |

Calibrated six-pair distinct-value cases improved 55%/52% for 1/2 IDs;
raw-different values sharing a boundary class improved 41%/35%. Missing-bound
cases improved 25%/21%. These figures describe source groups of the stated
size, not the number of final matches or the size of the whole stored index.
The synthetic bank has 16 requests reapplied cyclically. The production Fresh
stream generates new full requests using the common pinned workload.

The first prototype had two avoidable costs. Its tiny loop sat behind a wrapper
and used a different getter expression from the established repeated-query
loop. Repeated-query regressions reproduced at +1.8%/+2.1%; paired CPU/allocation
profiles and assembly were collected. Removing the wrapper and restoring direct
getter calls corrected the combined signal. Their individual contributions were
not isolated, so the report does not assign an exact percentage to each.

The next prototype still called the original large-group kernel through a new
method, reproducing about +1.2% on 8-ID distinct batches. It was profiled on both
sides. Moving the selection into Typed dispatch removed the extra kernel call;
the original large-group method body is byte-identical to the parent (recorded
in `legacy-kernel-proof.json`), and the long 4/8-ID controls returned to equality.
The small branch needs its own concrete method, not a wrapper around every old
call. Neither prototype regression is intentionally accepted.

An initial production-single control flagged +3.9%. Its longer six-pair
100,000-call confirmation was 2126.5 -> 2102.5 ns (-1.1%, unresolved). All
prototype, correction and final samples remain in the archive. CPU profiles
are diagnostic rather than acceptance timings, and cannot independently resolve
every roughly 1% movement; explicit corrective comparisons are retained.

The untimed original-dump route census explains the limited production effect.
Across the entire mixed bank, each Between operand reached 1,031 offers out of
6,400. Only 39 reached offers belonged to source groups of 1–2 IDs (3.8%).
The other reached offers had source groups of 3–16 IDs, frequently with only
one or two *active mask bits*. Source-group cardinality and a row's surviving
mask cardinality are different facts. This candidate intentionally specializes
the former. A further surviving-mask/union specialization requires a separate
reuse proof and measurement; no unmeasured extension to larger groups is shipped.
The census uses an instrumented disposable source clone, never a timed binary,
and retains only counts, not private production rows or query values.

## Stabilizing short production measurements

The final original-harness matrix again flagged the mixed singleton at +4.3%,
while the isolated 100,000-call confirmation was neutral. A dedicated six-pair
GC ablation using exactly the same frozen binaries measured isolated 20,000-call
GOGC=100 medians of 1935.5 -> 1927 ns, and 100,000-call medians of
2125 -> 2085.5 ns. With GOGC disabled, the 100,000-call medians were approximately
1953 -> 1951 ns. Allocation counts stayed 10/request and 783 bytes/request.
The flags therefore depend on setup/workload context and iteration length;
these observations alone do not prove GC is their sole cause.

The benchmark now explicitly collects GC after Build, output warmup and sample
allocation, before resetting the timer. This normalizes the starting live heap
and pool generation instead of inheriting a preceding sub-benchmark's trigger
point. All search allocations and GC occurring during measured requests remain
included. The timed public Search loop and request generation are unchanged.
The comparison runner accepts multiple explicit shared-fixture overrides and
records/asserts each fixture's exact bytes on both sides; old single-fixture
commands remain compatible. The final normalized comparison records both the
synthetic fixture and this production benchmark setup override separately.

The full follow-up found residual roughly 1% large-group movement. Assembly
localized an additional cost in the shared Typed dispatcher itself: its frame
grew from 176 to 192 bytes when the tiny interface branch was added inside the
operand loop. Final correction selects once per source group in
`searchBatchGroup`, using a separate tiny loop. The complete `batch_typed.go`
file, not only its large Between method, is restored byte-for-byte to the
parent. This also removes a redundant batch-interface assertion before the
tiny-interface assertion. Build still proves both capabilities.

The accepted source identity is now `typed-group/pair/prepared.json`.
`legacy-kernel-proof.json` records unchanged ordinary query executor files and
the complete legacy Typed kernel. The group branch is the necessary crossover
decision; repeating that invariant decision for every operand is unnecessary.

Final group-level checkpoint: six paired 100,000-call controls gave repeated
1/2-ID batches -4.1%/-3.4%, original 4/8-ID distinct lanes -0.06%/-0.47%,
compact repeated batches +0.12% (unresolved), and the unchanged ordinary
2-ID All control -1.27%. Six paired 20,000-call distinct cases confirmed
1/2-ID gains of 55.6%/52.2%, equal-boundary raw variations 40.3%/35.4%, and
missing-bound cases 25.7%/20.9%. No final latency metric resolved as slower.

The full normalized production Fresh matrix used 10,000 calls/case and six
pairs. Mixed/broad were +0.4%/-0.6%; medium/tiny +0.7%/-1.0%, with the four
empty cohorts between -1.3% and -0.04%. All are neutral for the purpose of a
production speedup claim. Search allocations stayed unchanged, including
0 B/op and 0 allocations/op for the measured Fresh mixed/broad routes.
The original and normalized negative samples remain visible in the archive;
the final crossover admission and complete legacy kernel isolation are the
accepted implementation, rather than either intermediate dispatch experiment.

Final candidate 3 verification: full original-dump and example tests, vet, lint
and concurrent/race checks passed; changed executable coverage is 66/66 (100%).
Scalar tests cover 1/2/4/8/16-ID groups, duplicated IDs across equality keys,
missing/wildcard bounds, repeated/distinct/equal-boundary values and widths
1/16/100. Explicit tests verify incoming masks, unsupported prospective Build
capabilities and non-comparable slice endpoints.

Accepted evidence: [source and common-fixture identities](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/typed-group/pair/prepared.json),
[long controls](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/typed-group/pair/group-controls/run-summary.json),
[full short matrix](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/typed-group/pair/group-matrix/run-summary.json),
[production Fresh matrix](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/typed-group/pair/group-production/run-summary.json),
[distinct tiny cases](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/typed-group/pair/group-distinct/run-summary.json),
[coverage](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/typed-group/diff-coverage.txt), and
[untimed production census](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/typed-direct/route-audit.json).
All archived phases and reproduction instructions are indexed in
[the evidence directory](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/README.md).
