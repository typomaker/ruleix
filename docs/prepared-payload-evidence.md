# Prepared posting payload evidence

This intermediate comparison is not final acceptance of the full short-lock
goal. Before: 6dcd7342c71276216ee75fd8bbaea78ef41c455a. Prepared payloads:
8889d668d92073c1e30c035bf848d640ecc5073e. Private-destination COW normalization:
ae3c196d0b3c9858e1a24a509ee7ec29b85ff777 (production source hash verified against
the measured binary sources). Keep the two candidates distinct.

Environment: Apple M1 Max, 64 GiB, darwin/arm64, Go1.27.3. Production update
controls use GOMAXPROCS=4, 5M constraints plus one wildcard probe ID, patch16,
alternating changed activity bounds, 20 writes, 25ms arrival cadence and three
reader goroutines. Each exact leaf runs in a separate process. Revision order
is before/after/after/before/before/after, with no compilers/tests/profilers
running during timing. A requested 40 writes/s overloads both revisions.

## Production update/Search results before normalization

The table contains medians of three per-process statistics, not pooled
percentiles. Histogram percentiles round upward by at most 3.125%; observed
maxima are exact per process. Probe and public rows are different experiments.

| Control | Before | Prepared payloads |
| --- | ---: | ---: |
| Diagnostic write hold p50, ms | 60.817 | 51.380 |
| Diagnostic observed write hold max, ms | 62.732 | 52.845 |
| Public Upsert p50, ms | 67.109 | 62.915 |
| Public busy Search p50, ms | 67.109 | 6.029 |
| Public busy Search p99, ms | 73.400 | 65.012 |
| Public observed busy Search max, ms | 71.732 | 64.643 |
| Public busy Search calls/s | 45.68 | 98.19 |
| Achieved writes/s | 14.92 | 16.00 |

Moving real posting work outside the Search lock creates more reader windows.
The remaining roughly 51ms hold is still long. These are patch16 measurements,
not final acceptance across all patches, schema families or maintenance paths.
Contended B/op includes reader work; more completed reader calls mean its change
cannot be interpreted as isolated Upsert allocation growth. Final isolated
allocation, retained/peak and broader Search gates remain required.

## Idle controls and the retained-memory investigation

The existing idle public Search/retained/refresh-peak controls ran with three
interleaved 200ms samples per revision, GOMAXPROCS=1. Allocations per Search are
unchanged for all 22 selected leaves. Short-run apparent slowdowns were +2.56%
for equality/16, +2.51% for exclusion/16 and +4.16% for exclusion/100. Longer
rechecks/profiles are required before attributing or accepting these changes.
No Search regression is intentionally accepted.

Retained composite indexes (4096 IDs, five indexes/process) increased from
262,539 to 263,531 B/index, medians of three samples. Ordinary refresh sampled
extra peak changed 187,288 to 189,720 B, unique compact bounds 3,353,608 to
3,353,016 B. Peak sampling can miss maxima and includes GC; it is not latency.
The retained increase was investigated, rather than accepted.

A diagnostic harness writes the live heap with 64 indexes, input and builder
kept reachable, two GCs and memprofilerate=1. Both source revisions use the
identical harness. Profile deltas localize the extra allocations to Roaring
container-directory growth and array containers: appendContainer contributes
+256KiB, with offsetting clone allocations; arrayContainer.clone contributes
+78.44KiB, partly offset by lower iadd allocations. Raw ordered node allocation
moves between constructors and preparation and cancels in the aggregate.

Source inspection confirms two differences from native Clone: New.Or grows
its container-directory slices by append and leaves the destination non-COW;
later aggregation can copy its unmarked containers. The correction marks and
clones only the private destination. This trims its directory and enables COW
sharing while never writing published source ownership flags. Standalone source
immutability and concurrent preparation tests now assert destination COW too.

After correction, three interleaved retained samples are 262,731 B/index before
and 262,722 B/index corrected, with overlapping ranges (262,712..262,731 and
262,712..262,827). No savings are claimed. The repeated live-heap profile has
essentially balanced retained allocations: excess arrayContainer.clone storage
is gone and directory allocations balance old clone/iadd storage. This removes
the measured roughly 1KB increase on this fixture; integrated 5M retained/peak
and all Search gates remain open.

## Normalized candidate rechecks

The complete short idle controls were repeated against ae3c with the same
interleaved order and parameters. Search allocation counts remain unchanged.
The three previously apparent slowdowns were also rechecked independently
with six interleaved 1s samples per revision:

| Idle Search case | Before ns/op | Normalized ns/op | Exploratory rank-sum p |
| --- | ---: | ---: | ---: |
| equality/16 | 6555.5 | 6535.5 | 1.0000 |
| exclusion/16 | 17010.5 | 17052.0 | 0.6991 |
| exclusion/100 | 74657.0 | 75761.0 | 0.1320 |

These longer samples do not establish a repeatable causal regression. They are
not an equivalence proof; the final integrated Search performance gate remains
open. Short normalized controls give 6522/6518, 17110/17099 and 75742/75984 ns/op
respectively, showing why a short apparent difference is not causal evidence.

Three isolated 5M patch16 changed pairs, 20 writes, GOMAXPROCS=4, have Upsert
p50 61.866/60.817ms, 10,519,007/10,093,696 B/op and 16,663/15,039 allocs/op.
There are no concurrent readers in the measured update region; these allocation
numbers can be attributed to update work, unlike the contended control.

The repeated full retained control gives 262,712/262,722 B/index. Sampled extra
refresh peaks are 187,288/191,384 B on ordinary data and 3,353,608/3,359,176 B
on unique compact bounds. Small additional transient header allocations remain;
retained-data growth from the initial snapshot construction is removed. Initial
4096-ID Build/Upsert/Sync allocates 2,163,956/2,197,412 B and 28,175/30,123
objects per index: private Clone adds temporary bitmap headers/directories to
preserve source ownership and final sharing. This is measured initialization
cost, not a Search allocation or accepted final budget. The update-focused and
live-heap profiles identify the affected Roaring allocations; final broad
initialization/maintenance/5M retained/peak acceptance is still required.

## Remaining CPU bottleneck

Paired CPU and allocation profiles use exactly 100 isolated patch16 updates at
5M, GOMAXPROCS=4, memprofilerate=16384. Focus on the
runResourceProductionUpdates stack to exclude initial population. Profiled
wall times are not canonical latency measurements. Update-focused samples for
8889 contain about 4.96 CPU-seconds in Upsert, including 4.35 in
prepareMutableSearch and 4.15 in Bitmap.Checksum. The before profile likewise
shows Checksum as the dominant work (3.95 CPU-seconds). These totals are across
100 updates, not per-update wall time.

The next implementation step is source-only fingerprint preparation for
immutable current/prepared postings before the write lock. Slot renaming and
any fitting that mutates cached contents must invalidate affected fingerprints.
This does not replace the required dirty metadata/inverse-column integration;
full global compilation cannot remain the final ordinary update algorithm.

## Reproduction and artifacts

Use compare-prepared.py with the exact before/after binaries, --size 5000000,
--batch 16 --operation changed --load readers --iterations 20 --samples 3.
For diagnostic hold/wait, build both with publication-probe.patch and
publication-probe.go.txt and add --probe. For idle controls use the existing
upsert-contention/controls.py. Recheck the three named Search leaves with
repeat-search.py --case selectors and six interleaved 1s samples.

For CPU/alloc profiles select exactly
BenchmarkResourceProductionContention/5000000/16/changed/isolated with
-test.benchtime=100x, -test.cpuprofile, -test.memprofile and
-test.memprofilerate=16384. Filter pprof by runResourceProductionUpdates.
For retained profiles copy retained-profile.go.txt into each source worktree as
resource_retained_diagnostic_test.go; select BenchmarkSyncRetainedDiagnostic,
-benchtime=1x -test.memprofilerate=1 and set RULEIX_RETAINED_PROFILE to the output
heap path. The file is written while all 64 indexes are still reachable.

[Raw process metrics](experiments/resource-updates/prepared-payload.jsonl),
[source/environment metadata](experiments/resource-updates/prepared-payload-metadata.json)
and [profile summaries](experiments/resource-updates/prepared-payload-profiles/)
are archived. Raw profiles/logs remain under /tmp/ruleix-resource-evidence.
The source-only payload checkpoint passed full tests/race/lint and 98.62%
changed executable-line coverage. Destination normalization passes full normal
tests, focused source/payload/model/concurrency race tests and lint; its two
added executable statements are covered. The complete goal stays active.
