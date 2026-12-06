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
Its [prepared identity](experiments/adaptive-between/group-bounded/pair/prepared.json)
and [lossless production patch](experiments/adaptive-between/group-bounded/pair/source.patch.json)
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
are in the accepted phase archive. Candidate B is the next separate checkpoint.
