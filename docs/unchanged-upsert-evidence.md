# Unchanged Upsert evidence

Before: 6b66d1f1a2cba35f83551b77d9ea4aad0dbd0195. After:
6cf60f1cec15c1d95ab7de56bbd783cb6d2c534a. This staged implementation skips
publication and checksums for unchanged unobserved, unlimited batches.
Inspect and MemoryLimit publication remain coarse. Inverse attachment and
incremental compilation are not complete; the full goal remains active.

M1 Max, 64 GiB, darwin/arm64, Go1.27.3. Production-shaped data has 5M
constraints plus the wildcard probe ID. Each exact leaf runs in a separate
process, GOMAXPROCS=4, 20 updates, normal default GC, three interleaved pairs
in before/after/after/before/before/after order. No concurrent compilers, tests,
profilers or other timed jobs run during comparisons. Readers use three workers;
updates request 25ms arrival spacing. Histograms round upward by <=3.125%.
Tables report medians of per-process statistics, not pooled percentiles.

## Unchanged batches

| Patch IDs | Isolated Upsert p50 before/after, ms | Isolated B/op before/after | Allocs/op before/after |
| --- | ---: | ---: | ---: |
| 1 | 51.380 / 0.03481 | 4,553,022 / 10,408 | 13,177 / 163 |
| 16 | 51.380 / 0.07373 | 4,579,837 / 37,216 | 13,427 / 413 |
| 256 | 52.429 / 0.83560 | 4,927,813 / 385,192 | 14,689 / 1,675 |

| Patch IDs | Contended Upsert p50 before/after, ms | Busy Search p99 before/after, ms | Observed busy Search max before/after, ms |
| --- | ---: | ---: | ---: |
| 1 | 54.526 / 0.2499 | 27.787 / 6.291 | 52.845 / 6.373 |
| 16 | 53.477 / 0.3277 | 28.312 / 6.160 | 50.058 / 6.426 |
| 256 | 57.672 / 1.2120 | 24.117 / 6.554 | 53.260 / 8.563 |

The candidate meets the requested cadence; the baseline is overloaded. First
updates do not wait for an arrival interval, so observed throughput can exceed
40/s slightly. Reader sample counts and active window durations differ: these
maxima are observations, not equal-exposure worst-case bounds or an SLO.
Contended B/op includes reader allocations and cannot isolate Upsert allocation.
No direct mutex diagnostic overlay is used in these public comparisons. Tests
prove an unchanged Upsert completes while a Search read lock remains held.
The speedup removes both publication and CPU/allocation work; Search tail
improvement must not be attributed exclusively to mutex wait time.

## Real-change control and investigation

For patch16 changed input, isolated Upsert p50 is 62.915ms on both revisions,
with 10,094,232/10,095,556 B/op and 15,061/15,063 allocs/op. The small extra
transaction traversal is outside Search publication. Its transient allocation
cost is retained within the approved priority of reducing Search interference;
no retained user-data copy or Search allocation increase is introduced. This checkpoint does not
claim faster changed updates or a completed dirty compilation implementation.

The initial 20-update contention series shows an apparent worsening: Upsert p50
67.109/77.595ms, Search p99 27.263/31.982ms, observed max 62.955/99.720ms.
Do not hide that result. Three new interleaved pairs of 100 changed updates
recheck it with longer steady-state exposure:

| 100-update real-change control | Before | After |
| --- | ---: | ---: |
| Upsert p50, ms | 69.206 | 67.109 |
| Busy Search p99, ms | 31.457 | 29.360 |
| Observed busy Search max, ms | 84.204 | 64.422 |

The short apparent regression is not reproduced as stable causal degradation.
This does not prove equivalence or assign every tail to GC. No Search regression
is intentionally accepted, and final integrated Search gates remain open.

Separate paired CPU/alloc profiles use 100 changed updates with three readers,
GOMAXPROCS=4 and memprofilerate=16384. Focusing on runResourceProductionUpdates
excludes initial construction and other reader goroutines. Checksum sampled CPU
is about 4.00/4.06 seconds; total Upsert sampled CPU is 4.93/5.03 seconds.
The sampled allocation breakdown remains dominated by private posting directory
clones and container unions, consistent with the isolated allocation control.
Profiles do not identify a new cause for the short wall-time outliers. Old large
checksums still dominate changed-update CPU and remain work for the active goal.

## Idle Search and memory controls

Three interleaved 200ms samples cover all 22 public/compact Search leaves with
GOMAXPROCS=1. Allocation counts are unchanged. Short apparent timing increases
are compact/one +3.12%, compact/broad +1.55% and lossy/16 +2.47%. Six 1s samples
per revision recheck these exact leaves:

| Case | Before ns/op | After ns/op | Exploratory rank-sum p |
| --- | ---: | ---: | ---: |
| compact/one | 817.15 | 843.65 | 0.3939 |
| compact/broad | 245230.5 | 246223.5 | 0.5887 |
| lossy/16 | 1491771.0 | 1488919.0 | 0.8182 |

These comparisons do not establish stable causal slowdowns; overlapping noisy
samples and a nonsignificant exploratory test are not equivalence proofs.
Retained 4096-ID indexes are 262,731/262,712 B/index, medians of three samples.
Ordinary sampled extra peak is 191,504/191,472 B; unique compact bounds are
3,359,248/3,359,264 B. Tiny differences are noise, not memory savings claims.
No persistent Index field or user-data copy is introduced by this checkpoint.
Final attached-inverse metadata, capacity and 5M memory gates remain required.

## Verification and reproduction

Full tests and full race pass (root 19.630s and 168.052s). Coverage is 63/63
changed executable lines; a subsequently added large-posting no-checksum test
also passes under race. Lint reports zero issues. The design and invariants are
in [unchanged Upsert](unchanged-upsert.md).

Use resource-updates/compare-prepared.py with the exact source binaries,
--size 5000000 --batch 1/16/256 --operation unchanged --load isolated/readers,
--iterations 20 --samples 3. Real-change rechecks use --batch 16 --operation
changed --load readers --iterations 100 --samples 3. Idle controls use
upsert-contention/controls.py and repeat-search.py with the three cases above.
CPU/alloc profiles select the same changed/readers leaf with -test.benchtime=100x,
-test.cpuprofile=FILE, -test.memprofile=FILE and -test.memprofilerate=16384;
inspect them with go tool pprof -focus=runResourceProductionUpdates.

[Raw 240 process/case records](experiments/resource-updates/unchanged-upsert.jsonl),
[source/environment metadata](experiments/resource-updates/unchanged-upsert-metadata.json)
and [paired focused profiles](experiments/resource-updates/unchanged-upsert-profiles/)
are archived. Raw logs remain under /tmp/ruleix-resource-evidence/unchanged-upsert.
No measurement here completes inverse integration, dirty metadata, maintenance
or the complete final acceptance matrix.
