# Release measurements and audit checkpoints

Related design and context: [performance-history](../performance-history.md).

## Release measurements

### Immediate unbounded Local cache checkpoint

On 2026-09-12, baseline `d0e6daa` and the candidate working tree were measured
on Apple M1 Max, macOS/arm64, Go 1.26, with `-benchmem`, 300-500 ms runs, and
three to five samples. Production exact-result hits stayed at zero allocations:
the baseline medians were 188.6 and 190.5 ns/op for its first and second slots,
while the candidate's unbounded reverse-recency lookup measured about 190-192
ns/op for both queries. Repeated `Between` Local measured about 58 ns/op on
both revisions, and the four-value cycle remained about 70 ns/op. The new
1,024-value `Between` working set measured about 1.22 us/op versus 2.53 us/op
for `Index.Search`; comparable equality and exclusion caches use hash lookup
instead of a linear overflow scan. All reported warm cache paths retained their
existing allocation classes.

The joined-query checkpoint uses the identical
`BenchmarkProductionJoinLocal` harness on `v0.8.4` (`b7d0ef9`), the pre-change
main baseline `d0e6daa`, and candidate `2eb4fec`. Each Local processes a
reflected `5 x 5 x 2 x 2` Cartesian product: 100 queries where adjacent values
change exactly one of activity day, platform version, slot type, or DBS flag.
Runs were interleaved with `GOMAXPROCS=1`, `-benchmem`, `-benchtime=300ms`, and
five samples on Apple M1 Max with Go 1.26.

| Revision | Index batch, ns | Cold Local batch, ns | Warm Local batch, ns | Warm allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `v0.8.4` (`b7d0ef9`) | 1,788,243 | 1,298,559 | 1,186,206 | 1,400 |
| Baseline (`d0e6daa`) | 1,729,227 | 1,271,996 | 1,155,796 | 1,400 |
| Candidate (`2eb4fec`) | 1,770,979 | 1,198,984 | 237,107 | 0 |

The candidate warm batch is 4.87x faster than the immediate baseline and
5.00x faster than the latest release. Cold Local improved 5.7% and 7.7%
respectively. Candidate cold filling retained every query immediately, changing
the measured cold allocation shape from about 934 KiB and 1,401 allocations to
628 KiB and 2,141 allocations per batch; the extra small allocations become
retained cache state rather than repeated warm work. A separate interleaved
`20x`, three-sample retained-memory run measured 241,258 B/Local for the
candidate versus 150,634 B/Local for both controls, a deliberate 60.2% increase
for the larger retained working set.

### `v0.8.3` to `v0.8.4`

Measured 2026-09-08 on Apple M1 Max, macOS arm64, Go 1.26.0,
`GOMAXPROCS=1`; five 1-second runs of the production search paths. The `v0.8.2`
control was built with the same harness.

| Path | `v0.8.2` | `v0.8.3` | `v0.8.4` | Outcome |
| --- | ---: | ---: | ---: | --- |
| `Index.Search` | 35.58 us/op | 32.45 us/op | 32.46 us/op | `v0.8.3` gain retained |
| warm `Local.Search` | 221.1 ns/op | 230.1 ns/op | 220.4 ns/op | 4.2% regression corrected |
| parallel Local, ns/search | 229.9 | 233.2 | 226.4 | parity restored |
| Index allocations | 28 | 28 | 28 | unchanged |
| Local allocations | 0 | 0 | 0 | unchanged |

`v0.8.3` improved uncached Index search by 8.8% against `v0.8.2`, but regressed
warm Local by 4.1%. CPU and compiler analysis localized the regression to
group-aware query validation added to the ordinary cache-hit loop. Commit
`a89b6de` split that path and produced `v0.8.4`. Retained index and Local
controls remained within noise. Historical reproduction details are available
at tag `v0.8.4` before the repository-history cleanup.

### `v0.8.1` to `v0.8.2`

Measured 2026-08-31 on Apple M1 Max, Go 1.26.0, `GOMAXPROCS=1`. The measured
`v0.8.2` commit was `d81c9ca`; changes before the tag affected only benchmarks,
documentation, and lint formatting.

| Path | Change from `v0.8.1` | Change from `v0.7.1` |
| --- | ---: | ---: |
| `Index.Search` | 18.4% faster | 19.7% faster |
| warm `Local.Search` | 59.5% faster | 91.4% faster |
| parallel Local | 59.0% faster | 90.8% faster |

Build time matched `v0.8.1`. Build traffic differed from `v0.8.1` by only
0.6% B/op and 0.2% allocs/op, while retained index memory rose 0.4%. Against
`v0.7.1`, build traffic was 4.9% higher in B/op and 22.0% higher in allocs/op.

### `v0.4.2` to `v0.5.0`

Production-shaped workload with 38,098 constraints on Apple M1 Max; medians of
five runs with 50 iterations.

| Scenario | `v0.4.2` | `v0.5.0` | Change |
| --- | ---: | ---: | ---: |
| `Index.Search` | 115.8 us | 93.1 us | -19.6% |
| Index memory/op | 208.2 KB | 108.3 KB | -48.0% |
| Index allocations | 74 | 33 | -55.4% |
| `Local.Search` | 36.2 us | 6.8 us | -81.2% |
| Local memory/op | 152.4 KB | 7.7 KB | -95.0% |
| Local allocations | 50 | 7 | -86.0% |
| Build | 44.6 ms | 33.3 ms | -25.4% |
| Build memory/op | 14.83 MB | 4.51 MB | -69.6% |
| Build allocations | 311,254 | 24,587 | -92.1% |

The improvement came from fewer temporary bitmaps, compact postings, and
removal of duplicate structures.

## Significant checkpoints

Historical checkpoint measurements are preserved in the
[checkpoint archive](../performance-checkpoints.md).

## Cardinality planning audit (2026-12-05)

The [cardinality audit](../cardinality-work-audit.md) compares `8f71207` with
`78fd967`, including the corrected late-empty experiment, paired latency and
allocation controls, native batch paths, and retained-memory checks.
The [public production harness](../production-public-benchmark.md) compares `8f71207`
with `083d951` on 96,630 input rows / 1,447 IDs. Six million-call samples per
binary give 15.4665 → 15.411 µs per new 100-condition request, both 0 B/0 allocations;
confirmed initial dispatch regressions were corrected with shared request flags.
The [immutable-count and planning comparison](../cardinality-build-counts.md) (`360933d` -> `8f5b64d`, common harness `da37b20`) keeps six million-call production means neutral at 15.230 -> 15.2295 us/request, both 0 B/0 allocations; focused count, ordering and native controls improve, with Build/retained-memory and complete mean/tail evidence recorded separately.
The [current Typed/Local route comparison](../batch-route-verification.md) uses the same `70d89aa` production source with only the temporary strategy constant changed: six 20,000-call fresh mixed samples give 36.671 -> 15.6155 us/request (2.35x), 771 -> 0 B and 9 -> 0 allocations; Typed remains the existing default.

The [dispatch followups](../dispatch-candidates.md) record four separately committed runtime candidates; [Between work reduction](../between-optimizations.md) records the next checkpoint: Three Between checkpoints: repeated bound capture removed; ordinary All groups of 2/8 IDs improve 9%/26%; Typed tiny distinct batches improve 35–56%, while source-wide controls and the original production matrix remain neutral.
Exact source/common-input identities, all control samples, profiles, corrected admissions and verification are linked there.
The [direct v0.10.1 comparison](../production-v0101-comparison.md) freezes current source 3613a97: Fresh mixed/100 14.581 -> 14.424 us, cold Build 152.915 -> 152.764 ms, and approximately 2.58 MB retained heap/index on both; short broad/1 and tiny/5 improve 10.6%/7.6%, with all primary and negative follow-ups preserved.
The [adaptive Between experiment](../adaptive-between.md) records bounded union-two routing: full Fresh mixed median -1.48%, longer confirmation -0.98% unresolved; zero warm allocations and neutral Build/retained heap.
The [adaptive Between experiment](../adaptive-between.md) records final adaptive masks: cumulative Fresh mixed -5.52%, incremental long confirmation -3.99%; zero warm allocations and neutral Build/retained heap.

[Production path candidate 1](../production-path-experiments.md): empty-intersection/100 4263 -> 3168 ns/op (-25.69%); mixed/100 14263.5 -> 14593.5 ns/op (+2.31%, unresolved, p=0.818); no confirmed no-match regressions, zero warm Typed allocations and neutral retained heap.

[Production path candidate 4](../production-path-experiments.md): older-class repeat 4457 -> 4117.5 ns/op (-7.62%); production mixed 13849.5 -> 13874.5 ns/op (+0.18%) (see exploratory resolution in the report); no confirmed no-match regressions, unchanged zero warm Typed allocations.

[Production path candidate 3](../production-path-experiments.md): 128 groups 29644.5 -> 25092 ns/op (-15.36%); production mixed 13598.5 -> 13553 ns/op (-0.33%); no confirmed no-match regression.
The [2026-12-07 release/local-main comparison](../release-main-20261207-comparison.md) freezes v0.10.1 against f6e355f: Fresh mixed/100 mean 14.609 -> 13.660 us (-6.50%), p99 -10.54%; independent short-miss controls also show 2.35-3.05% slower early rejections. First/rebuild retained heap above the input baseline is about 2.74/2.57 MB in both versions, with separate observed heap/RSS peaks and all raw data.
The follow-up expands this comparison to 106 Search cases: the added 54 have at most +1.84% mean slowdown; large initial p99.9 spikes shrink in independent repeats, while Fresh slotzero/100 still has an unresolved +12.24% tail difference.
All raw samples and limitations are retained in the same report.

[Early-miss localization](../production-miss-localization.md) reproduces zero/1 slowing 1.81-2.66% across final main f6e355f4 versus its immediate parent; changed code/data references are observed but exact cause remains unresolved.
A smaller-frame prototype does not fix it and is not adopted; prior Search acceptance is qualified accordingly.

[The f6e355f4 early-miss correction](../production-miss-cause.md) skips resets of uninitialized node caches after controlled cleanup-placement experiments.
Against its parent, fixed main Fresh mixed/100 improves 5.46% and zero/1 improves 35.30%; 52 main and 106 current-checkpoint cases plus all 16 initial large-tail and two positive-mean confirmations retain production gains, with no reproduced new slowdown or allocation increase.
The [2026-12-08 stable-release/corrected-source comparison](../release-fixed-20261208-comparison.md) freezes v0.10.1 against 5dd2ad0b: all106 median Search means are lower (3.26-33.53%), Fresh mixed/100 14.6785 -> 13.750 us (-6.33%), zero/1 -32.34%; the initial +40.70% SlotTime/1 p99.9 difference is -0.31% in independent confirmation. Cold/warm/clean Build timing differences are unresolved; additional peak heap is about 10.29/14.46/6.91 MB and post-GC index-plus-builder heap about 2.74/2.57/2.57 MB in both versions, with absolute heap and noisy whole-process RSS separately reported.
The [Build heap buffer audit](../build-heap-buffer-audit.md) profiles unchanged source at aa5a8a65: cold equality vector/map construction has 5.85 MB allocated-minus-retained growth, already largely avoided by rebuild hints; the equality-class map reserves for 25948 while visiting21 sources/18 distinct pairs and allocates0.874 MB per Build.
Replaced small-ID buffers have a0.296 MB transient-site ceiling; ownership, bounded pooling and absolute-heap admission experiments are proposed, with no implementation accepted.

[Build heap experiments](../build-heap-experiments.md) accept fused equality-source reservation at efb93196: allocation10.2881->9.4153 MB cold and4.1717->3.2989 MB clean rebuild, incremental observed peaks10.29->9.42/14.46->12.71/6.91->6.04 MB, post-GC retention unchanged. Full106 Search screen,32 independent confirmations and a fixed24-process broad/5 check retain no confirmed slower metric; Build timing repeats are unresolved.
The report retains the initial second-scan flag, falsified relocation explanation, profile limitations and all raw data.

[Bounded Build buffer reuse](../build-heap-experiments.md) adds a separate candidate after d50a1060: allocation 9.4153->9.1470 MB cold and 3.2989->3.0306 MB clean rebuild, incremental clean peak 6.0362->5.7581 MB, post-GC heap about 12 KB lower.
Relative to the original checkpoint, adjacent comparisons imply -11.1% cold/-27.4% rebuild allocation.
All 106 Search cases, 12 independent selected-case confirmations and one fixed 24-process Fresh broad tail comparison retain no confirmed slowdown; the latter mean/p99.9 differences are +0.118%/+0.082%, p=.325/.660.
Warm Build confirmation is unresolved.
Interrupted overlap groups and all exploratory signals remain evidence; supplemental RSS excludes terminal zero samples without rewriting raw data.

[Retrospective optimization releases](../optimization-release-checkpoints.md) map v0.10.2-v0.10.14 to 13 complete accepted checkpoints, grouping required corrections and excluding cancelled/unaccepted intermediate release targets.
Source identity is checked against archived candidate manifests; final documentation retains9293b67b production unchanged.
Existing measurements are linked with their original workload limits and Build tradeoffs, without relabeling historical timings as new results.

[Ten-million-row memory measurement](../ten-million-index-memory.md) freezes v0.10.14-equivalent source 1bf0f541: 10M streamed production-proportion rows / 150,006 IDs retain 275.00 MB cold and 277.77 MB rebuilt; maximum observed heap above fixture 582.55 MB, whole-process RSS 626.49 MB, including old-index coexistence in rebuild.
Three processes per mode and sampled public scalar checks pass; no memory-driven need for partitions is established under the owner's index-only 2 GB budget.
Changed cardinalities, application input and sampling limits are explicit.
