# Independent Exact levels for WithinRadiusBy

[Shared search](shared-geo-search.md) can assign each physical circle to
one of several independent directories or a short Direct list. A large
delivery area no longer forces every small circle into a coarse cell.
As with CompareBy operators, the query visits each populated group and
unions the results. There is no parent lookup or inherited posting.

On the [House sweep](#seven-way-comparison), balanced radii cut mean
latency from 321 to 117 µs per 100 offers. The previous plan repeatedly
walked circles by modifier. Forced shared BVH already brought it to 126 µs.
At 30 m the same single directory remains in use. For the 30/300/3,000 m
mix the reduction in checks is much larger than the end-to-end gain.

## Query and storage

* Use the two Cartesian axes orthogonal to the largest aggregate absolute
  component. Map the point once to positive integer coordinates at the
  finest subcell resolution. Right shifts give every coarser coordinate.
  Each directory has its own bounds and cell origin.
* Exact here describes **cell equality**. The previous single directory
  uses the general uint64 equality index. Independent levels use the
  dense array or open-addressed full-key lookup from [geoGrid](geo-grid.md)
  with contiguous shape offsets and conservative 4 × 4 subcell masks.
  Build covers the whole projected box, with outward rounding. Replication
  across cells of the same level is possible. A point probes just one.
* Check each survivor with the original signed chord predicate before
  expanding its owners. This ensures that sharing and point reuse need
  only one check per physical circle. Caps represented by the antipodal
  predicate always use Direct in a level plan. A failed plan can use BVH.
  The shared ID set deduplicates results and restores insertion order.
  Existing All order, scalar ID checks, wildcard handling, batch grouping,
  append semantics and public getters are unchanged.
* When interning succeeds, use 16-bit owner IDs only within the existing
  16,384-ID adaptive limit. Keep the reverse shape offsets and count those
  edges for cardinality estimates. No per-request center cache is required.

## Admission at Build

1. Preserve the previous shared-posting eligibility and single-cell plan
   as a fallback. Only try levels from 128 physical circles, a chord range
   of at least 8× and a largest radius at least 8× the median bucket
   (powers of two, floor 2⁻²⁶). An antipodal cap counts as unbounded.
   Reconsider dense coverage only for reusable All requests with at least
   eight links per ID and 32× spread above the median bucket. Restore the
   original circles when that trial fails. The broad overlap guard remains.
2. Start at six times the median bucket and double up to 96 times to
   satisfy space constraints. Use six possible widths with ratio 4,
   or 8 above 1,024×. Assign to the finest width covering the diameter.
   Move groups above the finest with up to eight members to Direct. Merge
   groups of 9–31 into an occupied adjacent coarser level when possible.
   Skip empty directories and reject more than 32 Direct circles.
3. Charge directory slots, keys, references, headers and Direct capacity.
   Limit references to four per shape on average within each level. Use
   75% of the estimated BVH node bytes or, for a replaced interned index,
   48 bytes per allocated equality set plus two bytes per shape. Credit
   two bytes per narrowed owner. Retry with reusable temporary groups
   and circle storage. Failed attempts never enter the published index.
4. Against an existing single directory, sample 32 evenly spaced stored
   centers. Require fewer estimated checks after charging eight checks
   per extra lookup, one per Direct entry, one per mask survivor and
   one per four references per lookup. This is a cost estimate, never a
   membership test. A single level without Direct keeps the previous plan.
5. For standalone rules without shared postings, retain the previous
   adaptive grid or BVH except when at least 256 circles include an
   antipodal cap. There, floor the initial width at twice the estimated
   center spacing (square root of the widest projected area per circle).
   Existing limits on offsets and eligibility for index planning apply.
   The policy has no knowledge of stores, filters or query coordinates.

## Reproduction and interpretation

Baseline `1b53763517dacb1755d0f0a01aa60a39ae53ca81` and the commit
introducing this document. Apple M1 Max, macOS 26.6.2 arm64, Go 1.27.3.
Use the private dump and [sequential baseline commands](shared-geo-search.md#reproduction).
Additional equivalent commands for the candidate follow.

```sh
export GOMAXPROCS=1 GOGC=100
export RULEIX_PRODUCTION_DUMP="$PWD/.codex/data/production-dump.json"
RULEIX_HOUSE_FULL=1 go test -run '^TestHouse' -count=1 .
go test -run '^$' -bench '^BenchmarkProductionHouseLevels$' -benchtime=10000x -benchmem .
RULEIX_GEO_HOLDOUT=1 go test -run '^$' -bench '^BenchmarkProductionHouseLevels$/.*/^(current|adaptive|bvh)$' -benchtime=10000x -benchmem .
go test -run '^$' -bench '^BenchmarkLevelScale$' -benchtime=1024x -benchmem .
go test -run '^$' -bench '^BenchmarkLevelTuning$' -benchtime=128x -benchmem .
go test -run '^$' -bench '^BenchmarkLevel(Distance|Center)$' -benchtime=150ms -count=3 -benchmem .
go test -run '^$' -bench '^Benchmark(AdaptiveBatch|Eq|BatchEqualityReuse|BatchCompareByReuse|BatchBetweenReuse)$' -benchtime=1000x -count=3 -benchmem .
```

As in the previous study, compile relevant test subsets with the same
production sources and heap reader. Run uninstrumented binaries separately.
Repeat tuning and distance trials with RULEIX_GEO_HOLDOUT=1. Use
`-cpuprofile`, `-memprofile`, `-memprofilerate=16384` separately from
reported timings. Focus CPU on Search/searchBatch and allocation space on
buildIndexPhysicalAliases. Heap figures use decimal units. Level benchmarks
time one Build with GC disabled, report TotalAlloc, Mallocs and end-of-Build
heap growth (peak proxy, not process RSS), then measure live heap after GC.
Public HouseCost also times 12 Builds with normal GC. Do not compare these
two time series directly. Search mean includes destination reset and clock
overhead. Percentiles time Search itself. Work counters replay one spatial
lookup at the first point of the first 256 batches. They measure possible
spatial work, not how often All actually chooses that path.

The controls are internal to tests. Current runs the preceding planner.
BVH forces sharing and reuse with no Exact cells. Single forces the generic
equality directory. Multi uses up to six 4× widths. Single+D and Multi+D
use packed cells, sparse merging and Direct overflow with one or six widths.
These stress controls bypass adaptive budgets and can fall back if a
representation is impossible. In particular Single uses BVH on antipodal
caps. The adaptive column uses ordinary dispatch. No mode is a public option.

## Mixed-radius House profiles

Use the pinned 96,630-row UUID dump, the same 30,012 derived rows,
6,297 synthetic homes at cap 50 and 10,000 Fresh mixed requests of 100
offers. Shuffle home ordinals with PCG(11,313), then repeat with (7919,313).
Only radius assignment changes between these seeds. These simulations
do not establish the distribution of real delivery areas.

* Uniform uses 30 m and houses cycles from 10 through 100 m.
* Mixed assigns 80/15/5% to 30/300/3,000 m. Rare replaces 1% with 5 km,
  extreme replaces 0.1% with 50 km, both against 30 m.
* Balanced cycles over 10 m, 100 m, 1 km, 10 km and 100 km. Center offsets
  that cycle by row ordinal modulo five to vary radii at the same home.
* Global assigns 0.1% whole-sphere and 0.9% 50 km, with 30 m elsewhere.
  Fractions are approximate because the last cycle may be incomplete.

The original UUID oracle applies to uniform only. For each timed variant
check the first 64 requests against haversine and independent offer and
interval tests. TestHouseLevelFreshParity cycles through 15 shuffled point
mixtures across 10,000 requests per profile with the full fixture flag.
It compares the return value and every ordered ID slice. Boundary tests
also exercise poles, the date line, invalid points, zero radii, append
prefixes, concurrent reads and disjoint ownership.

### Seven-way comparison

Mean µs per request in one complete sweep, with identical queries per row.

| Profile | Current | BVH | Single | Multi | Single+D | Multi+D | Adaptive |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| uniform | 12.31 | 12.42 | 12.29 | 12.53 | 12.36 | 12.35 | 12.27 |
| houses | 12.39 | 12.59 | 12.36 | 12.34 | 12.36 | 12.43 | 12.38 |
| mixed | 29.56 | 30.75 | 30.79 | 29.88 | 36.46 | 30.18 | 29.81 |
| rare | 24.30 | 23.78 | 23.88 | 23.20 | 23.66 | 23.29 | 23.19 |
| extreme | 24.30 | 19.09 | 24.11 | 18.33 | 18.23 | 18.32 | 18.21 |
| balanced | 321.29 | 126.04 | 120.84 | 113.66 | 130.23 | 114.04 | 117.12 |
| center | 311.83 | 161.73 | 166.81 | 134.88 | 171.84 | 141.66 | 133.47 |
| global | 39.64 | 39.22 | 39.63 | 37.31 | 38.96 | 37.43 | 37.58 |

Build ms / allocated MB (also peak proxy) / live kB in that sweep.

| Profile | Current | BVH | Single | Multi | Single+D | Multi+D | Adaptive |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| uniform | 50.83/11.76/912.0 | 53.52/11.43/762.8 | 50.68/12.25/1086.6 | 50.43/11.83/926.9 | 50.57/11.83/926.9 | 50.34/11.83/926.9 | 51.33/11.76/912.0 |
| houses | 50.75/11.45/804.2 | 53.98/11.43/762.8 | 50.96/11.68/895.0 | 50.73/11.82/918.7 | 50.72/11.82/918.7 | 50.75/11.82/918.7 | 50.66/11.45/804.2 |
| mixed | 50.44/11.25/705.6 | 57.57/11.43/762.8 | 52.44/11.29/724.5 | 53.68/11.79/959.3 | 52.29/11.74/916.0 | 52.63/11.79/959.3 | 53.38/11.85/687.2 |
| rare | 52.20/11.29/723.0 | 55.63/11.43/762.8 | 52.45/11.36/753.2 | 51.47/11.83/929.1 | 51.42/11.83/927.2 | 52.05/11.83/929.1 | 52.86/11.90/702.0 |
| extreme | 52.26/11.21/688.6 | 55.95/11.43/762.8 | 50.02/11.21/688.5 | 50.25/11.83/927.4 | 50.20/11.83/927.0 | 50.15/11.83/927.0 | 50.77/11.78/674.4 |
| balanced | 67.81/13.33/2138.6 | 55.72/11.43/762.8 | 50.02/11.24/697.6 | 50.81/11.56/803.4 | 49.59/11.54/789.0 | 53.61/11.56/803.4 | 50.69/11.63/672.8 |
| center | 67.36/13.33/2138.6 | 63.45/18.92/1620.3 | 52.41/17.92/1361.1 | 53.18/18.74/1517.6 | 52.71/18.70/1481.3 | 56.30/18.74/1517.6 | 56.01/18.72/1872.5 |
| global | 54.89/11.43/762.8 | 54.19/11.43/762.8 | 53.60/11.43/762.8 | 52.18/11.83/928.0 | 52.41/11.83/927.2 | 51.33/11.83/928.0 | 50.68/11.77/700.7 |

### Main controls

Mean / p50 / p95 / p99 / p99.9 in µs. The additional two Current and
Adaptive passes use reverse order on the second pair. The median column
includes the full sweep and both repeats. Holdout is a single pass with
the second seed. Objects count Build allocations. Work is candidates /
full predicate checks per sampled point.

| Profile | Plan | Sweep | Median mean | Holdout mean | Objects | Work | Search B / allocs |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| uniform | current | 12.31/12.33/16.96/19.54/22.33 | 12.31 | 12.84 | 9913 | 4.4/4.4 | 0/0 |
| uniform | bvh | 12.42/12.46/17.12/19.67/22.17 | — | 12.73 | 3935 | 11.2/11.2 | 0/0 |
| uniform | adaptive | 12.27/12.29/16.92/19.38/21.42 | 13.21 | 12.85 | 9912 | 4.4/4.4 | 0/0 |
| houses | current | 12.39/12.42/17.08/19.50/22.54 | 12.89 | 12.34 | 7427 | 16.6/16.6 | 0/0 |
| houses | bvh | 12.59/12.58/17.42/20.12/28.42 | — | 12.32 | 3935 | 13.8/13.8 | 0/0 |
| houses | adaptive | 12.38/12.42/17.08/19.58/21.79 | 13.20 | 12.46 | 7427 | 16.6/16.6 | 0/0 |
| mixed | current | 29.56/30.29/37.83/40.12/44.58 | 29.96 | 29.06 | 5265 | 164.8/164.8 | 0/0 |
| mixed | bvh | 30.75/31.38/39.54/42.62/65.42 | — | 29.73 | 3935 | 156.8/156.8 | 0/0 |
| mixed | adaptive | 29.81/30.54/38.42/41.17/60.54 | 31.06 | 28.68 | 5336 | 74.0/35.0 | 0/0 |
| rare | current | 24.30/24.88/34.00/37.25/60.38 | 24.30 | 22.16 | 5685 | 107.9/107.9 | 0/0 |
| rare | bvh | 23.78/24.54/33.38/35.92/47.38 | — | 21.93 | 3935 | 67.1/67.1 | 0/0 |
| rare | adaptive | 23.19/23.79/32.62/35.67/55.88 | 23.87 | 21.37 | 5727 | 19.7/9.5 | 0/0 |
| extreme | current | 24.30/23.67/33.29/35.96/61.67 | 24.83 | 21.05 | 4331 | 1059.0/1059.0 | 0/0 |
| extreme | bvh | 19.09/19.00/28.25/30.38/40.50 | — | 15.91 | 3935 | 26.7/26.7 | 0/0 |
| extreme | adaptive | 18.21/18.21/27.04/28.75/30.62 | 19.79 | 15.83 | 4367 | 16.2/8.5 | 0/0 |
| balanced | current | 321.29/280.71/517.92/1550.62/3654.75 | 353.71 | 347.42 | 3871 | 4409.0/4409.0 | 0/0 |
| balanced | bvh | 126.04/124.92/143.12/159.79/389.62 | — | 128.09 | 3935 | 1511.0/1511.0 | 0/0 |
| balanced | adaptive | 117.12/117.08/136.29/147.71/188.25 | 123.31 | 119.83 | 4260 | 1192.0/654.9 | 0/0 |
| center | current | 311.83/282.46/519.79/1004.29/2728.71 | 342.45 | 323.30 | 3871 | 6986.0/6986.0 | 0/0 |
| center | bvh | 161.73/161.75/180.62/191.08/228.42 | — | 162.66 | 4042 | 4487.0/4487.0 | 0/0 |
| center | adaptive | 133.47/133.50/150.79/165.79/222.54 | 144.72 | 143.59 | 4314 | 3542.0/3100.0 | 0/0 |
| global | current | 39.64/39.54/44.21/51.50/88.08 | 41.33 | 42.26 | 3935 | 213.8/213.8 | 0/0 |
| global | bvh | 39.22/39.29/43.50/46.12/64.75 | — | 38.46 | 3935 | 213.8/213.8 | 0/0 |
| global | adaptive | 37.58/37.62/41.88/45.42/68.17 | 39.53 | 39.15 | 3965 | 29.7/22.1 | 0/0 |

Adaptive directory sizes exclude shared shapes, owners, Direct and
headers. A dash denotes an existing generic equality directory. Keys
count nonempty cells. Replication counts cell references per physical
circle including Direct shapes in the denominator.

| Profile | Levels | Direct | Keys | References | Replication | Packed bytes by active level |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| uniform | 1 | 0 | 3057 | 11237 | 1.785 | — |
| houses | 1 | 0 | 1150 | 10789 | 1.713 | — |
| mixed | 3 | 0 | 722 | 8410 | 1.336 | 49136 + 18080 + 9444 |
| rare | 2 | 0 | 1464 | 9194 | 1.46 | 85388 + 2084 |
| extreme | 1 | 7 | 1447 | 9138 | 1.451 | 61132 |
| balanced | 3 | 0 | 52 | 9661 | 1.534 | 38836 + 14040 + 8644 |
| center | 3 | 0 | 92 | 52853 | 1.761 | 182204 + 43084 + 70316 |
| global | 2 | 7 | 1461 | 9224 | 1.465 | 85388 + 844 |

Extra runs of the first four profiles with Current and Adaptive in one
binary at 10,000 iterations × 5 gave median means of 12.98/12.82,
12.87/12.97, 30.71/29.92 and 23.96/23.11 µs respectively. On mixed,
the same comparison reduced median p99 from 42.62 to 41.42 µs. Small
timing differences changed sign across passes. Treat mixed as near parity.

## Standalone scaling and the BVH fallback

BenchmarkLevelScale, 1,024 one-point queries at sampled centers per
layout. Standard and mixed scale from 1k through 1M. Global here means
geographic dispersion, while caps uses the whole-sphere outlier profile.
Check 10–32 batches per variant by a linear distance scan. Figures are
mean µs / Build ms / live kB, followed by adaptive Build MB and query
bytes. Caps uses the median of three final passes. Other rows come from
the pre-scratch screen. Single-link standard and mixed use the identical
ordinary grid in Current and Adaptive, so variation between those columns
on these rows is measurement noise.

| Size/layout | Current | BVH | Multi | Adaptive | Build MB | B/query |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| 1000/standard | 0.34/0.19/103.3 | 0.46/0.71/105.4 | 0.45/0.32/95.0 | 0.34/0.20/103.3 | 0.28 | 34 |
| 1000/mixed | 0.24/0.16/94.6 | 0.32/0.72/105.4 | 0.29/0.39/126.1 | 0.24/0.15/94.6 | 0.27 | 32 |
| 10000/standard | 1.31/1.74/829.7 | 1.75/10.74/893.9 | 2.10/3.11/797.3 | 1.31/1.75/829.7 | 3.24 | 135 |
| 10000/compact | 0.26/1.68/836.5 | 0.41/10.72/893.9 | 0.27/3.06/828.6 | 0.26/1.68/836.5 | 3.24 | 32 |
| 10000/islands | 0.69/1.85/846.0 | 0.78/9.45/893.9 | 0.82/3.11/1213.6 | 0.71/1.92/846.0 | 3.25 | 54 |
| 10000/global | 0.27/1.53/795.5 | 0.41/11.16/893.9 | 0.26/4.09/1180.9 | 0.29/1.62/795.6 | 3.20 | 32 |
| 10000/overlap | 133.64/1.75/828.3 | 471.80/10.42/893.9 | 156.51/3.22/861.6 | 128.40/1.76/828.4 | 3.24 | 34353 |
| 10000/skew | 0.50/1.63/844.7 | 1.16/10.72/893.9 | 0.47/4.79/1156.6 | 0.51/1.71/844.7 | 3.25 | 74 |
| 10000/mixed | 0.28/1.58/795.5 | 0.40/11.05/893.9 | 0.36/5.65/1173.0 | 0.26/1.51/795.6 | 3.20 | 32 |
| 10000/extreme | 0.26/1.48/795.5 | 0.40/10.85/893.9 | 0.27/3.43/1189.5 | 0.25/1.49/795.6 | 3.20 | 32 |
| 10000/caps | 1.40/10.23/893.6 | 1.41/11.62/893.9 | 0.59/3.96/1190.7 | 0.62/2.05/758.9 | 3.79 | 80 |
| 100000/standard | 10.21/19.57/7702.8 | 15.87/146.48/8512.5 | 15.35/31.35/7767.7 | 10.24/19.40/7702.8 | 41.38 | 1383 |
| 100000/mixed | 0.32/16.10/8029.1 | 0.62/146.55/8512.5 | 0.52/37.15/11470.5 | 0.33/16.66/8029.1 | 36.33 | 33 |
| 1000000/standard | 146.09/278.51/79399.8 | 182.25/2212.76/89031.6 | 252.13/419.37/73934.4 | 109.22/267.71/79399.8 | 438.71 | 13905 |
| 1000000/mixed | 0.81/257.31/83993.5 | 1.22/2120.04/89031.6 | 0.99/516.79/100902.5 | 0.85/241.04/83993.5 | 392.92 | 65 |

The earlier caps trial could not fit the fine directory. The spacing
floor made two levels and ten Direct checks feasible at 10k. Unbounded
Single+D tested 200,000 Direct entries on every 1M mixed lookup and took
2.35 ms. The production limit rules that out. Single-link results include
ordinary bitmap allocation. The zero-allocation observation applies to
the warmed House batches.

[Bounded directories](geo-cover.md) now replace this historical fallback. BVH supported signed
caps when too many would require Direct, oversized directories and paths
excluded from shared planning. The old dense and sparse grids also remain
useful. Forcing the experimental widths on 1M mixed increased live heap
from 84.0 to 100.9 MB. On the repeated-center House workload BVH used
less memory than Adaptive but did more checks. No forced plan dominates.


## Choosing levels

BenchmarkLevelTuning uses 2,048 shapes, eight links each, 1,024 IDs,
two additional dimensions (7 and 3 values), 256 batches of 100 offers
and four repeating points. For both seeds, each of six distributions has
64 crossed plans (four ratios × eight level caps × flags 0 and 7), six
intermediate flag sets and three controls. Each cell below is µs per
batch at 128 iterations. Ratios and caps show marginal medians across the
64 plans. Flags are individual runs at ratio 4 and cap 6, indexed 0–7.
Bit 0 selects actual span up to 2 × 2 instead of diameter, bit 1 enables
small-group merging and bit 2 permits Direct overflow. Tiny groups move
to Direct only with both bits 1 and 2. These are screening measurements,
not stable rankings of small differences.

| Seed/profile | ×2/4/8/16 | Cap 1–8 | Flags 0–7 |
| :--- | ---: | ---: | ---: |
| 11/mixed | 205.1/201.3/198.6/202.0 | 203.6/201.1/201.7/202.9/202.4/203.8/199.8/204.3 | 202.5/198.9/199.4/194.1/198.2/202.6/194.8/192.3 |
| 11/rare | 50.8/54.2/50.3/52.4 | 51.8/52.4/51.8/52.1/50.5/49.7/50.6/53.3 | 48.2/52.9/48.9/48.5/66.6/49.7/48.5/50.4 |
| 11/extreme | 16.5/14.6/14.5/14.2 | 15.9/17.1/15.2/16.4/15.0/14.4/13.9/13.9 | 14.9/14.1/14.1/13.7/16.8/18.2/14.0/13.9 |
| 11/balanced | 390.6/373.9/383.3/400.9 | 397.3/376.9/383.2/391.9/406.1/394.2/394.8/384.4 | 372.2/366.1/365.7/369.4/368.4/403.4/372.7/368.3 |
| 11/center | 402.1/399.6/404.5/395.6 | 398.1/406.5/407.4/404.1/408.3/400.2/394.6/392.9 | 397.3/385.9/403.0/404.7/397.0/422.3/397.4/448.1 |
| 11/global | 47.3/46.6/47.1/46.9 | 55.1/50.6/46.8/47.1/47.1/47.0/46.8/46.2 | 47.4/47.3/46.7/46.3/46.4/47.7/47.2/49.8 |
| 7919/mixed | 188.3/186.7/186.5/185.3 | 191.0/187.6/186.6/185.9/186.5/186.7/185.0/185.8 | 186.7/187.9/189.7/191.5/192.0/197.3/185.8/186.7 |
| 7919/rare | 47.6/47.2/49.1/49.0 | 48.6/49.1/47.6/48.7/48.3/48.0/48.3/48.6 | 47.0/47.2/47.0/46.8/46.9/47.1/47.1/46.9 |
| 7919/extreme | 14.1/13.6/13.6/13.7 | 15.7/16.2/13.9/13.7/13.6/13.6/13.6/13.6 | 13.6/13.6/13.6/13.5/13.6/13.6/13.6/13.6 |
| 7919/balanced | 466.2/439.4/440.8/435.4 | 461.1/447.8/432.9/450.2/441.4/439.2/440.1/442.5 | 427.8/409.7/407.8/440.3/424.2/409.6/419.8/417.3 |
| 7919/center | 469.4/461.2/464.0/468.8 | 522.7/487.4/470.3/472.5/450.5/463.2/459.6/456.6 | 506.9/463.3/474.2/449.8/469.3/479.5/489.6/465.1 |
| 7919/global | 49.9/48.7/49.4/48.8 | 58.6/54.5/50.5/49.7/48.5/49.0/48.5/48.8 | 49.0/49.2/48.5/48.4/48.9/49.2/49.6/52.7 |

Two widths often leave global outliers expensive, while seven or eight
show no consistent further benefit over six. Ratios 4 and 8 avoid most
of the small-step overhead while limiting coarsening. Diameter avoids
repeating span calculations. Actual span, more aggressive merging and
other caps remain benchmark options. The specific admission weights are
heuristics, not fitted universal thresholds.

Final tuning controls at 512 iterations on four recurring points gave
Current/Adaptive means of 211.91/206.07 µs mixed, 57.09/49.22 rare,
53.31/13.87 extreme and 54.57/49.30 global. The compact balanced and
center fixtures retained their old non-level plans (410.90/404.24 and
412.34/416.42 µs). Radius distribution alone does not determine the plan.

### Center and key calculations

Medians in ns for one spatial lookup including owner expansion. Distance
modes are recompute, shifted, recompute with a 64-slot cache and shifted
with that cache. The separate center test compares ordinary collection
to a collision-free center ordinal with per-query stamps. These two
loops differ, so compare only within a pair. Extra costs are ordinal
Build µs / allocated bytes / retained ID bytes / scratch bytes.

| Seed/profile | Distance modes 0–3 | Plain / ordinal | Extra ordinal costs |
| :--- | ---: | ---: | ---: |
| 11/mixed | 1317/1280/1584/1554 | 1553/1391 | 233/356840/8192/24576 |
| 11/rare | 335/323/397/385 | 355/323 | 225/356840/8192/24576 |
| 11/center | 12516/12462/14907/14910 | 15064/14369 | 83/50520/8192/4920 |
| 11/balanced | 11352/11350/13267/13447 | 13128/13090 | 228/356840/8192/24576 |
| 7919/mixed | 1316/1250/1577/1548 | 1502/1350 | 223/356840/8192/24576 |
| 7919/rare | 326/311/385/380 | 338/312 | 204/356840/8192/24576 |
| 7919/center | 12180/11985/14152/14063 | 14667/13776 | 183/50520/8192/4920 |
| 7919/balanced | 10935/10961/12964/13056 | 12786/12506 | 214/356840/8192/24576 |

Shifts saved a little time on sparse mixes and were approximately neutral
on long postings. The 64-slot cache requires key verification, stores
and per-call initialization. In the 350 ms center profile trialContains
accounted for 15.3% flat CPU and ordinary geoCircle.contains for 1.6%
across the combined variants. The ordinal removes coordinate comparisons
and sometimes wins within its own pair. It still adds an ID array and
per-reader random-access state. The profiled center run spent 90 ms
in centerTrial.contains, and owner expansion still had to run. Keep
ordinals experimental pending evidence of a net batch gain. No trial
allocated during lookup.

## CPU, storage and Build trade-offs

Focused 10,000-request profiles per mode combined extreme, balanced,
center and global. Search sampled 6.67 s Current, 3.45 s forced BVH
and 3.07 s Adaptive. Current spent 34.2% flat in projectedCircle and
14.1% in geoTree.matches, walking per-ID chains. BVH spent 11.0% flat
expanding circles. Adaptive spent 18.6% in filterPointBucket, 15.3%
in remaining range checks and 6.8% in circle containment. Reusing an
early exact geographic result removes repeated checks across offers.
The remaining work depends strongly on how many modifiers really match.

The unrestricted global trial occupied 772.4 kB versus 762.9 kB for
the old plan. Its first directory alone used 147,828 bytes. Reducing the
budget to three quarters of estimated BVH storage cut that directory to
85,388 bytes and the trial to 700.3 kB. The production plan also counts
owner savings. Budget estimates do not guarantee an exact allocator size.

Before temporary storage reuse, tryLevels accounted for 8.9% of sampled
Build allocation on the four-profile run. On uniform cap 50, 20-Build
profiles put compaction at 24.0% versus 23.9% and the ordinary cell
builder at 5.1% versus 5.2%. Both allocated 11.49 MB and 9,705 objects
per Build in those profiles. No independent directory was constructed.

Repeating the mixed, rare and global allocation profiles before and after
sharing temporary arrays dropped cumulative tryLevels allocation from
6.61 to 3.29 MB (9.37% to 4.85% of focused allocation). Assignment went
from 1.30 to 0.50 MB, level construction from 4.91 to 2.41 MB. The
unprofiled mixed Build dropped from 12.64 to 11.85 MB against 11.25 MB
previously. A successful alternative still has to evaluate the old plan
and materialize temporary groups. Balanced saved both Build time and
bytes, while center spent 18.72 versus 13.33 MB transiently to intern
and index a much larger shape set. Center reduced live storage by 12%,
Build time by 17% and search time by 57%. This is the largest transient
cost in the measured adaptive House profiles. For moderate mixes weigh
the extra Build work against the smaller live directory and modest or
indistinguishable latency difference. A narrower grid is not a guarantee
of faster end-to-end search.

### Checkpoints

The production patch SHA-256 from
`git diff 1b537635 HEAD -- '*.go' ':!*test.go'` for this change is
`3e74aa1bcacb067ee449aab58857d378c8286b4a7bec59736f9c102257c2c197`.
Temporary experiment identifiers are SHA-256 of concatenated
geo_levels.go, geo_postings.go, geo.go, geo_point_batch.go and builder.go
in that order, before forced overrides.

| Trial | Digest |
| :--- | :--- |
| Wider budget | `76116347c1c8b58ca69650726cd4f1093eee86e2e8a92e0b3c073b98f93b3477` |
| Reduced budget and crossed tuning | `356d84310b03fb9a06aaaf151976c238fbab1de216ee18dd35ef5913452e54df` |
| Standalone caps before spacing | `138f1ddba6b35fc542759ab3f0e622afec005c204d7665e50a8371b03a1e240b` |
| Scale screen | `fd3d06aa348144628ff3d11e2628777cdcf510ae2ed9f40c09592380008f224b` |
| Initial public sweep, CPU profiles and distance trials | `6e815bab21fc6eb0fde53fd09ab80ebba9246eafb2e45906000b3f1237a7645d` |

## Equal-output regression controls

The original 30 m House fixture preserves UUID eligibility. The first
sweep below uses the previous revision and the candidate before temporary
Build storage reuse. Entries show mean µs in order mixed, tiny, medium,
broad, zero, storezero, slotzero, intersectzero for 10,000 Fresh batches
per cohort. The five caps constrain buyers per home. They do not request
that every home reach the cap. Build uses 12 iterations and reports
ms / allocated MB / objects / retained kB / one-pass peak MB.

| Cap | Pass | Fresh means | Build |
| :--- | ---: | ---: | ---: |
| UUID | base | 11.80 / 8.77 / 12.47 / 13.91 / 1.39 / 1.48 / 1.33 / 2.86 | 115.69/2.74/25457/1856.6/6.36 |
| UUID | trial | 11.72 / 8.51 / 12.30 / 14.39 / 1.41 / 1.46 / 1.28 / 2.82 | 109.72/2.74/25457/1856.7/6.36 |
| 10 | base | 12.03 / 9.24 / 13.93 / 15.60 / 1.14 / 1.36 / 1.18 / 2.56 | 42.83/12.39/10377/1054.5/12.68 |
| 10 | trial | 12.98 / 9.02 / 13.78 / 15.37 / 1.14 / 1.37 / 1.30 / 2.90 | 43.85/12.43/10379/1056.1/12.61 |
| 30 | base | 12.67 / 8.53 / 12.86 / 14.19 / 1.04 / 1.28 / 1.16 / 2.76 | 40.92/11.51/9771/916.1/11.77 |
| 30 | trial | 13.26 / 9.31 / 13.80 / 15.62 / 1.10 / 1.41 / 1.32 / 3.04 | 41.52/11.51/9771/916.1/11.77 |
| 50 | base | 11.99 / 8.53 / 13.08 / 15.16 / 1.09 / 1.35 / 1.27 / 2.56 | 39.78/11.50/9712/907.4/11.76 |
| 50 | trial | 14.36 / 11.25 / 19.18 / 16.96 / 1.73 / 2.03 / 1.93 / 3.60 | 39.91/11.50/9712/907.4/11.76 |
| 100 | base | 12.60 / 8.64 / 13.42 / 14.69 / 1.15 / 1.43 / 1.22 / 2.74 | 39.95/11.50/9693/907.1/11.76 |
| 100 | trial | 13.44 / 10.09 / 15.03 / 16.97 / 1.19 / 2.26 / 2.17 / 4.73 | 39.96/11.50/9693/907.2/11.76 |
| 200 | base | 13.42 / 8.54 / 13.20 / 14.36 / 1.04 / 1.35 / 1.39 / 2.53 | 40.44/11.50/9692/907.2/11.76 |
| 200 | trial | 16.12 / 12.90 / 15.69 / 16.54 / 1.64 / 1.88 / 2.02 / 4.00 | 39.89/11.50/9692/907.2/11.76 |

The first sequential sweep showed a 14.5% median shift across the 40
House cases, even on empty paths. Independently profiled cap-50 mixed
runs at 100,000 requests gave 12.58 and 12.48 µs. Interleaved order was
baseline, release, release, baseline. The table gives medians of both
passes per binary for selected controls, with µs mean/p50/p95/p99/p99.9.

| Case | Baseline | Release |
| :--- | ---: | ---: |
| UUID/mixed | 12.55/12.02/19.00/27.29/58.00 | 12.00/11.79/16.13/21.52/48.12 |
| UUID/tiny | 9.40/8.79/11.77/18.17/61.96 | 8.79/8.48/10.65/12.02/28.17 |
| UUID/broad | 15.82/14.31/25.04/31.58/82.69 | 14.00/13.60/17.17/19.00/41.52 |
| 10/mixed | 14.79/13.46/26.46/39.23/123.33 | 12.60/12.62/17.46/20.17/26.73 |
| 10/tiny | 10.60/9.00/17.10/28.56/108.19 | 9.01/8.62/11.33/12.77/26.67 |
| 10/broad | 16.84/15.10/28.00/38.92/88.58 | 15.38/14.90/19.67/23.08/41.12 |
| 10/storezero | 2.15/2.15/2.29/4.56/30.29 | 1.33/1.23/1.31/1.44/4.90 |
| 10/slotzero | 1.72/1.15/1.98/4.23/31.77 | 1.23/1.10/1.21/1.33/5.94 |
| 50/mixed | 14.57/13.25/26.23/35.37/85.46 | 13.03/12.85/18.17/25.13/44.54 |
| 50/tiny | 10.51/9.00/17.40/22.90/64.38 | 9.63/8.88/14.77/19.46/45.31 |
| 50/broad | 17.78/15.35/29.38/39.12/127.15 | 15.45/14.73/19.62/30.23/72.12 |
| 50/storezero | 1.61/1.25/2.23/3.62/13.71 | 1.46/1.23/1.77/2.29/13.17 |
| 50/slotzero | 1.40/1.12/2.00/2.79/12.67 | 1.36/1.10/1.94/2.19/11.83 |
| 200/mixed | 12.97/12.69/18.44/27.10/45.46 | 12.89/12.83/17.96/21.23/33.44 |
| 200/tiny | 8.87/8.52/11.17/12.25/22.06 | 8.98/8.63/11.31/12.46/19.31 |
| 200/broad | 16.04/14.83/26.23/31.67/53.67 | 14.94/14.56/19.04/21.19/32.56 |
| 200/storezero | 1.60/1.23/2.19/2.35/9.42 | 1.34/1.23/1.31/1.42/3.90 |
| 200/slotzero | 1.22/1.10/1.17/1.29/4.96 | 1.24/1.12/1.27/1.38/5.71 |
| one/shuffle | 12.88/12.83/17.88/21.00/32.56 | 12.82/12.79/17.73/20.67/27.42 |
| 99-1/shuffle | 14.20/14.04/21.12/23.79/34.58 | 14.22/14.04/21.19/23.69/30.75 |
| 95-5/shuffle | 16.76/14.92/31.69/38.48/93.69 | 13.79/13.62/20.54/23.25/37.12 |
| 90-10/shuffle | 14.13/13.90/20.77/24.00/55.00 | 13.95/13.73/20.50/23.50/50.08 |
| 75-25/shuffle | 15.11/13.92/28.35/34.46/56.42 | 13.64/13.37/19.50/21.71/33.38 |
| 50-50/shuffle | 15.64/13.85/29.50/34.35/46.98 | 13.02/12.54/18.62/20.88/31.73 |
| 80-15-5/shuffle | 14.20/13.85/20.33/26.56/47.21 | 13.87/13.67/19.90/22.00/29.79 |
| u4/shuffle | 13.47/12.77/18.90/22.96/42.17 | 13.36/12.75/18.77/21.65/33.08 |
| u8/shuffle | 17.40/14.88/30.62/38.08/80.56 | 14.29/13.85/19.02/21.60/35.08 |
| u10/shuffle | 16.63/15.23/23.83/43.85/99.75 | 14.65/14.12/19.38/21.94/35.19 |
| u16/shuffle | 17.87/16.92/23.27/38.17/58.35 | 16.94/16.38/21.94/25.40/36.62 |
| u32/shuffle | 25.87/22.02/42.35/53.31/101.94 | 21.68/20.96/27.27/34.35/56.35 |
| u50/shuffle | 28.72/26.12/46.10/55.75/89.27 | 26.69/25.90/32.52/41.21/67.65 |
| u64/shuffle | 30.21/29.58/35.31/40.50/59.69 | 29.52/28.83/34.60/40.58/61.73 |
| u100/shuffle | 39.14/38.50/44.38/53.08/92.23 | 41.17/40.08/47.31/69.60/122.23 |

Private overrides for the original uniform fixture used the geo and
levels fields of levelOptions in the default builder in isolated test
binaries. Each override ran all 40 Fresh cases, the 45 radius point
mixtures and the HouseCost series. These one-pass comparisons are
diagnostics. The preceding interleaved results take precedence.

| Mode | Cap 50 mixed µs | 4/16/100 shuffled µs | Cap 50 Build |
| :--- | ---: | ---: | ---: |
| old | 11.99 | 13.13/16.24/39.33 | 39.78/11.50/9712/907.4/11.76 |
| bvh | 12.99 | 13.16/17.89/51.01 | 46.06/11.17/3735/758.3/11.43 |
| single | 12.84 | 12.54/15.42/40.00 | 42.20/11.99/11353/1082.0/12.25 |
| multi | 13.11 | 14.23/16.24/35.66 | 42.29/11.57/3744/922.3/11.83 |
| single-direct | 13.15 | 13.25/16.45/33.84 | 40.44/11.57/3744/922.3/11.83 |
| multi-direct | 13.02 | 12.51/15.05/36.23 | 39.69/11.57/3744/922.3/11.83 |
| final | 14.36 | 15.89/17.08/38.46 | 39.91/11.50/9712/907.4/11.76 |

Across the interleaved cap 10/50/200 repeats the median of the 24
candidate/base mean ratios was 0.910. For the 15 shuffled point counts
it was 0.948. Cap-50 public Build was 42.25 vs 41.28 ms with 907.36 vs
907.39 kB live. All 40 Fresh radius cases and all 45 point mixtures per
radius plan measured zero warm bytes and allocations per request. Both
directions of timing movement occurred on the unchanged single directory
and even on UUID. There is no evidence for a uniform speedup.

At 300 ms × 3, 1k/10k/100k/1M GeoSearch medians were
0.21/0.61/4.07/71.26 µs before and 0.21/0.59/3.96/61.88 µs in the
first sweep. Interleaved 300 ms repeats gave 0.20/0.59/3.89/64.03 and
0.20/0.61/3.96/66.01 µs, with unchanged allocation counts. At 1,000
iterations × 3 the median candidate/base ratios across 120 AdaptiveBatch,
5 Eq, 2 EqualityReuse, 8 CompareByReuse and 12 BetweenReuse cases were
0.943, 0.975, 0.905, 0.993 and 0.907. Allocation counts matched in
every case. Those non-spatial controls use the initial public sweep
binary and serve as indicators of machine variability.

On 100 shuffled points the first two pairs varied enough to warrant
three more 10,000-request runs per binary in reverse/forward/reverse
pairs. Medians were 41.88 and 42.04 µs. Separate 30,000-request profiles
gave 39.74 and 39.27 µs. Both spent time in partitionRows and neither
entered the independent-level lookup. No slowdown reproduced consistently.
