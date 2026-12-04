# Released-input immutable-publication controls

Latest integrated outcome: [final validation](atomic-publication-validation.md).
Earlier adverse checkpoints below are preserved with their exact sources.

The frozen `recordunique` candidate is identified by its complete source hashes
and binary hash in the raw evidence. The matched flat baseline is 0997375.
Go 1.27.3, Darwin/arm64, M1 Max 64GB, GOMAXPROCS=4, GOGC=100,
default GOMEMLIMIT. Timed children, builds, tests and analyzers do not overlap.

## Broad production matrix

Three interleaved process pairs, `BenchmarkResourceProductionContention`, 5M
IDs, batches 1/16/256, changed/unchanged/delete-cycle, isolated/readers,
100 updates per leaf. Three readers and 25ms update arrival spacing.
`RULEIX_RESOURCE_RELEASE_INPUT=1` drops construction input after preserving the
small update prefix. Fixture live heap is about 308MB. It is not comparable to
the earlier input-kept 1.718GB protocol without qualification.
Raw results, commands and source identities:
[record-matrix-released-5m](experiments/atomic-publication/record-matrix-released-5m/).
The benchmark reports B/op for the whole measurement, including active readers.
Use isolated leaves when attributing allocation to Upsert.

| Batch/operation | Upsert p50 flat/trial, us | Search p99 flat/trial, us |
| --- | ---: | ---: |
| 1 changed | 3801 / 1114 | 7864 / 8126 |
| 1 unchanged | 81.92 / 90.11 | 6947 / 7733 |
| 1 delete-cycle | 8651 / 5505 | 8651 / 8651 |
| 16 changed | 4456 / 1540 | 7733 / 8126 |
| 16 unchanged | 172 / 184.3 | 7733 / 8258 |
| 16 delete-cycle | 19399 / 15204 | 9437 / 9175 |
| 256 changed | 5898 / 2949 | 8913 / 8913 |
| 256 unchanged | 1147 / 1180 | 7471 / 8651 |
| 256 delete-cycle | 60817 / 56623 | 12059 / 10224 |

Search p99 improves for some delete workloads but worsens for unchanged and
small changed updates. This is an open regression signal, not acceptance of
these differences. Isolated unchanged allocation increases by 2,880 bytes per
call; it does not demonstrate a full ID-directory rebuild on unchanged input.
Changed isolated allocation rises by about 200KB for batches 1/16/256. The ID
read directory alone is 156,256 bytes on this fixture, but attribution requires
profiles rather than this size comparison.

## Longer unchanged control

Repeat only `5000000/256/unchanged/readers` with 1,000 updates per process,
three balanced pairs, otherwise identical settings and frozen binaries.
[Raw evidence](experiments/atomic-publication/record-unchanged256-released-5m/).

| Median | Flat | Immutable trial |
| --- | ---: | ---: |
| Busy Search p50, us | 5636 | 5636 |
| Busy Search p99, us | 7209 | 7995 |
| Busy Search p999, us | 8913 | 9961 |
| Busy searches/s | 532.0 | 525.0 |
| Upsert p50, us | 1081 | 1114 |
| Upsert p99, us | 2490 | 2621 |
| GC cycles | 173 | 170 |
| Total GC stop time, us | 21230 | 19436 |

The p99 signal reproduces over the longer window. Total GC stop time is lower
in this run, so it cannot by itself explain the slower tail. These aggregates
do not establish allocation assist, scheduler contention, pointer scanning,
map lookup, or any other particular cause. Matched CPU/allocation profiles and
longer isolated-reader controls are the next investigation step.

## Focused follow-up profiles

An ABBA series uses the same released-input 1,000-update leaf and frozen
binaries, with CPU sampling and `-memprofilerate=16384`. Whole-process profiles
include construction; focused reports select `searchBatch`, writer-update or
GC stacks. Normal timings above remain the latency controls.
[Commands and reports](experiments/atomic-publication/record-released-profiles/).
The first pair attributes 9.92/11.66 CPU seconds to Roaring union2by2, and
1.32/1.61 seconds to GC scanObject on the selected GC stacks. The second
pair remains a control; individual counts are not normalized per completed
Search and are not a causal explanation of p99.

Search allocation profiles have the same dominant shape: array-container union,
bitmap conversion and cloned containers. About 85% of whole-process allocated
bytes belong to Search stacks. The dominant Between side construction is shared
with the flat control. The evidence does not establish a new per-query
allocation source in the immutable trial or isolate the tail cause.

## Inline-header correction

Three balanced pairs repeat the identical 1,000-update released-input leaf with
flat0997375 and frozen inlinepages (small-record threshold32, headers embedded
inside leaf directories). Median Search p99 is 7.209/7.733ms; throughput is
532.8/523.4 calls/s. The adverse signal remains. This is a correction under
investigation, not a rejection of the representation or an established GC cause.
[Exact controls and source identities](experiments/atomic-publication/inline-unchanged256-released-5m/).
Full functional coverage passes15.113s, root94.8%, changed lines110/112.

The next bounded trial uses native immutable Go maps up to1,024 keys and paged
storage above that boundary. Publication seals the native map; the first later
mutation clones it. Above1,024 keys it migrates once to pages; at512 keys or less
it may demote on publication. Only one key representation remains in each box.
Old views retain their own prior representation until readers release them.
The original large reservation hint is cleared after promotion. Tests cover
both transitions, updates/deletions, old versions and concurrent native-map reads.
No timing or memory gain is asserted before the repeated controls finish.

## Adaptive-map results and cold-source correction

Three balanced 1,000-update released-input pairs give flat/adaptive p99
7.078/7.733ms and throughput532.7/524.8 calls/s. Bounded native maps do not
remove this adverse signal. Their retained control, measured separately in
three balanced pairs, is307,146,712/308,020,712 bytes (+874,000,0.2846%).
[Latency raw evidence](experiments/atomic-publication/adaptive-unchanged256-released-5m/)
and [retained evidence](experiments/atomic-publication/adaptive-retained-5m/).
The new 18-leaf public comparison is archived under
[public-modes-adaptive](experiments/atomic-publication/public-modes-adaptive/);
Composite/Lossy differences remain under investigation.

The next correction targets the dominant *shared* materialization cost visible
in both CPU/allocation profiles. It does not claim that this explains the
additional p99 introduced by immutable publication. Public Search uses a Local
context even for one condition. Existing candidate filtering was disabled for
all Local contexts, favoring reuse that a one-condition request cannot exploit.

A request-local flag now identifies one unobserved public query. When its
smallest-cardinality operand is not ready, the existing complete-plan cost
model can select a broader ready posting. Candidate filters are permitted for
this request. Multiple-condition requests, persistent test Local controls and
observed contexts retain their existing policy. Reset clears the flag before
pooling. The test checks exact ordered appends, unchanged source bitmaps and
avoided materialization through an independent candidate filter.
An initial test run exposed both the Local filter gate and an unintended change
to the legacy cardinality-order control. Restricting the flag to one unobserved
public query addresses those boundaries; complete checks and timings follow.

## One-query cold-source results

Three balanced process pairs, the same released-input 5M/256/unchanged/readers
leaf,1,000 updates,25ms spacing,GOMAXPROCS=4,GOGC=100. Frozen coldsource versus
flat0997375. [Exact commands, source hashes and raw controls](experiments/atomic-publication/coldsource-unchanged256-released-5m/).

| Median | Flat | Cold-source trial |
| --- | ---: | ---: |
| Search p50, us | 5636 | 1769 |
| Search p99, us | 7078 | 2163 |
| Search p999, us | 8651 | 3736 |
| Search calls/s | 534.4 | 1682.0 |
| Median run maximum, us | 15528 | 9087 |
| Upsert p50, us | 1081 | 1081 |
| Upsert p99, us | 2556 | 1999 |
| Update calls/s | 40.04 | 40.04 |
| GC cycles | 174 | 60 |
| Allocated bytes/update window | 54,199,541 | 18,582,837 |

The p99 improvement is69.4% on this scenario. Allocation includes all readers
and must not be called isolated Upsert allocation. The trial completes3.15times
as many searches while allocating less overall. The largest single run maximum
is25.603ms in the trial versus22.609ms in flat; normal sample counts differ
substantially and this is not a proven latency ceiling. No extreme-tail bound
or broad acceptance is claimed. Matched CPU/allocation profiles compare the
preceding adaptive-offset candidate with coldsource to check the removed work.
Full tests15.454s/root94.8%, changed lines163/165(98.79%), lint0; focused race
(one-query, versioning and concurrency controls,count3) passes5.028s. The full
adaptive-offset race176.080s precedes this one-query correction.

The matched adaptive/coldsource ABBA profiles confirm removal of the targeted
work: in the first pair, Search allocation falls from46,760.61MB to roughly
16.30GB while the latter completes substantially more queries. The former
Between.addSide accounts for34,590.28MB; that materialization stack disappears
from the cold-source top report. Array-container union is no longer the
leading Search allocation source. The remaining allocation is dominated by
cloned candidate containers. CPU union2by2 previously accounts for10.29s in
that pair; compare complete normalized reports rather than equating raw sample
counts across different throughputs.
[Matched commands and CPU/allocation reports](experiments/atomic-publication/coldsource-released-profiles/).


## Final bounded-union candidate: full released-input matrix

Three balanced process pairs compare frozen flat0997375 with finaltrial
(runtime equivalent to denseunion with a helper rename and benchmark-only
history control). Go1.27.3, Darwin/arm64 M1 Max64GB, GOMAXPROCS=4/GOGC=100,
5M original IDs plus probe, released input, three Search readers,25ms interval,
100 updates per leaf. All18 leaves share one fixture per process; cases reset
the first256 IDs. These short windows are not extreme-tail certification.

| Patch/operation | Flat Search p99 us | Candidate us | Calls/s ratio |
| --- | ---: | ---: | ---: |
| 1 changed | 12,059 | 2,228 | 3.28 |
| 1 unchanged | 7,078 | 2,228 | 3.12 |
| 1 deletion cycle | 8,651 | 2,687 | 2.87 |
| 16 changed | 9,699 | 2,556 | 2.87 |
| 16 unchanged | 7,209 | 2,556 | 2.78 |
| 16 deletion cycle | 10,486 | 2,621 | 2.88 |
| 256 changed | 9,699 | 2,687 | 2.88 |
| 256 unchanged | 7,864 | 2,556 | 2.76 |
| 256 deletion cycle | 11,796 | 2,818 | 2.86 |

Every reader leaf improves p99 and throughput. Maxima and raw sample counts
remain available, as do isolated writer time and whole reader/writer allocation
windows. Greater candidate Search counts preclude interpreting a single run
maximum as an equal-quantile latency comparison. Long kept-input and previous
candidate comparisons, reader-only controls, and maintenance/memory checks
are recorded separately before final acceptance.
[Full raw results and per-case summaries](experiments/atomic-publication/final-matrix-released-5m/).
