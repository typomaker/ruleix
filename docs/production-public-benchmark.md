# Public production request benchmark

See [House radius](#house-radius) for the current geographic benchmark.

See [Exact cell keys and late radius checks](geo-exact.md) for the comparison with Packed BVH and adaptive grids.

See [All intersections](all-intersections.md) for the five equality strategies, adaptive results and memory probes.

## Outcome

`BenchmarkProductionBatch` now measures one public `Index.Search` call per
complete request. Primary requests are new deterministic 100-condition batches;
Repeated is an explicit separate control. Generation and sample storage do not
inflate measured search allocations. Expected results come from a scalar scan,
not another search kernel. The primary harness compiles no legacy search bridge
or experimental strategy bridge.

The original dump was found in iCloud trash using its filename from previous
command records. Its verified working copy is `.codex/data/production-dump.json`
(ignored by Git, permissions 0600); the source is preserved. No production rows
are committed. [Input recovery](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/public-production/evidence/input-recovery.json)
and [validation](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/public-production/evidence/input-validation.json)
record the file identity and counts.

The main million-request comparison is almost neutral: 15.4665 → 15.411 µs
per new 100-condition request (-0.36%), with 0 B/op and 0 allocations/op on both
sides. It does not demonstrate a material production throughput improvement
from the earlier cardinality optimizations. Their large microbenchmark gains
affect other paths; the bounded batch engine largely uses prepared masks.

The real-data harness also exposed 1–2% regressions in the previous candidate's
unrelated-condition controls. A shared-byte request-mode correction removes
that confirmed penalty while preserving the single-request allocation savings.
Final controls and remaining measurement limits are described below.

## Exact data and batch composition

The original snapshot has 96,630 constraint rows, **1,447 distinct modifier
IDs**, 25,911 customers and 29 stores. Its populated slot fields contain three
weekday values and one slot-type value. Input rows and distinct result IDs are
different counts; neither is the benchmark operation count.

SHA-256: `ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`;
file size 137,775,621 bytes. The existing parser rejects unsupported populated
indexed columns. Schema, row stream and first-insertion ID ordering are kept.

The historical generator selects up to 64 distinct customers, spreading seeds
across input rows. Every bank request has 100 offers for one customer, fixed
customer/activity parameters and observed store/slot combinations. Activity is
the snapshot's latest activity start. Slot points are interval midpoints,
truncated to seconds. The actual slot type is constant in ordinary requests;
its dedicated missing-key cohort deliberately uses an absent value.

Fresh builds a graph over each buyer's 100 bank offers. An edge joins different
offers when 1–3 of store UUID, weekday, slot type and slot time change. Fixed-seed
PCG selects a customer, starting offer and a 100-offer walk. Customer/activity
stay constant inside that request. No timestamp nonce or artificial ordinary
field value is introduced. Complete offers come from that buyer's bank.

Every complete batch is fingerprinted. Previously submitted batches are redrawn
across the entire run, including chunk boundaries. Exhausting the observed
request domain fails explicitly. Individual values and offers may repeat;
only the complete batch must be new. Finite short-prefix domains use Repeated.

This is a deterministic stress distribution over observed combinations, not a
measurement of production traffic frequencies. Offer multiplicity and empty
result proportions can differ from historical fixed banks. In the independent
Fresh/mixed verification, 128 requests contain 12,800 offers: 11,756 are empty,
1,044 are nonempty, and 1,225 modifier IDs are returned. Both versions receive
identical request/result digests.

| Cohort | Meaning |
| --- | --- |
| mixed | Original selected buyer bank |
| tiny / medium / broad | Buyers with 1–3 / 5–8 / 9–16 distinct modifier IDs |
| zero | Customer key absent from the complete dump |
| storezero / slotzero | Store or slot-type key absent from the complete dump |
| intersectzero | Existing keys, empty buyer/store intersection |
| Repeated stress controls | Rotated, identical, unrelated, partial and alternating offers |

Missing customer/store/type keys are verified globally against the dump.
Unrelated and partial deliberately mix customers; alternating changes customer
presence. These stress cohorts are separate from the one-customer main stream.
Repeated prefixes are 0, 1, 5, 15 and 100 conditions.

## Meaning of one operation

One operation is one public call with 100 conditions in Fresh. One million
operations therefore execute 100 million conditions per process, over the same
96,630-row / 1,447-ID index. The long comparison runs two A/B/B/A/A/B cycles:
six samples per version, twelve million requests in total. Every process
reports exactly 1,000,000 unique Fresh requests. Percentiles are computed per
process; reported medians do not pool percentile samples across runs.

## Timing and memory accounting

The index, bank, graph, output buffers, sample array and request chunk are
prepared outside measurement. Two complete bank passes warm the public API
and find the maximum output length. All submitted offers belong to that bank,
so this maximum bounds each independent destination without reserving the
whole index per offer. For mixed it is four IDs per destination. Every public
call still acquires/releases its own private context.

At most 256 requests are generated at once with the timer stopped. Search
then processes the chunk, resetting output lengths between requests. A fixed
array stores one duration per operation and cannot grow inside timing. The
fingerprint set is generator memory, excluded from search allocation accounting.

Go ns/op includes output-length resets, loop and clock/sample bookkeeping.
Percentile samples surround the public Search call. Loading, Build, generation,
fingerprints, verification, sorting and output allocation are excluded. Timer
stops occur once per chunk. Generation can still influence GC/cache state,
so comparison requires identical harnesses and interleaving.

CPU profiles label search and generation separately. Search top reports use
`-tagfocus=phase=search`. Allocation profiles include setup/generation; stack
attribution must separate those from search. Profiled latency is not used as
an unprofiled performance comparison.

## Correctness

The independent oracle scans original rows grouped only by customer. It checks
equality, activity and slot containment, deduplicates modifier IDs, and orders
results by first occurrence in the dump. It uses no postings, caches, execution
descriptors, cardinality estimates or alternative search API.

It checks 128 Fresh requests per primary cohort and every Repeated bank request
at all measured prefix lengths: 4,509 calls, 186,737 offers and 20,279 returned
IDs per version. Destinations alternate between empty and sentinel-prefixed
buffers. Exact order, multiplicity, retained prefixes and the boolean indicating
newly appended results are checked. Ordered workload/result digests match
before each timed suite begins.

Normal tests also use a small fixture with duplicate IDs, UUID values out of
insertion order, boundary matches and missing customer/activity cases. Stream
tests check determinism, observed offer membership, 1–3 changes, 1,024 unique
batches and explicit Repeated cycling without private data.

## Source checkpoints and protocol

Environment: Apple M1 Max, macOS 26.6.2 arm64, Go 1.27.3,
GOMAXPROCS=1, GOGC=100, test.cpu=1. Binaries are prebuilt. A cooperative
`/private/tmp/ruleix-benchmark.lock` and before/after process checks prevent
competing compiler/test/build jobs. Run commands and load averages are archived.
Uncooperative background virtualization/system activity remains a limitation.

Original production is `8f71207`; initial cardinality candidate is `fe3e041`
(search behavior from `78fd967`). Immediate previous production is `7ef9073`.
The final shared-byte candidate is `083d951`; its production files match the
measured frozen candidate byte-for-byte, as verified in
[evidence](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/public-production/evidence/provenance.json). The identical common harness is
Git revision `23019df`, reproduced with `prepare --harness 23019df`.

Primary Fresh/Repeated screens use 40,000 calls and three samples per version.
Focused reviews use 200,000 calls and six samples; long/tail repeats use one
million calls and six samples. Source/fixture/binary/dump identities accompany
all suites. Three-sample screens are diagnostic, not equivalence evidence.
Exact two-sided rank permutation checks are exploratory and unadjusted for
multiple comparisons. Non-significance does not prove equal performance.

## Final real-data results

Medians per complete Fresh/mixed 100-condition request, original → final:

| Metric | Original | Final | Change |
| --- | ---: | ---: | ---: |
| Go ns/op | 15,466.5 | 15,411 | -0.36% |
| p99 ns/request | 27,291.5 | 27,208.5 | -0.30% |
| p99.9 ns/request | 37,125 | 36,708 | -1.12% |
| B/op | 0 | 0 | unchanged |
| Allocations/op | 0 | 0 | unchanged |

Mean-time p=0.041; p99 p=0.102; p99.9 p=0.937. The small mean difference is
nominally resolved by this exploratory test, but is not a material throughput
win. No tail-latency improvement is established.

Final focused unrelated 1/5/15/100-condition mean deltas are
-0.92%/+0.23%/+0.16%/+0.07%; none establishes a slowdown. A marginal p99.9
signal for 15 conditions in the 200,000-call review was repeated with one
million calls: mean +0.40% (p=0.065), p99 +0.40% (p=0.093), p99.9 +1.56%
(p=0.372). That longer control does not confirm the tail regression.

Extra focused repeats resolve short-screen signals: mixed/5 changes -0.47%,
empty/0 +0.06%, Fresh/intersectzero/100 +0.28%; means and tails do not establish
slowdowns. All raw positive deltas remain in the evidence. Reported allocation
counts and corresponding byte classes do not increase in production screens.

## Regression localization and correction

Initial fe3e041 unrelated 5/15/100-condition controls regressed
1.63%/2.19%/1.46% versus original; six-sample p=0.002 in each case. Against
7ef9073 the same cases regressed 1.21%/2.22%/1.43%. Empty-intersection/5 changed
+1.87% (p=0.041). The main million-request mixed control stayed neutral (+0.10%).

Paired CPU/allocation profiles cover original, immediate parent and initial
candidate. The affected native batch-mask path bypasses All ranking. Entry
assembly shows unconditional single-query flag calculation/store and an
additional length comparison after clobbering the previous flags. Those are
identifiable added work; they do not prove the entire timing delta's cause.

64bc6d4 moved initialization into the short branch; native-first then moved it
past bounded dispatch; a further prototype moved it into context acquisition.
Screens/reviews and paired profiles for each are preserved. Rearrangement alone
did not remove the penalty reliably. These are correction attempts, not an
intrinsic rejection of single-query plan avoidance.

The final correction stores native-batch and single-query modes in bits of the
original native byte. The modes are mutually exclusive in public dispatch.
Context acquisition initializes the single bit only for a one-condition public
request; native dispatch sets its bit only when eligible. False is already
supplied by new/recycled contexts. One byte is cleared at close. This removes
redundant false writes and keeps initialization outside the mask dispatch.

No new Index field, query reference or retained structure is added. A layout
test verifies use of the original byte and original aligned pool size. Single
request plan-admission criteria and mode reset are tested. Whole request length,
not subgroup/chunk length, determines single-query mode. Private long-lived
adapters explicitly pass zero to keep their existing plan reuse.

The final combined representation/initialization correction removes confirmed
mean regressions in the reviewed cases. The precise split between instruction
work and code-layout effects remains a hypothesis; no inherent regression is
accepted or experiment rejected on an unproven layout explanation.

## Other controls and final verification

A separate common native-only harness compares fe3e041 with the final code.
Six one-second samples show AllAlias 459.5 → 457.45 ns, AllEQ 294.8 → 290.3 ns,
WideAllEQ 849.5 → 847.9 ns, standalone EQ 127.05 → 127.35 ns. The first two
resolve faster; the other two do not resolve a difference. All keep zero
allocations. The 156-case 100ms screen has no >3% mean or allocation-count
increase; it remains a short diagnostic screen.

Private retained-context controls (128 contexts, seven keys, three samples)
report identical 1,641 B/13 allocations per context, 976 open retained bytes
and 455 closed retained bytes. Caller adaptation is only the new explicit zero
request length for that private lifetime probe; it is not public request timing.

`go test ./...` with the real dump, examples, vet and compatible golangci-lint
v2.14.0 pass with unchanged lint configuration. Changed executable-line coverage
against 23019df is 11/11 (100%), including context initialization. Python tools
reject missing/wrong dumps and successful Go exits without benchmark samples.
Final whitespace and <=500-line artifact checks passed before the source
checkpoint; the final documentation commit repeats those checks.

The synthetic ProductionShape Search/Lossy controls also now call public
Search with one/100 conditions. Their existing checkpoints are separate from
this real-data comparison. Private context-retention probes are explicitly
Legacy diagnostics. Historical scripts require their pinned fixture revision;
old /Local, /Index and /Auto primary paths no longer apply.

[Reproduction](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/public-production/README.md) and archived metadata,
raw runs, all samples, profiles, bounded assembly and source overrides preserve
every measurement stage. Synthetic smoke is only harness validation. These
measurements describe one snapshot, one generator and a development machine;
they do not guarantee all production traffic or server tail latency.

## Comparing individual and batched requests

The search test suite now uses the public batch API for functional checks.
Tests that inspect cache state or need an independent execution path call the
internal kernel directly. The test-only single-condition methods and exported
context handles have been removed. To reproduce historical private context
measurements, use the test files at the original revision.

In the batch reuse benchmarks and `BenchmarkProductionJoin`, one operation
processes 100 conditions in the same order. `Batch=1` makes 100 public calls
and `Batch=100` makes one. Both reuse caller-owned output buffers. Each
`Search` call owns its context, so cached work can only be shared within
that call. The rotating 1,024-key cases cycle through eleven requests.
`BenchmarkBatchShapes` uses the requested length as the operation size and
compares individual calls with a single batch. The parallel production case
runs five independent 20-condition requests per operation.

The older synthetic ProductionShape controls above retain their original
unit of one request per operation. Their batch sizes carry different amounts
of work. Historical timings of manually retained contexts cannot serve as
baselines for the new public calls.

### Public API migration smoke run

On 2026-12-15 the migration based on `ccae5495` ran on an Apple M1 Max
with Go 1.27.3, darwin/arm64, GOMAXPROCS=1 and GOGC=100. The ordinary
test binary ran with `-test.run='^$' -test.cpu=1 -test.benchmem` and
`-test.benchtime=10x` for the public reuse comparisons. The build, batch
shape and Between experiment checks used 1x. The scale screen completed
all six 10,000-entry cases. The larger matrix was interrupted and is excluded.
These short samples verify the harness and are unsuitable for regression
decisions. The benchmark comments identify representative cases.

| ProductionJoin, 100 conditions | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| 100 individual calls | 9,632,183 | 1,418,249 | 2,003 |
| One batch | 1,430,079 | 626,769 | 2,141 |

The Lossy All runtime control extracts its per-batch loop to keep the
budget matrix readable. The 10x smoke check for Budget100/Repeated/Batch=100
on M1 Max, Go 1.27.3, GOMAXPROCS=1 and GOGC=100 reported 8,525 ns/op,
0 B/op and 0 allocs/op. This is a harness check only.

## House radius

This is the current geographic counterpart of the public UUID benchmark.
See [shared radius postings](geo-postings.md) for updated measurements.
The original run used the engine from 1a05ec28. Both schemas use the same dump
and deterministic Fresh streams. The historical store-wide comparison
below used different data and cannot serve as a before/after timing.

There are no addresses in the dump. For each of 25,911 buyers sort their
distinct modifiers by decreasing buyer count, breaking ties by UUID.
Sort buyers lexicographically by those lists with UUID as the last tie
breaker. Split into consecutive groups of the target occupancy, with one
possibly smaller tail. This puts similar offers together and can understate
coverage growth relative to unrelated residents. These are synthetic
scenarios, not estimates of actual occupancy or geography.

Cycle the homes across four synthetic cities and eight districts per city.
Residents have stable, distinct point offsets (PCG 1234,7919). Centers are
over 90 m apart. Each modifier covers the union of the 30 m circles of the
homes containing at least one original buyer. Keep the first occurrence of
each home, modifier, store, weekday, slot type and interval tuple. A buyer
can gain offers from neighbors. All residents of a home have the same
eligibility for the same offer and time. The absent-buyer control uses a
point outside all cities. Generating data and projecting queries are untimed.

Run on the commit introducing this section with RULEIX_PRODUCTION_DUMP set.
Apple M1 Max, darwin/arm64, Go 1.27.3. Measure one process at a time.
The timed binary includes production files and the public fixture tests,
with the same heapAlloc helper as the full suite. Diagnostics run separately.

```sh
export GOMAXPROCS=1 GOGC=100
go test -run '^TestHouseRadius' -count=1 -v .
go test -run '^$' -bench '^BenchmarkProductionBatch$/^Fresh$/.*/^100$' -benchtime=10000x -benchmem .
go test -run '^$' -bench '^BenchmarkProductionHouseRadius$/.*/^Fresh$/.*/^100$' -benchtime=10000x -benchmem .
go test -run '^$' -bench '^BenchmarkProductionHouseCost$/.*/^(Build|Retained)$' -benchtime=12x -benchmem .
go test -run '^$' -bench '^BenchmarkProductionHouseCost$/.*/^Peak$' -benchtime=1x -benchmem .
```

Repeat mixed and all cost probes twice more. Tables use the median of
three per-run metrics for those cases. The other cohorts have one run.
Times in µs per 100-offer request. The mean includes destination reset
and timing overhead. Quantiles measure Search itself. All mixed searches
used preallocated outputs and reported zero bytes and allocations per call.

| Residents | Mean | p50 | p95 | p99 | p99.9 |
| --- | ---: | ---: | ---: | ---: | ---: |
| UUID | 12.43 | 12.17 | 16.83 | 19.29 | 36.42 |
| 10 | 447.07 | 432.96 | 593.67 | 784.29 | 2659.71 |
| 30 | 341.84 | 333.67 | 427.42 | 554.38 | 1874.04 |
| 50 | 315.57 | 309.58 | 389.46 | 497.46 | 1686.88 |
| 100 | 280.74 | 275.58 | 341.83 | 440.96 | 1429.58 |
| 200 | 246.11 | 241.0 | 298.62 | 393.96 | 1185.5 |

Build reuses a builder. Peak measures the HeapAlloc increase for one
cold build with GC disabled, excluding fixture storage. This is a heap
upper estimate for the normal GC policy, not RSS. Retained measures
the post-GC delta for 12 live indexes divided by 12.

| Residents | Build ms | Allocated B | Allocations | Peak B | Retained B |
| --- | ---: | ---: | ---: | ---: | ---: |
| UUID | 121.45 | 2743810 | 25457 | 6364240 | 1856640 |
| 10 | 47.08 | 10362836 | 3669 | 10620984 | 1855419 |
| 30 | 34.03 | 7487406 | 3665 | 7745592 | 1339325 |
| 50 | 30.44 | 7413687 | 3666 | 7671864 | 1265596 |
| 100 | 25.69 | 6234031 | 3664 | 6492216 | 1167283 |
| 200 | 22.02 | 4612004 | 3662 | 4870200 | 1068987 |

Cohorts retain the UUID classification. An empty buyer/store intersection
can become a hit through a neighbor. Mean time in µs follows.

| Cohort | UUID | 10 | 30 | 50 | 100 | 200 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| tiny | 8.58 | 445.24 | 327.31 | 320.93 | 288.21 | 256.31 |
| medium | 12.92 | 430.22 | 338.63 | 317.75 | 281.47 | 243.12 |
| broad | 14.5 | 387.38 | 323.5 | 297.44 | 263.38 | 233.63 |
| zero | 1.36 | 162.01 | 142.47 | 136.93 | 133.14 | 129.05 |
| storezero | 1.42 | 1.41 | 1.44 | 1.46 | 1.4 | 1.43 |
| slotzero | 1.33 | 1.23 | 1.28 | 1.26 | 1.26 | 1.28 |
| intersectzero | 2.82 | 56.17 | 50.6 | 46.74 | 45.0 | 43.24 |

TestHouseRadiusDump checks every original row, disjoint homes, modifier
identity and ordered results against independent scans. Links count
buyer/modifier pairs before store and time filtering. Eligible counts
those modifiers per buyer averaged over the 6,400 mixed bank offers.
Hits and returned IDs are totals across that bank. The shortest exact
posting per offer before reuse averaged 6.08 IDs for UUID and 87.65
for all home cases. The last column counts actual circle tests per
100-offer Fresh request in a separate instrumented 10,000-request run.

| Residents | Homes | Rows | Links | Eligible | Hits | IDs | Circle tests |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| UUID | — | 96630 | 96630 | 6.08 | 526 | 624 | — |
| 10 | 2592 | 25980 | 259791 | 17.75 | 987 | 1779 | 36920 |
| 30 | 864 | 19602 | 587871 | 37.03 | 1463 | 3747 | 27240 |
| 50 | 519 | 17931 | 896121 | 56.11 | 1835 | 5615 | 24563 |
| 100 | 260 | 15873 | 1586321 | 93.36 | 2393 | 9249 | 20886 |
| 200 | 130 | 13854 | 2764748 | 157.09 | 2851 | 15302 | 17050 |

All five indexes built a packed BVH. Counters at geoCircle.contains and
geoTree.search, reset after warmup, found no full-tree searches. All
filters exact postings and follows each candidate's circle list. At 50
residents a modifier spans up to 61 homes. The 10,000-request mixed CPU
profile (pprof tagfocus phase=search, focus Search or searchBatch) spent
50.8% cumulatively in projectedCircle and 12.4% in geoTree.matches.
Fewer house links per modifier help even as the result count increases.
The 25.4× gap at 50 residents includes different eligibility, loss of a
selective UUID posting and repeated circle checks. It is not a standalone
distance-computation benchmark.

## One radius per store

Historical fixture through 1a05ec28. Run its commands at that revision.

The opt-in BenchmarkProductionStoreRadius uses the original dump and
BenchmarkProductionBatch/Fresh request stream. It replaces only the buyer
Include with WithinRadiusBy. Each shop owns one center and one radius.
Keep the first occurrence of each (modifier ID, store, weekday, slot type,
activity interval, slot interval) tuple. The 96,630 input rows become 1,447
conditions for the same 1,447 modifier IDs at 29 stores. Different modifiers
at one store must remain independently returnable. No location or buyer
identity from the dump is published.

The dump has no coordinates. Place each distinct buyer and store in a
synthetic rectangle using PCG(1234,7919) in first-appearance order. For
each store count its k distinct buyers. Put the radius halfway between
the kth and next nearest of all 25,911 synthetic buyers, or one meter
past the last buyer if everyone qualifies. The resulting radii span
606–4,221 m. This preserves the per-store buyer count, not the identity
of buyers or the overlap between stores. All modifiers for the same
store inherit that circle, even if they had different customer lists.
Actual business eligibility and demand require real coordinates and
store radii. Deployment would supply the store circles directly.

One buyer point is shared by the 100 offers in each request. Request
generation, calibration, grouping and translation to typed rows happen
outside the timers. The index receives no customer UUID. A synthetic
absent customer maps to a point outside the city. Cohorts are selected
by the original UUID distribution. An absent customer/store intersection
can become a real hit after the substitution. Use TestStoreRadiusDump
with RULEIX_PRODUCTION_DUMP to verify counts and compare ordered results
on the 6,400 mixed bank offers with a separate great-circle scan.

### Reproduction and measurements

M1 Max, Go 1.27.3, darwin/arm64, GOMAXPROCS=1, GOGC=100, library
e3424c7f, the fixture in this section's commit. Set RULEIX_PRODUCTION_DUMP
to the original snapshot. Run each schema separately in ABBA order.
Use the following selectors with `go test -run '^$' -benchmem`.

- Search at `-benchtime=10000x` with
  `-bench '^BenchmarkProduction(Batch|StoreRadius)$/^Fresh$/.*/^100$'`.
- Build and live heap at `-benchtime=12x` with
  `-bench '^BenchmarkProduction(Dump(Build|Retained)Probe|StoreRadius(Build|Retained))$'`.

Medians of two processes per schema. The original UUID control and
new store variant share the timed loop. Times below are µs per fresh
request. Coverage and matches per offer are measured during warmup over
the original bank, before random walks. Every Search cohort reported
0 B/op and 0 allocs/op with reused output buffers.

| Cohort | Mean UUID → radius | p99 UUID → radius | Bank hit % | Bank matches/offer |
| --- | --- | --- | --- | --- |
| mixed | 13.94 → 361.46 | 23.79 → 1190.31 | 8.22 → 13.64 | 0.0975 → 3.129 |
| tiny | 9.23 → 360.59 | 12.63 → 1187.06 | 3.31 → 12.31 | 0.0331 → 2.730 |
| medium | 14.77 → 377.31 | 18.67 → 1235.69 | 9.61 → 14.96 | 0.115 → 3.451 |
| broad | 17.02 → 363.27 | 23.69 → 1227.25 | 12.69 → 14.85 | 0.158 → 3.572 |
| zero | 1.40 → 357.16 | 1.48 → 1185.27 | 0 → 0 | 0 → 0 |
| storezero | 1.47 → 1.38 | 1.60 → 3.27 | 0 → 0 | 0 → 0 |
| slotzero | 1.33 → 1.23 | 1.50 → 2.04 | 0 → 0 | 0 → 0 |
| intersectzero | 2.87 → 31.72 | 3.27 → 57.65 | 0 → 4.89 | 0 → 0.502 |

| Cost | UUID | Store radius |
| --- | ---: | ---: |
| Input conditions | 96,630 | 1,447 |
| Build ms | 114.23 | 2.03 |
| Allocated B/build | 2,744,258 | 769,674 |
| Allocations/build | 25,447 | 3,639 |
| Retained B/index | 1,859,662 | 198,095 |

On mixed requests the average latency ratio was 25.9×. The number of
results per bank offer rose 32×. The outside-city miss cost 357 µs
despite an empty output. CPU profiles at 10,000 mixed requests with
`-cpuprofile` and `go tool pprof -tagfocus=phase=search -top` showed
1.76 s in Roaring binary search out of 3.11 s of listed Search samples.
The equality-first multiword path checks residual postings before Geo.
The original customer posting is no longer available as a selective anchor.

Run the identical store-radius fixture at d27ef12d and e3424c7f in
ABBA order, 10,000 fresh mixed requests per process. The medians were
362.18 and 357.65 µs. Roaring binary search was also the largest CPU
sample at d27ef12d (1.80 s). The large difference between schemas
already exists without Build-time candidate preparation. These data
do not establish a general slowdown for a standalone radius check.

[Adaptive All order](all-batch-order.md#production-controls) repeats
both workloads against 78fab1e2 with the same inputs and oracle.
[Spatial index selection](geo-grid.md#production-workloads) repeats them
against 3c0dc627 under both forced grids and the adaptive planner.
