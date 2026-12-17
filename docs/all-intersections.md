# Equality intersections in All

The candidate mask is local to a sorted block of at most 64 distinct
internal IDs. Bit 9 means the tenth ID in that block. Intersecting that mask
with a global bitmap without translating positions would return wrong IDs.
This matters even when both operands happen to occupy one machine word.

## Build and Search

* The physical index still uses singletons, sorted short lists through 32
  IDs, then Roaring. This boundary governs insertion, duplicates, sharing
  and enumeration. It is independent of the width of a Search mask.
* Build considers exact postings of a root All after interning and before
  publication. Inspected roots, exclusions, memory-limited builds and
  experimental Exact cells retain their previous storage. The existing
  spatial index, ordering, getters, grouping and public API are unchanged.
* The adaptive planner requires at least 128 internal IDs for extra storage.
  It examines up to 16 postings per equality child for a full-universe
  bitmap, compresses that bitmap with RunOptimize and measures the change
  in Roaring payload. One half of the saving above 128 bytes, capped at
  64 MiB total, can fund projections. These estimates are conservative
  accounting for payloads, not an allocator or RSS guarantee. Without
  savings the existing representations serve Search directly.
* Dense candidates get first claim on that budget. A full posting needs
  only a marker. A posting covering at least 1/16 of the internal ID space
  can use a bit vector (at most two payload bytes per member before word
  rounding). Sparser bitmaps through 128 IDs can get a sorted copy. A
  64-slot cache checks bitmap identity before sharing a projection. Within
  a priority class the first eligible postings that fit win. A collision
  can reduce sharing but cannot substitute another posting.
* A bitmap keeps its original pointer for cardinality, whole intersections,
  Local and enumeration. Its unused short-list pointer can reference a
  length-prefixed projection. Its size remains zero. The capacity byte
  identifies the plan only on bitmap postings. The planner adds no fields
  to the per-key structure and no writable state shared by searches.
* Search removes already accepted wildcard slots from the work. Four live
  candidates justify merging a short sorted list. For a sorted bitmap copy
  use merge at 16 or fewer list members per live candidate. Below that
  candidate count probe Roaring. The forced array also seeks over long
  gaps above 256 members. For dense vectors, a contiguous prefix spanning
  at least eight positions permits a shifted window across up to three
  uint32 words. AND with the active mask preserves gaps from earlier checks.
  Scattered candidates use individual bit tests.
* Whole bitmap intersections retain the existing Roaring And path. An
  operand covering the internal universe is an identity. Skip it after
  the first operand. A prototype compressed partial runs too. Roaring's
  array/run intersection can allocate a new array even for a run covering
  every live ID. The 1,024-ID full-survival EG case gained 2,072 bytes per
  affected intersection. Restrict compression to full postings and bypass
  identity intersections, including in recycled Local contexts.
  Move borrowed, proved full postings past the active operand slice before
  costing the remaining intersections. Keep the first source and preserve
  owned buffers for release. Estimated cardinality alone cannot prove identity.
  An identity also leaves the candidate count unchanged. Skip the decision
  to switch to per-ID validation until an actual narrowing step, even when
  compression puts the full posting first among remaining operands.
  See the [scaled release control](releases/release-0.11.0.md#full-postings).
* The five forced strategies are internal controls. They use the same
  anchor and residual filters as adaptive Search. Forcing applies where a
  posting and budget permit it. Singletons, wildcards, cached answers and
  whole-set operations can bypass the tested kernel. The forced Roaring
  And intersects an existing wide prefix once, otherwise builds a scratch
  bitmap from active IDs, intersects it and maps hits back to slots. Forced
  Dense And gathers scattered IDs by word and maps them back too.

## Measurement protocol

The reference is 76aff187. The candidate is the production Go diff in the
commit introducing this document. The SHA-256 of the Git production patch
(`git diff 76aff187 HEAD -- '*.go' ':!*_test.go'` at that commit) is
`325aff000b8dbdb00f2eb68a11f5ea7d89b44cef7c1ba332f874d912389aa982`.
Apple M1 Max, macOS arm64, Go 1.27.3,
GOMAXPROCS=1, GOGC=100. Runs were serialized. All numbers are local.
Use the same RULEIX_PRODUCTION_DUMP and the unchanged public benchmark
sources from the reference for each build. [Fixture and oracle details](production-public-benchmark.md)
include synthetic store coordinates. The two workloads have different hit
counts. Compare each workload with its own baseline.

In disposable source copies select the private defaultIntersection from
intersectionArray, intersectionContains, intersectionAnd, intersectionDense,
intersectionBits or intersectionAuto before building. The five-way screen
used one binary selecting that variable once at process startup. A separate
production binary uses the committed constant. The forced screens used
the development layout before moving the full-posting size to pool
padding. Only adaptive creates the full marker. The final adaptive runs
include both identity fixes. The library reads no switch.

```sh
export GOMAXPROCS=1 GOGC=100
go test -run '^TestStoreRadiusDump$' -bench '^BenchmarkProduction(Batch|StoreRadius)$/^Fresh$/.*/^100$' -benchtime=10000x -benchmem
go test -run '^$' -bench '^BenchmarkProduction(Dump(Build|Retained)Probe|StoreRadius(Build|Retained))$' -benchtime=12x -benchmem
go test -run '^$' -bench '^BenchmarkGeoSearch$' -benchtime=300ms -count=3 -benchmem
go test -run '^$' -bench '^BenchmarkAllIntersection(Matrix|Storage)$' -benchtime=1x -v
go test -run '^$' -bench '^Benchmark(GeoDispatch|Wide)Matrix$' -benchtime=1x -v
RULEIX_WIDE_HOLDOUT=1 RULEIX_GEO_HOLDOUT=1 go test -run '^$' -bench '^Benchmark(GeoDispatch|Wide)Matrix$' -benchtime=1x -v
RULEIX_SCALE_MODE=cold go test -run '^TestScaleTenMillionMemory$' -v
```

The StoreRadius commands refer to the historical harness. See [House radius](performance/house-measurements.md#house-radius) for its replacement.

For Wide time only public mode 4 and compare with ordered Direct. For Geo
Dispatch time mode 2 and preserve the reference checks. Wrap fixture Build
in sampleBuild, keeping rows and IDs live. This removes unrelated timings
from the existing matrix drivers. Peak is the increase in HeapAlloc with
GC disabled across Build, live is the post-GC increase. Production retained
uses the 12-index probe. The 10M stream instead samples heap at 5 ms
intervals with GC enabled. Its observed peak is a lower bound. Build inputs,
query bank generation and CPU/heap profiling are outside Search timings.

## Exact kernel and threshold sweep

Each seed has 456 cells over universes 512, 4,096 and 65,536, list sizes
8–512 and density probes from roughly 0.1% to 100%, 1/4/8/16/32/64 IDs
in runs and scatters. Each row emits seed, universe, cardinality, active
count, run flag, hits and seven triples of median ns, bytes and allocations
per intersection. Three rotated timings reuse one fixture. The kernel
reference probes the original physical representation. Adaptive here
assumes a projection fits. Public Search includes admission and reuse.

| Strategy | Median ns 11 / 7919 | p99 across cells ns 11 / 7919 | Geometric ratio to probes 11 / 7919 |
| --- | ---: | ---: | ---: |
| Original probes | 130.5 / 129 | 1520 / 1301 | 1 / 1 |
| Sorted | 47 / 51 | 877 / 726 | .400 / .407 |
| Roaring Contains | 153 / 148.5 | 1443 / 1526 | 1.136 / 1.125 |
| Roaring And | 230.5 / 248.5 | 2441 / 1690 | 2.102 / 2.115 |
| Dense probes | 17 / 17 | 91 / 174 | .125 / .126 |
| Dense And | 8 / 8 | 143 / 187 | .094 / .096 |
| Adaptive | 16 / 16 | 926 / 979 | .141 / .139 |

Only scratch Roaring And allocated regularly (median 96 B and 6.5 allocations
across cells). Replaying each measured kernel per cell with one threshold
changed gives the following geometric time ratios on seed 11. This model
excludes dispatch cost and budget competition.

| Parameter | Values in order | Ratios |
| --- | --- | --- |
| Sorted copy ceiling | 8, 16, 32, 64, 128, 256, 512 | .168, .168, .168, .151, .139, .137, .135 |
| Dense minimum, reciprocal | 4, 8, 16, 32, 64, 100, 1000 | .199, .176, .139, .132, .127, .127, .091 |
| Sorted members per candidate | 1, 2, 4, 8, 16, 32, 64, 128 | .163, .155, .148, .143, .139, .138, .139, .139 |
| Short-list minimum live count | 1, 4, 8, 16, 32 | .138, .139, .146, .156, .169 |
| Window span | 1, 4, 8, 16, 32, 64 | .142, .140, .139, .143, .149, .159 |

The independent seed gives .139 with the selected settings. Raising the
ceiling to 512 costs 857 vs 776 projected bytes per cell on average.
A 1/1000 density floor costs 1,641. A span of eight wins on both seeds.
The small difference at one live ID does not warrant scanning long lists
for a singleton. These are operating points under a memory budget.

The storage control builds 64 copies of each of seven ordered lists, 448
postings total. Medians over three universes follow. This isolates payload
construction, excluding ingestion and duplicate handling. Array length
above 255 is possible only in this isolated slice control. A physical
cutover of 64 saved 1,024 live bytes over 32 in this mix. Moving the global
insertion threshold would also change unrelated indexes and rebuild pools.

| Array limit | Build µs | Peak / allocated B | Allocations | Live B |
| ---: | ---: | ---: | ---: | ---: |
| 8 | 454.9 | 322016 | 4113 | 193024 |
| 16 | 451.5 | 317920 | 3666 | 188160 |
| 32 | 419.8 | 313056 | 3154 | 184576 |
| 64 | 1116.0 | 304864 | 2578 | 183552 |
| 128 | 949.3 | 294368 | 1937 | 189568 |
| 256 | 252.0 | 301408 | 1233 | 220672 |
| 512 | 33.9 | 292200 | 458 | 276480 |

## Public sensitivity and work counts

In a separate trial binary make the four thresholds variables, rebuild
the store fixture for each setting and run the unchanged Fresh/mixed
stream for 3,000 requests. Rotate 21 choices over three passes. Median
µs/request with one parameter varied and all others fixed follow.

| Parameter | Values in order | Store Radius µs |
| --- | --- | --- |
| Sorted copy ceiling | 8, 16, 32, 64, 128, 256, 512 | 29.33, 25.03, 25.35, 25.74, 25.50, 26.00, 24.89 |
| Dense minimum, reciprocal | 4, 8, 16, 32, 64, 100, 1000 | 28.29, 29.04, 25.50, 39.31, 39.10, 39.65, 38.40 |
| Sorted members per candidate | 4, 8, 16, 32, 64 | 25.63, 25.46, 25.50, 28.30, 26.59 |
| Window span | 4, 8, 16, 32, 64 | 25.07, 25.50, 26.44, 25.72, 26.09 |

Density materially changes which sets fit. Spending the budget on
low-density copies first also cost 38.71 µs in the earlier single-pass
prototype. The selected 1/16 threshold with two passes avoids that cost.
The trace below shows no sorted copies or dense windows in this particular
radius workload. Do not select those thresholds by small timing differences
in this table. The kernel sweep measures them directly.

A separate untimed build counted nonempty calls at intersectSlots and
whole wide prefixes. Search each of the 64 mixed bank requests once, 100
offers each. Sum the popcounts entering and leaving the kernel. These
counts exclude cached results, direct scalar checks and non-equality
predicates. They do not measure circles or unique returned IDs.

| Adaptive work | UUID calls / input / output | Store Radius calls / input / output |
| --- | ---: | ---: |
| Short probes | 167 / 357 / 6 | 0 |
| Sorted merge | 479 / 3520 / 18 | 0 |
| Roaring Contains | 381 / 2318 / 94 | 0 |
| Dense probes | 374 / 2377 / 610 | 1019 / 25770 / 12949 |
| Full identity | 64 / 389 / 389 | 1892 / 19909 / 19909 |
| Total | 1465 / 8961 / 1117 | 2911 / 45679 / 32858 |

All five forced modes gave the same input/output totals. The Roaring And
control combined 12,086 radius slots into 83 whole prefixes. It still
built 2,695 scratch bitmaps for 33,593 slots. Both fixtures have 1,447
internal IDs and 17 bitmap postings containing 3,991 members. Adaptive
uses one full marker, seven dense vectors (1,316 bytes) and nine unchanged
bitmaps. All-dense needs 3,196 bytes and all-sorted needs 16,032 bytes.

| Separate cold Build peak B above fixture | UUID | Store Radius |
| --- | ---: | ---: |
| Original policy in trial binary | 6363032 | 1027296 |
| Sorted | 6380104 | 1044416 |
| Roaring Contains | 6363080 | 1027296 |
| Roaring And | 6363080 | 1027296 |
| Dense probes | 6366296 | 1030560 |
| Dense And | 6366296 | 1030608 |
| Adaptive | 6364416 | 1028680 |

The original-policy row here disables projection planning in the same
instrumented binary. The detached reference supplies the other baselines.
The peak probe creates a fresh builder with GC disabled. Warm Build below
reuses a builder.

## CPU and allocation attribution

Profile each mixed stream separately at 10,000 calls with cpuprofile and
memprofile (16,384-byte sampling), then repeat StoreRadiusBuild at 400ms.
Use pprof top with tagfocus phase=search, focus on Search or searchBatch
and relative percentages. Inspect alloc_space and inuse_space separately
because whole-process profiles include fixture construction. Samples are
short and give attribution rather than precise CPU fractions.

On the reference radius stream Bitmap.Contains accounted for 56.8%
cumulative CPU, with 45.9% flat in binarySearch. Forced Contains still
spent 57.9% in Contains. Forced sorted spent 37.5% in merge, including
31.3% in seek. Seeking over gaps cut the early linear-merge Geo Dispatch
ratio from 11.87 to 1.72 on seed 11. Forced scratch And spent 64.0% in
roaringSlots. AddMany and reusing an existing prefix reduced the first
prototype's 8,192 B / 456 allocations per request to 7,528 B / 429.
The scratch bitmap and conversion back to slot positions remain necessary
for that implementation. The adaptive trial spent 5.6% in intersectSlots.
The final radius CPU sample had no binarySearch frame. The final
StoreRadiusBuild alloc_space profile with nodefraction zero attributed
0.19 MiB to equalitySet.project over 204 timed builds. The extra nine
Build allocations cover seven dense payloads and planning/compression
work. The CPU sample did not resolve a stable planner percentage.
The extra 1,376 allocated bytes in the radius Build buy lower Search
latency while the measured live index shrinks by 1,732 bytes.

A focused E and EG control used wideFixture with seed 11, K=1024, width
5, one group, 100% survival, pattern 0, mode 4, preallocated output,
5,000 calls and a 512-byte profile sampling rate. With compression and
only the whole And fix, EG allocated 10,361 B / 10 objects per request.
The alloc_space profile traced 49.33 MiB to Bitmap.Intersects through
runContainer16.andArray in runWideGroup. Bypassing the disjointness test
for a full operand removed that stack. EG went from 64.81 µs on the
reference to 34.03 µs with zero allocations on both. E went from
68.03 µs / 32,978 B / 43 allocations to 48.40 µs / 22,616 B / 33.

## End-to-end results

The table gives mean / p99 / p99.9 µs per Fresh mixed request of 100
offers, then Search bytes / allocations per request. R denotes Roaring.

| Plan | UUID | Store Radius | UUID B / objects | Radius B / objects |
| --- | ---: | ---: | ---: | ---: |
| 76aff187 | 14.02/23.92/38.29 | 56.48/325.29/790.17 | 0/0 | 0/0 |
| Sorted | 12.37/18.83/20.88 | 34.91/213.83/323.00 | 0/0 | 0/0 |
| R Contains | 13.58/23.00/28.00 | 53.87/309.04/735.67 | 0/0 | 0/0 |
| R And | 14.36/22.79/31.75 | 53.53/348.38/551.62 | 1023/73 | 7528/429 |
| Dense probes | 11.19/16.88/20.67 | 25.62/191.96/294.67 | 0/0 | 0/0 |
| Dense And | 15.97/40.54/69.17 | 28.24/215.12/340.29 | 0/0 | 0/0 |
| Adaptive | 12.23/18.54/21.50 | 25.43/208.96/363.38 | 0/0 | 0/0 |

Two more 10,000-request samples in reference, candidate, candidate,
reference order gave UUID means of 15.32, 12.71, 11.80, 14.31 µs.
Store Radius gave 61.95, 25.35, 25.05, 56.35 µs. Including the first
run, median means were 14.31 to 12.23 and 56.48 to 25.35 µs.
Tail estimates vary more than means. They are empirical request
quantiles, with just ten observations in the last 0.1% per run.

Warm Build cells give ms / allocated bytes / allocation count /
retained bytes per index, 12 iterations.

| Plan | UUID | Store Radius |
| --- | ---: | ---: |
| 76aff187 | 108.922/2746094/25448/1859672 | 1.968/768894/3640/198089 |
| Sorted | 116.393/2759674/25465/1874913 | 2.002/786149/3657/215188 |
| R Contains | 113.118/2742594/25448/1859679 | 1.977/769074/3640/198119 |
| R And | 115.884/2749945/25449/1857833 | 1.993/769054/3640/198116 |
| Dense probes | 117.922/2745854/25465/1861119 | 2.113/772326/3657/201376 |
| Dense And | 114.466/2749530/25465/1866615 | 2.499/772333/3657/201384 |
| Adaptive | 109.078/2747478/25457/1856112 | 2.072/770270/3649/196357 |

All cohort means in µs. U denotes UUID and R in the row label denotes
Store Radius. The workload named intersectzero can return radius hits.

| Cohort | 76aff187 | Sorted | R Contains | R And | Dense probes | Dense And | Adaptive |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| U/mixed | 14.02 | 12.37 | 13.58 | 14.36 | 11.19 | 15.97 | 12.23 |
| U/tiny | 9.1 | 8.79 | 9.04 | 10.1 | 8.36 | 8.71 | 8.78 |
| U/medium | 14.81 | 14.11 | 14.35 | 15.12 | 11.96 | 12.15 | 12.74 |
| U/broad | 17.58 | 14.28 | 16.73 | 17.2 | 13.45 | 13.87 | 14.43 |
| U/zero | 1.43 | 1.38 | 1.37 | 1.38 | 1.4 | 1.55 | 1.44 |
| U/storezero | 1.51 | 1.47 | 1.42 | 1.45 | 1.47 | 1.46 | 1.5 |
| U/slotzero | 1.36 | 1.37 | 1.28 | 1.29 | 1.34 | 1.32 | 1.35 |
| U/intersectzero | 2.96 | 2.83 | 2.78 | 2.92 | 2.84 | 3.24 | 2.88 |
| R/mixed | 56.48 | 34.91 | 53.87 | 53.53 | 25.62 | 28.24 | 25.43 |
| R/tiny | 50.97 | 32.26 | 49.01 | 48.85 | 24.72 | 25.69 | 23.99 |
| R/medium | 63.87 | 37.23 | 60.81 | 60.51 | 28.27 | 33.73 | 27.57 |
| R/broad | 58.25 | 37.14 | 57.75 | 58.61 | 27.0 | 29.28 | 26.49 |
| R/zero | 14.48 | 12.35 | 14.41 | 13.28 | 12.47 | 12.35 | 12.84 |
| R/storezero | 1.29 | 1.65 | 1.31 | 1.36 | 1.28 | 1.34 | 1.33 |
| R/slotzero | 1.19 | 1.2 | 1.19 | 1.25 | 1.17 | 1.23 | 1.19 |
| R/intersectzero | 4.62 | 4.55 | 4.69 | 4.94 | 4.39 | 4.63 | 4.62 |

### Scale and spatial-only controls

Use the [10M probe](experiments/ten-million-memory/README.md) with its
scale memory test and model copied as test sources into each disposable
production fixture build. Keep the two tested revisions instead of the
historical runner's frozen source. One cold stream per mode, 150,006
unique IDs and 13 validated samples each. Decimal MB. Duration includes
diagnostics and is a single sample. Peak above fixture varies with GC.

| Plan | Seconds | Allocated MB | Peak MB | Live MB | Allocations |
| --- | ---: | ---: | ---: | ---: | ---: |
| 76aff187 | 13.37 | 754.313 | 407.415 | 214.343 | 2228910 |
| Sorted | 14.05 | 756.002 | 412.106 | 216.037 | 2230264 |
| R Contains | 14.32 | 754.314 | 410.334 | 214.343 | 2228910 |
| R And | 13.06 | 754.314 | 335.384 | 214.348 | 2228911 |
| Dense probes | 14.72 | 780.137 | 424.608 | 240.17 | 2230264 |
| Dense And | 14.4 | 780.137 | 426.239 | 240.173 | 2230264 |
| Adaptive | 14.98 | 754.318 | 412.901 | 214.341 | 2228927 |

GeoSearch alone has no All intersection. Medians in ns across three
300 ms runs. Variation across forced settings here is a noise control.

| Plan | 1K | 10K | 100K | 1M |
| --- | ---: | ---: | ---: | ---: |
| 76aff187 | 192.5 | 559.1 | 3640.0 | 60004.0 |
| Sorted | 211.5 | 664.6 | 3964.0 | 62942.0 |
| R Contains | 191.9 | 561.1 | 3704.0 | 67320.0 |
| R And | 197.9 | 584.1 | 3990.0 | 66551.0 |
| Dense probes | 201.3 | 592.6 | 3903.0 | 65577.0 |
| Dense And | 209.6 | 599.2 | 3854.0 | 61722.0 |
| Adaptive | 202.0 | 586.9 | 4004.0 | 61099.0 |

For the spatial-only control four additional 300 ms samples per binary
in alternating pairs gave medians of 210/211, 597/623, 3977/4089 and
67213/67436 ns (reference/adaptive). There is no equality planning in
this fixture. The single three-sample sweep alone cannot establish
a speedup or a slowdown. Allocations remained 2, 5, 15 and 124 per call.

## Wide and Geo Dispatch

Each seed has 28,740 Wide and 3,920 Geo Dispatch cells. Seed 7919 changes
the equality postings as well as the requests. Keep the corresponding
reference for each seed. The forced screens retain each kernel's last
implementation (including sorted seek and whole-prefix And). Timing
columns W, E, Other and G are medians of paired ratios to 76aff187 for
all Wide, Wide shapes containing E, remaining Wide and Geo Dispatch.
The next columns show median / p99 / p99.9 of cell times in µs, not
request quantiles. The last columns count cells with measured nonzero
bytes. Very small differences can include runtime noise.

| Seed | Plan | W | E | Other | G | Wide µs | Geo µs | W alloc | G alloc |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 11 | 76aff187 | 1.0 | 1.0 | 1.0 | 1.0 | 15.9/593.0/1812.4 | 11.5/503.0/961.6 | 3636 | 0 |
| 11 | Sorted | 0.978 | 0.922 | 0.995 | 1.723 | 13.4/378.2/1596.3 | 20.0/1001.1/1352.1 | 3636 | 0 |
| 11 | R Contains | 0.981 | 0.987 | 0.978 | 0.962 | 13.7/373.6/1558.6 | 9.7/359.9/634.8 | 3636 | 0 |
| 11 | R And | 1.012 | 1.007 | 1.012 | 1.056 | 14.3/350.1/1557.4 | 12.0/360.4/641.6 | 11127 | 3808 |
| 11 | Dense probes | 0.961 | 0.738 | 0.994 | 0.981 | 12.1/333.3/1627.5 | 12.3/595.2/1630.8 | 3636 | 0 |
| 11 | Dense And | 1.011 | 0.884 | 1.031 | 0.852 | 15.5/371.9/1683.0 | 9.4/348.9/813.9 | 3636 | 0 |
| 11 | Adaptive | 1.004 | 0.983 | 1.008 | 0.95 | 14.1/386.3/1579.2 | 9.5/329.4/517.9 | 3636 | 0 |
| 7919 | 76aff187 | 1.0 | 1.0 | 1.0 | 1.0 | 16.3/516.7/1657.2 | 10.9/466.1/816.6 | 3636 | 0 |
| 7919 | Sorted | 0.99 | 0.955 | 0.997 | 2.106 | 16.5/636.5/2273.6 | 22.7/1157.0/1604.6 | 3636 | 0 |
| 7919 | R Contains | 0.998 | 1.006 | 0.996 | 0.963 | 16.8/484.8/1563.7 | 9.7/350.2/587.5 | 3636 | 0 |
| 7919 | R And | 0.996 | 0.994 | 0.996 | 1.1 | 15.7/421.5/1565.3 | 12.3/387.8/739.2 | 11127 | 3808 |
| 7919 | Dense probes | 0.969 | 0.755 | 0.992 | 0.852 | 13.9/693.5/2633.0 | 9.8/353.4/942.6 | 3637 | 0 |
| 7919 | Dense And | 0.976 | 0.765 | 0.997 | 0.804 | 13.5/429.8/1571.7 | 8.5/250.6/462.6 | 3636 | 0 |
| 7919 | Adaptive | 0.952 | 0.928 | 0.957 | 0.97 | 14.2/431.9/1537.5 | 10.1/368.5/771.0 | 3636 | 0 |

Median fixture Build ms / peak MB / allocations / live MB. With the GC
disabled during this measurement the heap delta equals allocated bytes.

| Seed | Plan | Wide | Geo Dispatch |
| --- | --- | ---: | ---: |
| 11 | 76aff187 | 2.79/2.200/2232/0.289 | 166.56/47.950/24262/9.746 |
| 11 | Sorted | 2.81/2.276/2240/0.366 | 162.62/48.521/24569/10.450 |
| 11 | R Contains | 2.82/2.200/2232/0.289 | 161.93/47.950/24262/9.746 |
| 11 | R And | 2.92/2.200/2232/0.289 | 159.17/47.950/24262/9.746 |
| 11 | Dense probes | 2.86/2.267/2240/0.469 | 175.03/54.505/24568/12.125 |
| 11 | Dense And | 3.13/2.267/2240/0.469 | 169.54/54.505/24568/12.125 |
| 11 | Adaptive | 2.92/2.200/2232/0.289 | 158.71/47.950/24262/9.746 |
| 7919 | 76aff187 | 4.18/3.266/3226/0.649 | 170.25/47.949/24168/9.746 |
| 7919 | Sorted | 4.31/3.348/3356/0.821 | 170.81/48.519/24431/10.450 |
| 7919 | R Contains | 4.11/3.266/3226/0.649 | 164.75/47.949/24168/9.746 |
| 7919 | R And | 4.05/3.266/3226/0.649 | 165.33/47.949/24168/9.746 |
| 7919 | Dense probes | 4.23/3.418/3356/0.937 | 170.25/54.505/24431/12.125 |
| 7919 | Dense And | 4.17/3.418/3356/0.937 | 166.85/54.505/24431/12.125 |
| 7919 | Adaptive | 3.83/3.266/3226/0.649 | 165.34/47.949/24168/9.746 |

The two adaptive Wide ratios straddle parity. The eligibility gate often
keeps the original storage on these fixtures. No uniform Wide improvement
is assumed. The forced dense results explain why density matters, but the
10M control shows the cost of copying every bitmap. Retain the budget
gate, the original Roaring path when it cannot pay for a projection, and
the existing whole-set planner. Forced scratch And remains a benchmark
control only. No spatial index is removed by these changes.

## Short-request controls and decision

The miss cohorts in eight additional separate-process samples were noisy.
For instance UUID storezero medians were 1,468 and 1,622 ns, with runs
up to 2,183 ns on the candidate. To separate long-run drift from kernel
cost, pre-generate 1,536 Fresh requests per cohort in each binary with the
same stream seed. Use capacity 64 per offer, warm once and time Search
including resetting output lengths. Alternate the two binaries for each
pair, reversing their order each round and rotating the ten workloads by
three positions. Only one binary runs at a time. Repeat 18 pairs in each
of two independent process launches. Ratios below are medians of paired
candidate/reference times.

| Cohort | UUID run 1 / 2 | Radius run 1 / 2 |
| --- | ---: | ---: |
| zero | .998 / 1.010 | .906 / .907 |
| storezero | 1.012 / 1.007 | 1.001 / 1.006 |
| slotzero | 1.002 / .998 | .998 / .994 |
| intersectzero | 1.001 / .995 | .951 / .948 |
| mixed | .864 / .863 | .466 / .465 |

The large miss-cohort differences did not reproduce under alternation.
UUID storezero remained close to parity (4.5 and 9.5 ns differences
between medians, 12 of 18 slower pairs in each launch). This miss returns
before mask evaluation. Small effects at that scale remain uncertain.
Mixed was faster in every pair on both workloads.

Accept the adaptive plan. In the 12x comparison UUID Build was essentially
flat and radius Build took 0.104 ms longer. The radius Search saving was
about 31 µs per mixed request of 100 offers. Roughly four such requests
amortize that measured difference. This estimate depends on the fixture
and does not predict production throughput. Use the original revision for
a complete rollback. The five strategies remain private controls.
