# Reusing geographic Exact results in All

[Independent Exact levels](independent-levels.md) extend the single-directory and high-overlap admission rules below for mixed radii. This is the current policy for [shared radius postings](geo-postings.md).
The [equal-output House fixture](production-public-benchmark.md#house-radius)
preserves eligibility. The preceding experiment with unrelated profiles in
one home answers a different question about changing the audience.

## Build

A cell is a regular uint64 equality key. Its posting contains offsets into a
circle array. This lets several modifiers share a distance check. It also
limits the search to nearby shapes when a single modifier covers hundreds
of distant homes. A key hit alone cannot prove containment.

* Keep the existing admission checks for 64–16,384 logical IDs, at least
  two links per ID, representable offsets and low sampled overlap. The
  density probes choose physical plans only. Never discard an ID on the
  strength of a sample.
* Intern by center vector and squared chord radius. With L original links,
  U distinct circles and N IDs, stop when the unique circle array plus
  4 × (U + N + 4 + 2L) bytes exceeds 75% of the original circle storage.
  Include both compressed adjacency tables in this estimate. This replaces
  the minimum of eight links per shape. It leaves space for a directory
  and rounding. It is an estimate, not a hard cap on allocator bytes.
* Start with four RMS chord radii for L ≥ 8U and six for weaker sharing.
  Keep the existing precision floor and widening rules, at most 64 cells
  per shape and four on average. Stop building a compact directory above
  L/6 occupied keys. Use [bounded geographic plans](geo-cover.md) for the remaining compact plans.
* When interning fails, an All with up to eight children and a required
  point can still reuse a query. Try Exact separately, charging 128 bytes
  per reserved set, backing arrays, bitmap sizes, 256 bytes per bitmap
  and 4096 bytes of slack against the displaced BVH nodes. Otherwise
  use an immutable reuse-only descriptor and the selected access path. This
  descriptor cannot hold an index-specific partition. Standalone
  unshared geography keeps the ordinary planner.
* A disjoint equality partition requires 2–256 keys, exactly one posting
  per ID and complete coverage. Use the existing group anchor proof.
  Neither projection nor grouping depends on a particular schema.

## Search

Existing capability, wildcard, first-posting, short-batch and broad-cover
guards still apply. The spatial result is request-local. There is no
cross-request cache, lock, input reordering or new public option.

1. For a common valid point, compare coordinates directly, then project,
   look up, refine and expand once across the entire request. A bit per
   logical ID removes duplicates and restores first-insertion order.
   An empty set finishes immediately. Up to 16 IDs go through the ordinary
   typed residual masks. Above 16, use a proven partition when available.
2. On a mismatch, classify valid points in bounded windows of 512 offers,
   spanning four 128-row mask chunks. Keep a linked list of original row
   numbers per point. Scan up to eight keys, then seed a 1024-slot hash
   table. Compare both coordinates after hashing, normalize signed zero
   and exclude missing or invalid required points. The uniform probe can
   read a prefix twice. Spatial work runs once per class per window.
3. For each mixed class, split the ordered result by a proven partition
   once, skip empty buckets, then apply residuals independently. Otherwise
   pass ascending blocks of 64 IDs to the typed executor. All writes append
   to the original row. Different stores, intervals or other operands may
   change the result even at identical coordinates.

A mixed request above 512 can recompute a point in the next window. This
bounds per-call workspace without allocating a map proportional to input
size. Warm Search allocations below exclude caller-owned output growth.
Stack storage and pooled buffers are still real memory costs.

## Reproduction

Baseline a6dea51b and the production patch in the commit introducing this
document. SHA-256 of the Git production diff against that revision is
`c4e319254845187cf3b0063e8c1f28e2998715ed1902cc1b8d7cbc0b0590c38e`.
The first sweep, profiles and broad screens use the initial patch (digest
`88407851479c2932ce93a29ce203c04147057ec8b1895fc5240f8903bea3ece0`).
The dispatch-only correction before resizing scratch has digest
`b396fffcf1edf419fbcf5e05ca4fb2075ea03752b6c7ab5cc3db551e2bc0a95d`.
See [final measurements](#final-measurements) for the merged policy.
Apple M1 Max, macOS 26.6.2 arm64, Go 1.27.3. Run each binary separately.
The production dump stays private. Equivalent commands from each worktree
follow. Use a task-local directory for outputs and temporary files.

```sh
export GOMAXPROCS=1 GOGC=100
export RULEIX_PRODUCTION_DUMP="$PWD/.codex/data/production-dump.json"
RULEIX_HOUSE_FULL=1 go test -run '^TestHouse' -count=1 .
go test -run '^$' -bench '^BenchmarkProductionBatch$/^Fresh$/.*/^100$' -benchtime=10000x -benchmem .
go test -run '^$' -bench '^BenchmarkProductionHouseRadius$/.*/^Fresh$/.*/^100$' -benchtime=10000x -benchmem .
go test -run '^$' -bench '^BenchmarkProductionHousePoints$' -benchtime=10000x -benchmem .
go test -run '^$' -bench '^BenchmarkProductionHouseCost$/.*/^(Build|Retained)$' -benchtime=12x -benchmem .
go test -run '^$' -bench '^BenchmarkProductionHouseCost$/.*/^Peak$' -benchtime=1x -benchmem .
go test -run '^$' -bench '^BenchmarkGeoPostingMatrix$' -benchtime=1x -v .
go test -run '^$' -bench '^BenchmarkGeoSearch$' -benchtime=300ms -count=3 -benchmem .
go test -tags ruleix_exactgrid -run '^TestExactGrid' -bench '^Benchmark(ExactLayouts|GridLayouts)$' -benchtime=1x -v .
```

For fast iteration we compiled production files with the relevant test
files and the same heap reader in isolated directories. Timings use test
binaries, without coverage or race instrumentation. Private forced controls
and work counters below are separate probes, never public dispatch flags.
All sizes use decimal bytes. Figures marked p99 are per request.

## Equal-output workload

The dump contains 96,630 rows, 25,911 buyers and 1,447 modifiers. A limit
of 50 gives 6,297 synthetic homes and 30,012 rows, with up to 215 homes per
modifier. Only buyers with identical complete profiles can share a home.
The limit is a maximum occupancy. Each measured request has 100 offers.
The full parity check compared the boolean and ordered IDs per offer for
80,000 Fresh requests at limit 50 and 450,000 additional point mixtures.
All five limits also passed the dump checks. The 64-request mixed bank
has 526 hit offers and 624 matches on both sides.

### First complete sweep

| Profile | Previous mean µs | New mean µs | New p50 / p95 / p99 / p99.9 µs | Build ms | Allocated MB | Objects | Live MB | Peak MB |
|---|---:|---:|---|---:|---:|---:|---:|---:|
| UUID | 12.29 | 13.84 | 13.75 / 18.13 / 20.71 / 37.25 | 125.80 | 2.74 | 25457 | 1.858 | 6.41 |
| 10 | 527.85 | 14.65 | 14.50 / 19.71 / 23.08 / 43.71 | 45.82 | 12.43 | 10379 | 1.050 | 12.71 |
| 30 | 498.36 | 14.57 | 14.50 / 19.75 / 22.79 / 39.58 | 43.45 | 11.51 | 9771 | 0.916 | 11.77 |
| 50 | 557.84 | 14.76 | 14.50 / 20.00 / 27.21 / 64.38 | 43.21 | 11.50 | 9712 | 0.907 | 11.76 |
| 100 | 476.20 | 14.53 | 14.46 / 19.71 / 22.88 / 34.29 | 43.06 | 11.50 | 9693 | 0.907 | 11.76 |
| 200 | 497.51 | 14.62 | 14.58 / 19.75 / 22.92 / 39.96 | 42.76 | 11.50 | 9692 | 0.907 | 11.76 |

At 50 the previous Build took 60.00 ms, allocated 14.67 MB in 3735
objects, kept 2.134 MB and peaked at 14.94 MB. The new Build uses more
objects for cell sets and adjacency arrays while reducing total bytes.
Compared with UUID, transient memory remains higher. At limit 10 live
memory exceeds half the UUID index. The first p99 at 50 also exceeds
the 1.20× target. Use paired repeats below to judge run-to-run variation.

| Cohort at 50 | Old radius µs | New radius µs | UUID µs | New radius p99 µs |
|---|---:|---:|---:|---:|
| tiny | 518.10 | 10.76 | 10.53 | 20.88 |
| medium | 506.87 | 15.38 | 14.48 | 20.54 |
| broad | 454.45 | 16.91 | 16.27 | 23.42 |
| zero | 151.62 | 1.31 | 1.49 | 2.75 |
| storezero | 1.31 | 1.43 | 1.58 | 3.13 |
| slotzero | 1.20 | 1.28 | 1.42 | 1.54 |
| intersectzero | 50.46 | 2.85 | 3.05 | 3.50 |

## Choosing what to share

The point benchmark starts with the same 10,000 mixed Fresh requests.
Keep the first buyer. For class k > 0 choose the lowest UUID of home
(original home + 37k) modulo 6297. Change only the buyer and the matching
projected point. The stride visits distinct homes in this fixture.
Generate consecutive runs, round robin and a fixed PCG(1234,7919)
shuffle. Warm the destination, generate 128 requests outside the timer,
reset lengths inside, and time Search separately for percentiles. The
mixed-point benchmark reserves space for all distinct modifiers per row.
The standard Fresh benchmark uses the measured output capacity of four.

| Shuffled counts | Radius mean µs | UUID mean µs | Radius p99 µs | UUID p99 µs |
|---|---:|---:|---:|---:|
| 100 | 14.48 | 13.66 | 23.42 | 20.46 |
| 99+1 | 16.57 | 14.22 | 27.46 | 21.63 |
| 95+5 | 15.92 | 15.25 | 25.75 | 33.88 |
| 90+10 | 15.80 | 15.51 | 24.75 | 23.00 |
| 75+25 | 14.69 | 15.30 | 21.88 | 20.13 |
| 50+50 | 15.00 | 15.68 | 23.54 | 21.00 |
| 80+15+5 | 15.60 | 18.02 | 23.96 | 48.38 |
| 4 balanced | 15.07 | 18.41 | 23.54 | 26.83 |
| 8 | 16.30 | 21.05 | 24.83 | 29.79 |
| 10 | 17.37 | 23.02 | 25.83 | 32.83 |
| 16 | 17.90 | 23.70 | 26.67 | 33.92 |
| 32 | 22.14 | 26.30 | 33.04 | 41.75 |
| 50 | 26.35 | 28.38 | 36.25 | 43.63 |
| 64 | 30.21 | 29.48 | 41.25 | 42.00 |
| 100 | 41.15 | 36.04 | 69.33 | 57.08 |

These are first-sweep values, without extrapolating the distribution
of buyers in production. All 90 cases and all standard Fresh cohorts
reported zero bytes and allocations per request. At 100 unique points
there is no reuse. A window still incurs classification overhead.

### Classification and execution probes

Isolate classification and collection using postingFixture(512, .003)
with forced Exact, interning and reuse. Sweep widths 1, 5, 16, 32, 64,
100, 128, 256, 512 and distinct counts from one to width, three orders,
median of three rounds of max(8, 5000/width) calls. The columns measure
different amounts of work. Only the last two also link output rows.
Values in ns for shuffled width 100 follow.

| Points | Independent | Previous | Uniform check only | Linear | Hash | Group + traversal | Group |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | 8796 | 480 | 455 | 537 | 630 | 1055 | 847 |
| 2 | 8970 | 4770 | 8961 | 643 | 710 | 1161 | 932 |
| 8 | 8952 | 7456 | 8954 | 1285 | 1251 | 1786 | 1586 |
| 32 | 9085 | 8735 | 9090 | 4028 | 3477 | 4006 | 3779 |
| 100 | 9187 | 9067 | 9189 | 12395 | 9395 | 9935 | 9727 |

At 512 unique points linear classification costs 147.85 µs versus
55.55 µs hashed. Use direct comparison for one point, then linear
classification with a hash transition at eight. Previous-point caching
loses reuse under rotation. A shared point across 1025 rows needs one
lookup even though typed masks consume nine chunks.

With the compact Exact prototype, 3000 shuffled requests and 1/4/16/100
points, using the partition took 14.33/14.13/17.30/37.74 µs.
Forcing typed blocks throughout took 14.55/18.18/26.04/55.62 µs.
For a common point, avoiding class and partition setup changes the
tradeoff. On 10k Fresh mixed requests, typed cutoffs 0/16/64 took
12.66/12.28/12.55 µs. Sixteen is a conservative measured choice.

A second probe on the candidate used the same shuffled tests, 3000x,
plus CPU and heap profiles. The minimum probe first counts surviving
owners of the first point, then uses ordinary batch dispatch if the
first Exact anchor is smaller. It pays for a second lookup when it
chooses geography. Figures are µs per request.

| Strategy | One | 99+1 | Four | 100 |
|---|---:|---:|---:|---:|
| Adaptive | 12.52 | 14.36 | 13.87 | 37.43 |
| Reverse typed passes | 22.46 | 14.62 | 15.93 | 38.80 |
| Always partition when possible | 13.38 | 15.23 | 13.97 | 38.62 |
| Disable partition | 19.61 | 15.70 | 19.28 | 55.22 |
| Minimum probe | 13.18 | 14.84 | 13.80 | 38.04 |
| Ordinary equality anchor | 224.16 | 221.67 | 269.26 | 256.85 |

Keep the ordinary empty-posting proof and the existing residual planner.
The 360 OrderDiversity cases, five rotating rounds of five calls, gave
median ratios to original order of 0.995/0.995/0.815/0.998 for geographic,
selective, cost and reuse priority. This isolated median motivates further
work on cost ordering. It does not establish a safe global replacement.
Equality posting identity can be shared. Generic CompareBy and Between
must keep their comparator and validity semantics. Reusing an entire
row result based only on the point would violate those semantics.

## Refinement and representations

A private instrumented probe built shape and modifier equality postings
and cell-local modifier-to-shape references over the corrected fixture.
Project to the same two axes. For each of 1024 requests, cycle the
64-request bank, verify against ordered public results, reuse storage
and run the normal typed residual masks. Compare early expansion, checking
surviving IDs against all their shapes, checking only local references,
a 128-slot direct-mapped cache keyed by shape, deferred materialization
and the union of residual survivors. Numbers are diagnostic, with a
known common point and without public dispatch or the Fresh generator.

| Four RMS radii | p50 µs | p99 µs | Circle checks/request |
|---|---:|---:|---:|
| Shape Exact, early | 9.50 | 15.92 | 2.48 |
| Modifier Exact, late with cache | 19.71 | 53.67 | 896.25 |
| Hybrid, local late | 14.63 | 24.88 | 22.98 |
| Hybrid, cached local late | 14.33 | 24.25 | 2.48 |
| Full/partial early | 9.54 | 15.83 | 2.48 |
| Full/partial cached late | 14.46 | 24.25 | 2.48 |
| Lazy on first survivor | 14.08 | 23.38 | 2.48 |
| Union of survivors | 14.33 | 23.78 | 2.47 |

Early refinement sends 9984 surviving row/ID pairs through emission
instead of revisiting 23328 pairs before refinement. The cached late
variant avoids 20992 checks but still walks the residual pairs. Only
0.25/0.5/1 RMS had any provably full entries, with 509614/154753/52311
keys. The combined diagnostic maps alone peaked at 562/166/53 MB.
These include multiple representations and are not index footprints.

Starting from the ordered bit vector, extra array sorting cost 9.50 µs
p50, rebuilding an equality set 9.63 and populating Roaring 9.75.
The latter two allocated 55808 bytes in 2688 objects and 49920 bytes
in 2912 objects over 1024 requests. Direct row-wise residual checks
took 30.71 µs. The bit vector alone needed zero heap bytes in this loop.

For the independently implemented [tagged late executor](geo-exact.md),
use RULEIX_EXACT_GRID=single, multi or adaptive with the tag above and
the same limit-50 commands. These plans include their own mapping and
refinement work. Single/multi/adaptive averaged 261.68/253.20/253.41 µs,
built in 41.88/41.03/40.85 ms, retained about 0.769 MB and peaked at
9.675 MB. They save live space but repeat modifier-level work. Keep
the physical shape key for the common path.

## Width, sharing and spatial fallback

Forced shape Exact plus reuse and interning on the corrected dump, limit
50, before the uniform shortcut. Build and live use three iterations,
the point tests use 3000 Fresh shuffled requests. Widths are starting
multipliers. The replication bound can widen the final grid.

| RMS | Build ms | Allocated MB | Live MB | Peak MB | One µs | 100 µs |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | 45.61 | 15.17 | 1.989 | 15.36 | 14.32 | 38.18 |
| 2 | 45.45 | 15.17 | 1.989 | 15.36 | 14.26 | 38.22 |
| 3 | 43.51 | 12.94 | 1.356 | 13.13 | 14.29 | 37.86 |
| 4 | 42.87 | 12.07 | 1.083 | 12.25 | 14.23 | 37.65 |
| 6 | 42.93 | 11.57 | 0.909 | 11.76 | 14.25 | 38.44 |
| 8 | 43.51 | 11.44 | 0.863 | 11.62 | 14.41 | 39.26 |
| 16 | 43.18 | 11.15 | 0.751 | 11.34 | 14.99 | 44.05 |

At six radii the directory fits within half the live UUID budget on the
main workload. At eight or sixteen more candidates reach the distance
test. At four the live target is missed. For highly shared shapes,
forcing six increased 100-point times on both seeds in dense 10 m and
district 1 km fixtures. Keep four for that region.

A separate 8192-link storage probe swept 1, 1.5, 2, 3, 4, 5, 6, 8, 12,
16, 32 and 64 links per distinct shape. Raw circles alone used 393240
bytes. Center-only storage used 229480/180328/163944/134248 bytes at
2/4/8/64. It still needs per-link radii and a spatial access path.
The complete forced shape tree with Exact used 806704/482096/262256/
95320 bytes. Interning identical short cell postings made no difference
at those factors. A memory-only pool of identical owner lists reduced
these to 775728/443616/238688/69064 bytes. This prototype replaces
owner edges with a pool and offsets and uses formatted list keys during
Build. It has no comparable end-to-end search measurement. Leave pooling
open. Do not equate center-only payloads with complete indexes.

The tagged layout sweep covered standard 1k, 10k, 100k and 1M plus
compact, islands, global, overlap, skew and extreme at 10k. At 1M
the ordinary grid probe gave the following standalone results.

| Plan | Build ms | Allocated MB | Live MB | Search ns | p99 ns |
|---|---:|---:|---:|---:|---:|
| Packed BVH | 2100.92 | 484.83 | 89.03 | 191809 | 217834 |
| Forced dense | 547.12 | 519.59 | 160.21 | 77789 | 100875 |
| Forced sparse | 483.18 | 426.83 | 117.91 | 135598 | 160583 |
| Budgeted dense | 267.03 | 438.64 | 79.40 | 113445 | 139000 |

The separate Exact layout test averaged 112755/230164/289009 ns for
ordinary/single/multi on standard 1M. Its late plans retained 96.10 and
124.20 MB. Keep the existing standalone planner. Dense has an attractive
speed ceiling but forcing it here would more than double live memory
relative to the budgeted plan. Expensive cell replication and global
caps still need a fallback.

## Independent switches and combined plans

In an isolated build set the private default feature bits to each row.
Use the limit-50 mixed benchmark at 10k with CPU and heap profiles,
Build/Retained 12x and Peak 1x. Forced Exact uses four RMS radii.
The zero row disables postings entirely, including the adaptive admission
probe. This differs from the previous release, which tried to compact
the data and stopped partway through.

| Features | Mean µs | p99 µs | Build ms | Alloc MB | Objects | Live MB | Peak MB |
|---|---:|---:|---:|---:|---:|---:|---:|
| None | 515.86 | 934.88 | 58.65 | 13.08 | 3671 | 2.134 | 13.34 |
| Exact | 47.90 | 79.92 | 42.58 | 11.34 | 25755 | 2.271 | 11.61 |
| Reuse | 13.00 | 21.00 | 57.78 | 13.08 | 3687 | 2.137 | 13.35 |
| Exact + reuse | 13.35 | 21.54 | 42.36 | 11.35 | 25770 | 2.274 | 11.62 |
| Intern | 46.28 | 76.29 | 44.30 | 11.17 | 3720 | 0.755 | 11.44 |
| Exact + intern | 42.61 | 73.00 | 40.77 | 11.99 | 11338 | 1.079 | 12.26 |
| Reuse + intern | 13.06 | 20.83 | 43.36 | 11.17 | 3735 | 0.758 | 11.44 |
| All three | 12.61 | 21.33 | 41.52 | 12.00 | 11353 | 1.082 | 12.26 |
| Adaptive | 13.03 | 22.33 | 40.52 | 11.50 | 9712 | 0.907 | 11.77 |

All profiled rows rounded to 0 allocations/op and 0–5 B/op. Use the
unprofiled runs to measure allocation-free steady state. Reuse dominates
the single-buyer improvement. Interning pays for the directory. With
100 mixed points, the earlier partitioned four-radius prototype took
37.74 µs against 51.13 µs for reuse plus interning on the BVH. This is
why the planner still prefers an affordable Exact directory.

### Profiles

Use the mixed limit-50 command with -cpuprofile and -memprofile,
-memprofilerate=16384 and 100000x for the candidate. Repeat Build
at 20x. Inspect the search phase separately from fixture construction.
The previous CPU profile spent 59% cumulatively in projectedCircle and
20% in geoTree.matches. On the candidate, 1.43 of 1.99 sampled seconds
were kevent. Of 0.52 s under pointBlock, equality masks accounted for
0.27 s and interval masks for 0.17 s cumulatively. Avoid interpreting
the event loop as geographic work. The sample is too short to establish
small percentage differences.

Allocation profiles for 20 builds include JSON and fixture setup.
Circle insertion still accounts for about 148 MB in each profile.
The previous tree builder accounted for 54.74 MB and compaction for
30.28 MB flat. Compaction now uses 41.39 MB flat and equality insertion
9.79 MB. The measured live delta comes from retaining the indexes across
GC in the dedicated benchmark. End-of-process heap samples do not keep
those indexes alive.

## Regression and holdout checks

Use seeds 11 and 7919 (RULEIX_WIDE_HOLDOUT and RULEIX_GEO_HOLDOUT),
-benchtime=1x -v on WideMatrix, PreparedMatrix and GeoDispatchMatrix.
The focused screen retained reference parity and timed the public column,
plus the prepared control, in copies of the benchmark drivers. Wide and
Prepared each covered 28740 cells per seed and GeoDispatch 3920. Median
candidate/previous across cells was 1.012/1.019 for Wide, 1.038/1.000
for Prepared and 1.074/1.001 for GeoDispatch. The short screen had
large outliers, including a 6.19 ms interval-only cell previously timed
at 37.88 µs. Do not treat those single cells as stable latency estimates.

Repeat the largest outlier per matrix and seed using the same fixtures
and public calls, warmed outputs and 200 ms loops in baseline, candidate,
candidate, baseline order. The pairs below are means of the two runs
in µs. Each tuple lists shape, K, width, group, survival percent and
pattern, or the repeat flag for GeoDispatch.

| Cell | Previous | Candidate |
|---|---:|---:|
| EG 256 50 8 100 0 | 9.71 | 9.37 |
| B 512 15 1 100 1 | 39.98 | 37.73 |
| E 65 15 8 100 2 | 3.00 | 2.88 |
| EG 192 50 1 100 1 | 81.56 | 80.85 |
| Geo 64 1 1 100 true | 2.49 | 2.41 |
| Geo 65 100 100 100 false | 49.49 | 48.43 |

The E case used 1344 B and 16 allocations on both sides. The rest
reported zero allocations per operation. The ordinary controls used
-bench '^Benchmark(AdaptiveBatch|Eq|BatchEqualityReuse|BatchCompareByReuse|BatchBetweenReuse)$'
-benchtime=1000x -count=3 -benchmem. Median ratios across 120/5/2/8/12
cases were 0.979/1.011/0.965/0.987/1.002. Median allocation counts
were unchanged. The largest AdaptiveBatch outlier, Source32/Remain2/
repeat/16, went from 1.73 to 1.77 µs in the longer 300 ms paired run.

A separate synthetic sweep used a permuted point lattice, 17 equality
groups and a second binary selector. Vary links per ID over 1/2/8/32/
128/512, geometry reuse from 1 to 64, survival over 0/1/10/50/100%,
radii 10 m to 10 km plus a mixture including global coverage. Layouts
were regular, coincident, islands, global, dense and districts. Run
off, reuse, intern, reuse+intern, all and adaptive on 1/4/100 points
in 100 rows. Check the reference, measure 32 rotating samples and
sample Build cost per case. The two seeds give 116 distinct parameter
sets after collapsing duplicates. The admission change activated 20
additional plans, 16 compact and four reuse-only. No synthetic retained
sample exceeded its old counterpart by more than 2%.

### Dispatch correction and repeatability

The initial candidate passed the first posting into the per-chunk
function for all schemas. In the first sweep plus two ABBA runs, the
median mixed UUID time drifted from 12.06 to 12.95 µs. Radius was
13.97 µs with p99 21.71 µs against the previous 502.34 and 877.33 µs.
A focused CPU profile sampled 90/130/90 ms under batch search for
baseline, initial and revised dispatch, dominated by ordinary typed
equality masks. No added UUID allocations were observed.

Restore the ordinary chunk signature and dispatch. Only eligible
geographic requests longer than 128 need a separate cross-chunk
probe. The first posting can be read again on fallback. Alternating
two profiled runs per variant on mixed/tiny/broad gave baseline
12.47/9.04/14.60 µs, initial 14.94/10.34/15.83 and revised
12.37/9.19/14.48. With the identical mixed-buyer test harness and
without CPU profiling, the three sets were 12.24/9.04/14.23,
12.23/9.12/14.42 and 12.42/8.87/14.14. These measurements do not
isolate a causal slowdown in the old calling convention. The revision
keeps ordinary chunks unchanged.

On the revised dispatcher, three mixed runs at limit 50 gave mean
13.01 µs, p50 13.00, p95 17.92, p99 20.79 and p99.9 26.63 versus
UUID 12.25/12.13/16.33/18.79/41.63. These are medians across runs.
Build 41.74 vs 120.94 ms, retained 907357 vs 1856651 B, peak 11755984
vs 6364240 B. Warm Search used zero bytes on each side.

### Mixed scratch correction

Three runs per seed including ABBA synthetic repeats gave median ratios
of 0.707/1.049/0.925 for 1/4/100 points on the initial patch. Four
points in the global 10 km fixture exceeded the previous time by over
9% on both seeds. In longer 100 ms loops rotating 32 starting positions
the previous and revised times were 7.66 and 8.05 µs. A request used
32 KiB of partition links even for 512 logical IDs.

For mixed requests with at most 2048 IDs, initialize 4 KiB of links.
Storing a slice in the scratch descriptor cost 4096 B and one allocation
per mixed request. The allocation profile attributed 262 MB to
searchPoints. Pass the slice separately through the split and traversal
calls to keep the array on the stack. Repeat in ABBA order with CPU
and heap profiles, 120 ms per case. Global 10 km at four points took
7.52 vs 7.71 µs previously, regular 10 m 7.54 vs 7.77 and islands
with 256 shapes 13.36 vs 13.23. All reported zero allocations/op.
On 10k shuffled House requests, two runs per version, 99+1/4/16 points
fell from 15.35/14.38/18.74 to 14.55/13.71/17.86 µs.

The typed path still uses the shared scratch pool. A cold pool can
allocate. For example, the initial 512-shape synthetic case with a
single point recorded 4256 bytes in three allocations across 256
requests after an empty warm-up. Warm production numbers do not imply
a guarantee for the first request after GC.

## Final measurements

After both corrections, repeat the full matrix of Fresh cohorts and
point mixes. At limit 50 the three 10k mixed runs took 12.66/12.72/14.22
µs per request, p99 20.17/20.25/30.63. UUID took 12.53/12.83/12.33,
p99 24.17/21.25/19.08. Median mean/p50/p95/p99/p99.9 was
12.72/12.71/17.58/20.25/25.88 µs versus 12.53/12.29/17.00/21.25/39.25.
The mean ratio is 1.015 and the p99 ratio 0.953. The tails vary enough
that a consistent p99 advantage cannot be inferred. The previous radius
mean was 502.34 µs across three runs. All 48 standard cases and 90
point cases reported 0 B/op and 0 allocs/op.

| Shuffled points | Radius mean / p99 µs | UUID mean / p99 µs |
|---|---:|---:|
| One | 12.67 / 20.29 | 12.26 / 19.21 |
| 99+1 | 14.10 / 25.13 | 12.41 / 19.21 |
| 50+50 | 13.12 / 22.29 | 14.57 / 21.04 |
| Four | 14.64 / 26.63 | 19.84 / 40.46 |
| Sixteen | 16.84 / 26.54 | 21.59 / 33.58 |
| 100 | 39.44 / 61.58 | 35.03 / 56.58 |

Build took 40.46 vs 117.16 ms, allocated 11.50 vs 2.74 MB, retained
907364 vs 1856649 B and peaked at 11755984 vs 6364240 B. At limits
10/30/50/100/200 the first mixed means were 13.03/12.90/12.66/12.69/
13.29 µs and live sizes were 1.047/0.916/0.907/0.907/0.907 MB.
