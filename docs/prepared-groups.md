# Build-time candidate groups

## Ownership and dispatch

After normal search preparation, an eligible root All can retain one immutable
plan. The builder requires complete direct matchers, native masks, no memory
limit or exclusions, and a wildcard-free exact equality source. Pick the
source with the most distinct keys, breaking ties in child order. The request
still chooses its own anchor. Match the child index and actual posting pointer
before using its projection. The original bitmap remains necessary for scalar
search, arbitrary intersections, unprepared keys and oversized groups.
Observed requests keep their instrumented execution.

Each projection follows ascending internal ID order. Operand order is the
existing equality-first storage order. [Adaptive evaluation](all-batch-order.md)
permutes operand and column references together in request scratch. Slices point into index-owned slabs. Requests
own masks, row keys and destinations. No cached query results cross requests.
Circle indices point into the final physical order. A repeated ID still
walks its entire one-based chain. Every stored circle contributes to the
outward-rounded box, including caps larger than a hemisphere. Pruning never
removes wildcard matches. A surviving point still requires the exact chord
test. Between keeps two independent wildcard masks and uses the existing
packed boundary dictionary. Missing and invalid points keep their original
semantics.

| Bit | Experiment | Extra payload before rounding |
| --- | --- | --- |
| A | Compile residual operands | One interface per operand |
| B | Decode posting once at Build | 4 B/slot |
| C | Project each nonempty wildcard posting | 8 B/word per mask |
| D | Project Between boundary pairs | 2 B/slot per interval |
| E | Project compact circle list heads | 4 B/slot per tree with at most 2³²−1 circles |
| F | Bound the full posting | 48 B/group per tree |
| G | Bound consecutive 64-slot blocks | 48 B/word per tree |
| H | Select projections under the memory budget | Subset of A–G |

A slot counts once per selected key, even when keys share IDs. The budget
counts the posting map, group descriptors and column windows in addition
to payload. The column layout also reserves windows for unprojected operands.
For example, B without columns costs less than B plus an empty column per
child. The index pointer fits the existing 256-byte allocation class on arm64.

## Selection

[Direct and cell budgets](geo-cover.md) replace spare tree capacity. The original measurements below describe the previous policy.

H considers only groups of 65–2,048 IDs. The existing specialized one-word
route stays in use up to 64. Larger groups retain Local. Internal ablations
also allow 33–64, where projected columns use a single word of the general
kernel and B alone can feed existing Typed execution. Forced controls can
therefore change the kernel at that boundary. The public builder exposes no
strategy switch.

Use unused capacity of the first residual Geo tree's node and circle arrays,
less 8 KiB per replacement for rounding. This leaves pure equality and
Between-only schemas unchanged. Budget 512 bytes plus 112 per group, column
descriptors and payload, with an additional 12.5% reserve. The estimate is
a selection heuristic, not a public memory limit. Copy eligible arrays to
exact lengths only when a plan is selected. This trades transient Build
space for a bounded live projection without changing BVH order.

1. Prefer C. Inspect the first eligible posting for spatial locality.
   Span is the longest side of a 3D box. At 128+ IDs choose G if mean
   block span is below half the posting span. Otherwise consider F if the
   posting span is below half the tree span. Sampling affects cost only.
2. Try G, B, F, D and E in order while they fit. Include A with every
   selected projection. F alone adds a check on every hit, so require a
   complementary projection. F and G are mutually exclusive in H.
3. When no full projection fits, take the longest eligible prefix of B
   fitting the same budget if it covers at least half the eligible slots.
   Other postings keep lazy decoding. This avoids paying compaction for a
   small fraction of keys. The cutoff is a conservative policy, not a
   measured optimum for every key distribution.

## Measurements

Apple M1 Max, macOS arm64, Go 1.27.3, GOMAXPROCS=1, GOGC=100.
Baseline d27ef12d. fe49b77f changed tests and documentation only.
Production source identities are SHA-256 of
`git diff fe49b77f -- '*.go' ':!*test.go'`.
The initial unconstrained prototype was
`3ccedae9a04554425e34ac2427c46a153f9bff748578eea40c388555e377b402`.
The first budgeted candidate was
`a73833b48c76ddd1cdeab451b54cf4249b10bf5a7ed55e8ccce0999641d5fa37`.
The measured prefix candidate was
`6f569540dd311a2d7b1d92bf23b26ed8d92f544a85f5f4fd004bbf3d21be2fcb`.
After wrapping the feature list for lint the production diff is
`efb5727b7c291f59b69b74182e728217dba8801f3bc3c3ea62656f58199df62e`.
All timings are local workload measurements. Key frequencies are synthetic.

Run each BenchmarkPreparedMatrix, BenchmarkPreparedCost and
BenchmarkPreparedScale separately with
`go test -run '^$' -bench '^BenchmarkPreparedMatrix$' -benchtime=1x -v .`,
substituting the benchmark name. Matrix uses the
[existing dimensions](performance/batch-measurements.md#multiword-measurements), 28,740 cells
per seed, first seed 11, then RULEIX_WIDE_HOLDOUT=1 for 7919.
All means all seven bits. A minus sign removes one bit from All.
Unsupported features contribute no data. Base disables the terminal pass
inside the candidate binary. For the matrix, swap immutable plans between
measurements on a private index. Compare all ordered outputs and the return
flag, then rotate execution order over three rounds. Identical nil plans
and W=1 use the same control sample. Per-cell medians are a screen, not
individual significance tests.

Median ns/request ratios to disabled preparation, K=65–2,048 and W≥5.
Train and holdout cover 12,480 cells each across four residual shapes.
Shape columns show holdout. Eq-only controls never prepare. Here B in
a shape means Between, E means Include and G means WithinRadiusBy.


| Mode | Train | Holdout | Between | Geo | Eq+Geo | Between+Geo |
| --- | --- | --- | --- | --- | --- | --- |
| Base | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 |
| A | 0.993 | 0.994 | 0.993 | 0.995 | 0.995 | 0.991 |
| B | 0.888 | 0.886 | 0.720 | 0.910 | 0.935 | 0.854 |
| C | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 |
| D | 1.000 | 1.000 | 0.988 | 1.000 | 1.000 | 1.000 |
| E | 0.993 | 0.993 | 1.000 | 0.948 | 0.985 | 0.982 |
| F | 1.003 | 1.003 | 1.000 | 1.006 | 1.008 | 1.012 |
| G | 1.000 | 1.000 | 1.000 | 1.004 | 1.006 | 1.009 |
| AB | 0.881 | 0.878 | 0.713 | 0.908 | 0.931 | 0.842 |
| ABCD | 0.877 | 0.875 | 0.695 | 0.904 | 0.929 | 0.841 |
| ABE | 0.844 | 0.841 | 0.712 | 0.857 | 0.913 | 0.803 |
| ABEF | 0.837 | 0.833 | 0.707 | 0.823 | 0.914 | 0.807 |
| ABEG | 0.838 | 0.834 | 0.706 | 0.825 | 0.915 | 0.806 |
| ABEFG | 0.839 | 0.835 | 0.707 | 0.824 | 0.918 | 0.812 |
| All | 0.836 | 0.831 | 0.694 | 0.820 | 0.916 | 0.806 |
| -A | 0.840 | 0.836 | 0.702 | 0.824 | 0.919 | 0.812 |
| -B | 0.975 | 0.974 | 0.983 | 0.929 | 0.987 | 0.973 |
| -C | 0.835 | 0.831 | 0.693 | 0.819 | 0.917 | 0.804 |
| -D | 0.839 | 0.834 | 0.710 | 0.819 | 0.916 | 0.811 |
| -E | 0.887 | 0.884 | 0.694 | 0.897 | 0.944 | 0.860 |
| -F | 0.833 | 0.830 | 0.690 | 0.823 | 0.914 | 0.802 |
| -G | 0.834 | 0.829 | 0.690 | 0.825 | 0.913 | 0.800 |
| H | 0.951 | 0.950 | 1.000 | 0.916 | 0.938 | 0.861 |

## Build and request costs

BenchmarkPreparedCost uses 16,384 IDs, 64 interleaved keys, 256 candidates
per key and W=100. Each of three processes builds each mode from scratch.
Each measures 256 calls over 32 warmed requests with reused destinations.
Reported medians combine the three per-process statistics. Mixed includes
equality, Between and Geo, independent wildcard positions and a repeated
ID every 31 rows. Cluster uses narrow latitude bands, scatter random
latitudes at similar longitude, blocks consecutive bands 3 degrees apart,
and radii range from zero to 10,000 km.

Build is ms. MB is decimal allocated bytes per build and also the
incremental Go heap peak with GC suspended. Objects count Build allocations.
Live is incremental MB after forced GC. B/ID is live bytes per unique ID.
Search p50 and p99 are µs per whole request. BE is the ceiling of added
Build ns divided by saved median Search ns, zero if Build was also faster,
and a dash without median savings. Small differences are noise-sensitive.
All warmed cost and scale controls reported 0 B/op and 0 allocs/op after
integer division. These peaks exclude process RSS, input preparation and
runtime memory outside the Go heap.

### Mixed wildcard workload

| Mode | Build | MB | Objects | Live | B/ID | p50 | p99 | BE |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Base | 13.49 | 7.262 | 3196 | 1.642 | 100.19 | 1497.08 | 1589.88 | – |
| A | 13.20 | 7.263 | 3198 | 1.642 | 100.20 | 1490.88 | 1582.62 | 0 |
| B | 13.48 | 7.342 | 3204 | 1.713 | 104.54 | 1486.62 | 1573.88 | 0 |
| C | 15.61 | 7.312 | 3208 | 1.683 | 102.70 | 288.54 | 312.83 | 2 |
| D | 13.39 | 7.336 | 3205 | 1.707 | 104.20 | 1554.54 | 1701.29 | – |
| E | 13.35 | 7.369 | 3205 | 1.740 | 106.20 | 1586.92 | 1663.88 | – |
| F | 13.39 | 7.307 | 3205 | 1.678 | 102.39 | 1491.58 | 1606.88 | 0 |
| G | 13.55 | 7.316 | 3205 | 1.687 | 102.95 | 1498.67 | 1617.46 | – |
| AB | 13.59 | 7.342 | 3205 | 1.713 | 104.54 | 1485.12 | 1631.04 | 8 |
| ABCD | 16.18 | 7.410 | 3211 | 1.781 | 108.70 | 274.21 | 310.12 | 3 |
| ABE | 13.37 | 7.435 | 3207 | 1.806 | 110.20 | 1578.21 | 1801.25 | – |
| ABEF | 13.62 | 7.438 | 3208 | 1.809 | 110.39 | 1569.54 | 1655.54 | – |
| ABEG | 13.57 | 7.447 | 3208 | 1.818 | 110.95 | 1568.12 | 1750.96 | – |
| ABEFG | 13.55 | 7.450 | 3209 | 1.821 | 111.14 | 1564.25 | 1714.96 | – |
| All | 16.20 | 7.491 | 3214 | 1.862 | 113.64 | 266.12 | 344.88 | 3 |
| -A | 16.44 | 7.491 | 3213 | 1.862 | 113.64 | 265.21 | 336.00 | 3 |
| -B | 16.25 | 7.425 | 3213 | 1.796 | 109.64 | 272.08 | 307.00 | 3 |
| -C | 13.61 | 7.483 | 3210 | 1.854 | 113.14 | 1629.08 | 1766.29 | – |
| -D | 16.30 | 7.458 | 3213 | 1.829 | 111.64 | 271.83 | 323.29 | 3 |
| -E | 16.21 | 7.425 | 3213 | 1.796 | 109.64 | 268.08 | 311.92 | 3 |
| -F | 16.26 | 7.488 | 3213 | 1.859 | 113.45 | 265.54 | 310.75 | 3 |
| -G | 16.11 | 7.479 | 3213 | 1.850 | 112.89 | 265.83 | 288.33 | 3 |
| H | 16.22 | 8.414 | 3215 | 1.596 | 97.39 | 275.75 | 296.96 | 3 |

### Other layouts

| Shape | Layout | Mode | Build | MB | Objects | Live | B/ID | p50 | p99 | BE |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| B | cluster | Base | 4.31 | 2.188 | 2845 | 0.242 | 14.77 | 57.71 | 62.92 | – |
| B | cluster | All | 4.32 | 2.310 | 2856 | 0.355 | 21.69 | 46.67 | 53.54 | 1 |
| B | cluster | H | 4.25 | 2.188 | 2845 | 0.242 | 14.77 | 57.83 | 65.33 | – |
| G | cluster | Base | 11.22 | 6.702 | 1896 | 1.500 | 91.56 | 247.38 | 301.21 | – |
| G | cluster | All | 11.37 | 6.872 | 1909 | 1.662 | 101.42 | 186.46 | 223.88 | 3 |
| G | cluster | H | 11.28 | 7.864 | 1909 | 1.465 | 89.41 | 239.88 | 273.75 | 8 |
| EG | cluster | Base | 11.55 | 6.806 | 2010 | 1.526 | 93.11 | 260.08 | 330.00 | – |
| EG | cluster | All | 11.74 | 6.984 | 2023 | 1.696 | 103.52 | 236.75 | 255.42 | 8 |
| EG | cluster | H | 11.84 | 7.968 | 2023 | 1.490 | 90.96 | 252.92 | 290.83 | 41 |
| BG | cluster | Base | 13.39 | 7.086 | 2887 | 1.561 | 95.29 | 126.42 | 153.62 | – |
| BG | cluster | All | 13.89 | 7.298 | 2901 | 1.765 | 107.70 | 103.71 | 128.08 | 22 |
| BG | cluster | H | 13.73 | 8.249 | 2900 | 1.526 | 93.14 | 121.75 | 146.96 | 72 |
| G | scatter | Base | 9.86 | 6.702 | 1896 | 1.500 | 91.56 | 162.00 | 182.25 | – |
| G | scatter | All | 9.06 | 6.872 | 1909 | 1.662 | 101.42 | 140.08 | 162.96 | 0 |
| G | scatter | H | 8.63 | 7.864 | 1909 | 1.465 | 89.41 | 156.25 | 172.38 | 0 |
| G | blocks | Base | 10.88 | 6.702 | 1896 | 1.500 | 91.56 | 186.29 | 198.75 | – |
| G | blocks | All | 11.12 | 6.872 | 1909 | 1.662 | 101.42 | 60.08 | 68.21 | 2 |
| G | blocks | H | 11.11 | 7.821 | 1910 | 1.421 | 86.73 | 70.00 | 80.00 | 2 |
| G | radii | Base | 11.45 | 6.702 | 1896 | 1.500 | 91.56 | 187.08 | 207.33 | – |
| G | radii | All | 11.59 | 6.872 | 1909 | 1.662 | 101.42 | 128.88 | 147.38 | 3 |
| G | radii | H | 14.49 | 7.864 | 1909 | 1.465 | 89.41 | 179.38 | 400.21 | 395 |

### Individual and combined Search medians by layout (µs)

| Mode | Between | Geo | Eq+Geo | Between+Geo | Scatter | Blocks | Radii |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Base | 57.71 | 247.38 | 260.08 | 126.42 | 162.00 | 186.29 | 187.08 |
| A | 57.38 | 247.96 | 258.00 | 130.04 | 167.88 | 185.79 | 187.17 |
| B | 49.00 | 236.33 | 251.88 | 118.29 | 154.58 | 178.50 | 180.62 |
| C | 57.08 | 244.42 | 261.54 | 125.62 | 163.58 | 186.46 | 187.88 |
| D | 54.54 | 243.67 | 263.04 | 123.79 | 163.71 | 186.00 | 187.71 |
| E | 57.25 | 221.50 | 253.58 | 120.50 | 150.46 | 167.54 | 170.75 |
| F | 57.00 | 219.08 | 250.75 | 122.04 | 163.71 | 152.88 | 154.62 |
| G | 56.92 | 216.92 | 255.33 | 121.33 | 165.12 | 70.33 | 150.83 |
| AB | 48.54 | 233.29 | 260.42 | 120.58 | 159.62 | 178.38 | 179.04 |
| ABCD | 44.96 | 234.83 | 259.29 | 116.46 | 157.50 | 178.62 | 179.83 |
| ABE | 49.08 | 215.58 | 245.42 | 114.42 | 144.21 | 159.08 | 160.58 |
| ABEF | 48.92 | 188.71 | 233.79 | 106.33 | 140.46 | 128.62 | 129.96 |
| ABEG | 49.88 | 189.42 | 237.67 | 106.17 | 136.50 | 59.92 | 127.71 |
| ABEFG | 49.96 | 189.00 | 237.33 | 107.71 | 139.08 | 60.21 | 128.42 |
| All | 46.67 | 186.46 | 236.75 | 103.71 | 140.08 | 60.08 | 128.88 |
| -A | 46.58 | 188.25 | 235.08 | 103.58 | 139.75 | 60.12 | 129.79 |
| -B | 54.29 | 195.54 | 242.83 | 110.25 | 149.83 | 67.96 | 137.29 |
| -C | 46.42 | 189.42 | 234.42 | 103.83 | 141.17 | 60.21 | 128.58 |
| -D | 49.96 | 189.75 | 235.42 | 107.29 | 141.83 | 60.17 | 129.79 |
| -E | 46.25 | 213.83 | 241.38 | 110.58 | 157.62 | 62.79 | 145.96 |
| -F | 46.42 | 192.38 | 236.33 | 102.42 | 137.29 | 59.67 | 128.92 |
| -G | 46.46 | 189.79 | 238.46 | 102.54 | 140.83 | 128.88 | 130.54 |
| H | 57.83 | 239.88 | 252.92 | 121.75 | 156.25 | 70.00 | 179.38 |

### Scale

BenchmarkPreparedScale streams the clustered Geo fixture. The common
Build prefix runs once per size. Each terminal pass starts with the
previous plan released and a fresh GC. H runs last because it compacts
arrays. Build, allocations, live and peak below sum the common prefix
and the measured terminal delta. Peaks model no intervening GC. These
are single measurements with shared prefix, not independent cold trials.
There are floor(N/256) gates, so some groups have 257 IDs.

#### 100,000 IDs

| Mode | Build | MB | Objects | Live | B/ID | p50 | p99 | BE |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Base | 77.94 | 42.715 | 13585 | 8.910 | 89.10 | 273.25 | 313.00 | – |
| A | 77.95 | 42.715 | 13587 | 8.910 | 89.10 | 276.33 | 912.21 | – |
| B | 78.22 | 43.153 | 13593 | 9.340 | 93.40 | 260.75 | 298.54 | 23 |
| C | 77.94 | 42.715 | 13585 | 8.910 | 89.10 | 264.29 | 301.21 | 1 |
| D | 77.94 | 42.715 | 13585 | 8.910 | 89.10 | 266.83 | 303.54 | 1 |
| E | 78.71 | 43.211 | 13594 | 9.397 | 93.97 | 248.12 | 282.12 | 31 |
| F | 82.60 | 42.828 | 13594 | 9.015 | 90.15 | 236.00 | 295.12 | 126 |
| G | 79.41 | 42.900 | 13594 | 9.086 | 90.86 | 234.96 | 301.12 | 39 |
| AB | 78.23 | 43.153 | 13594 | 9.340 | 93.40 | 259.54 | 311.00 | 22 |
| ABCD | 78.22 | 43.153 | 13594 | 9.340 | 93.40 | 258.29 | 309.17 | 19 |
| ABE | 78.63 | 43.612 | 13596 | 9.799 | 97.99 | 237.79 | 293.29 | 20 |
| ABEF | 79.64 | 43.631 | 13597 | 9.818 | 98.18 | 201.04 | 254.92 | 24 |
| ABEG | 79.50 | 43.702 | 13597 | 9.889 | 98.89 | 205.12 | 262.79 | 23 |
| ABEFG | 80.26 | 43.721 | 13598 | 9.908 | 99.08 | 206.33 | 263.12 | 35 |
| All | 79.83 | 43.721 | 13598 | 9.908 | 99.08 | 209.12 | 243.21 | 30 |
| -A | 80.05 | 43.721 | 13597 | 9.908 | 99.08 | 201.04 | 256.17 | 30 |
| -B | 79.78 | 43.320 | 13597 | 9.507 | 95.07 | 211.38 | 259.29 | 30 |
| -C | 79.67 | 43.721 | 13598 | 9.908 | 99.08 | 200.58 | 239.33 | 24 |
| -D | 79.92 | 43.721 | 13598 | 9.908 | 99.08 | 203.17 | 240.33 | 29 |
| -E | 79.96 | 43.320 | 13597 | 9.507 | 95.07 | 223.12 | 263.79 | 41 |
| -F | 79.40 | 43.702 | 13597 | 9.889 | 98.89 | 200.50 | 231.92 | 21 |
| -G | 79.55 | 43.631 | 13597 | 9.818 | 98.18 | 199.75 | 233.71 | 22 |
| H | 79.93 | 49.457 | 13600 | 8.818 | 88.18 | 221.12 | 256.79 | 39 |

#### 1,000,000 IDs

| Mode | Build | MB | Objects | Live | B/ID | p50 | p99 | BE |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Base | 1195.65 | 500.868 | 391369 | 95.711 | 95.71 | 353.54 | 409.79 | – |
| A | 1195.67 | 500.868 | 391371 | 95.711 | 95.71 | 324.62 | 376.58 | 1 |
| B | 1198.54 | 505.219 | 391391 | 100.053 | 100.05 | 307.96 | 419.54 | 64 |
| C | 1195.67 | 500.868 | 391369 | 95.711 | 95.71 | 310.54 | 577.25 | 1 |
| D | 1195.67 | 500.868 | 391369 | 95.711 | 95.71 | 318.00 | 376.79 | 1 |
| E | 1202.26 | 505.727 | 391392 | 100.561 | 100.56 | 287.33 | 341.75 | 100 |
| F | 1233.59 | 501.909 | 391392 | 96.744 | 96.74 | 276.12 | 333.92 | 491 |
| G | 1234.57 | 502.474 | 391392 | 97.309 | 97.31 | 287.46 | 344.62 | 589 |
| AB | 1198.51 | 505.219 | 391392 | 100.053 | 100.05 | 296.58 | 377.21 | 51 |
| ABCD | 1198.55 | 505.219 | 391392 | 100.053 | 100.05 | 293.21 | 345.04 | 49 |
| ABE | 1202.51 | 509.732 | 391394 | 104.567 | 104.57 | 315.83 | 514.88 | 182 |
| ABEF | 1231.25 | 509.921 | 391395 | 104.756 | 104.76 | 261.46 | 365.29 | 387 |
| ABEG | 1232.76 | 510.486 | 391395 | 105.321 | 105.32 | 237.54 | 304.42 | 320 |
| ABEFG | 1244.46 | 510.675 | 391396 | 105.509 | 105.51 | 229.46 | 283.50 | 394 |
| All | 1244.03 | 510.675 | 391396 | 105.509 | 105.51 | 239.96 | 307.92 | 426 |
| -A | 1247.57 | 510.674 | 391395 | 105.509 | 105.51 | 222.38 | 256.62 | 396 |
| -B | 1239.64 | 506.669 | 391395 | 101.503 | 101.50 | 237.17 | 288.92 | 379 |
| -C | 1241.01 | 510.675 | 391396 | 105.509 | 105.51 | 228.08 | 275.42 | 362 |
| -D | 1242.20 | 510.675 | 391396 | 105.509 | 105.51 | 227.58 | 261.62 | 370 |
| -E | 1244.05 | 506.669 | 391395 | 101.503 | 101.50 | 254.12 | 319.25 | 487 |
| -F | 1238.57 | 510.486 | 391395 | 105.321 | 105.32 | 271.83 | 324.83 | 526 |
| -G | 1238.11 | 509.921 | 391395 | 104.756 | 104.76 | 238.29 | 277.33 | 369 |
| H | 1203.46 | 572.100 | 391396 | 94.352 | 94.35 | 293.08 | 348.46 | 130 |

#### 10,000,000 IDs

| Mode | Build | MB | Objects | Live | B/ID | p50 | p99 | BE |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Base | 18973.70 | 5835.387 | 13424606 | 1348.498 | 134.85 | 360.62 | 400.50 | – |
| A | 18973.83 | 5835.387 | 13424608 | 1348.498 | 134.85 | 376.79 | 420.12 | – |
| B | 19028.36 | 5878.455 | 13424740 | 1391.558 | 139.16 | 355.04 | 426.58 | 9790 |
| C | 18974.03 | 5835.387 | 13424606 | 1348.498 | 134.85 | 363.62 | 400.38 | – |
| D | 18973.82 | 5835.387 | 13424606 | 1348.498 | 134.85 | 354.42 | 401.88 | 19 |
| E | 19069.06 | 5883.460 | 13424741 | 1396.564 | 139.66 | 313.29 | 378.75 | 2015 |
| F | 19458.33 | 5845.335 | 13424741 | 1358.438 | 135.84 | 285.92 | 387.50 | 6488 |
| G | 19491.10 | 5850.971 | 13424741 | 1364.074 | 136.41 | 280.88 | 333.67 | 6488 |
| AB | 19026.72 | 5878.455 | 13424741 | 1391.558 | 139.16 | 368.17 | 411.62 | – |
| ABCD | 19025.58 | 5878.455 | 13424741 | 1391.558 | 139.16 | 324.75 | 389.12 | 1447 |
| ABE | 19062.14 | 5923.462 | 13424743 | 1436.565 | 143.66 | 304.83 | 357.38 | 1586 |
| ABEF | 19467.97 | 5925.338 | 13424744 | 1438.441 | 143.84 | 236.17 | 304.17 | 3972 |
| ABEG | 19490.08 | 5930.974 | 13424744 | 1444.077 | 144.41 | 245.25 | 285.62 | 4476 |
| ABEFG | 19637.38 | 5932.850 | 13424745 | 1445.953 | 144.60 | 284.25 | 319.58 | 8690 |
| All | 19646.58 | 5932.850 | 13424745 | 1445.953 | 144.60 | 282.71 | 706.83 | 8636 |
| -A | 19677.88 | 5932.850 | 13424744 | 1445.953 | 144.60 | 252.29 | 384.62 | 6501 |
| -B | 19636.64 | 5892.848 | 13424744 | 1405.952 | 140.60 | 258.58 | 333.96 | 6497 |
| -C | 19619.60 | 5932.850 | 13424745 | 1445.953 | 144.60 | 237.04 | 338.79 | 5227 |
| -D | 19630.30 | 5932.850 | 13424745 | 1445.953 | 144.60 | 231.79 | 259.71 | 5097 |
| -E | 19634.84 | 5892.848 | 13424744 | 1405.952 | 140.60 | 261.08 | 401.29 | 6642 |
| -F | 19462.00 | 5930.974 | 13424744 | 1444.077 | 144.41 | 233.50 | 310.00 | 3842 |
| -G | 19462.35 | 5925.338 | 13424744 | 1438.441 | 143.84 | 235.04 | 311.21 | 3892 |
| H | 19511.88 | 6556.337 | 13424748 | 1316.421 | 131.64 | 237.54 | 311.12 | 4373 |


## Selection evidence

The unconstrained prototype built A–F. With 16,384 mixed IDs this
increased live heap from 1,641,552 to 1,849,608 bytes. Its Search
median fell from 1,432 to 264 µs. C alone reached 281 µs. With no
wildcards C is a no-op. On spatially separated blocks the prototype
without G took 132 µs against 68 µs for G alone. A full plan everywhere
therefore spends bytes on data that may not be read. The first budgeted
version required space for all keys and prioritized F before B. It often
left 65–128 candidates unprepared. The prefix revision favors decoded
IDs over whole-group checks for full-hit queries. Sampling distinguishes
spatial blocks from scattered postings without a second full pass.

D originally evaluated each projected interval through the scalar
one-word loop. The revised dense-prefix loop uses the same unsigned
underflow test as the existing multiword dictionary kernel. Sparse masks
still visit only live positions. In focused 500ms runs D improved from
59.90 to 54.48 µs, versus 46.38 and 58.20 µs for the respective controls.
Use the paired matrix for selection given the process drift. D alone
cannot pay for its additional retained slab on Between-only indexes.
E preserves links for repeated IDs. It helps when many probes reach the
tree but saves no work on rejected equality or interval masks.

Reproduce CPU and heap profiles in separate processes with
`-bench '^BenchmarkPreparedFocus$/^Search$' -benchtime=500ms -benchmem`
and then Build, adding `-cpuprofile`, `-memprofile` and
`-memprofilerate=16384`. Set RULEIX_WIDE_SHAPE, RULEIX_LAYOUT and
RULEIX_PREPARED_MODE. Compare EBG/mixed Base and H, G/blocks Base,
All and H, G/scatter Base and G, and B/cluster Base and D.
Keep the last index reachable for the in-use heap profile. Profiled
Search may include one-time sampling overhead. The independent warm
allocation tests exclude the race detector's pool eviction.

For K=65–128, W≥5 the initial whole-partition policy measured a median
ratio of 1.000 on each of G, EG and BG. The revised policy measured
0.940, 0.944 and 0.910 on seed 11, then 0.935, 0.941 and 0.897 on
the holdout. Above that range the corresponding holdout ratios were
0.895, 0.936 and 0.821. These results support partial preparation in
these fixtures. They do not predict how often a hot key falls inside
the prefix on another data set.

The 10M clustered run saved 123.08 µs per request at an estimated 538.18 ms
of additional Build time. The estimated peak increased by 721 MB while
live heap fell by 32 MB. This is a material peak-space tradeoff when
rebuilding large indexes. The sample includes a single Build prefix and
does not estimate process RSS or concurrent rebuild traffic.

The radii workload's initial p99 increased from 207 to 400 µs. Its
three H samples were 512, 400 and 216 µs. Repeat in separate d27ef12d
and candidate binaries with the same preparedSchema("G", "radii"),
public New/Build, ABBA order and 16 warmed sampleQueries windows per
process. Across 32 windows per revision, median p50 went from 178.63
to 171.92 µs and median p99 from 194.54 to 189.52 µs. Both reported
zero B/op and allocs/op. The initial tail increase did not reproduce.

The independent radii profiles spent 58% and 69% cumulative CPU in
filterGeoWord, including geoTree.matches. On the mixed control, the
Roaring binary search routine accounted for 64% flat Search CPU and
dropped out of the H profile. Projecting wildcards moved this work to
groupStorage.fill (6% cumulative Build CPU). Allocated-space profiles
attributed 33.51 of the 36.16 MB sampled in preparation to replacing
BVH arrays over repeated builds. The live heap profile attributed
87.65 KiB to projectGroups, with exact-size BVH arrays replacing the
old storage. The table uses heap deltas rather than sampled profiles.

## Public controls

Separate binaries built at d27ef12d and the prefix candidate used
the same test source. For each matrix seed, retain the Direct oracle
and time only mode 4 of BenchmarkWideMatrix, baseline first for 11,
candidate first for 7919. Ordered results must match the oracle.
These independent process ratios include changes to the dispatcher
and cold code layout. Report median candidate/baseline for W≥5.

| Seed | K | Eq | Between | Geo | Eq+Geo | Between+Geo |
| --- | --- | --- | --- | --- | --- | --- |
| 11 | 1–64 | 0.995 | 0.993 | 1.007 | 1.003 | 1.000 |
| 11 | 65–2048 | 0.956 | 1.000 | 0.889 | 0.907 | 0.827 |
| 7919 | 1–64 | 1.019 | 1.009 | 1.018 | 1.020 | 1.005 |
| 7919 | 65–2048 | 1.025 | 1.008 | 0.935 | 0.960 | 0.899 |

See the [102,400-ID geographic controls](geo-radius.md#prepared-group-controls)
for the previous public Geo fixture and per-feature cost comparisons.

### Production dump

Use the pinned fe49b77f harness and the private 96,630-row dump,
1,447 IDs, RULEIX_PRODUCTION_DUMP, 10,000 fresh requests/process,
two processes per binary in ABBA order. Same
[public command](performance/batch-measurements.md#multiword-measurements) and 12x
Build/Retained probes. The production schema has no Geo operand and
cannot activate any adaptive projection. This is a negative control.

| Cohort | ns/request | p99 ns | B/op | allocs/op |
| --- | --- | --- | --- | --- |
| mixed | 13712 → 13665.5 | 23291.5 → 23166.5 | 1 → 1 | 0 → 0 |
| tiny | 9012.5 → 9096 | 11687.5 → 11937.5 | 0 → 0 | 0 → 0 |
| broad | 16988.5 → 16868 | 23479.5 → 23458 | 0 → 0 | 0 → 0 |
| zero | 1383 → 1377 | 1458.5 → 1458.5 | 0 → 0 | 0 → 0 |

Build took 113.95 → 113.47 ms and allocated 2,744,248 → 2,744,252
bytes with 25,447 allocations on both. Retained bytes per index were
1,858,752 → 1,857,824. The data do not establish a production speedup.
The 1 B/op mixed residual is a whole-run average from the fresh-request
harness. The controlled warm loops above report zero.
