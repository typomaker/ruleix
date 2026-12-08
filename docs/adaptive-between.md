# Adaptive Between masks

This experiment distinguishes a source posting, the union of surviving masks
across a batch group, and one condition's surviving mask. A small condition mask
does not imply a small group union. The original source slots remain stable;
filtering never renumbers bits or replays an earlier operand.

## Reproducibility

Baseline: `3238854d79a1d00b47892c5ed9f02b160988aae6`; production code is identical
to `3613a97386a00eb90d02dda94936d3329c5d91db`.
Original production input: 96,630 rows, 1,447 IDs, SHA256
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
Go 1.27.3, darwin/arm64, Apple M1 Max; timed processes use P1 and GOGC=100.
All builds, tests and measurements acquire `/private/tmp/ruleix-benchmark.lock`.
No production input, executable or cloned source tree is archived.

Both frozen binaries share the baseline public production harness and the exact
same independent adaptive scalar fixture. Preparation records per-file source,
fixture and executable SHA256 values and a lossless production source patch.
Counters exist only in the separate census source clone. Timed loops call public
`Index.Search`, without private strategy bridges or SearchOne wrappers. Production
Fresh requests are generated outside the timer; timed GC remains enabled.

Search comparisons use six samples per binary in interleaved order
baseline/candidate/candidate/baseline/baseline/candidate, repeated twice.
Focused and control samples use 10,000 calls, rather than a million; targeted
confirmation and diagnostic profiles state their own counts. Reported deltas
compare medians. Rank tests are exploratory, without multiplicity adjustment;
a noisy percentile or unresolved mean is not a demonstrated improvement.

## Untimed production census

128 Fresh requests of 100 conditions were checked for each positive cohort,
plus the existing Repeated banks. Search results and boolean returns were checked
against the independent production scalar oracle, including existing output
prefixes and order. The census is distribution evidence, not a time profile.

Fresh mixed reaches 122 groups and 2,071 nonempty condition masks out of 12,800
input conditions. After equality filters, 1,841 masks (88.89%) contain at most two
IDs. Group unions have sizes 1:15, 2:21, 3:10, 4:16, 5:10, 6:18, 7:18, 8:4,
9:5, 11:2, 12:3. Only 17 groups newly cross union threshold two from a larger
source; a per-row threshold could reach many more conditions.

The first Between keeps these cardinality bins unchanged. It sees 1,949 adjacent
equal raw values and 122 changed values. The second sees only 146 equal and 1,925
changed values; its global boundary-class cache has 999 hits and 999 misses.
Repeating a raw value and repeating a boundary class are different opportunities.
There are two remaining ranges after equality, one after the first range and none
after the second; these counts are derived from the fixed production schema.

Fresh tiny: 119 groups / 695 live rows, all at most two IDs; 32 groups newly
cross union threshold two. Fresh medium: 128 / 2,625, with 2,434 rows at most two;
13 newly small unions. Fresh broad: 128 / 2,854, with 2,291 rows at most two;
only two newly small unions. Row-level routing matters most when unions stay wide.

## Candidate A: small surviving union

Only Build-proved Typed All groups containing an ordered operand enter the
adaptive dispatcher. Equality-only groups retain the legacy dispatcher. Original
source groups of one or two IDs retain the existing tiny path. Equality operands
keep posting-identity caches. After each reached operand, the existing alive scan
collects the mask union. The next range may use direct endpoint comparisons for a
small union; otherwise it retains global boundary positions and class reuse.

The direct descriptor borrows immutable endpoint pointers, retains original slots
and resolves independent lower/upper wildcard bits. Its cached result covers the
whole active union, so adjacent equal raw values with different incoming masks
can safely intersect that complete result. Empty masks do not invoke getters.
No query-dependent state is added to the index or retained in recycled scratch.

Thresholds 1, 2, 4 and 8 were frozen and measured separately. Four initially
improved Fresh mixed by 2.02% and reduced the focused distinct-value union-two
case by 50.18%. These are initial measurements, not final acceptance evidence.
The final strict-shrink/out-parameter version repeated the latter gain at 50.98%,
while Fresh mixed improved only 0.88%, statistically unresolved.

Eight initially slowed an unchanged source-eight repeated-value control by
4.97%. Requiring an actual reduction before switching removes that unnecessary
transition; the repeated control is then unresolved at +1.21%. Returning a large
descriptor by value was also replaced with an out-parameter. However, the
16-to-8-to-1 repeated control remains slower by 2.05%, after an initial +2.48%.
A lower threshold preserves global class reuse for that stage.

Full controls initially flagged the source-eight-to-one day-filter case at
+2.00%. This motivated the corrections below; the corrected loop reverses that
regression. Candidate B and final acceptance are recorded separately.

## Correcting repeated-query overhead

The source-eight-to-one slowdown reproduced with 100,000 calls per sample at
+2.27%; Fresh mixed in the same series was -2.43%. Reducing the descriptor from
eight to four slots did not fix the control: a separate 50,000-call series gave
+2.54%. CPU profiles locate most of this control in by-value getter invocation,
not boundary preparation. Paired disassembly shows the adaptive operand's
256-byte condition copies use a temporary at stack offset 328 (8 modulo 16),
while the legacy copy temporary is at 2016 (0 modulo 16). Both implementations
copy from the condition slice into a temporary separately for each endpoint,
then copy again into the getter's outgoing argument area. Exact attribution of
the entire 2% difference to alignment alone is not established.

Reusing one local condition snapshot for both endpoint getters removes the
second slice-to-temporary copy without changing getter counts. The independent
scalar and counted-getter checks preserve the existing value-based condition
contract, as in the other captured Between kernels. Six 30,000-call pairs then
show the problem control -13.06%, repeated union-two -14.39%, and varied union-two
-52.93%. Fresh mixed is only -0.57%, unresolved. This corrects the synthetic
regression but does not establish a production win. All thresholds are rechecked
with the corrected loop before choosing the final admission.

With the corrected one-snapshot loop, threshold one is neutral across Fresh
cohorts (+0.3 to +0.9%, unresolved). Threshold two gives mixed -1.74%, tiny -1.88%,
medium -1.49%, broad -0.77%. Threshold eight gives mixed -1.38%, medium -3.43%,
tiny -1.58% and broad -1.67% (the last two unresolved). Its formerly slower
16-to-8-to-1 repeated control now improves 11.75%. These trials motivate a full
matrix at eight; they do not prove a universal optimal threshold.

## Why the default returns to two survivors

A separate public control uses a 32-byte `[4]int` condition, with a sixteen-ID
source reduced by equality to eight IDs. It separates comparator/routing work
from the large-condition copy correction. Different raw values repeatedly select
the same boundary class. At threshold eight, six 30,000-call pairs reproduce a
3.74% slowdown; another six 100,000-call pairs reproduce 3.02%. The same binary
improves the production mixed mean by 3.06%, which does not justify that control
regression. Other small-condition cases improve, including union-two varied
queries by 68.42%.

Paired CPU and memory profiles plus an untimed public Search diagnostic identify
the added work: 1,199 comparator calls become 1,699, while endpoint reads remain
200. Each changed raw query directly reevaluates eight union slots; the previous
boundary-class cache instead reuses its complete result after finding the same
class. The direct evaluator adds exactly 500 comparisons per 100-condition
request in this example. The additional comparisons are a design cost of a
wider direct threshold, not a correctness issue or allocation regression.

The large-condition snapshot correction and smaller descriptor did not remove
this separate cost. The final admission therefore switches at two survivors and
preserves boundary-class reuse for wider unions. Four was also evaluated and
helps some distributions; it did not establish an incremental advantage strong
enough to widen the conservative default. Eight remains documented as a measured
alternative with a known regression, rather than a generally faster route.

Two additional work reductions avoid bookkeeping that has no consumer. The final
reached operand returns before scanning its masks again. During earlier scans,
the union proof is bounded: once more than two IDs are found, the dispatcher
keeps the source mask as a conservative wide scope and stops. Unchanged partial
unions reuse their count. A tiny union is exact only after the complete scan. Neither optimization invokes a getter again or
changes an original source bit position.

The initial short-path flags were checked on the exact same frozen binaries with
100,000 calls per sample. Zero/15 becomes +0.54%, unresolved, zero/5 -1.75%, and
intersectzero/15 -0.39%; the earlier tail flags do not reproduce. These paths do
not reach the new adaptive dispatcher. Every flagged initial sample remains in
the evidence, rather than being silently dropped.

## Candidate A acceptance

The accepted source is the `group-bounded` snapshot, with threshold two, one
condition snapshot per row, no final-operand scan, and a bounded union proof.
Its [prepared identity](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/adaptive-between/group-bounded/pair/prepared.json)
and [lossless production patch](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/adaptive-between/group-bounded/pair/source.patch.json)
record the exact code, common fixtures and binaries. Every earlier threshold,
correction, negative sample and profile remains in the adjacent phase archives.
The benchmark fixture bodies are unchanged when their nearby result comments
are refreshed for this commit; each phase stores the actual frozen source text.

Six 10,000-call full-matrix samples give the following Fresh/100 means:

| Cohort | Baseline ns | Candidate ns | Delta | Interpretation |
| --- | ---: | ---: | ---: | --- |
| mixed | 14358.0 | 14145.0 | -1.48% | faster |
| tiny | 9165.0 | 9026.0 | -1.52% | faster |
| medium | 15323.0 | 15196.0 | -0.83% | not resolved |
| broad | 17513.5 | 17697.0 | +1.05% | not resolved |

The longer six 100,000-call mixed samples give -0.98%, unresolved, with neutral
p99 and p99.9. The original source-coverage limits make this a modest, uncertain
production effect, not a broad production acceleration. The focused union-two
cases and the 32-byte condition repeat control improve; the formerly regressing
eight-survivor boundary-class control is -0.62%, unresolved, with no added direct
comparisons. No latency metric is flagged slower in the final full matrix.
The initial broad/15 tail flag also does not reproduce in the longer series.

Cold Build is 148.855 -> 148.912 ms, unresolved. Twelve-live-index retained heap
is approximately 2.579 MB/index on both sides; no index or recycled-scratch fields
were added. Search allocation medians stay at zero bytes and zero allocations.
Full original-dump tests and all examples pass, with 93.5% aggregate root statement
coverage and 80/80 changed executable lines covered (100%). Vet, lint and the
meaningful concurrent/race checks pass. Raw check logs and compressed coverage
are in the accepted phase archive. Candidate B is evaluated in the separate checkpoint below.

## Candidate B: sparse rows in a wide group

Incremental baseline: `fb79e4e950697d87c65e5ee7eb8639aaac6c0c77` (candidate A).
All four row thresholds were tested against that exact parent with common public
fixtures. Initial mixed/100 medians improve 2.89%, 4.04%, 6.14% and 4.55% at
thresholds one, two, four and eight respectively. These initial numbers alone
are insufficient to select a default: wider paths have important counterexamples.

The final implementation shares the conservative two-ID cutoff with candidate A.
It reuses the bounded union scan rather than classifying every row in an extra
pass. Once a union becomes wide, a previous nonzero tiny contribution proves
that a sparse row exists. A wide first contribution keeps the legacy kernel,
even if a later unseen row might be sparse. This deliberate conservative hint
protects uniform wide groups from an admission scan with no useful outcome.
After each reached operand the hint is recomputed from its actual survivors;
no completed equality or range filter runs again.

The dispatcher retains one routing word: an exact tiny mask or one of two
reserved wide states. A real two-bit union, including bits 62 and 63, cannot
collide with those states. Routing markers never enter condition masks. The
first implementation kept a separate boolean and grew the `[4]int` dispatcher
frame from 208 to 224 bytes. The one-word correction restores 208 bytes; the
legacy wide dispatcher remains at 176 bytes. Initial small-condition flags were
reproduced, profiled and corrected before acceptance. Anchor children now skip
the redundant capability assertion before either pass, including the original
tiny-source dispatcher.

The existing narrow tiny-union interface remains on its established hot path.
The row kernel uses the wider capability bundle already proved during Build.
No separate row-only interface is needed. Row admission is deferred until the
tiny-union path is ruled out, so an already tiny group does not pay to compute
an unused row hint. The final source carries no experimental threshold-one,
four or eight selection branches.

### Why wider row thresholds are not defaults

A 32-byte condition with a 256-byte ordered value and eight distinct endpoints
models a long common-prefix key. Threshold four changes 799 comparator calls to
899 per 100-condition request, with endpoint reads unchanged at 200. It slows
that public case by 11.31%, despite improving production mixed by about 5%.
Threshold eight still slows the corresponding eight-ID case by 86.09% after
metadata-hoisting corrections; the small integer-key control remains 12.41%
slower. Paired profiles and untimed public Search counts identify the added
comparisons. Directly testing four/eight IDs can cost more than finding a cached
global boundary class in a short dictionary, especially with expensive keys.

Metadata corrections borrow immutable dictionary slices/comparator functions
once per row instead of repeatedly walking the same index fields per slot.
They do not eliminate the inherent additional comparisons of a wider threshold.
The two-ID default preserves the established class path for those cases. A
comparator-hoisting attempt inside the existing two-slot union loop was also
profiled and removed: its extra live temporaries are not justified for two
iterations. The successful hoisting remains scoped to the new row/run kernels.

### Repetition determines the mask path too

Even two IDs per condition are not sufficient to always choose direct checks.
With equal values and disjoint two-ID masks spanning a wider source, the initial
partial-result cache slows the long-prefix public case by 8.85%. Its incremental
ID checks do more comparator work than one complete shared mask.

The correction captures the next meaningful condition once before selecting the
current mask kernel. A singleton raw value with at most two surviving IDs uses
direct endpoint checks. A repeated raw value selects a complete boundary-class
mask before its first row is evaluated; a run then intersects that mask with
every incoming row mask. Wider singleton masks also use complete class masks.
Only complete masks enter the class cache. A direct singleton result is never
reused for another condition, so neither a partial-known bitset nor an incremental
class-completion helper is needed. Both were removed.

Two typed value slots are local to the call. The repeated run consumes the
already captured lookahead and reads each later row once. A changed value is
carried into the next iteration without recapturing it. Noncomparable values use
the supplied comparator; nothing is boxed into a raw-value map or retained in an
index/recycled Local. Counted public tests cap comparator work at the legacy
budget for repeated disjoint masks, including a different first value, and
require exactly 200 endpoint reads for 100 nonempty rows.

The first two-slot implementation removed the extra comparisons but exposed a
separate large-value copying cost: its long-prefix repeat control was 39.97%
slower. Paired line/assembly profiles locate the work in indexed buffer
assignments and comparator arguments, rather than in the comparator itself.
Repeated runs now use local values, write the pending slot only on a value
change, and borrow immutable comparator functions for the run. Direct row
comparisons borrow query-value pointers rather than copying large optional
values into another helper frame. The final longer repeat comparison is +0.28%,
unresolved, with the original comparison budget preserved.

Missing endpoints first intersect the incoming mask with the already prepared
stored-wildcard masks. Empty rows and both-missing constant rows finish without
dictionary searches and act as raw-run barriers. This preserves independent
lower/upper wildcard unions for duplicate IDs. Getters still run at most once
per endpoint of each nonempty input row; a first range emptying the group does
not read later ranges. Original bit positions, destination prefixes, order,
boolean returns, exclusions and observed/unsupported fallbacks remain intact.

| Reached shape | Kernel and reason |
| --- | --- |
| Original source of one/two IDs | Existing tiny-source kernel; no adaptive admission needed. |
| Proved surviving union of one/two IDs | Complete tiny-union mask; cheap reuse across differing row masks. |
| Wide union with a sparse contributing prefix | Row kernel; reuse the existing bounded proof instead of another scan. |
| Singleton raw value, one/two survivors | Direct checks only for those original slots; avoid global boundary searches. |
| Repeated raw values, differing masks | Complete shared class mask selected before the first row; avoid repeated endpoint checks. |
| Wider singleton row | Global boundary class; keep the efficient wider-mask representation. |
| Wide first contribution/no sparse hint | Legacy Typed mask kernel; avoid speculative per-row admission work. |
| Missing endpoints | Compiled wildcard filtering/constant mask before boundary work. |
| Short, observed or unsupported shape | Existing short/observed/Local route; the adaptive proof does not admit it. |

### Final production route census

The accepted source was instrumented only in a disposable clone and checked on
the same 128 Fresh requests per cohort plus the existing Repeated banks. Every
selected row is accounted for, and all public outputs/boolean returns match the
independent production oracle. The source and instrumentation are archived in
`census-b`; these counters never enter timed code.

Fresh mixed reaches 122 groups / 2,071 live rows at each production range:
19 original tiny-source groups (73 rows), 17 newly tiny-union groups (145 rows),
81 row-kernel groups (1,748 rows), and five legacy groups (105 rows). At the first
range, all 1,748 row-kernel conditions use repeated-value shared masks. At the
second range, 1,371 use direct singleton checks, 211 use repeated-value masks,
and 166 use wider singleton class masks. Thus the new direct row path covers
66.2% of these live second-range conditions, rather than blindly applying direct
checks to every condition with two IDs.

The repeated-value counterexample is also checked with an untimed public Search
counter on both frozen sources: the rejected partial cache gives 205 -> 230
comparisons, with 200 -> 200 endpoint reads. The accepted lookahead/run kernel
gives 205 -> 205 and the same 200 reads. A different first value is covered by a
separate public budget test. This is operation-count evidence, independent of
latency noise and caller-frame changes.

Wider-threshold results are version-specific measured alternatives, not a claim
that they are slower for every possible workload. The conservative default keeps
the validated two-slot path and the complete-mask path that handles its measured
counterexamples efficiently.

## Final acceptance and cumulative comparison

Later [early-miss localization](production-miss-localization.md) reproduces a
zero/1 slowdown of 1.81–2.66% across the final commit and its immediate parent.
The original acceptance matrix did not establish this short-miss boundary.
The [correction study](production-miss-cause.md) demonstrates sensitivity to
placement of the existing cleanup code and removes unnecessary resets of
uninitialized node caches. The adaptive range algorithm remains intact;
independent parent/fix Fresh mixed improves 5.46%. Earlier acceptance numbers
below remain historical measurements, not a universal regression-free guarantee.

Accepted B source: `rows-runfunc`, exactly matching its
[prepared production identity](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/adaptive-between/rows-runfunc/pair/prepared.json)
and [lossless source patch](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/adaptive-between/rows-runfunc/pair/source.patch.json).
The [cumulative pair](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/adaptive-between/final-main/pair/prepared.json)
uses baseline `3238854`, the original frozen main, with the same final production
files. Its snapshot parent remains `fb79e4e`, correctly recording where the
candidate was developed; the actual compared baseline hashes and cumulative
patch are recorded independently. Shared fixtures are byte-identical between
each pair, including the production, small-condition, large-prefix and missing
endpoint controls. Frozen fixture text is stored in each phase archive.

Six interleaved full-matrix samples use 10,000 calls per case. Long confirmations
use 100,000 calls only for the previously flagged controls and primary mixed
request; cumulative Search uses 20,000. No case defaults to a million requests.

| Fresh/100 cohort | A -> B ns | Incremental delta | Original main -> final ns | Cumulative delta |
| --- | ---: | ---: | ---: | ---: |
| mixed | 14123.0 -> 13556.0 | -4.01% | 14368.5 -> 13576.0 | -5.52% |
| tiny | 8979.0 -> 8982.5 | +0.04% | 9234.0 -> 8985.5 | -2.69% |
| medium | 15316.0 -> 14360.5 | -6.24% | 15437.5 -> 14393.5 | -6.76% |
| broad | 17457.5 -> 16670.0 | -4.51% | 17589.5 -> 16711.5 | -4.99% |

The longer incremental mixed confirmation is -3.99%, p99 -7.65%, and p99.9
-6.79% (the last unresolved). Tiny remains neutral in B. The formerly regressing
repeated long-prefix control is +0.28%, unresolved, after comparator work returns
to the original budget and repeated indexed-value copies are removed. Distinct
wide-union prefix queries improve 32.97% in their focused comparison.
No latency metric is flagged slower in the final incremental full matrix,
long confirmation or cumulative selection. This is measured coverage of the
listed controls, not a universal optimality guarantee for arbitrary callbacks.

Cold Build: incremental 149.593 -> 147.066 ms; cumulative 150.273 -> 148.467 ms. Retained heap: incremental 2.579 -> 2.581 MB/index; cumulative 2.579 -> 2.579 MB/index. Both are neutral at the measured precision. Search allocation medians remain
zero bytes and zero allocations in the final controls. No fields are added to an
index or recycled request state; the two typed lookahead slots are call-local.

Full original-dump tests and all examples, vet, lint and meaningful race checks
pass. Changed executable-line coverage is 145/147 (98.6%), above the 90% gate.
The coverage profile, exact check commands/output, all source/input identities,
negative variants, paired profiles and corrections are archived alongside the
accepted phase. The unrelated staged Roaring evaluation is preserved separately.
