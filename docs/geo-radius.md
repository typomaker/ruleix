# WithinRadiusBy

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

Up to 12 circles use a linear scan. Larger inputs split at the median along
the widest center axis until each leaf fits that limit. The bounding boxes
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
