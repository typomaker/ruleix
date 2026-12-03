# Fingerprint preparation evidence

Before production: 4ef75ab002acb32e423caa0c6f1ebbaa2a813c11, equivalent to
ae3c196 for production Go sources (the intervening commit changes documentation
and benchmark comments). After: fc539388349ae23ddeb74da260cf087524d982e6.
This checkpoint moves large checksums before the Search write lock. It does not
complete dirty metadata, inverse integration or the full acceptance matrix.

Environment: M1 Max, 64 GiB, darwin/arm64, Go1.27.3. Production update runs use
GOMAXPROCS=4, 5M constraints plus the wildcard probe ID, patch16 changed bounds,
20 writes and three readers. Each exact leaf is a separate process. Three pairs
alternate before/after/after/before/before/after. Timing runs have no concurrent
compilers, tests, profilers or other benchmarks. Diagnostic and uninstrumented
binaries are kept separate.

## Publication and public latency

Medians of three per-process statistics; they are not pooled percentiles.
Histograms round percentiles upward by <=3.125%; per-process observed maxima
are exact. Both revisions are overloaded by the requested 40 writes/s cadence.

| Control | Before | Fingerprint preparation |
| --- | ---: | ---: |
| Diagnostic write hold p50, ms | 51.380 | 2.228 |
| Diagnostic observed write hold max, ms | 52.487 | 4.415 |
| Diagnostic write wait p50, ms | 1.343 | 2.425 |
| Public Upsert p50, ms | 62.915 | 67.109 |
| Public busy Search p99, ms | 58.720 | 24.642 |
| Public observed busy Search max, ms | 58.440 | 63.681 |
| Public busy Search calls/s | 97.64 | 463.50 |

The write-hold p50 decreases about 95.7%, but not every public latency statistic
improves: rare observed Search maxima remain high. Upsert total time is lower
priority than Search pauses, and the moved work still consumes CPU. No claim
that every stall is a mutex wait or that the full Search gate is closed is valid.
The next controls examine collection/allocation and input retention separately.

Isolated patch16 changed runs (no readers in the measured region) have Upsert
p50 61.866/62.915ms, 10,093,698/10,094,226 B/op and 15,039/15,061 allocs/op.
Contended B/op rises from 34,228,439 to 140,616,528 as substantially more reader
calls complete. It must not be interpreted as isolated Upsert allocation growth.

## Idle public Search controls

Three interleaved 200ms samples cover all 22 public/compact Search leaves, plus
retained and refresh-peak controls, GOMAXPROCS=1. Search allocation counts remain
unchanged except composite/100, where both compared revisions report 1491.
Short apparent slowdowns were +9.50% for lossy/1, +2.31% for compact/eight and
+1.11% for ordered/16. Six interleaved 1s samples per revision recheck them:

| Case | Before ns/op | After ns/op | Exploratory rank-sum p |
| --- | ---: | ---: | ---: |
| lossy/1 | 10689.0 | 10681.5 | 0.9372 |
| compact/eight | 1318.5 | 1263.5 | 0.4848 |
| ordered/16 | 78368.0 | 78427.5 | 0.6991 |

The short apparent slowdowns are not reproduced as stable causal regressions.
These exploratory tests are not equivalence proofs. Final integrated Search
correctness, latency, allocation and retained-context gates still apply.

4096-ID retained indexes are 262,712/262,514 B/index, medians of three samples;
small differences are not savings claims. Ordinary sampled refresh extra peak
is 191,384/191,504 B; unique compact bounds are 3,359,176/3,359,296 B. These are
sampled memory controls with GC, not latency measurements or exact peak bounds.
A retained per-Index fingerprint map is not introduced by this checkpoint.

## Two-second reader-only control

Identical harnesses run three public Search workers with no writer for two
seconds, 5M, GOMAXPROCS=4, one exact leaf per process, three interleaved pairs per
mode. The query/probe and correctness checks match the update contention fixture.
Two GCs precede the region. nogc changes only the diagnostic process GC percent;
released keeps normal collection and drops fixture rows/IDs after building.
Rows, IDs and the index are explicitly kept reachable in the default/nogc modes.

| Mode | Revision | Search p99, ms | Observed max, ms | GC cycles | Pre-region heap MB |
| --- | --- | ---: | ---: | ---: | ---: |
| Default, input alive | Before | 9.437 | 29.077 | 2 | 1714.194 |
| Default, input alive | After | 10.486 | 21.917 | 2 | 1714.194 |
| No GC, input alive | Before | 6.947 | 8.017 | 0 | 1714.193 |
| No GC, input alive | After | 6.685 | 7.799 | 0 | 1714.193 |
| Normal GC, input released | Before | 7.471 | 8.757 | 13 | 304.845 |
| Normal GC, input released | After | 7.340 | 9.626 | 13 | 304.845 |

Search p50 is about 5.636ms throughout (before/released 5.767ms). Per-call
allocation is about 4.023MB in both revisions. Aggregate stop-the-world time is
only about 0.18/0.23ms per default region and 1.64/1.62ms with released inputs;
this is not the same metric as GC assist, scheduling or per-call elapsed time.

Even without a writer, default collection with retained pointer-rich fixture
inputs produces outliers. Disabling collection or releasing the fixture lowers
tails. Released inputs remove about 1.41GB from live heap while preserving the
complete index and query result; the index does not retain those original rows.
More GC cycles with a much smaller live graph do not imply longer pauses. These
controls support collection/live-input pressure as contributors; they do not
prove every contended 60ms outlier has the same cause. The bounded no-GC update
control and focused CPU/alloc profiles further separate publication and runtime
work. No-GC figures are not production recommendations or memory acceptance.

## Bounded no-GC update and CPU controls

The shared update benchmark now also reports completed GC cycles and aggregate
STW time. A bounded diagnostic mode disables collection after two setup GCs,
with the same index, patch16 changed input, three readers and 20 writes. Three
interleaved pairs report zero GC cycles in both revisions:

| Diagnostic only | Before | Fingerprint preparation |
| --- | ---: | ---: |
| Busy Search p99, ms | 59.769 | 9.699 |
| Observed busy Search max, ms | 61.144 | 12.666 |
| Busy Search calls/s | 97.85 | 504.50 |
| Upsert p50, ms | 62.915 | 65.012 |

Collection is not needed to explain the old roughly 60ms blocking. Removing
large checksums from the lock substantially reduces that delay. Differences
between the candidate's normal-GC 24.642ms p99/63.681ms observed max and this
no-GC 9.699/12.666ms diagnostic show runtime/collection contributions too.
They do not justify substituting no-GC results for production latency or
claiming the remaining tail is entirely STW. More readers now complete and
allocate memory; CPU scheduling and GC assist remain relevant to total time.

Paired CPU/alloc profiles use exactly 100 isolated changed updates, 5M,
GOMAXPROCS=4, memprofilerate=16384. Focus on runResourceProductionUpdates to
exclude construction. Checksum CPU remains about 4.15/4.06 seconds across 100
updates: the work is moved, not eliminated. Focusing on prepareMutableSearch
reduces its sampled CPU from 4.40 to 0.13 seconds. This agrees with the separate
direct lock-hold measurements; CPU samples are not wall-time percentiles.
No profiler was running during uninstrumented comparisons.

## Verification and reproduction

The production checkpoint passed full tests, full race, zero lint issues and
71/71 changed executable-line coverage. New controls cover large native cached
checksums, alias deduplication, independent slot renaming and concurrent readers.
The reader/no-GC benchmark harnesses add no production behavior.

Use compare-prepared.py with the exact binaries, --size 5000000 --batch 16,
--operation changed --load readers --iterations 20 --samples 3; add --probe only
for identically instrumented binaries. Use --load isolated for pure update
allocations. Idle controls use upsert-contention/controls.py and repeat-search.py.
Long reader-only and bounded no-GC commands are in the resource-updates README.

[Raw process metrics](experiments/resource-updates/fingerprint-preparation.jsonl)
and [source/environment metadata](experiments/resource-updates/fingerprint-preparation-metadata.json)
and [paired focused profiles](experiments/resource-updates/fingerprint-preparation-profiles/)
are archived; raw logs are under /tmp/ruleix-resource-evidence/fingerprint-preparation.
The complete goal remains active: global compilation still runs under the lock,
MemoryLimit roots and Sync stay coarse, and numeric inverse columns are not yet
attached. All patch sizes, policy/maintenance and final 5M memory/Search gates
remain required before completion.
