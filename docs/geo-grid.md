# Spatial index selection for WithinRadiusBy

[Independent Exact levels](independent-levels.md) cover mixed scales, including sparse near-global outliers. See [Exact cell keys and late radius checks](geo-exact.md) for the comparison with Packed BVH and adaptive grids.

## Contract and planning

The public getters and [spherical distance contract](geo-radius.md)
are unchanged. Each positive geographic rule owns its immutable circles
and one spatial access path. A Dense Grid uses a contiguous array of
posting offsets. A Sparse Grid uses a power-of-two table of exact
coordinate keys with linear probing and a parallel offset array. Both
use one slab of four-byte references. No second tree is built alongside
a successful grid. A single root box serves existing cardinality and
Wide checks. Direct ID chains, stored wildcards, duplicate IDs, exclusions,
observed searches and ordered output retain their existing semantics.

After the [shared geometry gate](geo-postings.md), ordinary grid selection runs during Build, before finalizing ID chains.
Internal controls in buildOptions support comparisons. There is no
public tuning switch, request training or mutable shared state.

1. Keep the existing linear scan through 12 circles. Defer 13–255 to
   [bounded planning](geo-cover.md). Skip this first pass for limited builds and on
   accounting errors. An All with a posting of at most 2,048 IDs in
   the first 16 entries of an equality partition retains its previous
   route. Such groups can use direct ID checks and invest available
   capacity in [prepared columns](prepared-groups.md). This bounded
   sample is a cost hint. It has no role in determining a match.
2. Defer to bounded planning when any circle exceeds a hemisphere, including a full
   sphere, or more than 8,388,607 circles would exceed the reference
   encoding limit. Otherwise compute the outward root box, the mean
   and root mean square (RMS) of chord radii and the absolute coordinate
   sums. Drop the axis with largest absolute sum. For a local cloud
   this usually leaves the two coordinates closest to its tangent plane.
3. For projected area A and N circles use the larger of RMS radius and
   sqrt(A/N) as the base width. Consider 13 multiples from 0.5 to 16,
   with scale capped at 2²⁶. For width w, predict the number of references
   as N × (1 + 4 mean(r)/w + 4 mean(r²)/w²). This averages square
   coverage over cell alignments. Minimize predicted references per
   cell plus cells per circle among affordable dense plans.
4. When the base exceeds six RMS radii, sample up to 512 evenly spaced
   centers. More than one third repeated cell keys in a 512-slot sample
   table indicate clustering. Try a sparse plan with 11 widths between
   0.75 and 8 RMS radii. Select the finest affordable table with at least
   N/6 slots. A sparse table stops inserting at 75% occupancy. Hash
   collisions require full key comparison. Sampling errors can alter
   only cost and admission.
5. The automatic directory and reference budget is the node count of
   the historical balanced BVH times the platform node size, less 256
   bytes for fixed data. This excludes unused BVH capacity. Allow 2.5%
   estimation margin on links. Count actual postings before allocating
   the reference slab. Retry with [bounded plans](geo-cover.md) on directory
   or link overflow. Publish only successful plans. Temporary counting
   storage is private to Build.

These thresholds were measured on the workloads below. Estimated
coverage and repeated centers do not predict every future query stream.

## Correctness and cost

Convert coordinates once to the unit vector already used by the BVH.
The Cartesian projection is continuous at the date line and handles
both poles. A circle of chord radius r is enclosed by center ± r on
each axis with 1e-14 outward slack. The grid uses the same monotone
coordinate conversion on the box ends and query. Adding 3 keeps even
the padded low endpoints positive. A cell can project onto two sides
of the sphere. Both sides contribute candidates.

Each posting reference has a 23-bit circle offset, two four-bit
subdivision masks and a full-containment bit. A point selects one bit
per axis. A missing bit proves the projected box misses the query.
For a root entirely on one side of the omitted axis, an upper bound
on distance can prove full containment. If x,y are the projected
coordinates and z the omitted coordinate, bound the absolute change
in z by the sum of absolute changes in x² and y² plus roundoff, divided
by a lower bound on |z + z'|. This follows from the unit sphere equation.
Use the center's absolute depth plus the nearest root depth for that
denominator. Round outward and require a strict upper bound below
the stored squared chord. All other surviving references use the
same inclusive `geoCircle.contains` as BVH. A zero radius never gains
a full-cell shortcut.

Prefix sums and reverse filling preserve insertion order within each
posting. Dense layouts with at least 32,768 circles and at least 128
references per offset entry pack centers by cell for locality. Rewrite
references in the original posting order before creating the ID links.
The pack pass allocates a replacement circle array and a temporary
cursor per offset. Query work is a root check, one directory lookup
and the selected references. A highly overlapping cell can still
require linear work. Sparse lookup is expected constant time under
ordinary hash distribution.

## Measurement protocol

Apple M1 Max, Go 1.27.3, darwin/arm64, GOMAXPROCS=1, GOGC=100.
Baseline 3c0dc627. Candidate is the implementation accompanying this
document. Its production-only diff SHA-256 is
`73bfd595c5cf994cb99d40df79626382ccc2269dc031931bfdb3db5b32f1e085`
using `git diff 3c0dc627 -- '*.go' ':!*test.go'`.
Use `go test -run '^$' -benchmem` with the selectors in each section.
The four modes are BVH, forced Dense, forced Sparse and automatic.
For existing public fixtures build isolated test copies changing only
the internal defaultGrid to the desired gridMode. The executable for
the actual before/after comparison uses the unmodified public defaults.
The forced grids have a separate experimental ceiling of 128 bytes per
circle, floored at 1 MiB and capped at 128 MiB. This explores the time
and space tradeoff beyond the production budget. A forced grid can
fall back when the exact coverage does not fit. The layout and matrix
measurements distinguish actual publication from requested mode.

### Cell width

Run `-bench '^BenchmarkGridSteps$' -benchtime=1x -v`. Use 10,000
circles and 2,048 varying center queries. Report the median of five
passes with reusable bitmap, including point conversion and excluding
public result materialization. Grid construction here times only
planning and filling on existing circles. Storage counts the two
directories and reference array. Widths are multiples of RMS chord
radius. SKIP means the requested grid did not fit. For the islands
fixture a 350 m step would require roughly 156 million dense cells,
over 590 MiB of offsets alone. Sparse coverage avoids this rectangle.

| Layout | Grid | Width | Build-µs | KiB | Search-ns | Links | Checks |
| --- | --- | --- | --- | --- | --- | --- | --- |
| standard | dense | 0.50 | 2987 | 962 | 1098 | 39.23 | 17.97 |
| standard | dense | 1.50 | 979 | 202 | 1231 | 72.74 | 34.40 |
| standard | dense | 2.50 | 681 | 119 | 1335 | 118.39 | 42.85 |
| standard | dense | 4.00 | 579 | 84 | 1442 | 206.20 | 54.89 |
| standard | dense | 8.00 | 469 | 58 | 1825 | 555.93 | 94.69 |
| standard | dense | 128.00 | 356 | 39 | 12510 | 10000.00 | 3091.82 |
| standard | sparse | 0.50 | 5657 | 1125 | 1088 | 39.23 | 17.97 |
| standard | sparse | 1.50 | 1451 | 222 | 1211 | 72.74 | 34.40 |
| standard | sparse | 2.50 | 899 | 130 | 1275 | 118.39 | 42.85 |
| standard | sparse | 4.00 | 664 | 86 | 1466 | 206.20 | 54.89 |
| standard | sparse | 8.00 | 503 | 60 | 1828 | 555.93 | 94.69 |
| standard | sparse | 128.00 | 378 | 39 | 12058 | 10000.00 | 3091.82 |
| islands | dense | 128.00 | 366 | 78 | 1036 | 305.29 | 239.83 |
| islands | sparse | 2.50 | 780 | 895 | 497 | 49.28 | 20.05 |
| islands | sparse | 4.00 | 655 | 856 | 530 | 76.17 | 25.10 |
| islands | sparse | 8.00 | 498 | 443 | 607 | 145.98 | 40.47 |
| islands | sparse | 128.00 | 401 | 424 | 1032 | 305.29 | 239.83 |
| compact | dense | 1.50 | 900 | 559 | 122 | 1.61 | 1.28 |
| compact | dense | 2.50 | 644 | 254 | 139 | 2.03 | 1.35 |
| compact | dense | 4.00 | 647 | 136 | 139 | 2.83 | 1.46 |
| compact | dense | 8.00 | 518 | 74 | 153 | 5.99 | 1.82 |
| compact | dense | 128.00 | 363 | 41 | 660 | 729.49 | 57.44 |
| compact | sparse | 2.50 | 1085 | 895 | 129 | 2.03 | 1.35 |
| compact | sparse | 4.00 | 875 | 471 | 141 | 2.83 | 1.46 |
| compact | sparse | 8.00 | 703 | 157 | 148 | 5.99 | 1.82 |
| compact | sparse | 128.00 | 376 | 41 | 661 | 729.49 | 57.44 |
| skew | dense | 0.50 | 2119 | 804 | 469 | 12.69 | 2.02 |
| skew | dense | 1.50 | 854 | 127 | 308 | 28.44 | 3.26 |
| skew | dense | 2.50 | 435 | 72 | 549 | 61.48 | 5.72 |
| skew | dense | 4.00 | 451 | 52 | 421 | 129.69 | 10.69 |
| skew | dense | 8.00 | 386 | 43 | 686 | 440.74 | 34.41 |
| skew | dense | 128.00 | 356 | 39 | 10371 | 10000.00 | 2636.23 |
| skew | sparse | 1.50 | 815 | 208 | 322 | 28.44 | 3.26 |
| skew | sparse | 2.50 | 570 | 115 | 371 | 61.48 | 5.72 |
| skew | sparse | 4.00 | 459 | 74 | 494 | 129.69 | 10.69 |
| skew | sparse | 8.00 | 464 | 48 | 669 | 440.74 | 34.41 |
| skew | sparse | 128.00 | 363 | 39 | 10430 | 10000.00 | 2636.23 |

For standard data, reducing the factor from 2.5 to 0.5 saves 237 ns
per isolated lookup but uses about eight times the posting storage.
On islands an oversized dense cell holds nearly an entire cluster.
The sparse table makes much smaller cells feasible. A fixed geographic
resolution would lose either locality or memory across these workloads.

### Planning overhead

Run `-bench '^BenchmarkGridPlanning$' -benchtime=300ms -count=3`.
Time the entire summary pass and policy selection over existing circles,
without directory construction or ID chains. At 1K, 10K, 100K and 1M
standard circles the medians were 7.13, 68.62, 689.93 and 6,660.69 µs
respectively, all 0 B/op and 0 allocs/op. At 1M this represents 2.55%
of the measured adaptive Build. The pass is included in all reported
adaptive builds. Skipped equality partitions avoid the pass.

### Standalone search

Run `-bench '^BenchmarkGeoSearch$' -benchtime=300ms -count=3`.
Use the [original fixture](geo-radius.md#local-search-measurements)
and repeat its first point. Median ns per public call over three runs.
The B/op columns compare parent to adaptive. Allocation counts include
the existing scalar bitmap path.

| N | Parent | BVH | Dense | Sparse | Auto | Speedup | B/op | Allocs/op |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1000 | 259.9 | 234.0 | 187.4 | 184.9 | 195.8 | 1.33× | 32 → 32 | 2 |
| 10000 | 947.7 | 828.1 | 470.1 | 481.9 | 591.6 | 1.60× | 144 → 144 | 5 |
| 100000 | 7594.0 | 6829.0 | 2933.0 | 2942.0 | 3703.0 | 2.05× | 1568 → 1568 | 15 |
| 1000000 | 159121.0 | 147685.0 | 37647.0 | 43870.0 | 62630.0 | 2.54× | 14875 → 14859 | 124 |

### Varying query points and Build

Run `-bench '^BenchmarkGridLayouts$' -benchtime=1x -v` three times.
Values below are medians over independent processes. Each build sample
collects twice before timing, disables GC during one fresh Build and
collects again with the index and fixture live. Live memory is a heap
delta. Build bytes are cumulative allocations. Preallocate output for
all circles. Time 1,024 separate public requests at input centers with
stride 7,919, including point conversion and materialization. Query
times include timer overhead and the first call. These are hit-biased
probes. Work counts are computed separately. For BVH both counts are
the circles in visited leaves. For grids report the selected posting
size and the exact chord checks after masks and containment proofs.
Step is the projected width times Earth radius, not surface distance.

The standard fixture uses the existing 10° square and 0–50 km radii.
The other 10K fixtures use a 1° square at 250 m, 32 separated 0.04°
islands at 350 m, global latitude/longitude at 1.5 km, a 0.1° square
under overlapping 0–50 km radii, and 100 m with every thousandth radius
at 1,000 km. The fixture and random seeds live in
`geo_grid_benchmark_test.go`. The two forced modes may spend more
memory than adaptive.

| Layout | N | Index | Step-m | Mean-ns | p99-ns | Build-ms | KiB/build | Allocs/build | Live-KiB | Refs | Checks |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| standard | 1000 | bvh | 0 | 465 | 709 | 0.683 | 298 | 76 | 103 | 17.0 | 17.0 |
| standard | 1000 | dense | 28188 | 288 | 417 | 0.276 | 307 | 69 | 131 | 6.3 | 3.3 |
| standard | 1000 | sparse | 21161 | 289 | 417 | 0.476 | 419 | 70 | 243 | 5.6 | 2.7 |
| standard | 1000 | auto→dense | 56377 | 311 | 459 | 0.198 | 277 | 69 | 101 | 10.3 | 4.8 |
| standard | 10000 | bvh | 0 | 1718 | 2500 | 9.821 | 3599 | 152 | 873 | 85.0 | 85.0 |
| standard | 10000 | dense | 14330 | 847 | 1167 | 4.038 | 4009 | 142 | 1657 | 39.3 | 18.1 |
| standard | 10000 | sparse | 21495 | 918 | 1250 | 4.453 | 3649 | 143 | 1297 | 46.5 | 23.2 |
| standard | 10000 | auto→dense | 71650 | 1290 | 1750 | 1.800 | 3162 | 142 | 810 | 118.4 | 43.0 |
| compact | 10000 | bvh | 0 | 372 | 542 | 9.665 | 3599 | 152 | 873 | 11.7 | 11.7 |
| compact | 10000 | dense | 1117 | 233 | 333 | 1.742 | 3169 | 142 | 817 | 3.1 | 1.5 |
| compact | 10000 | sparse | 625 | 230 | 334 | 2.184 | 3945 | 143 | 1593 | 2.0 | 1.4 |
| compact | 10000 | auto→dense | 1117 | 228 | 333 | 1.731 | 3169 | 142 | 817 | 3.1 | 1.5 |
| islands | 10000 | bvh | 0 | 726 | 1125 | 8.093 | 3599 | 152 | 873 | 31.6 | 31.6 |
| islands | 10000 | dense | 43717 | 1328 | 2083 | 1.443 | 3129 | 142 | 777 | 306.4 | 259.6 |
| islands | 10000 | sparse | 875 | 636 | 1083 | 1.804 | 3945 | 143 | 1593 | 49.2 | 20.1 |
| islands | 10000 | auto→sparse | 1050 | 650 | 1084 | 1.896 | 3178 | 143 | 826 | 57.2 | 21.5 |
| global | 10000 | bvh | 0 | 344 | 458 | 9.764 | 3599 | 152 | 873 | 9.9 | 9.9 |
| global | 10000 | dense | 127402 | 227 | 334 | 1.596 | 3129 | 142 | 777 | 3.7 | 1.2 |
| global | 10000 | sparse | 3750 | 222 | 292 | 2.356 | 3945 | 143 | 1593 | 1.0 | 1.0 |
| global | 10000 | auto→dense | 127402 | 227 | 334 | 1.577 | 3129 | 142 | 777 | 3.7 | 1.2 |
| overlap | 10000 | bvh | 0 | 462275 | 614792 | 9.204 | 3599 | 152 | 873 | 10000.0 | 10000.0 |
| overlap | 10000 | dense | 35825 | 157721 | 249542 | 2.154 | 3281 | 142 | 929 | 10000.0 | 5441.8 |
| overlap | 10000 | sparse | 21495 | 159856 | 248208 | 3.192 | 3546 | 143 | 1194 | 9729.6 | 4816.5 |
| overlap | 10000 | auto→dense | 71650 | 141708 | 212208 | 1.764 | 3161 | 142 | 809 | 10000.0 | 9521.8 |
| skew | 10000 | bvh | 0 | 1136 | 1708 | 9.609 | 3599 | 152 | 873 | 104.0 | 104.0 |
| skew | 10000 | dense | 31590 | 423 | 583 | 1.919 | 3289 | 142 | 937 | 18.6 | 2.6 |
| skew | 10000 | sparse | 23693 | 396 | 542 | 2.729 | 3761 | 143 | 1409 | 15.2 | 2.3 |
| skew | 10000 | auto→dense | 47386 | 465 | 666 | 1.672 | 3177 | 142 | 825 | 28.5 | 3.3 |
| standard | 100000 | bvh | 0 | 15745 | 19875 | 136.499 | 40768 | 630 | 8313 | 682.4 | 682.4 |
| standard | 100000 | dense | 14422 | 6105 | 7916 | 44.424 | 48674 | 614 | 15729 | 389.1 | 180.2 |
| standard | 100000 | sparse | 21633 | 7036 | 9209 | 43.792 | 39610 | 613 | 11969 | 463.9 | 230.8 |
| standard | 100000 | auto→dense | 72112 | 10195 | 12250 | 19.400 | 40406 | 614 | 7522 | 1179.9 | 426.4 |
| standard | 1000000 | bvh | 0 | 185259 | 213666 | 1963.948 | 473506 | 8346 | 86945 | 6232.1 | 6232.1 |
| standard | 1000000 | dense | 14433 | 75260 | 97875 | 524.388 | 507408 | 8314 | 156457 | 3912.9 | 1816.3 |
| standard | 1000000 | sparse | 21650 | 127510 | 152125 | 476.553 | 416792 | 8313 | 115145 | 4670.3 | 2326.0 |
| standard | 1000000 | auto→dense | 57733 | 115028 | 137917 | 261.489 | 428358 | 8306 | 77539 | 9551.6 | 3897.7 |

### Profiling and corrections

Run the same CPU and heap profiles for the parent, intermediate controls
and final variants. Use `-cpuprofile`, `-memprofile`,
`-memprofilerate=16384`, `go tool pprof -top`, alloc_space and
inuse_space. Select GeoSearch/100000 for 800ms, the mixed radius
stream for 5,000 requests and StoreRadiusBuild for 500ms.

The first directory-only trial checked 1,179.9 circles per standard
100K center query. On a repeated point it took 8.19 µs against the
parent median of 7.59 µs. CPU profiles showed 330 ms flat in the
grid loop and 90 ms cumulative in the chord predicate. Adding the
two four-bit masks reduced exact checks to 426.4 and measured 3.79 µs
on the same repeated point. The loop dropped to 180 ms flat. This
change reused the reference word and cost no extra posting storage.

At one million circles the mask-only version still accessed thousands
of scattered centers. Variable queries averaged 218.54 µs against
207.08 µs for BVH with p99 of 264.29 and 241.75 µs. Packing the centers
by cell reduced that trial to 114.52 µs and p99 to 147.29 µs with the
same 3,897.7 exact checks. Build allocation moved from 390.67 to
438.71 MB, below the paired BVH's 484.76 MB. Retained size fell from
81.82 to 79.40 MB. The packed 100K profile showed 90 ms flat in grid
search and 340 ms cumulative in bitmap Add. CPU sample times include
runtime work and are diagnostic rather than elapsed timings.

The initial dense estimate also missed the 32-cluster case. It read
306.4 references and took 1,267 ns on average against 809 ns for BVH.
Checking repeated center keys and reserving sparse capacity for at
least N/6 slots reduced the trial to 57.2 references and 664 ns. The
first smaller table hit its load limit and safely reverted to BVH.
This correction avoids relying on geographic names or data-specific keys.

### Batch matrices

Use `-bench '^Benchmark(GeoDispatch|Wide)Matrix$' -benchtime=1x -v`
with seed 11, then RULEIX_WIDE_HOLDOUT=1 and RULEIX_GEO_HOLDOUT=1
for seed 7919. Reverse the four-mode order on holdout. Use isolated
test copies to time only public dispatch, leaving the original ordered
ID checks against Direct in Wide and Local in GeoDispatch. Wrap each
fixture's Build in the same GC control as the layouts above. Per mode
and seed there are 300 Wide builds and 14 dispatch builds. Confirm
the published index for each geographic build. All 194 geographic
fixtures used the requested grid when forced. Automatic retained BVH
for the short equality partitions. E and B have no spatial index.

The time ratio is the median of paired cell medians relative to forced
BVH. G means geographic, EG equality plus geographic, BG range plus
geographic, control pools E and B. Build columns report the median
across fixtures of that mix. Wide p99 is the 99th percentile across
cell medians. Dispatch p99 uses one separately timed public request per
cell. Neither is the production tail. Nonzero counts cells with any
measured allocation on the original sampling path, including fallback.

| Seed | Mode | Mix | Cells | Time-ratio | p99-µs | Build-ms | KiB/build | Allocs/build | Live-KiB | Nonzero |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 11 | bvh | G | 5748 | 1.000 | 1073.42 | 4.19 | 5437 | 1402 | 1124 | 24 |
| 11 | bvh | EG | 5748 | 1.000 | 440.79 | 4.53 | 5478 | 1482 | 1135 | 24 |
| 11 | bvh | BG | 5748 | 1.000 | 180.36 | 5.91 | 5756 | 2920 | 1206 | 108 |
| 11 | bvh | dispatch | 3920 | 1.000 | 349.04 | 166.63 | 46826 | 24261 | 9517 | 0 |
| 11 | bvh | control | 11496 | 1.000 | 229.58 | 1.99 | 1423 | 2263 | 184 | 3480 |
| 11 | dense | G | 5748 | 0.986 | 1220.29 | 3.83 | 6014 | 1389 | 1485 | 24 |
| 11 | dense | EG | 5748 | 0.983 | 396.25 | 3.39 | 4944 | 1469 | 1159 | 24 |
| 11 | dense | BG | 5748 | 1.016 | 149.25 | 5.02 | 5222 | 2907 | 1230 | 108 |
| 11 | dense | dispatch | 3920 | 1.013 | 356.42 | 42.95 | 46729 | 24238 | 12509 | 0 |
| 11 | dense | control | 11496 | 0.966 | 185.17 | 1.89 | 1423 | 2263 | 184 | 3480 |
| 11 | sparse | G | 5748 | 1.005 | 1491.04 | 4.46 | 5686 | 1390 | 1880 | 24 |
| 11 | sparse | EG | 5748 | 1.009 | 599.00 | 5.79 | 5336 | 1470 | 1552 | 24 |
| 11 | sparse | BG | 5748 | 1.022 | 184.38 | 6.79 | 5614 | 2908 | 1622 | 108 |
| 11 | sparse | dispatch | 3920 | 1.044 | 374.79 | 43.16 | 44020 | 24242 | 12950 | 0 |
| 11 | sparse | control | 11496 | 1.000 | 353.50 | 2.08 | 1423 | 2263 | 184 | 3480 |
| 11 | auto | G | 5748 | 0.998 | 1037.12 | 4.15 | 5437 | 1402 | 1124 | 24 |
| 11 | auto | EG | 5748 | 0.999 | 436.33 | 4.54 | 5478 | 1482 | 1135 | 24 |
| 11 | auto | BG | 5748 | 0.997 | 171.60 | 6.14 | 5756 | 2920 | 1206 | 108 |
| 11 | auto | dispatch | 3920 | 0.998 | 341.96 | 162.20 | 46826 | 24261 | 9517 | 0 |
| 11 | auto | control | 11496 | 0.995 | 207.17 | 1.98 | 1423 | 2263 | 184 | 3480 |
| 7919 | bvh | G | 5748 | 1.000 | 1014.17 | 3.80 | 5437 | 1402 | 1124 | 24 |
| 7919 | bvh | EG | 5748 | 1.000 | 384.50 | 4.06 | 5478 | 1482 | 1135 | 24 |
| 7919 | bvh | BG | 5748 | 1.000 | 157.80 | 5.51 | 5756 | 2920 | 1206 | 108 |
| 7919 | bvh | dispatch | 3920 | 1.000 | 333.96 | 158.81 | 46826 | 24168 | 9517 | 0 |
| 7919 | bvh | control | 11496 | 1.000 | 380.46 | 3.73 | 2142 | 4519 | 212 | 3480 |
| 7919 | dense | G | 5748 | 1.046 | 1217.54 | 4.05 | 6014 | 1389 | 1485 | 24 |
| 7919 | dense | EG | 5748 | 1.050 | 419.00 | 3.36 | 4944 | 1468 | 1159 | 24 |
| 7919 | dense | BG | 5748 | 1.066 | 161.90 | 4.83 | 5222 | 2907 | 1230 | 108 |
| 7919 | dense | dispatch | 3920 | 1.021 | 365.88 | 28.43 | 43092 | 24144 | 8877 | 0 |
| 7919 | dense | control | 11496 | 1.041 | 396.75 | 3.88 | 2142 | 4519 | 212 | 3480 |
| 7919 | sparse | G | 5748 | 1.049 | 1282.42 | 4.36 | 5686 | 1390 | 1880 | 24 |
| 7919 | sparse | EG | 5748 | 1.056 | 446.00 | 4.79 | 5336 | 1470 | 1552 | 24 |
| 7919 | sparse | BG | 5748 | 1.066 | 157.46 | 6.31 | 5614 | 2908 | 1622 | 108 |
| 7919 | sparse | dispatch | 3920 | 1.068 | 404.79 | 44.19 | 44084 | 24148 | 13014 | 0 |
| 7919 | sparse | control | 11496 | 1.042 | 457.75 | 4.04 | 2142 | 4519 | 212 | 3480 |
| 7919 | auto | G | 5748 | 1.041 | 1096.75 | 4.09 | 5437 | 1402 | 1124 | 24 |
| 7919 | auto | EG | 5748 | 1.042 | 393.29 | 4.37 | 5478 | 1482 | 1135 | 24 |
| 7919 | auto | BG | 5748 | 1.042 | 176.09 | 5.96 | 5756 | 2920 | 1206 | 108 |
| 7919 | auto | dispatch | 3920 | 1.078 | 423.42 | 178.75 | 46826 | 24167 | 9517 | 0 |
| 7919 | auto | control | 11496 | 1.047 | 417.04 | 3.99 | 2142 | 4519 | 212 | 3480 |

On seed 7919 automatic and forced BVH used the same representation
and search code. Ratios rose even on the control without spatial rules.
Check the parent and published candidate directly in ABBA order on
holdout at widths 5, 16, 100 and K of 8, 32, 64, 65, 128, 512, 2048
with the Wide timing numerator tripled. Include all dispatch widths
at K of 1, 8, 32, 64, 65, 128 and 512. Pool times per cell before taking
the median ratio. Across 1,236 cells per Wide shape the E, B, G, EG,
BG ratios were 0.994, 0.998, 0.995, 0.991 and 0.992. The 1,960 dispatch
cells gave 1.016 and 0.999 separately, 1.009 pooled. The holdout
slowdown did not repeat consistently.

### Production workloads

Use the [same dump and protocol](performance/house-measurements.md#reproduction-and-measurements)
on the original 96,630 conditions and the 1,447-condition model with
synthetic store radii. Use 10,000 fresh 100-offer requests per cohort,
12x for Build and retained probes. Run parent and candidate in ABBA
order with the four mode controls between pairs. Report medians of
two public processes and single mode controls. Each control uses the
same external harness and pre-timing oracle. The UUID schema has no
geographic operand. In the store fixture the selected equality posting
can identify a common circle for the entire group. This path rarely
needs a standalone spatial lookup. Forced variants are diagnostics
of whole-index effects including changes in available projection
storage. No coordinates from actual customers are inferred.

| Binary | Model | Mean-µs | p99-µs | Build-ms | B/build | Allocs/build | Live-B/index |
| --- | --- | --- | --- | --- | --- | --- | --- |
| bvh | UUID | 13.91 | 24.04 | 123.281 | 2742404 | 25447 | 1857836 |
| bvh | Radius | 56.00 | 322.62 | 2.042 | 768878 | 3639 | 198109 |
| dense | UUID | 14.19 | 24.42 | 118.074 | 2746086 | 25447 | 1859669 |
| dense | Radius | 57.12 | 324.58 | 2.150 | 877950 | 3634 | 326295 |
| sparse | UUID | 15.87 | 41.67 | 113.800 | 2746100 | 25447 | 1857851 |
| sparse | Radius | 56.57 | 328.33 | 1.957 | 806406 | 3635 | 254763 |
| auto | UUID | 14.24 | 24.67 | 122.990 | 2742414 | 25447 | 1859668 |
| auto | Radius | 58.20 | 344.50 | 2.046 | 768874 | 3639 | 198085 |
| parent | UUID | 14.31 | 30.52 | 115.664 | 2742420 | 25447 | 1857839 |
| parent | Radius | 56.78 | 331.48 | 2.014 | 768888 | 3639 | 198100 |
| candidate | UUID | 14.58 | 30.73 | 121.577 | 2742416 | 25447 | 1857836 |
| candidate | Radius | 58.32 | 349.02 | 2.380 | 768884 | 3639 | 198112 |

Mixed controls above. All cohort cells below give mean / p99 in µs per request.

| Model | Cohort | Parent | Dense | Sparse | Adaptive |
| --- | --- | --- | --- | --- | --- |
| Batch | mixed | 14.31 / 30.52 | 14.19 / 24.42 | 15.87 / 41.67 | 14.58 / 30.73 |
| Batch | tiny | 9.50 / 17.88 | 9.39 / 13.42 | 9.29 / 12.33 | 9.80 / 19.81 |
| Batch | medium | 14.84 / 19.52 | 17.00 / 39.67 | 15.96 / 38.67 | 15.47 / 24.56 |
| Batch | broad | 17.50 / 30.94 | 18.19 / 43.17 | 17.86 / 39.33 | 17.86 / 27.94 |
| Batch | zero | 1.52 / 2.38 | 1.89 / 3.29 | 2.17 / 3.33 | 1.44 / 1.85 |
| Batch | storezero | 1.58 / 2.60 | 1.98 / 3.79 | 2.14 / 3.75 | 1.55 / 3.81 |
| Batch | slotzero | 1.43 / 2.33 | 1.43 / 2.83 | 1.56 / 3.25 | 1.36 / 1.60 |
| Batch | intersectzero | 2.94 / 6.23 | 2.95 / 3.62 | 3.00 / 6.17 | 3.03 / 5.33 |
| StoreRadius | mixed | 56.78 / 331.48 | 57.12 / 324.58 | 56.57 / 328.33 | 58.32 / 349.02 |
| StoreRadius | tiny | 51.43 / 301.31 | 50.66 / 285.88 | 51.12 / 291.83 | 52.45 / 310.40 |
| StoreRadius | medium | 64.38 / 455.92 | 63.11 / 441.83 | 65.16 / 459.33 | 69.86 / 483.67 |
| StoreRadius | broad | 61.14 / 365.19 | 61.04 / 357.38 | 59.64 / 349.75 | 64.42 / 400.62 |
| StoreRadius | zero | 14.81 / 76.83 | 16.93 / 81.71 | 14.42 / 74.12 | 15.24 / 78.88 |
| StoreRadius | storezero | 1.62 / 3.19 | 1.49 / 3.25 | 1.34 / 1.50 | 1.37 / 1.88 |
| StoreRadius | slotzero | 1.22 / 1.67 | 1.84 / 2.96 | 1.23 / 1.38 | 1.29 / 2.00 |
| StoreRadius | intersectzero | 4.75 / 27.88 | 5.39 / 32.29 | 4.80 / 28.21 | 4.78 / 28.15 |

All 16 cohorts retained the same oracle results, bank hit fraction and
matches per offer. Every measured production search reported zero bytes
and zero allocations per request with preallocated outputs. The mixed
radius controls show no consistent search benefit from forcing a grid
over a selective partition. Dense and Sparse used 326,295 and 254,763
live bytes per index, against 198,109 for BVH. Both can change the
storage available to group projection. The common-circle path and
wide filters dominate this workload. At 5,000 mixed requests, the
parent and actual candidate each showed 120 ms cumulative CPU in
`wideFilter`. The standalone speedup does not carry over to queries
that already skip spatial traversal.

The first ABBA pair showed considerable drift, including a UUID-only
p99 range of 24.04–41.67 µs across modes that have no spatial operand.
Repeat the public before/after comparison in reverse ABBA order with
two samples per process and the same 10,000x and 12x settings. Over
four samples per revision the median radius mean moved 57.07 → 56.63 µs,
p99 335.31 → 318.48 µs, Build 2.061 → 2.049 ms, live bytes 198,094 →
198,091. The medium and broad radius cohorts moved 63.56 → 63.97
and 61.04 → 60.12 µs. UUID moved 14.36 → 14.78 µs, Build 119.01 →
116.81 ms. Its retained heap measurements fall into the same two
allocator ranges across both revisions. The UUID request path contains
no grid or BVH calls. The sign of several cohort differences changed
with process order. Treat these small differences as noisy controls.

Finally repeat mixed and tiny in ABBA order at 30,000 fresh requests
per cohort. The paired median radius means were 60.09 → 59.68 µs and
55.80 → 52.53 µs, with mixed p99 at 386.63 → 361.85 µs. UUID moved
16.83 → 14.59 µs and 11.03 → 9.38 µs. The reversal on UUID mixed and
radius tiny did not support a reproducible regression or speedup.
Use the isolated spatial measurements to estimate costs only when
the query actually uses the spatial index.
