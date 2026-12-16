# WithinRadiusBy

See [shared radius postings](geo-postings.md) for repeated circles and batch reuse.
See [Exact cell keys and late radius checks](geo-exact.md) for the comparison with Packed BVH and adaptive grids.

Each stored point defines a closed spherical cap. Latitude must be in
[-90, 90] and longitude in [-180, 180] degrees. Build rejects invalid centers
and missing, negative or nonfinite radii. Without a center the ID is a
wildcard and Build skips the radius getter. Search reads only the point.
Missing and invalid query points match only stored wildcards. Repeated IDs
match if any of their circles matches. The usual first-seen ID order and
exclusion semantics apply.

The model is a sphere of radius 6,371,008.8 meters. It ignores altitude
and ellipsoidal corrections. Zero radius means the same point, including
equivalent longitudes at a pole and ±180 degrees at the date line. A radius
of at least half the circumference covers the globe.

Build converts centers to unit vectors and angles to squared chord lengths.
For angles above π/2 it stores the negative squared chord of the complementary
cap. Search compares distance from the antipode in that case, preserving
precision near π. Negative zero represents the entire globe.

## Traversal and composition

Up to 12 circles use a linear scan. Build chooses between a packed BVH
and [dense or sparse grids](geo-grid.md) using the circle distribution,
projected coverage, available storage and other All operands. The grids
reuse the direct chains and root bound described here. The BVH splits along
the widest center axis at the median until each leaf fits that limit. The bounding boxes
enclose the circles, with outward rounding for floating-point error.
Caps larger than a hemisphere use a conservative full-sphere bound.
Nodes occupy a single preorder slice. A miss jumps to the first node beyond
the subtree. Overlapping or very large circles can require a full scan.
Storage is linear in circles and dense internal IDs.

All can test candidates directly after a selective operand.
One-based links into the same circle slice preserve all
centers for each ID without copying coordinates. Large candidate sets can
instead intersect the bitmap produced by tree traversal. Planning uses a
conservative upper bound, counting only wildcards for points outside the
root box. Published data is immutable and shared across concurrent queries.

## Local search measurements

Apple M1 Max, darwin/arm64, Go 1.27.3, base 9fb6796e plus the new production
files (SHA-256 of the Git diff for geo.go and geo_bvh.go
`9a33f61bacbf3de77c9c30d98de6777f2424854221b5e49af1523517330f1f1f`).
The base has no equivalent geographic operator. Run
`GOMAXPROCS=1 GOGC=100 go test -run '^$' -bench '^BenchmarkGeoSearch$' -benchmem -benchtime=300ms -count=3 .`.
Each sample repeats a single public Search query at the first stored center,
reusing the destination. PCG seeds 123 and 456 generate uniform coordinates
in [-5°, 5°) on each axis and radii in [0, 50 km). Build is outside timing.

| Circles | Median ns/op | Median B/op | Allocations/op |
| ---: | ---: | ---: | ---: |
| 1,000 | 261.1 | 32 | 2 |
| 10,000 | 862.6 | 144 | 5 |
| 100,000 | 7,156 | 1,568 | 15 |
| 1,000,000 | 157,205 | 14,876 | 124 |

These numbers describe one repeated point. They do not measure fresh-query
latency, retained memory or worst-case overlap.

## Candidate and batch execution

An unobserved All with up to eight directly matchable operands can use an
exact Include without stored wildcards as a source of candidate IDs. The
smallest such posting determines traversal order. A missing source proves
the result empty. Build stores the direct limit in existing All padding.
For equality and geographic checks the limit is 512 IDs. Other matchers
such as CompareBy lower it to 64 to bound potentially expensive ID lookups.
Larger sets, exclusions and sampled inspection retain the ordinary planner.
The direct path resolves postings and converts each query point once per
geographic operand. It writes accepted IDs directly to the caller's slice.

WithinRadiusBy can also participate in the Typed batch plan alongside
equality and eligible small Between operands. The existing dispatch selects
short batches (5–15 conditions) with a Build-proved bounded source, and
ordinary groups at 16 or more conditions. Each row visits only set bits in
its own mask, including slot 63. Empty masks skip point extraction.
A group with more than 64 IDs falls back to local search, which can still
use the direct path. Neither execution plan changes the public schema or
retains a point in the published index. CompareBy remains outside Typed.

### Comparison protocol

The [reusable benchmark](experiments/geo/cost_test.go) reproduces the local
fixture on 102,400 shuffled IDs. PCG seeds 11 and 42 generate centers and
points around a grid of zones, radii from 300 to 800 m and 10,000 varying
queries. Each gate retains K IDs, all of which pass the other predicates.
Zones hold 256 rows (260 for K=65 to keep each gate within one zone).
The incomplete final gate is excluded from query generation. W is the
number of conditions per public Search. Destination slices are preallocated.
Standalone GTE uses a fixed threshold. Compound GTE varies by zone.

On Apple M1 Max, darwin/arm64, Go 1.27.3, use the same test file with
each checkout and run sequentially from its module root:

```sh
GOMAXPROCS=1 GOGC=100 go test -run '^$' -bench '^BenchmarkCost$' \
  -benchtime=180ms -count=3 -benchmem ./docs/experiments/geo/cost_test.go
```

Baseline 9a541756. The direct stage adds all.go, index_search.go and
geo_candidates.go changes. The final stage also includes geo_masks.go
and local_candidate_mask.go. SHA-256 of the respective production diffs
from the baseline using Git's default patch format:

- Direct `d68e4d68f9cc6355d8c55fb5744c8e6f2c172475810fefcdc1b9f098a203688a`
- Final `59369c5e7c64923801f6f448eac9f11b2b9ca0146f74368fad4f0c737bb88a2a`

### Median search results

GateEqGeo combines two Include operands and WithinRadiusBy. Times below
are microseconds per complete call. The last column records baseline B/op
and allocations/op at W=100. Both optimized stages measured 0 B/op and
0 allocations/op at W=1 and W=100 in every row of this table.

| K | W=1 base | W=1 final | W=100 base | Direct | Final | Speedup | Base bytes / allocs |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 1.158 | 0.320 | 93.62 | 24.24 | 31.53 | 2.97× | 15013 / 320 |
| 8 | 1.924 | 0.771 | 176.03 | 69.05 | 82.43 | 2.14× | 19367 / 592 |
| 16 | 3.299 | 1.197 | 1490.65 | 142.08 | 117.89 | 12.64× | 186958 / 2667 |
| 32 | 5.168 | 1.547 | 1547.83 | 193.62 | 146.75 | 10.55× | 201122 / 2890 |
| 64 | 7.882 | 2.920 | 1623.57 | 284.31 | 264.18 | 6.15× | 175186 / 1904 |
| 65 | 8.126 | 3.552 | 1607.58 | 303.48 | 369.13 | 4.36× | 175384 / 1904 |
| 256 | 14.561 | 9.750 | 1589.40 | 879.06 | 988.29 | 1.61× | 215300 / 1904 |

At W=100, the final two-Include control without geography took 19.88,
44.20, 73.26, 113.11, 201.93, 202.65 and 248.92 µs for the seven K values
above. The added cost for K=32 was about 336 ns per condition. With
CompareBy GTE as a fourth operand, the K=32 batch went from 13.38 ms
to 0.82 ms via direct checks. Above 64, that mixed schema retained its
general execution path and allocations. Geography alone still uses the BVH.

Four alternating direct/final pairs at 250ms for GateEqGeo/W100 gave
32.66/35.10, 79.58/81.85, 136.34/117.28, 211.73/217.53 and 389.02/367.49
µs for K=1, 8, 16, 32 and 64 respectively. Grouping has a setup cost and
did not consistently beat the intermediate direct path for distinct
postings. The combined improvement over the original implementation
includes the elimination of bitmap materialization. At 65 and 256 the
final path still uses direct checks, so differences from the intermediate
stage there do not reflect a new mask kernel.

Production controls used the existing BenchmarkProductionBatch/Fresh
fixture with the original 96,630 rows, 100 conditions, four alternating
pairs, 5,000 requests per sample and the same environment. Median ns per
request for baseline and final were 14,423 and 13,849.5 (mixed), 9,362.5
and 9,077.5 (tiny), 17,710 and 17,320.5 (broad), 1,392 and 1,408 (zero).
All reported zero allocations/op with 0–3 B/op. These controls have no
geographic predicates. Short-run differences include host variability.

The sequential GateEqGTEGeo/K256/W100 result initially rose from 12.58
to 14.21 ms. Four interleaved pairs at 90ms did not reproduce that change.
Medians were 13.783 and 13.735 ms with 4,746,146 B/op each. At K=65 the
same control measured 13.046 and 13.015 ms, while K=32 went from 13.780
to 0.928 ms. The latter path reported zero B/op and allocations/op.
A standalone ByEQ/K1/W1 timing difference also disappeared in six
alternating 500ms pairs (314.25 to 302.0 ns, zero allocations on both).
Repeating Fresh broad and zero for four alternating pairs of 20,000
requests gave 17,818 to 17,604 ns (1 B/op each) and 1,460.5 to 1,423.5 ns
(0 B/op each). No reproducible slowdown was established on those controls.

## Adaptive geographic groups

Build marks eligible All roots in existing padding. The child rules must
support the existing Typed plan and include a geographic operand. All
equality operands must be exact and wildcard-free. Geographic wildcards
remain supported. CompareBy and groups with more than 64 IDs keep their
previous fallback. The public API and the limits on batch admission are
unchanged.

Once the anchor posting has been decoded, choose independently for each
group, including the last partial group. K is the posting cardinality and G
is the number of conditions sharing that posting in the current chunk.

| G | K | Method |
| --- | --- | --- |
| 1 | 1–64 | Direct checks on the decoded IDs |
| 2 | 1–4 | Direct checks on each row |
| 2 | 5–64 | Typed |
| 3 or more | 1–64 | Typed |

Direct checks reuse the anchor, process exact equalities first and stop on
an empty mask. While every slot is live, an exact equality can use the full
posting loop without probing an empty wildcard bitmap per ID. After any
rejection, process only active bits at their original positions. Geography
uses one point conversion per reached row. There is no separate population
count, selectivity sample or second evaluation of previous filters.
The choice requires no retained arrays or additional request buffers.

### Calibration and validation

Baseline `bf9c3e1f`. Candidate SHA-256 of
`git diff bf9c3e1f HEAD -- '*.go' ':!*test.go'` is
`faf9462f605e6cbba76d4dc1f61c4287e28d39f29478e3168e10fb2fff17544c`.
Apple M1 Max, darwin/arm64, Go 1.27.3, GOMAXPROCS=1, GOGC=100.
Run the [matrix](../geo_dispatch_benchmark_test.go) sequentially:

```sh
for holdout in 0 1; do
  RULEIX_GEO_HOLDOUT=$holdout GOMAXPROCS=1 GOGC=100 go test . \
    -run '^$' -bench '^BenchmarkGeoDispatchMatrix$' -benchtime=1x -v
done
```

Each CELL line reports K, width, target group size, target survivor
percentage, repeated-point flag, median ns/request for Direct, Typed and
Adaptive, then total observed malloc counts across three timed samples
for each mode. The enclosing benchmark time includes setup. Direct forces
the existing local candidate scan. Typed disables only adaptive group
selection. Adaptive uses public Search. Neither forced control changes
the existing fallback for unsupported widths or cardinalities.

Each seed covers 3,920 cells with 102,400 shuffled records, radii of
300–800 m, 14 cardinalities from 1 to 512, seven widths from 1 to 128
and group sizes up to the request width. The second equality retains
0%, 10%, 50% or 100% of each posting, rounded to the nearest ID.
Coordinates repeat or vary within a bank. All retained points pass the
radius check. Wide fallback cells can repeat a group when the number of
distinct postings is insufficient. Verify exact result order against
Direct before timing, rotate the modes, and use the median of three short
samples per cell. PCG seeds (11, 42) and (7919, 42) separate calibration
and validation. Short samples are for threshold selection, not tail latency.

The initial singleton trial used ordinary per-candidate equality checks.
In a focused 1.2 s CPU profile at K=32, W=100, G=1 and 100% survival,
Roaring Contains accounted for 35% cumulative CPU versus 25% with Typed.
Skipping per-ID empty-wildcard probes reduced that share to 28% in the
follow-up. Profiled batch times moved from 82.7 to 64.7 µs versus Typed
controls of 73.9 and 72.1 µs. Both controls and both trials reported zero
allocations/op. In the refined sweep at G=2, direct/Typed median ratios
were 0.84, 0.90, 0.89 and 0.95 for K=1–4. K=5–8 ranged from 0.95 to 1.02
overall but rose to 1.05–1.15 at zero survivors. G=3 already ranged from
0.98 to 1.15. The conservative cutoff avoids predicting later rejections.

On independent queries, the median Adaptive/Typed ratio was 0.809 across
480 singleton cells and 0.891 across 144 narrow pair cells. For 1,024
cells with full groups staying on Typed, the median paired difference was
−0.17 ns per condition (ratio 0.998). This is within measurement noise.
There was no clear benefit to another branch for repeated coordinates or
a separate active-count threshold. No Adaptive allocations were observed
in the timed matrix. The Typed control recorded one malloc in total.

### Previous fixture and controls

For the previous GateEqGeo fixture, use the same zone and gate getters,
PCG stream, 10,000 varying queries and preallocated W=100 outputs from
[BenchmarkCost](experiments/geo/cost_test.go). Rotate the three matrix
modes on one warmed index for 21 rounds of max(100, floor(3000/K)) calls
per mode. The table shows median µs/request. All measured zero allocations.
At this checkpoint K above 64 exceeded one mask, so only the common fallback
is meaningful. Differences between those control timings reflect noise.

| K | Direct | Typed | Adaptive |
| ---: | ---: | ---: | ---: |
| 1 | 26.24 | 26.23 | 21.36 |
| 8 | 57.41 | 57.35 | 51.57 |
| 16 | 100.38 | 104.78 | 95.71 |
| 32 | 151.49 | 146.86 | 142.81 |
| 64 | 342.20 | 334.03 | 329.91 |
| 65 | 381.00 | 385.36 | 362.98 |
| 256 | 1,192.12 | 1,187.01 | 1,156.68 |

A separate baseline/candidate comparison used four interleaved pairs of
BenchmarkCost at 100ms for GateGeo, GateEqGeo, GateEq and GateEqGTEGeo
at both widths. The mixed CompareBy schema keeps its existing path.
BenchmarkProductionBatch/Fresh at 10,000x with the original 96,630 rows
and W=100 measured 14,293 → 14,119.5 ns (mixed), 9,390 → 9,318.5 (tiny),
17,713.5 → 17,888.5 (broad), and 1,460 → 1,400.5 (zero). Each reported
0 allocations/op and the same median bytes (1, 0, 1 and 0 respectively).

Four further alternating pairs at 300ms gave 337.80 → 326.61 µs for
GateEqGeo/K64/W100 and 346.88 → 351.63 µs for K=65 (fallback). Fresh
broad at 20,000x measured 17,674.5 → 17,589 ns with 1 B/op and 0 allocs/op.
Some short controls varied by more than 5%, including single-condition
calls that never enter group selection. Six interleaved pairs with fixed
iteration counts rechecked GateGeo at K=64/65. W=1 (120,000x) measured
1,138.5 → 1,135.5 and 1,148.5 → 1,183 ns. W=100 (1,500x) measured
101.79 → 92.94 and 114.24 → 112.44 µs, all with zero allocations.
GateEqGTEGeo/K65/W100 (30x) measured 12.56 → 12.51 ms, 3,232 allocs/op
on both. No reproducible regression was established across these controls.

The later [multiword planner](search-batch.md#multiword-groups) extends eligible All batches through 2,048 candidates.

## Prepared group controls

These measurements use the [Build preparation study](prepared-groups.md)
environment, sources, feature names and request widths. The first column
of each comparison is d27ef12d. The second uses adaptive preparation.

### Shuffled geographic fixture

Use docs/experiments/geo/cost_test.go with 102,400 IDs and
`-run '^$' -bench '^BenchmarkCost$/^(GateGeo|GateEqGeo|GateEqGTEGeo|GateEq)$/^K(1|8|16|32|64|65|256)$/^W(1|100)$' -benchtime=100ms -benchmem`.
Two processes per version in ABBA order. Medians in µs/request at W=100.
The ordered CompareBy control takes the existing fallback.

| K | GateGeo | GateEqGeo | GateEq | GateEqGTEGeo |
| --- | --- | --- | --- | --- |
| 1 | 12.06 → 12.18 | 22.74 → 23.29 | 18.00 → 18.59 | 61.40 → 55.21 |
| 8 | 25.38 → 22.38 | 63.95 → 59.08 | 45.06 → 42.22 | 294.98 → 271.78 |
| 16 | 36.46 → 30.89 | 99.40 → 93.07 | 67.86 → 68.71 | 519.64 → 493.70 |
| 32 | 69.32 → 55.29 | 184.09 → 165.45 | 119.57 → 113.36 | 935.76 → 941.56 |
| 64 | 159.93 → 109.79 | 331.14 → 318.68 | 212.44 → 209.28 | 1792.86 → 1733.85 |
| 65 | 112.80 → 86.00 | 322.75 → 282.79 | 195.32 → 189.54 | 13056.34 → 13134.05 |
| 256 | 242.85 → 191.64 | 574.35 → 621.25 | 247.99 → 244.65 | 13749.80 → 13470.75 |

A separate 100ms screen per mode uses the same public fixture with
only the internal Build feature constant changed in a staging copy.
Columns are W=100 µs/request. Unavailable projections are no-ops.

| Mode | Geo65 | Geo256 | EqGeo65 | EqGeo256 |
| --- | --- | --- | --- | --- |
| Base | 112.36 | 259.54 | 300.75 | 570.23 |
| A | 100.20 | 275.43 | 307.21 | 617.21 |
| B | 100.84 | 239.03 | 307.01 | 527.18 |
| C | 121.33 | 314.68 | 331.93 | 679.96 |
| D | 148.16 | 327.06 | 360.26 | 751.15 |
| E | 165.64 | 261.77 | 342.22 | 601.69 |
| F | 136.25 | 314.13 | 354.53 | 652.81 |
| G | 140.84 | 289.59 | 351.64 | 656.53 |
| AB | 110.95 | 215.20 | 328.44 | 586.04 |
| ABCD | 99.35 | 212.73 | 336.17 | 619.00 |
| ABE | 90.02 | 200.08 | 298.50 | 537.39 |
| ABEF | 103.25 | 188.29 | 299.16 | 557.97 |
| ABEG | 88.08 | 257.01 | 278.61 | 517.32 |
| ABEFG | 79.40 | 180.42 | 278.62 | 525.96 |
| All | 92.95 | 180.61 | 290.39 | 510.05 |
| -A | 108.39 | 171.40 | 279.98 | 547.80 |
| -B | 102.93 | 228.78 | 306.92 | 551.59 |
| -C | 72.11 | 183.66 | 346.43 | 501.80 |
| -D | 75.44 | 167.32 | 275.99 | 508.75 |
| -E | 86.17 | 195.04 | 287.12 | 572.05 |
| -F | 102.84 | 169.03 | 315.33 | 506.72 |
| -G | 73.44 | 173.78 | 272.17 | 489.24 |
| H | 89.30 | 199.97 | 281.37 | 535.26 |

### Geographic Build detail

For the same K256 fixture, use the sampled Build protocol above, then
100 warmup and 256 timed batches cycling through the original 10,000
queries. One process, one build per mode and shape. Each cell below lists
Build ms / allocated and peak MB / allocation count / live B per ID /
Search p50 and p99 µs / break-even requests. Warmed Search reported
0 B/op and 0 allocs/op. Single samples are sensitive to scheduling.

| Mode | GateGeo | GateEqGeo |
| --- | --- | --- |
| Base | 83.51 / 44.587 / 13776 / 91.03 / 231.79 / 283.75 / – | 72.77 / 45.519 / 26420 / 91.25 / 539.50 / 626.92 / – |
| A | 66.10 / 44.587 / 13778 / 91.03 / 230.25 / 250.00 / 0 | 70.82 / 45.519 / 26423 / 91.25 / 538.54 / 615.42 / 0 |
| B | 66.15 / 45.035 / 13784 / 95.32 / 178.42 / 192.12 / 0 | 70.64 / 45.967 / 26428 / 95.55 / 512.92 / 620.79 / 0 |
| C | 65.97 / 44.587 / 13776 / 91.03 / 231.83 / 275.17 / – | 71.85 / 45.519 / 26420 / 91.25 / 585.29 / 761.58 / – |
| D | 66.08 / 44.587 / 13776 / 91.03 / 232.62 / 260.33 / – | 70.74 / 45.519 / 26420 / 91.25 / 539.46 / 572.83 / 0 |
| E | 66.43 / 45.092 / 13785 / 95.88 / 208.50 / 225.46 / 0 | 71.07 / 46.073 / 26429 / 96.59 / 517.08 / 592.62 / 0 |
| F | 67.05 / 44.703 / 13785 / 92.08 / 232.75 / 242.96 / – | 72.23 / 45.684 / 26430 / 92.79 / 542.54 / 604.33 / – |
| G | 67.36 / 44.765 / 13785 / 92.68 / 232.62 / 329.04 / – | 71.39 / 45.746 / 26429 / 93.39 / 541.58 / 613.25 / – |
| AB | 66.48 / 45.035 / 13785 / 95.32 / 176.92 / 185.71 / 0 | 70.42 / 45.967 / 26429 / 95.55 / 485.12 / 534.79 / 0 |
| ABCD | 67.91 / 45.035 / 13785 / 95.32 / 176.75 / 184.38 / 0 | 70.48 / 45.967 / 26429 / 95.55 / 482.88 / 575.21 / 0 |
| ABE | 66.92 / 45.502 / 13787 / 99.88 / 154.12 / 163.08 / 0 | 70.84 / 46.483 / 26431 / 100.59 / 460.08 / 490.38 / 0 |
| ABEF | 67.44 / 45.522 / 13788 / 100.08 / 155.08 / 208.21 / 0 | 71.55 / 46.504 / 26432 / 100.79 / 463.92 / 595.12 / 0 |
| ABEG | 67.90 / 45.584 / 13788 / 100.68 / 155.00 / 166.12 / 0 | 72.19 / 46.565 / 26432 / 101.39 / 461.00 / 510.29 / 0 |
| ABEFG | 67.47 / 45.604 / 13789 / 100.88 / 155.62 / 233.04 / 0 | 72.17 / 46.585 / 26433 / 101.59 / 464.00 / 670.58 / 0 |
| All | 69.20 / 45.604 / 13790 / 100.88 / 160.54 / 204.79 / 0 | 72.87 / 46.585 / 26433 / 101.59 / 461.12 / 490.67 / 2 |
| -A | 68.34 / 45.604 / 13788 / 100.88 / 157.08 / 201.54 / 0 | 72.08 / 46.585 / 26432 / 101.59 / 461.67 / 492.33 / 0 |
| -B | 68.49 / 45.195 / 13788 / 96.88 / 209.08 / 220.50 / 0 | 73.48 / 46.176 / 26432 / 97.59 / 518.21 / 612.79 / 34 |
| -C | 67.53 / 45.604 / 13789 / 100.88 / 155.71 / 165.54 / 0 | 72.72 / 46.585 / 26433 / 101.59 / 463.25 / 510.96 / 0 |
| -D | 68.53 / 45.604 / 13789 / 100.88 / 155.83 / 163.96 / 0 | 72.01 / 46.585 / 26433 / 101.59 / 458.75 / 493.67 / 0 |
| -E | 67.96 / 45.195 / 13788 / 96.88 / 179.21 / 190.46 / 0 | 72.61 / 46.176 / 26432 / 97.59 / 486.79 / 533.67 / 0 |
| -F | 67.55 / 45.584 / 13788 / 100.68 / 156.67 / 178.21 / 0 | 71.78 / 46.565 / 26432 / 101.39 / 462.42 / 501.25 / 0 |
| -G | 67.53 / 45.522 / 13788 / 100.08 / 155.21 / 169.79 / 0 | 72.28 / 46.504 / 26432 / 100.79 / 467.38 / 632.00 / 0 |
| H | 67.45 / 51.720 / 13789 / 90.19 / 197.58 / 230.29 / 0 | 71.90 / 52.652 / 26433 / 90.41 / 483.04 / 576.17 / 0 |

The short GateEqGeo/K256 screen included a 705 µs candidate outlier.
Repeat K64 and K256 at W100 for 500ms, ABBA then BAAB, four samples
per binary. GateEqGeo measured 297.31 → 284.96 µs and 568.30 → 519.12 µs.
GateGeo measured 111.85 → 97.30 µs and 250.88 → 179.87 µs. Both shapes
reported zero allocations. Separate one-second GateEqGeo/K256 CPU profiles
showed 27% and 35% flat time in Roaring binary search. The initial increase
did not reproduce. K64 does not use a prepared group.
