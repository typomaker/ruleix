# Compact ordered postings experiment

Date: 2026-12-04. Decision: reject this bitmap-materialization adapter; retain
released ordered and CompareBy storage and search code. This decision does not
reject a future search executor that consumes native postings directly.

## Scope and versions

The experiment replaces eligible 1–32-ID ordered leaves with an inline singleton
or sorted uint32 list. Block and range aggregates remain Roaring. A side map
avoids enlarging every ordered item; an index needs at least 256 eligible leaves.
One-value block aliases remain bitmaps. Between's existing specializations are
unchanged. Quantized CompareBy EQ retains its existing ceiling lookup.

No incremental update API or copy of user payloads is introduced. Native lists
contain internal slots; external values remain in the released value array.

| Version | Exact revision | Change |
| --- | --- | --- |
| Baseline | `ccbaf43585c4d7543415aa120ef1af24fec571fd` | Production sources equal release v0.10.1 (`a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4`) |
| First | `83b2ea2dfb4799cc0712bdd756a3ff7d47f3a783` | Compact leaves; individual Add operations |
| Bulk | `d5c7cc2b33bffa49e0d8d53b36ed1d892c87e500` | AddMany; preserve AndAny filtering with a pooled native-fragment bitmap |
| Cached | `e4009754d0cb98d284ad00468059a86feb030449` | Diagnostic: retain immutable posting bitmaps alongside native data |

Checkpoint refs live under `refs/codex/experiments/ordered-small-*`. Portable
patches and added sources are also archived, so reproduction does not depend on
those refs. The final task commit changes no production Go file or dependency.

## Workloads and method

Apple M1 Max, 64 GiB, macOS 26.6.2 (25G83), Go 1.27.3 darwin/arm64,
Roaring v2.26.0, GOMAXPROCS=1. Binaries and production source hashes are in
[experiment records](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/ordered-small/records/environment.json).

Search controls have 4,096 distinct ordered values and 1, 8, 32, or 128 slots per
value. CompareBy uses EQ to expose leaf cost; standalone GreaterOrEqual covers
boundary fragments plus whole-block aggregation. A different value is queried
on every operation. Public Search owns and resets its context each call; caller
destination capacity is reused. These are complete public calls, not isolated
bitmap operations or a permanently warm Local cache.

Each primary comparison uses A-B-B-A-A-B ordering, three samples per version,
300ms/Search sample and five operations/Build or retained sample. Cached-search
controls use 500ms; its retained comparison uses A-B-B-A, two samples per version.
Tables report medians, without claiming statistical confidence or tail latency.
Timed jobs never overlap builds, checks, other timed jobs, or pprof analysis.
A discarded one-operation smoke invocation is not measurement evidence.

Focused CPU profiles use two-second runs with the default allocation sampling
rate. Separate allocation profiles use 100,000 EQ calls and memprofilerate=1;
those heavily instrumented timings are not performance evidence. Initial combined
CPU/allocation profiles are retained for audit but do not support CPU conclusions.
Live-heap exports run after GC while the measured indexes remain reachable;
retained-B/op subtracts the collected fixture heap before those builds.

## Small-posting results

Bulk candidate versus its interleaved baseline:

| Complete Search case | Baseline ns | Bulk ns | Baseline/Bulk reported allocs |
| --- | ---: | ---: | ---: |
| CompareBy EQ, 1 slot | 183.2 | 273.5 | 0 / 2 |
| CompareBy EQ, 8 slots | 198.9 | 349.0 | 0 / 3 |
| CompareBy EQ, 32 slots | 266.6 | 533.5 | 0 / 5 |
| CompareBy EQ, 128 slots, unchanged bitmap | 491.0 | 488.4 | 0 / 0 |
| Ordered range, 8 slots/value | 104,709 | 108,350 | 11 / 14 |
| Ordered range, 32 slots/value | 326,590 | 368,444 | 14 / 20 |

At eight slots/value, CompareBy index retained memory falls from 1,283,853 to
1,104,614 bytes (14.0%). Standalone ordered falls from 1,182,267 to 1,002,808 bytes
(15.2%). CompareBy Build rises from 7.498 to 7.996ms, 6,685,528 to 7,161,076
allocated bytes, and 67,912 to 76,122 allocations. This Build/retained tradeoff
cannot justify the Search regression.

The first candidate's EQ-eight median was 372.8ns against 197.0ns. AddMany reduced
that to 349.0ns in the next matched comparison; it did not remove the regression.
Keeping AndAny avoids making candidate filtering materialize entire wide ranges,
but the public EQ regression remains even without filtering.

## Profile attribution and correction attempts

The released EQ path unions an immutable, search-prepared bitmap. Roaring can
share its container instead of rebuilding it for the cold query context. The
native adapter instead calls Add/AddMany into a cleared result bitmap.

[Focused bulk allocation stacks](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/ordered-small/records/alloc-bulk-addmany.txt)
attribute 250,005 allocation objects to the Search → visitPosting → AddMany path
in the fixed 100,000-call run. Of these, 100,001 are new array containers and
150,002 are array-container growth allocations. The benchmark rounds approximately
2.5 allocations/call to the displayed 3. The baseline has no corresponding
query-time AddMany stack. Build allocations are included in profile totals but
excluded by that focused query stack.

The [bulk CPU profile](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/ordered-small/records/cpu-bulk-eq-top.txt)
assigns 530ms cumulative samples to AddMany, including 330ms to
arrayContainer.iaddReturnMinimized. The matched
[baseline CPU profile](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/ordered-small/records/cpu-before-eq-top.txt)
uses Or/appendCopy and has no query-time native reconstruction. CPU percentages
also include runtime work; they are not per-request latency measurements.

Two corrections were measured, rather than rejecting on the first observation:

1. Bulk insertion amortizes container lookup, and pooled fragment assembly
   preserves the existing AndAny kernel. This reduces EQ-eight latency but
   still requires constructing mutable Roaring containers on each cold call.
2. Retaining immutable bitmaps alongside native leaves restores zero reported
   Search allocations. EQ-eight becomes 226.7ns against a separately interleaved
   198.6ns baseline. Retained index memory becomes 1,759,389 against 1,283,855
   bytes, a 37.0% increase. Ordered-eight also restores the baseline allocation
   class. This diagnostic isolates reconstruction cost; it is not a memory win.

The specific rejected design feeds native leaves back into the existing bitmap
executor. That executor requires a bitmap for these result and intersection paths;
AddMany necessarily constructs containers, while preserving the original immutable
bitmap retains the storage the experiment was intended to remove. Removing this
tradeoff requires changing the consumer, rather than another compact-storage
threshold. Compact side-map lookup also adds dispatch work; no precise fraction
of the residual cached latency is claimed from sampling alone.

## Production-shaped controls

The existing synthetic production schema really contains two CompareBy rules.
Its 38,098-row fixture has one order-count posting with 38,095 slots, and three
version postings with 2,055, 2,054, and 2,054 slots. None are small. The supported
real JSON-dump loader explicitly documents null order-count/platform fields in
its snapshot; no RULEIX_PRODUCTION_DUMP path was configured or found in this
workspace. A real dump with non-null CompareBy data was therefore not measured.

| Synthetic production control | Baseline | Bulk |
| --- | ---: | ---: |
| 38,098 rows, Search of 100 queries, median of three 500ms samples | 710.231 us | 716.042 us |
| Same Search reported allocations | 332 | 332 |
| 5M rows, Build, median of two 3x samples | 5.265 s | 5.210 s |
| 5M rows, collected retained bytes/index | 130,423,896 | 130,423,947 |
| 5M rows, Search100, median of two 3x samples | 38.705 ms | 38.601 ms |

The 5M series uses A-B-B-A ordering. Its three-operation Search controls include
cold caller-destination growth and are not steady-state or tail-latency estimates.
Minor timing differences do not establish an improvement. The representation is
inactive on these CompareBy postings, and the extra index fields add a few dozen
retained bytes. No production memory or search benefit is claimed.

## Correctness, final state, and reproduction

A standalone oracle checks 48 cases and 4,800 public queries across all operators,
mixed operator indexes, missing values, repeated IDs, 1/8/32/128-slot postings,
and both standalone and All execution. First-insertion result order is checked,
not just set equality. Data, query, and result SHA-256 digests match baseline,
first, bulk, and cached versions. Focused ordered tests additionally check every
standalone direction/inclusivity, matchesID, estimates, and candidate filtering.
The bulk candidate also passed the full root test binary.

The final tree retains these oracle controls and benchmark/profiling harnesses,
with released production behavior. Full correctness, race, vet, lint, source
identity, staged-user-change preservation, and artifact checks are recorded in
[verification](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/ordered-small/records/verification.md). Changed
production-line coverage is not applicable: no production executable line ships.

See the [artifact guide](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/ordered-small/README.md) for reproduction,
raw measurements, profiles, and exact source reconstruction. Any future attempt
should measure direct native result/intersection consumers before replacing
ordered leaves; this experiment does not establish their performance either way.
