# Lazy ordered preparation inside All

The approved experiment tests whether one typed query capture per reached
ordered operand can remove repeated getter and boundary work during candidate
validation, without changing operand ordering or cache policies.

## Protocol

Baseline: `104e74c604e855b02b955d379a9b59d09899a3ca`. The previous diagnostic
public Search fixture measured two/eight ordered getter reads for two/eight
surviving IDs, and 32/128 reads for 16-query batches. Existing narrowing and
short-circuit tests passed. A separate unsupported-leaf preparation finding is
outside this experiment, as is retuning cardinality/order heuristics.

Freeze each production prototype before compiling. Record every production
file SHA256, exact common public fixture bytes, binary hashes and lossless
source patch. Both variants use identical public Search/scalar bodies; timed
getters are pure, with counted getters/comparators confined to a separate
untimed work-report test. The original production harness is pinned to the
baseline revision. No SearchOne or private timed strategy bridge is used.

Sequential host-locked runs use Go 1.27.3 darwin/arm64 on Apple M1 Max,
GOMAXPROCS=1 and GOGC=100. Calibrate necessary iteration counts, then collect
six interleaved samples per side. Ordinary screening uses at most 20,000 calls;
focused single-request confirmations use 100,000 calls to resolve short-run
signals. There is no default million-call run. Profiles are separate evidence.
The original production dump contains 96,630 rows / 1,447 IDs, SHA256
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
Raw production rows are not archived.

The supplemental synthetic fixture has 1,024 rows, unique output IDs, a source
Include posting of 1/2/8/16/512 IDs and an ordered operand. Native singleton
ordered leaves and nonnative 32-ID ordered leaves exercise different layouts.
A third shape puts a positive but disjoint equality operand before ordered
validation. Modes cover hits, rejection, partial hits, missing values, missing
source keys, stored wildcards and distinct query keys. Batches have 1/16/100
conditions and small/large condition structs (zero/32 uint64 payload words).
Synthetic inputs repeat between requests; distinct keys vary within a request.
An independent scalar body checks append/order/bool on both binaries.

## Prototype contract

An optional `orderedCandidateOperand` consumes an active ID mask for direct
ordered execution slots. Nested/unsupported providers retain their existing
matching contract. It captures
the query value only when a nonwildcard ID reaches the operand, and prepares
its exact block/boundary positions once. ID checks then borrow existing native
columns or bitmap postings. The active mask narrows after each operand, so no
rejected ID reaches a later filter. Empty and all-wildcard masks do not read
the ordered key. A single active ID retains the original direct matcher.

The bounded kernel processes the established ranked operand order. Native
deferred plans still select the next operand before sorting a surviving tail.
Ordinary validation keeps its existing rejection/cost ordering. Observation
and explicit execution counters use their original kernels. Broad candidate
sets and unsupported direct operations keep established materialization.

An immutable All capability byte fits existing struct padding (verified by
reflection). Zero means none, ordinals 1–254 identify a single ordered child,
and 255 invokes exact descriptor checks for multiple/overflow ordinals. This
encoding capacity is not a search threshold. A source-only ordered operand
does not enter the captured tail kernel; multiple ordered children still can. There is no new Index/context field, retained query array, boxed
query value or captured closure. The bounded primitive ID array crosses the
interface by value: passing a stack-backed slice through an unknown interface
method would make it escape. Unrelated Eq-only/native kernels are retained.

Public paths above eight candidates also perform independent planning/cache
work. Their whole-call getter count must not be confused with preparation
count: the work report records both sides at 16 candidates, and direct range
tests isolate one lazy capture across 16 IDs. This experiment does not remove
those separate planning/cache operations.

## Results

The accepted source is the
[source-aware inline snapshot](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/all-ordered-capture/evidence/source-aware-inline/pair/prepared.json),
whose parent and common production/dispatch harness are the baseline above.
The final matrix contains 72 routes plus focused confirmations, with exact
counts in the archived iteration plans. Changed production must match this
snapshot byte for byte. All optimized native cases retain zero timed bytes and
allocations. No allocating control gained a byte or allocation in the final
matrix. All/Index/context storage sizes are preserved; the new metadata uses
existing padding and prepared values are not retained between queries.

| Public Search case | Parent ns | Candidate ns | Change |
| --- | ---: | ---: | ---: |
| Native 2 candidates / 1 query, small C | 344.2 | 268.5 | -21.99% |
| Native 8 candidates / 1 query, small C | 749.7 | 456 | -39.18% |
| Native 8 candidates / 100 queries, small C | 74614 | 45434 | -39.11% |
| Native 8 candidates / 100 queries, large C | 101277 | 66825.5 | -34.02% |
| Bitmap 8 candidates / 100 queries, large C | 74550 | 47667 | -36.06% |
| Native 16 candidates, distinct keys / 100, small C | 157962.5 | 100078.5 | -36.64% |
| Bitmap 16 candidates, distinct keys / 100, small C | 131379 | 84282.5 | -35.85% |
| Native 16 candidates, distinct keys / 100, large C | 201545 | 116658 | -42.12% |
| Native 1 candidate / 1 query | 280.55 | 277.45 | -1.10% |
| Native 16 candidates, repeated key / 100 | 11861 | 11760 | -0.85% |
| Native 512 candidates / 100 | 41738.5 | 41551.5 | -0.45% |
| Ordered bitmap source 8 IDs, remaining Eq / 100, large C | 32679.5 | 32726 | +0.14% |
| Fresh production mixed / 100 | 14644 | 15066 | +2.88% |

Large gains are limited to reached ordered validation with several IDs.
Repeated 16-ID requests already reuse caches; distinct keys still benefit on
misses. Singletons, broad/source-only and production controls do not establish
a material benefit. The fresh production difference is unresolved, not a
production acceleration claim. A focused 10,000-call confirmation gives
15077.5 → 15242 ns (+1.09%), also unresolved, with no slower tail. Means and
per-run tails are exploratory rank
checks without multiplicity adjustment; raw samples and all flags are retained.

One short-screen production single-request signal was +5.12% (2148 → 2258 ns).
An interleaved 100,000-call focused confirmation gives 2289 → 2255 ns (-1.49%,
p=0.132), with no slower tail. A source-only native short-screen signal also
did not reproduce: 100,000-call confirmation gives 426.9 → 428.15 ns (+0.29%,
p=0.201); large-C source-only confirmation is 53769.5 → 53779 ns (+0.02%, p=1).
These differences are unresolved; they are not classified as persistent
regressions or as speedups. No reproducible slower search control remains.

## Work, profiles and corrected admission

Untimed public work reports show two/eight getters per query becoming one,
and 16/64 comparator calls becoming eight for the native two/eight-ID fixture.
At 100 queries the eight-ID case changes 800 → 100 getter calls and
6400 → 800 comparisons. An empty source or an earlier disjoint equality
intersection never reaches ordered preparation. Wildcard-only IDs do not read
the key. Sixteen-ID hit reports are unchanged because planning/cache work is
already shared; direct tests separately verify one preparation across 16 IDs.

The initial broad capability flag routed source-only ordered queries into the
new mask kernel even though no ordered tail remained. It gathered IDs, checked
masks and assembled output without removing repeated ordered work. Six paired
samples and a focused repeat reproduced +6.11% for a small-C bitmap source,
+11.87% for large-C bitmap and +5.68% for large-C native. Paired CPU/allocation
profiles and assembly were collected before changing this admission.

The ordinal byte fixes the role distinction. A second correction removes two
redundant source GetCardinality calls: acquisition already measures materialized
sources, while ready postings carry exact counts. Residual bitmap differences
(+1.83% small C, +2.53% large C in that screen) led to another paired profile
and disassembly comparison. The added branch had stopped the original
`appendScannedAllMatches` from inlining, introducing an out-of-line call/frame.
The final selector lives in its caller; the legacy function body is byte-for-
byte identical to the parent and both binaries again inline it. Source-only
queries retain the original one-pass kernel. Exact individual-cycle attribution
is not claimed, but the extra passes/count work and lost/restored inlining are
established, and the reproduced source regression is removed.

The final positive and source-only CPU/memory profiles accompany both variants.
Synthetic profiles include setup/GC/warmup and have no search-phase tags;
unfiltered/search-focused views are supplied. Profile timings are not paired
acceptance samples. Benchmem measures allocations in the timed Search loop.
The fixed-width array passed across the interface avoids heap escape of the
caller's small ID buffer. Observation and explicit counters retain their old
kernels; no claim is made that an observed query captures a value once.

## Verification and evidence

Independent scalar checks cover native/bitmap, missing values, wildcard,
append/bool/order and changed keys. Additional tests cover all four comparison
operators, equality boundaries across blocks, alias IDs, noncomparable byte
slice values, empty initialized indexes, singleton rejection, deferred tail
rejection, exclusions/Inspector fallback, single/multiple/wide metadata and
concurrent calls. The source-only anchor2/anchor8 modes use Include cardinality
512 and an ordered source of 2/8 IDs; the historical benchmark metric
`source-IDs/request-row` reports the Include posting size, not necessarily the
chosen execution anchor.

Full original-dump/example tests, vet and lint (zero issues) pass. Added/modified
executable production coverage is 157/158 (99.4%). The eight-worker concurrent
check passes under `go test -race` with GOMAXPROCS=4; the implementation adds no
shared mutable query state. A final native-posting/sibling-wildcard contract
test also passes in the full suite. Initial focused/full checks and their
test-fixture corrections are retained with their snapshots.
The final result comment is updated after measurement; fixture identity proof
separates that comment from the unchanged common executable harness.

Evidence keeps the [initial screen](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/all-ordered-capture/evidence/mask-range/archive.json),
[full pre-admission screen](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/all-ordered-capture/evidence/mask-range-final/archive.json),
[source counterexample](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/all-ordered-capture/evidence/source-control/archive.json),
[ordinal correction](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/all-ordered-capture/evidence/source-aware/archive.json),
[count correction](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/all-ordered-capture/evidence/source-aware-gate/archive.json)
and [completed implementation](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/all-ordered-capture/evidence/source-aware-inline/archive.json).
Earlier snapshots are superseded corrections, not unexplained algorithm
rejections. Raw production data, binaries and unrelated user work are excluded.
