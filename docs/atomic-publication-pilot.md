# Atomic publication: public API pilot

Latest integrated outcome: [final validation](atomic-publication-validation.md).
Earlier adverse checkpoints below are preserved with their exact sources.

This is an investigation checkpoint, not performance acceptance. Raw normal
benchmark results, source manifests, run settings and matched profile summaries
are under [experiments/atomic-publication](experiments/atomic-publication/).
The source manifests identify every compiled Go file and module file. Frozen
controls are flat RWMutex 0997375, native paged RWMutex 424527a and public atomic
17aaa23. All binaries use Go 1.27.3 on Darwin/arm64, Apple M1 Max, 64 GB.
Timed/profile processes run serially, without concurrent builds or tests.

## Production contention

Three balanced orders (flat/locked/atomic, atomic/flat/locked,
locked/atomic/flat), GOMAXPROCS=4, GOGC=100, default GOMEMLIMIT, 5M constraints,
patch 16 changed, three reader goroutines, 25ms update interval, 1000 updates per
process. Command: `-test.run=^$ -test.bench=^BenchmarkResourceProductionContention$/^5000000$/^16$/^changed$/^readers$ -test.benchtime=1000x -test.benchmem -test.count=1`.
The archived metadata records the exact command and environment.

Medians across the three processes:

| Metric | Flat | Paged locked | Atomic |
| --- | ---: | ---: | ---: |
| Search p50, ms | 5.767 | 5.898 | 5.767 |
| Search p99, ms | 18.350 | 25.690 | 8.258 |
| Search p999, ms | 32.506 | 32.506 | 18.874 |
| Run maximum Search, ms | 35.006 | 43.112 | 31.739 |
| Search calls/s | 494.3 | 478.6 | 513.7 |
| Upsert p50 under readers, ms | 5.374 | 5.112 | 1.032 |
| Upsert p99 under readers, ms | 11.796 | see raw | 29.360 |

Search p99 improves about 55%, but maximum latency remains substantial and
Upsert p99 worsens. Upsert median improvement is not a universal writer speedup.
Fixture heap with input retained is approximately 1.717 GB in every variant;
this is not a pure retained-index census. B/op includes concurrent reader work,
so cannot establish isolated Upsert allocation. The idle sampling window is too
short for isolated Search acceptance. Other patch sizes, released-input controls,
Sync, detailed memory census and long-history reclamation remain required.

## Isolated public Search regression

Three interleaved pairs flat/atomic, atomic/flat, flat/atomic; GOMAXPROCS=1,
GOGC=100, default GOMEMLIMIT. `-test.run=^$ -test.bench=^BenchmarkSyncPublicSearch$ -test.benchtime=300ms -test.benchmem -test.count=1`.
All six supported families and batch sizes 1/16/100 are included (18 cases).
Allocations per operation are unchanged, but latency regresses: equality 37–46%,
ordered 146–156%, between 8–60%, exclusion 21–22%, composite 0–2%, lossy 1–6%.
These signals prevent acceptance despite the contention improvement.

Matched ordered/1 and equality/1 CPU and allocation profiles use four runs each
in flat/atomic/atomic/flat order, 2s per leaf, memprofilerate=16384. All eight
processes exit before pprof analysis starts. Profiles include setup, calibration,
GC and profiler overhead; compare the Search call paths, not total-process CPU
percentages as normalized per-operation costs.

In the first ordered/1 atomic profile `pagedValueReader.get` accounts for 0.57s
flat CPU (28.5% of samples); the flat implementation directly indexes its value
slice. Equality/1 also spends 0.54s flat CPU in this getter (25.5%). Both candidate
profiles contain repeated result-reading calls absent from the baseline. This
localizes a major added cost to paged result materialization. It does not prove
that every family regression has the same cause. Allocation profiles do not show
a new steady Search allocation in equality/1, consistent with the normal zero
B/op and zero allocations/op controls; setup allocations are present in both.

## Mitigation under investigation

Add a read-only pointer directory to immutable ID pages, built by the writer at
publication. Full pages share the existing data; a short final page may copy at
most 255 values into a fixed array. One pointer per 256 IDs avoids walking the
radix directory and checking logical/slice bounds for each materialized result.
All edits invalidate the writer's directory; previously published views retain
immutable directories and pages. Sparse private vectors keep checked lookup.
Bitmap maximum is validated once before selecting the fast materializer.

This adds page-pointer metadata and bounded tail data, not a second full ID
array or retained raw constraints. Its actual retained/peak cost, publication
cost and Search effect must still be measured. No mitigation result is claimed
until repeated normal controls and matched profiles finish.

The first mitigation is frozen by `readpages-sources.json` (parent 17aaa23 plus
hashed Go sources and binary). Three balanced rounds compare flat/atomic/readpages,
readpages/flat/atomic, atomic/readpages/flat with the same 18 cases and settings.
Median ordered/1 improves from 11.895 us to 5.347 us, but remains 12.6% above flat
4.750 us; ordered/16 and /100 remain 16.9% and 16.1% slower. Equality/1 improves
339.6 ns to 272.5 ns but remains 18.7% above flat 229.6 ns. Equality batches remain
13.4–14.3% slower; exclusion batches remain 7.5–8.4% slower. Between remains 2.8–6.0%
slower; composite 0.4–2.3%; lossy -2.1 to -0.3%. Allocations remain unchanged.
The directory removes most materialization overhead, but does not yet satisfy
the no-Search-regression criterion. Matched profiles and further mitigation follow.

## Request-owned batched materialization

The second mitigation keeps a reusable Roaring ManyIntIterator and 256-ID buffer
in a lazily allocated request-owned scratch object. The pool gains one pointer
(plain context header 336 to 344 bytes); scratch has a bounded per-context cost
that still requires accounting. A deferred reset releases the source bitmap.
The shared test-only kernel pool retains the original concurrent-safe path.
For cardinality at least 4096, cardinality equal to maximum+1 proves a complete
prefix; bulk page append then avoids decoding the bitmap altogether. No result
is inferred merely from density or estimated cardinality.

The `pooled-sources.json` manifest freezes this dirty candidate against 17aaa23.
All normal tests pass (15.532s root, plus examples). An initial embedded-scratch
prototype failed the context layout guard and a test-only shared-pool concurrency
check; lazy request-only scratch corrects both. These failed runs are not passes.

Three balanced orders flat/readpages/pooled, pooled/flat/readpages,
readpages/pooled/flat, same 18 cases/300ms/GOMAXPROCS=1. Median flat to pooled:

| Case | Flat | Pooled | Allocations/op |
| --- | ---: | ---: | ---: |
| equality/1 | 228.8 ns | 162.6 ns | 0 to 0 |
| equality/16 | 6.434 us | 5.874 us | 26 to 26 |
| equality/100 | 35.206 us | 29.905 us | 80 to 80 |
| ordered/1 | 4.738 us | 0.603 us | 2 to 0 |
| ordered/16 | 77.378 us | 13.776 us | 51 to 19 |
| ordered/100 | 477.652 us | 81.260 us | 236 to 36 |
| between/1 | 12.084 us | 8.185 us | 4 to 2 |
| between/16 | 1.591 ms | 1.526 ms | 112 to 97 |
| between/100 | 4.304 ms | 3.911 ms | 277 to 227 |

Exclusion improves 0.2–3.7%. Composite batches show +1.3–2.0% and lossy batches
+1.0–2.2% in this short series; these require longer interleaved reproduction
before attributing any difference. All allocation counts are unchanged or lower.
The current isolated results do not replace large-index contention, arbitrary
result-shape coverage, memory accounting or remaining full validation gates.

Five longer interleaved flat/pooled process pairs (1s per leaf, composite and
lossy batches 16/100) show median differences +0.68%, +0.92%, +2.45%, +1.14%
respectively. Every lossy/16 pair is positive (+0.55% to +3.13%). This small
signal remains open, not accepted as noise. Matched flat/pooled ABBA CPU and
allocation profiles for composite/100 and lossy/16 show the same dominant
Roaring array-union path. These top-level profiles do not establish the cause
of the small difference. Further attribution and mitigation remain required.

The matched materialization profiles confirm the intended change: equality/1
uses NextMany rather than a callback per result, and ordered/1 spends most Search
CPU in memmove instead of decoding result IDs. This supports those two measured
improvements; it does not establish performance of arbitrary result distributions.

## Checkpoint verification

The final materializer code passes full normal coverage tests (15.287s root,
94.9% root statements), full race tests (190.995s root, plus examples), compatible
Go 1.26/v2.12.2 lint (zero issues), diff coverage 90/90 added/modified executable
lines (100%), whitespace checks and the 500-line changed-file limit. Race and
coverage checks may run together; their durations are validation observations,
not comparable benchmark results. No timed/profile job overlaps those checks.
These checks validate this checkpoint, not the remaining performance gates.

To reconstruct each intermediate source exactly, extract 17aaa23 and apply the
corresponding `readpages.patch` or `pooled.patch` with `git apply --unidiff-zero`.
The zero-context format avoids whitespace artifacts when storing Go patches in
Git. Check every source against its manifest before building. The committed
materializer adds only formatting and benchmark-comment changes to the frozen
pooled source; future timing controls must freeze their own exact build again.

A further balanced three-version series (flat/locked/pooled, pooled/flat/locked,
locked/pooled/flat, 1s per composite/16 and lossy/16 leaf) gives respectively
1.526/1.542/1.527 ms and 1.490/1.509/1.493 ms. Pooled differences from flat shrink
to +0.06% and +0.24%. Thus the earlier +2.45% lossy signal is not stable across
comparable series. This does not establish a cause or reject the experiment;
the small signal and standalone dictionary/unique-key controls remain open.

## Committed checkpoint at 5M constraints

Repeat the original production protocol with exact committed 88990cd versus
flat 0997375 and initial atomic 17aaa23. Three balanced orders
flat/atomic/checkpoint, checkpoint/flat/atomic, atomic/checkpoint/flat; 1000 updates
at 25ms arrival spacing, three readers, patch16 changed, input kept, GOMAXPROCS=4,
GOGC=100, default GOMEMLIMIT. Source manifests, SHA256 binaries, exact commands,
metrics and raw logs are in `public-checkpoint-patch16`.

| Median across processes | Flat | Atomic 17aaa23 | Checkpoint 88990cd |
| --- | ---: | ---: | ---: |
| Search p50, ms | 5.767 | 5.767 | 5.767 |
| Search p99, ms | 20.447 | 8.651 | 8.651 |
| Search p999, ms | 31.457 | 19.923 | 16.777 |
| Run maximum Search, ms | 35.577 | 32.534 | 36.351 |
| Search calls/s | 487.5 | 506.0 | 511.1 |
| Upsert p50 under readers, ms | 5.374 | 1.049 | 1.245 |
| Upsert p99 under readers, ms | 12.321 | 28.836 | 30.409 |

Checkpoint Search p99 improves 57.7% and throughput 4.8% with equal p50. The
median run maximum does not improve; rare pauses remain. One flat run reaches
52.607ms, while checkpoint runs reach 35.316–36.372ms; these maxima do not prove
a tail ceiling. Upsert p99 worsens substantially despite the better median.
Total GC stop time is only 3.297/2.871/2.804ms over each roughly 25-second window
(flat/atomic/checkpoint medians), so it must not be equated to an individual
30ms writer delay. Concurrent GC/assist and scheduler effects require attribution;
no specific cause is established by cycle counts or total pause counters.

Concurrent allocation traffic is approximately 2 GB/s in all variants, mostly
reader work; it is not isolated Upsert allocation. Fixture heap includes input,
so still does not establish retained-index or shared-version memory cost. Isolated
writer, released-input, detailed paged capacities, longer idle controls, remaining
patch sizes/operations and standalone unique-key paths remain required.
