# Upsert latency and Search interference

## Scope and reproducibility

This measures the removal of the live-ID scan, then investigates the remaining
writer critical section. It does not implement resource locks or change the
whole-batch Search consistency contract. The proposed next stage is documented
in [resource-aware planning](incremental-locking-plan.md).

Baseline: `c3b68bd4548d09d2b0455c0089f3befc7c5e1cc5` (scan).
Lookup: `85e2b96ed0bc6810d936cc1bfe53b9b173518d3f` (ID-to-slot map).
The fingerprint candidate is the production diff in this task, against lookup;
its behavior and bounded lifetime are described below. The same test-only
harness was copied into all revision worktrees; initial population is untimed.
Environment: Apple M1 Max, darwin/arm64, Go 1.27.3, GOMAXPROCS=4.

[Reproduction commands and experiment patches](experiments/upsert-contention/README.md)
define the exact workload, selectors and profiling protocol. There are three
samples per revision, interleaved baseline/candidate/candidate/baseline/baseline/
candidate for every case. Numbers below are medians of run metrics. Sizes count
bulk integer IDs, plus one untouched probe. Patches contain 1 or 16 existing IDs
and really change equality keys and numeric bounds. Equality uses Include;
composite combines Include, GreaterOrEqual and Between. All reader results and
final replacement results are checked. Readers query a matching unchanged ID,
so the result exercises traversal and external-ID materialization.

Each process has a 100ms idle reader control. Contended runs use three readers
and twenty writes at a 25ms arrival cadence; isolated runs have no concurrent
readers. Late writes run immediately. Paced benchmark ns/op is not Upsert time;
the harness separately times each Upsert. Histogram percentiles are upper bucket
bounds with at most 3.125% rounding; they can exceed the exact observed maximum.
Search timings include execution, mutex wait, GC and scheduling. Observed maxima
are not bounds or an SLA. [Complete per-case median metrics](experiments/upsert-contention/results.jsonl)
include idle/busy distributions, update rates and diagnostic profile summaries.
Raw profiles and samples were retained locally under
`/tmp/ruleix-upsert-contention-evidence`, outside the repository.

## ID lookup comparison

Median per-run Upsert p50, milliseconds:

| Schema | Bulk IDs | Patch | Isolated scan | Isolated lookup | Readers scan | Readers lookup |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| equality | 65536 | 1 | 0.573 | 0.197 | 0.655 | 0.328 |
| equality | 65536 | 16 | 0.754 | 0.197 | 1.212 | 0.426 |
| equality | 262144 | 1 | 2.228 | 0.721 | 2.621 | 0.917 |
| equality | 262144 | 16 | 3.015 | 0.737 | 4.063 | 1.245 |
| equality | 1048576 | 1 | 10.486 | 2.884 | 9.437 | 3.015 |
| equality | 1048576 | 16 | 11.796 | 2.884 | 11.796 | 2.949 |
| composite | 65536 | 1 | 1.442 | 1.049 | 1.540 | 1.245 |
| composite | 65536 | 16 | 1.769 | 1.114 | 2.064 | 1.802 |
| composite | 262144 | 1 | 5.767 | 4.063 | 5.767 | 4.063 |
| composite | 262144 | 16 | 6.291 | 3.998 | 6.423 | 4.129 |
| composite | 1048576 | 1 | 22.020 | 15.729 | 22.544 | 16.253 |
| composite | 1048576 | 16 | 24.642 | 15.729 | 26.214 | 16.777 |

At 1,048,576 IDs and patch 16, equality Search p99 was 0.85/0.93us
(scan/lookup), while observed maxima were 19.855/6.009ms and throughput was
3.608/7.611 million calls/s. Composite p99 was 150.995ms/11.26us, maxima
150.011/19.471ms and throughput 114/208,020 calls/s. The enormous composite
throughput ratio crosses an overload threshold: the old writer needs about
26ms against 25ms arrivals, leaving very little read time. It is not a general
lookup-map speedup or a promise for arbitrary update rates. High call volume
also makes ordinary p99 hide the rare multi-millisecond writer stalls.
Idle equality throughput was 5.865/8.519 million calls/s and composite
763,304/853,412 calls/s; idle p99 was 0.847/0.799us and 9.983/9.471us.
These short instrumented idle controls also vary, so aggregate QPS differences
must not all be attributed to reduced lock time. Achieved update rates were
40.99/41.76 per second (equality) and 38.03/40.68 (composite).

Runtime block profiles independently record actual RLock waiting. Separate
100-write diagnostic runs, same largest index/patch/readers, give:

| Schema | Version | Blocked reader events | Conditional mean wait, ms | Aggregate wait, ms |
| --- | --- | ---: | ---: | ---: |
| Equality | Scan | 300 | 12.138 | 3641.311 |
| Equality | Lookup | 300 | 2.895 | 868.386 |
| Composite | Scan | 197 | 38.978 | 7678.694 |
| Composite | Lookup | 300 | 16.054 | 4816.131 |

Before/after profile subtraction removes construction and benchmark calibration.
Aggregate wait sums three goroutines and can exceed wall time. Conditional means
exclude calls that never blocked. Queueing and scheduling, especially with
back-to-back writes, mean these are not measurements of writer lock hold time.
Profiled runs have overhead and are not mixed with unprofiled latency results.

A standalone hot read-plan benchmark (100 iterations, three interleaved runs,
largest index, patch 16) changed from 9.713ms to 1.735us for equality and from
9.340ms to 1.840us for composite; both versions allocate 2,184 bytes/16 objects.
This isolates the scan removed by the persistent map. It is neither the complete
update nor a bound on arbitrary user validation callbacks. The retained map
tradeoff remains documented in [ID lookup](id-slot-lookup.md).

## Moving preparation outside the search lock

Two measured prototypes against lookup were kept as reproducible patches:
input-only batch-ID preparation, and a separate writer mutex which serializes
Upsert/Sync and moves the entire current read-only plan before the search mutex.
Neither prepares detached leaf deltas. Three interleaved largest/patch-16 runs
show no useful improvement: equality isolated p50 stays 2.884ms, composite
15.729ms; composite reader p50 stays 15.991ms. Profiled conditional RLock means
are lookup/serialized-plan 2.895/2.907ms (equality) and 16.054/16.071ms
(composite). Input-only preparation is similarly unchanged. These variants are
not adopted; there is no demonstrated gain from moving this small remaining
plan. Noisy maximum differences are not attributed to the mutex design.

Focused writer CPU explains why: lookup composite Upsert has 1.45s cumulative
samples, including 1.10s search preparation and 1.08s Roaring Checksum (74.5% of
writer CPU); mutation accounts for 0.35s. Scan composite spends 0.81 of 2.21s
in the old read plan. Equality has few writer samples and cannot support an
exact universal percentage. Comparable CPU/allocation/block profiles exist for
both preparation prototypes and their lookup baseline. Allocation deltas include
readers and profiling startup, so they are not pure Upsert allocation counts.

## Reusing fingerprints within one preparation pass

The accepted mitigation hashes a canonical large bitmap once per interning
pass, reusing that fingerprint for its aliases. It still collision-checks via
Equals and performs normal ownership/source registration. The pointer cache is
opt-in for mutable preparation, only for cardinalities >=256, and is destroyed
at the end of the pass. It stores only canonical targets already owned by that
interner, never discarded clones. It adds no Index field, cross-update cache,
old index snapshot, or retained generation. Small/singleton postings and the
independent immutable builder retain their old path. A fresh pass always hashes
a changed bitmap again, including after slot compaction.

Three interleaved focused runs against lookup, largest index and patch 16:

| Metric | Lookup | Fingerprint cache |
| --- | ---: | ---: |
| Composite isolated Upsert p50 | 15.466ms | 10.748ms |
| Composite readers Upsert p50 | 15.466ms | 10.748ms |
| Composite Search observed maximum | 16.770ms | 11.376ms |
| Composite busy Search calls/s | 359,194 | 542,357 |
| Composite idle Search p99 | 4.607us | 4.607us |
| Equality readers Upsert p50 | 2.884ms | 2.884ms |
| Equality Search observed maximum | 3.136ms | 3.135ms |
| Equality busy Search p99 | 0.671us | 0.671us |

Equality isolated mean ns/op is 2.815/2.827ms; rounded p50 lands in adjacent
2.818/2.884ms histogram bins. This does not establish a regression. Composite
isolated allocations are 2,258,007/2,271,531 bytes and 5,194/5,207 objects per
Upsert; equality 66,279/73,244 bytes and 646/657 objects. This is temporary
fingerprint-map overhead. Contended B/op also includes Search allocations and
rises when more searches complete, so it must not be used as writer overhead.

The improvement still leaves millisecond reader stalls. Moving substantial work
outside locks requires a complete posting/block delta and dirty metadata
tracking; simply moving the existing ID plan does not achieve that. Component
presence masks proposed for ID records are not sufficient to determine changed
posting keys. Those masks and finer locks remain a design proposal.

Fresh paired 100-write profiles of lookup/cache confirm that the mitigation
removes repeated work: composite writer CPU is 1.26/0.95s, Checksum 1.01/0.67s;
mutation stays 0.24/0.22s. Conditional reader RLock mean is 15.999/11.716ms
(298/297 blocked events). Equality mean is 2.893/2.853ms (300/300 events), with
too few CPU samples for a reliable small difference. Aggregate composite wait
is 4767.763/3479.706ms. Allocation profiles localize most overall added bytes
to reader-local planning/value caches as additional searches complete; use the
isolated allocation numbers above to evaluate the writer's temporary map cost.
The higher aggregate contended allocation volume is not retained index memory.

[Independent Search and memory controls](upsert-contention-controls.md) record
all six schemas, query batches, compact shapes, unchanged retained heap and the
measured temporary peak overhead. Longer six-sample interleaved rechecks did not
reproduce the initial small apparent Search slowdowns; Search allocation counts
are unchanged.

## Verification

`go test ./... -coverprofile=/tmp/ruleix-contention.cover` passes, including
examples (root package aggregate statement coverage 93.5%). Changed executable
lines are 16/16 covered (100%), measured against 85e2b96 with
`docs/experiments/incremental-sync/diff-coverage.py`. `go test -race ./...`
passes, including examples. The new public contention benchmark also passes
under `-race` for equality/composite, 65,536 IDs, patch 16 and two writes, plus
the histogram unit test. Race-instrumented timing is not performance evidence.
Golangci-lint v2.12.2, built and run with Go 1.26.0,
reports zero issues. The cached module was built locally after a transient Go
proxy TLS timeout; both the lint binary and its invoked Go toolchain must use
1.26.0. All archived prototype patches pass `git apply --unidiff-zero --check` against lookup
with the test harness present. Changed files satisfy the 500-line limit and
local Markdown links resolve; `git diff --check` passes.

New tests cover cache opt-in/threshold behavior, canonical pointer identity,
clone ownership, source IDs, singleton owner counts, and rehashing across passes.
Existing mutation tests exercise replacement, deletion, duplicate IDs, Sync,
rollback, compaction, aliases, policy fitting and concurrent Search. Histogram
validation checks rounding, merging and slow-request counts. The contention
benchmark validates every probe response and verifies the final real replacement
batch and insertion order. No separate writer mutex, component masks, per-ID
locks or fine-grained resource locks are enabled by this change.
