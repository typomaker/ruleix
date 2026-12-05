# Public production request benchmark

## Purpose and current status

The primary benchmark is `BenchmarkProductionBatch`. It calls only public
`Index.Search(conditions, found)`, once per complete request. The measured
call includes private context acquisition, planning, matching, ordered output
appends and context release. No `SearchOne`, `TestLocal`, experimental strategy
selection or separately timed per-offer loop is involved.

This task modernizes measurement and removes redundant dispatch flag
initialization; matching semantics remain unchanged.
The comparison baseline is pre-cardinality `8f71207`; candidate production is
`fe3e041` (the measured search implementation from `78fd967`, plus comments).
Both are compiled with identical current test fixtures. See
[the runner](experiments/public-production/README.md).

The original dump has been recovered from iCloud trash after finding its old
Downloads filename in local command records. It contains 96,630 rows and has
SHA-256 `ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
The source is preserved; a verified 0600 working copy lives at the ignored
`.codex/data/production-dump.json`. No raw production rows are checked in.
See [recovery evidence](experiments/public-production/evidence/input-recovery.json).
Actual interleaved measurements are now in progress; synthetic smoke runs
remain separate and do not substitute for production evidence.

## Exact workload

The input dump provides the index, field values and initial customer/offer
bank. Historical `productionDumpRequests` selects up to 64 distinct customers,
spreading seeds across dump rows. Each bank request supplies 100 offers,
one customer, a fixed activity point, and observed store/slot combinations.
The activity point is the latest activity start in the snapshot; slot points
are interval midpoints truncated to seconds. Input/schema are unchanged.

The main `Fresh` stream builds a graph over each buyer's 100 bank offers.
An edge connects different offers when 1–3 of these four fields change:
store UUID, weekday, slot type, slot time. A fixed-seed PCG chooses a buyer,
starting offer and random walk of 100 offers. Customer/activity stay constant
inside the request. All complete offer combinations come from that bank;
the generator does not invent timestamp nonces or change indexed fields to
manufacture uniqueness. Dedicated miss cohorts deliberately transform keys
as in the historical workload before constructing the stream.

Every generated complete batch is fingerprinted. Previously submitted batches
are rejected and redrawn, across chunk boundaries as well as within a chunk.
If the observed domain cannot supply another batch, generation fails explicitly
rather than silently repeating or inventing a field value. Individual values
and offers may repeat, including within a batch. Those repetitions represent
real shared search work and cache opportunities. Only the complete batch must
be new. Short finite-domain prefixes are measured in `Repeated`, not forced
through an impossible million-unique-prefix requirement.

The random walk is a reproducible stress distribution over observed offers,
not a claim to reproduce production request frequencies. It can change offer
multiplicity and the proportions of empty/nonempty results. Oracle digest
summaries record those proportions; historical traffic results are not directly
comparable to this stream. Both compared revisions receive the same sequence.

| Mode | Workload |
| --- | --- |
| Fresh/mixed | New 100-offer batch each call; original selected buyer bank |
| Fresh/tiny, medium, broad | Buyers with 1–3, 5–8, 9–16 distinct modifier IDs |
| Fresh/zero | Deliberately absent customer key |
| Fresh/storezero, slotzero | Deliberately absent store or slot-type key |
| Fresh/intersectzero | Globally present keys, empty buyer/store intersection |
| Repeated | Cycle the same historical bank, with prefix lengths 0/1/5/15/100 |
| Repeated stress controls | Rotated, identical, unrelated, partial and alternating offers |

Unrelated/partial deliberately mix buyers; alternating changes customer
presence. These stress cases are not described as the one-customer main stream.

## What one operation means

- Index rows: 96,630 in the original snapshot, independent of operation count.
- Fresh batch width: 100 conditions submitted in one public call.
- One benchmark operation: one complete public request.
- `-test.benchtime=1000000x`: one million requests, therefore 100 million
  conditions per process. It does not create a million-row index.
- The long control uses two A/B/B/A/A/B cycles: six samples per revision.
  Percentiles are computed per process; run percentiles are never pooled.

The benchmark reports Go ns/op, bytes/op, allocations/op, p99 and p99.9 per
request, row count, conditions/request and the count of unique Fresh batches.

## Timing and memory accounting

The index, bank, graph, output buffers, sample array and request chunk are
prepared outside measurement. Each offer has independent output backing
storage. Two complete passes over the bank establish the maximum output length
and warm the public API. All submitted offers belong to that bank, so this
maximum bounds each destination without reserving the entire index per offer.
Buffers are then reserved uniformly to that bound outside timing; the bound is
reported as output-capacity/offer. Every call still acquires/releases its own
private context. No context is kept across public calls by the harness.

At most 256 requests are generated at once with the benchmark timer stopped.
Search then runs on that chunk with output lengths reset between requests.
A preallocated duration array stores exactly one sample per operation; it
cannot grow inside timing. There is no per-offer result-copy helper and no
per-request sample allocation. The SHA fingerprint set is generator memory;
it grows with the run and is excluded from search allocation accounting.

Go ns/op includes output-length resets, loop and clock/sample bookkeeping.
Percentile samples surround the public Search call. Generation, graph walks,
fingerprints, verification, sorting, loading and Build are excluded. Timer
stops occur once per chunk, not once per request. Generator activity can still
influence GC/cache state; identical harnesses and interleaving are essential.
These are elapsed-time measurements on a development machine, not server SLOs.

CPU profiles label chunks with `phase=search` and generation separately.
Use `pprof -tagfocus=phase=search` to inspect search CPU. Allocation profiles
include process setup and generation; stack attribution, not total profile
allocation, must distinguish them from search. B/op and allocs/op are the
benchmark timer's search measurements.

## Correctness and compatibility

An independent oracle scans original rows grouped only by customer. It checks
equality, activity and slot containment, deduplicates modifier IDs and sorts
by first occurrence in the original dump. It does not call another index API
or use postings, caches, cardinality estimates or execution descriptors.

The oracle checks 128 Fresh requests per primary cohort and every Repeated
bank request at every measured prefix length. Destinations alternate between
empty and sentinel-prefixed buffers. It checks exact order, multiplicity,
preserved prefixes and the boolean indicating newly appended matches.
Workload and ordered-result digests must match across both compiled versions
before any timed comparison begins. Dump identity and fixture/source/binary
hashes accompany the evidence.

Normal tests also use a small in-memory fixture with duplicate IDs, UUID values
out of insertion order, boundary matches and missing customer/activity cases.
The stream test checks determinism, 1–3 field changes, use of observed offers,
1,024 unique batches and explicit Repeated cycling without needing private data.

The former production Local request differential test now uses the public
API and scalar oracle. The synthetic `BenchmarkProductionShapeSearch` and
Lossy counterpart also call public Search, with one/100-condition repeated
controls. Their new results cannot be compared directly to old long-lived
Local timings. Internal context-retention probes remain separately named
`BenchmarkLegacyProductionDump*`; they diagnose private lifetime mechanics
and are not production request performance baselines.

## Evidence and remaining work

A degenerate synthetic smoke fixture that varied only store keys correctly
failed Fresh store-miss/intersection setup: replacing store keys collapsed all
neighbor changes. This is a workload-domain failure, not a search regression;
no invented timestamp workaround or repeated-batch fallback was added.
A varied synthetic fixture exercises all primary cohorts. It is not the
original production dump, and its timings are not production speedup evidence.

The next required step is to supply the original dump path, run both oracle
binaries, the interleaved matrix and short controls, and the million-request
long control. Confirmed differences require focused baseline/parent/candidate
profiles and investigation under project governance. Until those runs finish,
there is no new production performance or no-regression claim from this task.

## Checkpoint verification

`go test ./...`, including examples, and `go vet ./...` pass. The compatible
Go1.27 linter v2.14.0 reports zero issues using the unchanged configuration.
The initial harness checkpoint changes no production executable lines. The
dispatch mitigation adds/modifies two executable lines, both covered (100%)
against `23019df`. Python scripts parse successfully, the immutable common
fixture hashes match the final sources, and the original-dump guard rejects
the toy snapshot before measurements.

Both frozen production revisions pass the final shared oracle against the
varied 2,432-row toy fixture. Workload/result digests match for all Fresh and
Repeated cohorts and measured prefixes. The final smoke also executes Fresh
and Repeated 100-offer calls and a one-offer control, at 1,000 operations.
These checks validate harness compatibility, not real production throughput.

Synthetic 38,098-row public controls use Go1.27.3, Apple M1 Max,
GOMAXPROCS=1, GOGC=100, 500ms x3, two alternating query dates. Medians:

| Control | ns/request | B/request | Allocations/request |
| --- | ---: | ---: | ---: |
| Exact, one condition | 96,480 | 14,346 | 22 |
| Exact, 100 conditions | 285,146 | 155,839 | 126 |
| Lossy, one condition | 75,225 | 41,541 | 32 |
| Lossy, 100 conditions | 231,355 | 127,062 | 119 |

The Lossy budget is 320,895 bytes. These are new public-call checkpoints,
not before/after speedup measurements. They include cold per-call query/cache
admission and must not be compared to the former warm Local nanoseconds.
An initial synthetic helper fixed the one-condition case to the first date;
it was corrected to rotate both original dates before recording this table.
Raw logs, failed protocol checks, binary/source identities and verification
are in [the evidence directory](experiments/public-production/evidence/provenance.json).

Historical experiment scripts must be run with their pinned fixture revision;
the old `/Local`, `/Index`, `/Auto` benchmark paths no longer describe the
primary public harness. The new runner rejects successful Go exits without
benchmark samples, preventing an outdated pattern from silently passing.

## Production dispatch mitigation under verification

Actual-data focused controls reproduce 1.46%/2.19%/1.63% slower unrelated
100/15/5-condition requests at `fe3e041` versus `8f71207`, six samples per
binary at 200,000 calls. The preceding production parent `7ef9073` likewise
reproduces 1.43%/2.22%/1.21% differences. Allocation counts do not increase.
The five-condition empty-intersection review changes +1.87% (p=0.041).
The million-new-request mixed control stays neutral at +0.10% (p=0.818).

Paired CPU and allocation profiles cover original/parent/candidate sources.
The affected short path uses compiled batch masks, bypassing All ranking.
Entry assembly shows the added unconditional single-query flag calculation
and store also clobbering the existing length-comparison flags, requiring a
second comparison before short dispatch. This identifies added work; it does
not establish that those instructions alone explain the entire timing delta.

The selected mitigation sets singleQuery only for one-condition requests in
the existing short branch. Recycled/new contexts already supply false, so
multi-condition calls need no repeat initialization. Pool size, plan admission
criteria, single-condition savings and public search semantics are preserved.
This correction remains under investigation until paired repeats, profiles,
assembly checks and complete validation establish its measured effect.
