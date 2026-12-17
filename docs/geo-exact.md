# Exact cell keys and late radius checks

This experiment implements three alternative Build plans for
[WithinRadiusBy](geo-radius.md). For highly shared geometry the normal build can select [physical shape postings](geo-postings.md). Other cases retain
[adaptive spatial indexing](geo-grid.md). No public options change.
The experimental code is compiled with `-tags ruleix_exactgrid`.
Use the test environment switch only for the benchmark or scan named
below. No environment switch is read by the library.

The subsequent [All intersection comparison](all-intersections.md) uses the normal spatial plan on both sides.

## Candidate generation

Project unit vectors using the two axes that remain after dropping
the axis with greatest absolute coordinate sum. Shift by 3 and use
power-of-two widths 8 / 2^level through level 28. Pack two 29-bit
coordinates and the level into a uint64 equality key. Add the ID to
every cell touching the outward-rounded chord box. For caps larger
than a hemisphere use a conservative radius of 2. For All a separate posting
records proven full coverage using the existing grid depth bound.
The query must lie on the same side and at sufficient depth to use
that proof. A whole-sphere cap is valid on both sides.

Single-Level rounds the larger of projected spacing and 0.65 times
the RMS chord radius up to the next grid width. Spacing is the square
root of projected center-box area divided by circle count. Multi-Level
uses the same rule with each circle's radius. Standalone Multi-Level
also floors the width at half the RMS for distributions that do not
meet the wide-spread condition below. Adaptive selects multiple
levels when the largest radius exceeds four times the larger of RMS
and spacing. These are experimental cost heuristics.

For each populated child, merge the closest occupied ancestor after
that ancestor has inherited its own parents. A query probes occupied
levels from fine to coarse until it finds one posting. This suffices
because cells are nested. The search does no runtime bitmap union.
Abort ancestor expansion above 16 inherited IDs per input circle on
average for Adaptive and 128 for forced Multi-Level, then rebuild at
the single RMS level. This limits inherited
references, not total heap usage. There is no BVH behind that limit.
Forced experiments reject inspected and memory-limited builds. The
ordinary planner still handles these configurations.

## Execution

The cell operand is an actual Include rule. Its equalityIndex holds
ordered singleton, short-array or Roaring postings. All retains its
normal choice of anchor, typed groups, chunked and wide paths, local
fallback, exclusions and operand ordering. The experimental plan
prepares decoded groups where eligible. Group checks can also use
one bit per internal ID for bitmap postings with at least one member
per 64 IDs. Each such mask costs at most eight bytes per member.
Roaring remains the enumeration and intersection source.

A private executor emits internal IDs into request scratch. A standalone
rule without wildcards reads its equality posting directly. For All,
the ordinary matcher first finishes all other filters. Only then does
the outer search check the surviving IDs against the actual point and
append public IDs. A coarse result can be reused across two different
points in a cell. A refined result cannot. Interning uses the center
and signed chord bits, preserving the distinction between zero radius
and whole sphere. Repeated IDs retain additional circles. A 64-slot
cache reuses shared circle decisions only for the identical unit vector
and operand. Collisions cause another test. Wildcards bypass geometry.
The circle array is compacted in place after coverage construction.

## Reproduction

Apple M1 Max, darwin/arm64, Go 1.27.3, GOMAXPROCS=1, GOGC=100.
The StoreRadius commands refer to the historical harness. See [House radius](performance/house-measurements.md#house-radius) for its replacement.

Baseline 7eea03f1. Candidate production diff SHA-256
`1239f3266fa44b827728a1a8ed0eed51afab964357bdbeff0bdf03596569d7ed`
from `git diff 7eea03f1 -- '*.go' ':!*test.go'`. Compare the untagged parent and untagged candidate
separately from strategy comparisons in the same tagged binary. The
tag adds a slice header to each equality set and one pointer to Index
even for the tagged controls. Normal builds use zero-size fields.
The test modes are bvh, unset (current), single, multi and adaptive.
Their numeric codes in layout output are 1, 0, 4, 5 and 6.

```sh
export GOMAXPROCS=1 GOGC=100
go test -tags ruleix_exactgrid -run '^TestExactGrid' .
go test -tags ruleix_exactgrid -run '^$' -bench '^BenchmarkExactLayouts$' -benchtime=1x -count=3 -v .
go test -tags ruleix_exactgrid -run '^$' -bench '^BenchmarkExactPlanning$' -benchtime=10x -count=3 -benchmem .
for mode in bvh '' single multi adaptive
do
  export RULEIX_EXACT_GRID="$mode"
  go test -tags ruleix_exactgrid -run '^$' -bench '^BenchmarkGeoSearch$' -benchtime=300ms -count=3 -benchmem .
  go test -tags ruleix_exactgrid -run '^TestStoreRadiusDump$' -count=1 .
  go test -tags ruleix_exactgrid -run '^$' -bench '^BenchmarkProduction(Batch|StoreRadius)$/^Fresh$/.*/^100$' -benchtime=10000x -benchmem .
  go test -tags ruleix_exactgrid -run '^$' -bench '^BenchmarkProduction(Dump(Build|Retained)Probe|StoreRadius(Build|Retained))$' -benchtime=12x -benchmem .
done
unset RULEIX_EXACT_GRID
```

Use the [same private dump](performance/house-measurements.md#reproduction-and-measurements)
in RULEIX_PRODUCTION_DUMP. Synthetic buyer and store coordinates preserve
each store's distinct customer count, not the original membership.
The 100-offer streams reuse the same request seeds. Search includes
writing all IDs into warmed destinations. Build excludes fixture generation.
The layout probe times 2,048 center queries with stride 7,919 and a
preallocated destination. Its columns after layout, size and strategy
are Build ns, allocated bytes, allocations, pre-GC heap growth, post-GC
retained bytes, mean, p99 and p99.9 ns, bytes and allocations per query,
level count, directory slots or occupied keys, references, inherited
references, mean candidates and mean remaining geometric checks.
The peak proxy measures heap growth with GC disabled through Build.
It includes temporary allocations and excludes the input and process RSS.

## Batch matrices

Follow the [matrix protocol](geo-grid.md#batch-matrices) in isolated
test copies. Run `-bench '^Benchmark(GeoDispatch|Wide)Matrix$' -benchtime=1x -v`.
Use seed 11, then set RULEIX_GEO_HOLDOUT=1 and RULEIX_WIDE_HOLDOUT=1 for
7919 and reverse the mode order. Time only public mode 4 in Wide and
mode 2 in Dispatch. When forcing Exact, build a second independent BVH
fixture outside timing for the Direct and Local references. Direct on
the transformed root alone would omit refinement. Keep existing ordered
ID and match-count checks. Wrap fixture Build with sampleBuild and keep
inputs alive. The matrices cover 28,740 Wide cells, including 17,244
with geography, and 3,920 Geo Dispatch cells per mode and seed.
All 326,600 cell comparisons passed.

Ratios are medians of paired per-cell times divided by Current, with
three samples per cell. Tails here are across cell medians. Allocating
cells use the fixtures' original counters, bytes per call in round one
for Wide and any allocations in three rounds for Dispatch. Matrix data
uses the initial 16N merge guard. The geographic Wide fixtures have one
radius. Dispatch has a narrow radius range with tightly clustered centers.
The later standalone changes do not affect these All schemas.

| Seed | Mode | Wide ratio | Geo subset | Non-geo | Wide p99 / p99.9 µs | Dispatch ratio | Dispatch p99 / p99.9 µs | Allocating cells W / D |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 11 | Current | 1.0 | 1.0 | 1.0 | 396.2 / 1622.5 | 1.0 | 477.3 / 757.2 | 3637 / 0 |
| 11 | BVH | 1.0 | 1.0 | 1.003 | 550.2 / 2320.8 | 0.995 | 500.7 / 971.5 | 3636 / 0 |
| 11 | Single | 1.091 | 1.71 | 0.997 | 1026.7 / 2757.5 | 1.485 | 1138.3 / 2027.4 | 10260 / 1200 |
| 11 | Multi | 1.109 | 1.713 | 1.0 | 888.5 / 2595.8 | 1.49 | 1002.9 / 1693.4 | 10260 / 1200 |
| 11 | Adaptive | 1.016 | 1.601 | 0.96 | 827.0 / 2594.2 | 1.378 | 1022.9 / 1740.3 | 10260 / 1200 |
| 7919 | Current | 1.0 | 1.0 | 1.0 | 440.2 / 1597.4 | 1.0 | 626.8 / 1499.9 | 3636 / 0 |
| 7919 | BVH | 1.027 | 1.028 | 1.026 | 458.7 / 1552.6 | 0.383 | 373.2 / 639.2 | 3636 / 0 |
| 7919 | Single | 1.029 | 1.661 | 0.986 | 951.9 / 2564.7 | 0.747 | 1038.9 / 1667.0 | 10261 / 1200 |
| 7919 | Multi | 1.153 | 1.781 | 1.03 | 1022.9 / 2701.6 | 0.779 | 1012.9 / 1718.9 | 10260 / 1200 |
| 7919 | Adaptive | 1.126 | 1.749 | 1.031 | 1049.5 / 2708.0 | 0.85 | 1126.5 / 2001.6 | 10260 / 1200 |

Median fixture Build in ms, pre-GC heap growth and retained heap in decimal MB.

| Seed | Mode | Geo Wide ms | Peak / live MB | Dispatch ms | Peak / live MB |
| --- | --- | --- | --- | --- | --- |
| 11 | Current | 4.42 | 5.62 / 1.17 | 181.32 | 49.77 / 9.88 |
| 11 | BVH | 4.5 | 5.62 / 1.17 | 167.41 | 49.77 / 9.88 |
| 11 | Single | 7.0 | 4.74 / 0.36 | 77.14 | 41.16 / 8.57 |
| 11 | Multi | 6.75 | 4.74 / 0.36 | 58.08 | 41.21 / 8.64 |
| 11 | Adaptive | 6.15 | 4.74 / 0.36 | 72.08 | 41.16 / 8.57 |
| 7919 | Current | 4.19 | 5.62 / 1.17 | 180.95 | 49.76 / 9.88 |
| 7919 | BVH | 4.59 | 5.62 / 1.17 | 170.28 | 49.76 / 9.88 |
| 7919 | Single | 6.18 | 4.74 / 0.36 | 73.08 | 41.16 / 8.57 |
| 7919 | Multi | 6.93 | 4.74 / 0.36 | 59.95 | 41.20 / 8.64 |
| 7919 | Adaptive | 6.52 | 4.74 / 0.36 | 77.66 | 41.16 / 8.57 |

The first Dispatch holdout is unstable. BVH and Current have the same
short-partition route here, yet their paired ratio was 0.383. Repeating
just this holdout in Current, Single, BVH, Multi, Adaptive order gave
1.000, 1.389, 0.977, 1.632 and 1.525. The initial apparent win over
Current did not reproduce. Neither run supports choosing a threshold
from an isolated tail percentile.

## Production trace

Single and Adaptive chose one level, with 42 populated cells, 12,787
ID references, 29 distinct circles and one cell with proven interior
members. The original 16N Multi plan reached its replication limit and
rebuilt those same 42 cells. Its mean was 93.95 µs/request and Build
2.61 ms, 1.14 MB allocated and 202 KB retained. That run motivated
the separate 128N forced experiment.

The following counters use one untimed pass over the 64 mixed bank
requests (6,400 offers). The actual batch anchor was a geographic cell
in only one request. Anchor postings summed to 558,676 IDs. A separate
diagnostic intersection in schema order, starting with the cell and
then applying equality before ranges, gives the following totals.
The executor chooses its own order. The intermediate counts describe
the selectivity of the predicates, not an execution trace.

| Surviving stage | IDs | Per offer |
| --- | ---: | ---: |
| Cell | 3,340,200 | 521.91 |
| Store | 276,959 | 43.27 |
| Slot type | 276,959 | 43.27 |
| Slot day | 125,856 | 19.67 |
| Activity | 125,856 | 19.67 |
| Slot interval | 50,916 | 7.96 |
| Radius | 20,023 | 3.13 |

In the actual final pass 1,796 IDs were covered by interior proofs.
Only 330 of the remaining 49,120 visits required a new chord comparison
after caching by circle and point. Late refinement therefore achieved
its immediate goal. It also prevented the current uniform-circle proof
from rejecting a whole store group before the slot checks.

Instrumenting equalitySet.contains by posting owner during the actual
public Search, before the diagnostic replay, gave these counts.
Anchor enumeration is not a membership call.

| Plan | Cell | Store | Slot type | Slot day |
| --- | ---: | ---: | ---: | ---: |
| Current and BVH | — | 0 | 19,909 | 25,770 |
| Single and Adaptive | 65,217 | 0 | 255,370 | 261,871 |

Exact lookup of a key and membership in the retrieved posting are
different operations. The first uses the inline directory or Go map.
The second compares a singleton, searches a sorted short array through
32 IDs or calls Roaring Contains. In Roaring v2.26.0 a sparse array
container uses binarySearch. The production fixture has 1,447 IDs,
so even a posting covering every ID fits under the 4,096 array limit.
A bitmap container would use a bit test. A run container has different
membership logic. The experimental side masks for Single use 6,992
bytes for cells, 2,392 for stores, 184 for slot type and 552 for day.

### Profile evidence

Collect CPU and memory profiles separately from the reported timings.
Use the same selectors with `-cpuprofile`, `-memprofile` and
`-memprofilerate=16384`. Use 20,000 mixed requests, 500 ms for Store
Radius Build and 800 ms for GeoSearch/100000. For CPU percentages filter
the mixed profile to phase=search and Search or searchBatch, using
relative percentages. Inspect alloc_space and inuse_space separately.
Fixture generation dominates some unfiltered profiles. Use the retained
probe for live index sizes because the index can die before profile
collection.

Before masks, Single took 331.8 µs per mixed request and spent 58.3%
of sampled Search CPU in Roaring binarySearch. The parent spent 52.6%
there on a much shorter operation. With masks the Single share fell to
2.0%. Wide filtering still accounted for 41.1% inclusive, compared with
6.0% in final acceptance. The initial prototype with masks only on
cell postings took 299.6 µs. These interventions and the owner counts
explain why optimizing the lookup of a cell alone is insufficient.

The Build allocation profiles show the common circle insertion array,
the baseline tree and its projected groups, and the new posting arrays,
shape interning and decoded groups. Single compacts the insertion array
in place and copies only a small surviving dictionary. This avoids
keeping a full circle per modifier for repeated stores.

### Untagged controls

The parent and normal candidate ran in parent, candidate, candidate,
parent order around the tagged comparisons. The two samples of
Fresh/mixed/100 used 10,000 calls each. GeoSearch used 300 ms per size.
All production Search samples below allocated zero bytes.

| Untagged mode | UUID µs | Store Radius µs | GeoSearch 1K / 10K / 100K / 1M ns |
| --- | ---: | ---: | --- |
| Parent first | 14.52 | 56.67 | 211 / 600 / 3,943 / 68,588 |
| Candidate first | 14.31 | 56.92 | 204 / 600 / 3,905 / 66,887 |
| Candidate second | 14.18 | 56.94 | 202 / 594 / 3,819 / 64,855 |
| Parent second | 14.22 | 56.94 | 205 / 588 / 3,896 / 60,940 |

There is no consistent slowdown in these controls. Current, BVH, Single
and Adaptive repeated at 56.73, 57.83, 98.73 and 99.04 µs in the
tagged mixed workload. The untagged parent UUID index retained 1.86 MB
versus 2.50 MB in tagged controls due to the larger equality sets. The
UUID workload has no radius rule and cannot benefit from the new grid.

## Standalone search

Median of three GeoSearch runs at the same first center. Cells show
ns / bytes / allocations per operation. Zero rounded allocations can
include amortized initial buffer growth.

| Mode | 1K | 10K | 100K | 1M |
| --- | --- | --- | --- | --- |
| BVH | 254 / 32 / 2 | 910 / 144 / 5 | 7507 / 1568 / 15 | 162063 / 14876 / 124 |
| Current | 213 / 32 / 2 | 598 / 144 / 5 | 4015 / 1568 / 15 | 66968 / 14860 / 124 |
| Single | 215 / 0 / 0 | 820 / 0 / 0 | 9136 / 0 / 0 | 104630 / 41 / 0 |
| Multi | 205 / 0 / 0 | 1031 / 0 / 0 | 10515 / 0 / 0 | 113870 / 53 / 0 |
| Adaptive | 210 / 0 / 0 | 836 / 0 / 0 | 9253 / 0 / 0 | 102973 / 39 / 0 |

At 100K the initial Single measured 13,960 ns. Checking a second
posting for full coverage spent 23.4% of CPU in binarySearch. Removing
this posting for standalone searches lowered it to 9,136 ns. The follow-up
one-second 100K profile put 67.9% inclusive in candidate acceptance.
The corresponding 1M result fell from 215,748 to 104,630 ns. The
existing grid still performs fewer expensive checks using packed
subcell masks. The benefit of the new plan is fewer output allocations
because a sorted posting can be refined without building a result bitmap.

At 1M the original Multi tried very fine cells, hit its 16N union
budget and rebuilt a single grid. The initial Build consumed 843 MB
before GC. The width floor and the separate forced budget retained two
levels, 7.17 million inherited IDs and 14.51 million final references.
The new peak was 482 MB. The current directory and packed references
needed 439 MB peak, with only 3.73 million references.

Median isolated sizing and union times for 10K, three runs of ten
iterations, fresh unmerged cells outside the union timer. Union includes
the directory visits and copying IDs into destination sets.

| Layout | Sizing µs | Union ms | Union MB allocated |
| --- | ---: | ---: | ---: |
| Standard | 64.6 | 2.05 | 0.90 |
| Skew | 67.4 | 2.26 | 1.12 |
| Extreme | 67.5 | 2.82 | 2.02 |

### Varying points and Build

Medians of three runs. Nonstandard layouts use 10K circles. Extreme
cycles through zero, 1 mm, 5 m, 50 m, 500 m, 5 km and 50 km, replacing
every thousandth with a cap within two meters of a full sphere.
Current reports directory slots, Exact reports occupied keys. BVH has
neither, and its candidate count includes tested leaf entries.

| Layout | Plan | Build ms | Peak / live MB | Mean ns | p99 / p99.9 ns | B / allocs | Levels / keys | Links / inherited | Candidates / checks |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| standard 1K | BVH | 0.68 | 0.30 / 0.11 | 448 | 708 / 1084 | 34 / 2 | 0 / 0 | 0 / 0 | 17.0 / 17.0 |
| standard 1K | Current | 0.22 | 0.28 / 0.10 | 318 | 500 / 750 | 34 / 2 | 1 / 484 | 3692 / 0 | 10.2 / 4.8 |
| standard 1K | Single | 0.34 | 0.45 / 0.17 | 311 | 417 / 500 | 0 / 0 | 1 / 570 | 4275 / 0 | 9.4 / 9.4 |
| standard 1K | Multi | 0.34 | 0.45 / 0.17 | 309 | 417 / 542 | 0 / 0 | 1 / 570 | 4275 / 0 | 9.4 / 9.4 |
| standard 1K | Adaptive | 0.34 | 0.45 / 0.17 | 308 | 417 / 459 | 0 / 0 | 1 / 570 | 4275 / 0 | 9.4 / 9.4 |
| standard 10K | BVH | 10.05 | 3.69 / 0.89 | 1831 | 2584 / 2833 | 135 / 4 | 0 / 0 | 0 / 0 | 85.4 / 85.4 |
| standard 10K | Current | 1.9 | 3.24 / 0.83 | 1399 | 1875 / 2083 | 135 / 4 | 1 / 324 | 30115 / 0 | 118.8 / 43.1 |
| standard 10K | Single | 6.02 | 5.69 / 1.44 | 1213 | 1708 / 2750 | 0 / 0 | 1 / 2374 | 102935 / 0 | 50.4 / 50.4 |
| standard 10K | Multi | 6.98 | 6.52 / 1.81 | 1378 | 1917 / 2208 | 0 / 0 | 2 / 2910 | 142859 / 69524 | 60.9 / 60.9 |
| standard 10K | Adaptive | 6.03 | 5.69 / 1.44 | 1280 | 1709 / 2125 | 0 / 0 | 1 / 2374 | 102935 / 0 | 50.4 / 50.4 |
| compact | BVH | 10.05 | 3.69 / 0.89 | 421 | 708 / 916 | 32 / 2 | 0 / 0 | 0 / 0 | 11.7 / 11.7 |
| compact | Current | 1.82 | 3.24 / 0.84 | 303 | 500 / 583 | 32 / 2 | 1 / 10201 | 20874 / 0 | 3.1 / 1.5 |
| compact | Single | 2.71 | 4.80 / 1.25 | 313 | 459 / 583 | 0 / 0 | 1 / 4981 | 17387 / 0 | 4.4 / 4.4 |
| compact | Multi | 2.78 | 4.80 / 1.25 | 308 | 459 / 583 | 0 / 0 | 1 / 4981 | 17387 / 0 | 4.4 / 4.4 |
| compact | Adaptive | 2.69 | 4.80 / 1.25 | 306 | 459 / 583 | 0 / 0 | 1 / 4981 | 17387 / 0 | 4.4 / 4.4 |
| islands | BVH | 8.65 | 3.69 / 0.89 | 788 | 1209 / 1417 | 53 / 3 | 0 / 0 | 0 / 0 | 31.7 / 31.7 |
| islands | Current | 2.02 | 3.25 / 0.85 | 691 | 1208 / 1625 | 53 / 3 | 1 / 2048 | 27535 / 0 | 57.5 / 21.8 |
| islands | Single | 1.73 | 3.27 / 0.72 | 2573 | 3667 / 3750 | 1 / 0 | 1 / 61 | 11414 / 0 | 230.2 / 230.2 |
| islands | Multi | 1.94 | 3.27 / 0.72 | 2570 | 3666 / 4042 | 1 / 0 | 1 / 61 | 11414 / 0 | 230.2 / 230.2 |
| islands | Adaptive | 1.84 | 3.27 / 0.72 | 2536 | 3667 / 5250 | 1 / 0 | 1 / 61 | 11414 / 0 | 230.2 / 230.2 |
| global | BVH | 10.27 | 3.69 / 0.89 | 394 | 583 / 792 | 32 / 2 | 0 / 0 | 0 / 0 | 9.9 / 9.9 |
| global | Current | 1.68 | 3.20 / 0.80 | 260 | 416 / 834 | 32 / 2 | 1 / 10100 | 10524 / 0 | 3.6 / 1.2 |
| global | Single | 2.28 | 3.99 / 0.99 | 374 | 958 / 1458 | 0 / 0 | 1 / 3044 | 10314 / 0 | 7.0 / 7.0 |
| global | Multi | 2.47 | 3.99 / 0.99 | 327 | 875 / 2417 | 0 / 0 | 1 / 3044 | 10314 / 0 | 7.0 / 7.0 |
| global | Adaptive | 2.29 | 3.99 / 0.99 | 413 | 1042 / 4459 | 0 / 0 | 1 / 3044 | 10314 / 0 | 7.0 / 7.0 |
| overlap | BVH | 9.82 | 3.69 / 0.89 | 486424 | 643625 / 818167 | 34356 / 18 | 0 / 0 | 0 / 0 | 10000.0 / 10000.0 |
| overlap | Current | 1.88 | 3.24 / 0.83 | 146506 | 243208 / 300291 | 34356 / 18 | 1 / 9 | 29052 / 0 | 10000.0 / 9521.2 |
| overlap | Single | 3.81 | 3.74 / 0.78 | 183783 | 339667 / 534375 | 141185 / 17 | 1 / 36 | 101264 / 0 | 9522.2 / 9522.2 |
| overlap | Multi | 3.79 | 3.88 / 0.78 | 189063 | 372250 / 720250 | 141184 / 17 | 2 / 32 | 107998 / 36272 | 9522.2 / 9522.2 |
| overlap | Adaptive | 3.91 | 3.74 / 0.78 | 188406 | 344083 / 464459 | 141185 / 17 | 1 / 36 | 101264 / 0 | 9522.2 / 9522.2 |
| skew | BVH | 10.0 | 3.69 / 0.89 | 1182 | 1625 / 2583 | 74 / 3 | 0 / 0 | 0 / 0 | 104.2 / 104.2 |
| skew | Current | 1.73 | 3.25 / 0.84 | 493 | 666 / 1000 | 74 / 3 | 1 / 3717 | 28692 / 0 | 28.5 / 3.3 |
| skew | Single | 4.2 | 7.40 / 1.84 | 459 | 667 / 709 | 0 / 0 | 1 / 12643 | 76513 / 0 | 15.7 / 15.7 |
| skew | Multi | 5.32 | 7.66 / 2.18 | 444 | 625 / 750 | 0 / 0 | 2 / 5872 | 68997 / 58560 | 12.3 / 12.3 |
| skew | Adaptive | 5.27 | 7.66 / 2.18 | 445 | 625 / 709 | 0 / 0 | 2 / 5872 | 68997 / 58560 | 12.3 / 12.3 |
| extreme | BVH | 10.06 | 3.69 / 0.89 | 2129 | 2958 / 3625 | 135 / 4 | 0 / 0 | 0 / 0 | 171.6 / 171.6 |
| extreme | Current | 10.22 | 3.69 / 0.89 | 2235 | 3042 / 4916 | 135 / 4 | 0 / 0 | 0 / 0 | 171.6 / 171.6 |
| extreme | Single | 3.1 | 4.90 / 1.11 | 10030 | 17125 / 19334 | 9 / 0 | 1 / 4554 | 53245 / 0 | 973.7 / 973.7 |
| extreme | Multi | 7.66 | 9.40 / 3.18 | 1116 | 1833 / 3500 | 0 / 0 | 3 / 6916 | 244226 / 219129 | 36.4 / 36.4 |
| extreme | Adaptive | 6.5 | 8.62 / 1.11 | 9883 | 14459 / 21917 | 9 / 0 | 1 / 4554 | 53245 / 0 | 973.7 / 973.7 |
| standard 100K | BVH | 150.36 | 41.75 / 8.51 | 17472 | 25250 / 39792 | 1380 / 14 | 0 / 0 | 0 / 0 | 685.0 / 685.0 |
| standard 100K | Current | 21.94 | 41.38 / 7.70 | 12003 | 16167 / 29708 | 1380 / 14 | 1 / 324 | 301759 / 0 | 1190.7 / 427.6 |
| standard 100K | Single | 56.69 | 44.58 / 10.37 | 13593 | 20875 / 30708 | 0 / 0 | 1 / 2495 | 1038720 / 0 | 501.7 / 501.7 |
| standard 100K | Multi | 51.25 | 48.46 / 13.33 | 14927 | 25708 / 41542 | 0 / 0 | 2 / 2977 | 1449094 / 713688 | 609.6 / 609.6 |
| standard 100K | Adaptive | 53.29 | 44.58 / 10.37 | 13602 | 21208 / 35917 | 0 / 0 | 1 / 2495 | 1038720 / 0 | 501.7 / 501.7 |
| standard 1M | BVH | 2028.91 | 484.83 / 89.03 | 184020 | 215166 / 237541 | 13786 / 121 | 0 / 0 | 0 / 0 | 6206.9 / 6206.9 |
| standard 1M | Current | 255.91 | 438.68 / 79.40 | 117970 | 153000 / 189292 | 13786 / 121 | 1 / 484 | 3733967 / 0 | 9489.6 / 3884.8 |
| standard 1M | Single | 538.03 | 447.97 / 96.10 | 220220 | 296000 / 331458 | 14 / 0 | 1 / 2499 | 10395242 / 0 | 5007.4 / 5007.4 |
| standard 1M | Multi | 530.32 | 481.92 / 124.20 | 240284 | 320958 / 388541 | 0 / 0 | 2 / 2979 | 14511981 / 7171776 | 6092.0 / 6092.0 |
| standard 1M | Adaptive | 531.89 | 448.01 / 96.10 | 206906 | 274166 / 325208 | 14 / 0 | 1 / 2499 | 10395242 / 0 | 5007.4 / 5007.4 |

## Production workloads

Mixed results followed by cohort means. Batch is the UUID control.
Memory columns show cumulative Build allocations and the 12-index
retained probe divided by 12. A separate cold Build with GC disabled
measured pre-GC heap growth of 9.04 MB for UUID, 1.04 MB for Current
and BVH Store Radius, 1.11 MB for Single and Adaptive, and 1.82 MB
for Multi. The cold probe includes initial map growth. Repeated Build
uses learned capacity hints.

| Workload | Mode | Mean µs | p99 / p99.9 µs | B / allocs | Build ms | MB / allocs | Live KB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Batch | BVH | 13.93 | 23.7 / 32.3 | 0 / 0 | 124.81 | 3.56 / 25448 | 2501.9 |
| Batch | Current | 14.36 | 24.8 / 43.1 | 0 / 0 | 120.7 | 3.56 / 25448 | 2501.9 |
| Batch | Single | 14.47 | 25.1 / 36.2 | 0 / 0 | 113.19 | 3.56 / 25449 | 2501.9 |
| Batch | Multi | 14.32 | 24.8 / 39.4 | 0 / 0 | 123.2 | 3.56 / 25449 | 2501.9 |
| Batch | Adaptive | 13.6 | 23.2 / 30.2 | 0 / 0 | 111.34 | 3.56 / 25449 | 2503.7 |
| StoreRadius | BVH | 56.32 | 321.5 / 761.3 | 0 / 0 | 2.01 | 0.77 / 3640 | 199.1 |
| StoreRadius | Current | 57.61 | 332.5 / 770.3 | 0 / 0 | 2.04 | 0.77 / 3640 | 199.1 |
| StoreRadius | Single | 93.7 | 235.2 / 297.3 | 0 / 0 | 2.09 | 0.84 / 4714 | 202.1 |
| StoreRadius | Multi | 99.52 | 236.0 / 310.8 | 0 / 0 | 5.14 | 1.56 / 8139 | 644.0 |
| StoreRadius | Adaptive | 98.71 | 253.2 / 324.3 | 0 / 0 | 2.12 | 0.84 / 4714 | 202.1 |

Batch mean µs by cohort.

| Cohort | BVH | Current | Single | Multi | Adaptive |
| --- | --- | --- | --- | --- | --- |
| mixed | 13.9 | 14.4 | 14.5 | 14.3 | 13.6 |
| tiny | 8.9 | 9.7 | 9.9 | 9.4 | 9.4 |
| medium | 14.5 | 15.2 | 15.8 | 15.3 | 14.7 |
| broad | 17.1 | 18.9 | 17.8 | 18.0 | 17.2 |
| zero | 1.4 | 1.6 | 1.5 | 1.5 | 1.4 |
| storezero | 1.5 | 1.6 | 1.6 | 1.4 | 1.5 |
| slotzero | 1.3 | 1.4 | 1.4 | 1.3 | 1.3 |
| intersectzero | 3.0 | 3.0 | 2.8 | 2.8 | 2.8 |

StoreRadius mean µs by cohort.

| Cohort | BVH | Current | Single | Multi | Adaptive |
| --- | --- | --- | --- | --- | --- |
| mixed | 56.3 | 57.6 | 93.7 | 99.5 | 98.7 |
| tiny | 50.5 | 53.1 | 93.2 | 100.6 | 94.3 |
| medium | 63.6 | 65.6 | 96.3 | 101.5 | 97.1 |
| broad | 60.7 | 61.8 | 93.1 | 101.7 | 93.7 |
| zero | 16.4 | 15.2 | 2.8 | 9.3 | 2.8 |
| storezero | 2.0 | 1.4 | 1.5 | 2.5 | 1.5 |
| slotzero | 1.6 | 1.2 | 1.4 | 2.1 | 1.4 |
| intersectzero | 7.3 | 5.2 | 15.8 | 22.5 | 14.6 |

All modes passed the independent Store Radius scan on the mixed bank.
The mixed bank yielded 0.0975 matches per offer for UUID and 3.129 for
Store Radius. The UUID stream has 96,630 rows. The synthetic store
stream uses 1,447 modifier constraints across 29 stores. The two
workloads answer different eligibility questions.

Forced Multi published three levels and 177 keys. Of 77,934 references,
61,691 came from ancestor unions. The union accounted for 12.6% of
the Build allocation profile including fixture setup. Cell mask storage
grew to 31,648 bytes. The cell became the anchor for 3 of 64 requests.
In the same diagnostic replay, 3,045,100 cell IDs fell to 270,237
after store, 121,064 after day and 48,130 after slot interval. Actual
refinement used 1,980 interior proofs and 247 chord tests, returning
the same 20,023 IDs. The smaller candidate count did not offset the
larger directory, additional lookups and repeated slot membership work.

## Separating the effect of membership masks

In an isolated tagged copy vary only prepareCellMasks in finishCells.
For none skip it. For cell only restrict the loop to the generated
uint64 equality operand. For Current with masks invoke the helper on
the All root even without a late plan. Repeat the same mixed stream
and Build probes. This is a separate single-run diagnostic. It does
not select a production threshold.

| Execution | Masks | Mean µs | p99 / p99.9 µs | Build ms | Allocated KB | Live KB |
| --- | --- | ---: | --- | ---: | ---: | ---: |
| Single | None | 351.2 | 862 / 1238 | 2.22 | 833 | 191.5 |
| Single | Cell | 307.3 | 778 / 1081 | 2.22 | 840 | 198.8 |
| Single | All eligible | 99.3 | 280 / 347 | 2.25 | 843 | 202.1 |
| Current | All eligible | 27.7 | 208 / 333 | 2.20 | 774 | 202.3 |
| Current | None | 57.7 | 326 / 774 | 2.02 | 771 | 199.1 |

The mask intervention alone improves Current on this workload.
Single loses the early shared-circle rejection even when both plans
have equally fast membership. A general membership change would need
a separate memory budget and tests across equality-only schemas.
The normal build does not enable it.

## Decision

Keep Packed BVH. Exact cell lookup is viable and the forced hierarchy
can win for extreme radius spreads. At 10K extreme, Multi took 1.12 µs
versus 2.13 µs for BVH but retained 3.18 MB versus 0.89 MB. Under the
tighter adaptive budget the hierarchy collapsed to one level and took
9.88 µs. At 1M the current grid wins both varying-point latency and
live heap. On the store fixture the current plan keeps the BVH and
uses a uniform-circle proof on prepared groups. These mixed results
do not establish a safe grid-only replacement or a general benefit
from mandatory late refinement. Keep both new representations behind
the experimental tag for future tests.
