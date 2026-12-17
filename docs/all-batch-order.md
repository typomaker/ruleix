# Adaptive operand order in All

## Execution contract

The anchor still comes from the existing exact equality planner. Every
residual predicate is identified by its original child number. The planner
has no store, customer, field name, schema signature or production-specific
cardinality check. An index can use different orders for different keys and
requests. The existing scalar, observed, exclusion, memory-limited and
unsupported paths keep their admission rules. No exported API changes.

Build uses three bytes of existing descriptor padding for the strategy,
a possible common circle operand and an anchor bit. The existing equality
mask and typed operands supply the physical cost information. For each
eligible geographic child with no stored wildcard, try the exact partition
with the most keys. Prove that every posting of 9–2,048 IDs in that partition
has exactly one circle per ID and that all circles within each posting
have equal centers and identical squared-chord bits. The sign of zero
distinguishes a zero radius from a full sphere. A missing link, duplicate
chain, wildcard or differing value prevents this shortcut. Stop at the
first proved child. Keep only the proof, with no per-key allocations.
The same proof cannot be used with another anchor.

A proved predicate admits only a full or empty mask for each offer. Query
one representative, reuse the exact decision across equal consecutive
points and omit the predicate for surviving rows. Absent and invalid points
fail this test. Typed masks preserve row positions. Chunked and Wide use
a request-local row list. A group rejected in full can skip decoding the
posting. The proof does not depend on all offers having the same point.

## Policy and thresholds

- Keep the ordinary path through eight IDs and for fewer than two residual
  operands. Preserve the existing single-word and singleton shortcuts with
  only one residual besides a common circle. Use the proof with more
  residuals or with multiple rows and more than 64 IDs.
- Otherwise sample a group from 128 IDs and four rows when there is another
  equality posting to check. A repeated leading key in the first two rows
  favors keeping the established Wide prefix cache. Reuse its prepared
  probes. Groups with only cheap residuals keep their existing order.
- Score the remaining multiword operands from the first eight IDs of the
  first surviving offer. A repeated physical key on the next offer reduces
  expected work by a factor bounded by the row count and eight. The key
  comparison includes the posting, bounds, wildcard identity or geographic
  probe as appropriate. These observations influence cost only. A sampled
  miss never discards an unsampled slot or offer.
- Approximate costs in relative units are 2 for a boundary pair, 4 for
  short equality, 6 for a circle lookup and 12 for bitmap membership. A
  wildcard lookup adds 8. Rank by sample rejections times expected reuse
  divided by cost. Integer scaling and stable ties keep the original
  equality-first storage order when scores tie. These weights are
  heuristics, not measured nanoseconds.
- Keep the plan fixed within a group. Permute operand references and
  projected column windows together in local arrays. Consume the sampled
  probes in that same order, without calling the getters again. The
  existing kernels still evaluate all surviving IDs, preserve independent
  destinations and emit IDs in first-insertion order. No shared mutable
  statistics, request cache or online training is required.

## Experiments

Apple M1 Max, darwin/arm64, Go 1.27.3, GOMAXPROCS=1, GOGC=100.
Baseline 78fab1e2. Production identities below use SHA-256 of
`git diff 78fab1e2 -- '*.go' ':!*test.go'` before test-only mode selection.

| Checkpoint | Production diff |
| --- | --- |
| First sampling trial | `b71e595fd890e202ca89341ac86787ede7c63436f0a4cb696c3357c41263ff70` |
| Saved probes | `0b9a6718c691545162101f4b7c9adb566d5e388a069e07ecfc7aa3a47a8eead8` |
| Cheap chain guard | `5e1b75a8251b2c21ab28d1150a0ddfa33533ff5d4cf4789e79f8004abadd1ae4` |
| Prefix guard and matrix | `fc55437bc379733cdf7fc740e9e1aecb19a150350321a92c5600d8e7cc92b53b` |
| Signed-zero proof and production runs | `2ca706394a9e00945fb17522ae7249390e7e36185c35f6abcbb35507e42c65ba` |
| Final cost and reuse | `69aca7cf3f6790d5e8496f788da0a3ddb48eb5f8956f6e1808f23e45a51f4ddc` |

The five internal modes are original order, unconditional geographic
priority, sampled rejection count, sampled rejection relative to cost,
and adaptive cost with reuse. The last includes the proof, group size
guards and prefix guard. The forced alternatives are measurements of
policies including their planning overhead. No public switch is added.

### Matrix

Use `go test -run '^$' -bench '^BenchmarkOrderMatrix$' -benchtime=1x -v .`
with the [multiword dimensions](performance/batch-measurements.md#multiword-measurements).
Repeat with RULEIX_WIDE_HOLDOUT=1. Each seed has 28,740 cells. Compare
ordered output and flags before rotating the mode order across three
rounds. Each cell reports the median. Ratios below are medians of paired
cell ratios, lower is faster. Widths below five and single residuals have
no order choice and share their control timing. The table covers widths
from five and at least two residuals. BG and EG have common circles in
these fixtures. The 9–64 bucket contains sampled K values 16, 32, 63 and 64.

| Seed | Shape | K | Cells | Geo | Selective | Cost | Reuse |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 11 | BG | 65–2048 | 3120 | 1.773 | 1.062 | 1.057 | 0.629 |
| 11 | BG | 9–64 | 1632 | 1.841 | 1.156 | 1.160 | 1.002 |
| 11 | EG | 65–2048 | 3120 | 1.730 | 1.053 | 1.044 | 0.785 |
| 11 | EG | 9–64 | 1632 | 1.505 | 1.195 | 1.194 | 1.002 |
| 7919 | BG | 65–2048 | 3120 | 1.768 | 1.064 | 1.059 | 0.629 |
| 7919 | BG | 9–64 | 1632 | 1.807 | 1.156 | 1.157 | 1.002 |
| 7919 | EG | 65–2048 | 3120 | 1.723 | 1.051 | 1.043 | 0.784 |
| 7919 | EG | 9–64 | 1632 | 1.518 | 1.199 | 1.196 | 1.002 |

### Changing the filter mix

BenchmarkOrderDiversity uses 32 shuffled gates per fixture, 100 offers
in runs of eight and six layouts. They vary repeated equality keys,
common or changing points, disjoint ranges, spatial misses and independent
wildcards. The letters after the gate denote Include (E), Between (B)
and WithinRadiusBy (G) in declaration order. The 360 cells cover K of
16, 64, 65, 128, 256 and 512. Check against Local before timing, rotate
the five modes over five rounds of five calls each. Median per-cell
ratios to the baseline are shown below.

| Shape | K | Geo | Selective | Cost | Reuse |
| --- | --- | --- | --- | --- | --- |
| BE | 16–65 | 1.037 | 1.051 | 1.042 | 1.002 |
| BE | 128–512 | 1.007 | 0.976 | 0.637 | 0.627 |
| BEB | 16–65 | 1.039 | 1.036 | 1.066 | 1.004 |
| BEB | 128–512 | 0.999 | 0.978 | 0.664 | 0.657 |
| BG | 16–65 | 1.264 | 1.122 | 1.105 | 1.001 |
| BG | 128–512 | 0.539 | 0.697 | 1.008 | 1.000 |
| BGE | 16–65 | 1.049 | 0.851 | 0.726 | 1.004 |
| BGE | 128–512 | 0.411 | 0.552 | 0.320 | 0.290 |
| EB | 16–65 | 1.014 | 1.053 | 1.047 | 1.002 |
| EB | 128–512 | 0.996 | 0.974 | 0.634 | 0.630 |
| EBG | 16–65 | 1.041 | 0.833 | 0.722 | 1.007 |
| EBG | 128–512 | 0.414 | 0.549 | 0.314 | 0.290 |
| EG | 16–65 | 1.038 | 1.071 | 1.036 | 1.008 |
| EG | 128–512 | 0.392 | 0.853 | 0.398 | 0.388 |
| GBE | 16–65 | 1.162 | 1.016 | 0.893 | 1.008 |
| GBE | 128–512 | 0.409 | 0.565 | 0.323 | 0.294 |
| GEG | 16–65 | 1.161 | 1.071 | 1.114 | 1.007 |
| GEG | 128–512 | 0.414 | 0.882 | 0.419 | 0.401 |
| GG | 16–65 | 1.062 | 1.120 | 1.119 | 1.002 |
| GG | 128–512 | 1.041 | 1.100 | 1.095 | 0.998 |

### Cutoffs and counterexamples

To isolate group size, lower the sampling gates to K ≥ 16 and one row
in the prefix-guard trial. Use the first 16 offers from
`BenchmarkOrderDiversity` with gate floor(i/g) and latitude
gate + 0.02 × (i mod 4). Run EB, EG, EBG, BGE and BEB over vary, equal,
wild, range and miss. This replaces the miss latitude, so this control
measures changed keys rather than the spatial miss itself. Alternate the
original and experimental order over five rounds of four calls per mode,
after warmup. Each entry is the median of 25 paired time ratios.

| K | g=1 | g=2 | g=4 | g=8 | g=16 |
| --- | --- | --- | --- | --- | --- |
| 32 | 1.431 | 1.421 | 1.283 | 1.171 | 1.127 |
| 64 | 1.283 | 1.247 | 1.219 | 1.197 | 1.079 |
| 65 | 0.732 | 0.729 | 0.687 | 0.731 | 0.725 |
| 96 | 0.601 | 0.672 | 0.644 | 0.645 | 0.785 |
| 128 | 0.511 | 0.646 | 0.625 | 0.581 | 0.684 |
| 256 | 0.503 | 0.524 | 0.506 | 0.482 | 0.455 |
| 512 | 0.487 | 0.509 | 0.494 | 0.443 | 0.428 |

The first multiword size already wins in this mix. The more conservative
128 × 4 sampling gate leaves short groups alone because the mix hides
counterexamples. In particular, single-row BG with no survivors took
1.595× at 9–64 and 1.344× above 64 in the saved-probe trial. Reusing an
exact common value has a separate gate. A single residual requires no sort.

Run `BenchmarkOrderFocus` at 350ms with benchmem, CPU and heap profiles
for each mode separately. Times below are µs per request. With the
saved-probe policy, BG/range at K=128 rose from 31.47 to 53.51. A repeated
geographic probe displaced a range that already rejected the group.
`filterGeoWord` took 21% of CPU. GG/wild rose from 39.77 to 47.30
while sorting equivalent work. Skipping general sampling without residual
equality brought these pairs to 30.78/30.96 and 38.44/38.23. EB/equal
still rose from 99.33 to 109.48. Preserving a repeated leading key
brought the pair to 95.95/93.70. Prepared probes also fix the extra
getter calls caught by the existing Wide test.

The signed-zero trial assigned an absolute priority to any operand
rejecting all eight sampled IDs. Removing that bonus in an isolated
ABBA comparison reduced mixed radius mean from 60.28 to 56.93 µs and
p99 from 553.85 to 326.77 µs. A complete sample miss is still scored
relative to probe cost and reuse. It cannot prove a group empty.

## Production controls

Use the [public workload protocol](performance/house-measurements.md#reproduction-and-measurements)
with the same dump, seed, oracle, destinations, cohorts and 100 offers.
Compare 96,630 original conditions and 1,447 conditions with a synthetic
circle per store separately. The latter preserves distinct modifiers,
slots and time intervals. It is a model of the proposed change. Exact
production coordinates and the future filter mix are unknown.

Run 10,000 fresh requests per cohort and 12 iterations of each Build
and retained heap probe. Use separate binaries for the parent and
candidate in ABBA order. Between the two pairs run the five controls
once each, setting the internal default order before Build in an isolated
test copy. The original-order control in the new binary includes dispatch
changes. The parent comparison below measures the complete change.

Mixed controls in µs per request.

| Policy | UUID-mean | UUID-p99 | Radius-mean | Radius-p99 |
| --- | --- | --- | --- | --- |
| Original | 13.99 | 24.08 | 358.97 | 1182.00 |
| Geo first | 14.30 | 24.67 | 146.39 | 459.46 |
| Selectivity | 15.20 | 31.33 | 128.39 | 909.67 |
| Cost | 15.16 | 31.21 | 115.13 | 438.17 |
| Cost + reuse | 13.88 | 24.50 | 56.18 | 323.12 |

Parent → candidate, µs per request, median of two processes per revision.

| Cohort | UUID-mean | UUID-p99 | Radius-mean | Radius-p99 |
| --- | --- | --- | --- | --- |
| mixed | 14.48 → 13.95 | 28.90 → 23.85 | 370.89 → 57.55 | 1220.31 → 327.15 |
| tiny | 9.35 → 9.38 | 12.56 → 13.15 | 366.45 → 52.48 | 1206.25 → 310.44 |
| medium | 15.29 → 15.33 | 21.56 → 20.77 | 380.24 → 64.91 | 1240.90 → 452.50 |
| broad | 17.76 → 18.27 | 25.08 → 32.69 | 370.07 → 60.31 | 1247.08 → 348.81 |
| zero | 1.69 → 1.45 | 2.60 → 1.98 | 368.12 → 14.77 | 1221.19 → 75.92 |
| storezero | 1.55 → 1.65 | 2.33 → 2.81 | 1.71 → 1.32 | 4.31 → 1.40 |
| slotzero | 1.51 → 1.49 | 2.65 → 3.27 | 1.49 → 1.23 | 3.98 → 1.31 |
| intersectzero | 3.03 → 3.09 | 3.94 → 6.17 | 34.18 → 4.81 | 66.06 → 28.54 |

| Schema | Build-ms | B/build | Allocs/build | Retained-B/index |
| --- | --- | --- | --- | --- |
| UUID | 119.592 → 118.413 | 2,747,924 → 2,744,252 | 25,448 → 25,447 | 1,857,836 → 1,858,750 |
| Radius | 2.123 → 2.215 | 768,888 → 768,890 | 3,639 → 3,639 | 198,102 → 198,102 |

All cohorts reported 0 B/op and 0 allocations/op with reused destinations.
The measured hit fractions and matches per offer were unchanged within
each workload. On mixed requests the average radius time fell 6.44×
and p99 fell 3.73×. The resulting radius workload still took 4.13×
the UUID time and returned about 32× as many matches per bank offer.

In the signed-zero checkpoint with only the common-circle shortcut
and no residual ranking, mixed radius cost 99.20 µs, p99 1,191.58 µs.
Disabling the proof and retaining the general sampling gates gave
333.27 µs, p99 526.88 µs. Each used one 10,000-request run. The two
optimizations interact. Forced cost ranking on all groups has more
opportunities on this workload but adds overhead on small groups
and changed the UUID control. The mixed result does not imply a
fixed ranking of predicate types.

### Profiles and independent dispatch checks

Capture CPU and heap profiles in separate processes with benchmem,
memprofilerate 16384, 5,000 mixed radius requests, 30,000 mixed UUID
requests and 500ms for radius Build. Use `go tool pprof -top` with
`-tagfocus=phase=search` for Search, plus alloc_space and inuse_space
for the whole process. On the radius stream Roaring binary search dropped
from 860 ms to 70 ms of flat CPU samples. Cumulative `wideCheck.filter`
dropped from 1,030 ms to 110 ms. The two measurements overlap.
The common circle removes rejected offers before expensive membership
checks, and the remaining ranking can move selective bounds earlier.

Neither sampled allocation nor live heap profiles attributed storage to
the new proof. Build samples attributed 30 ms to geographic tree construction
in both revisions. The full Build CPU profile did not resolve the proof
scan, so measure it separately on the published store fixture in a
single-threaded scratch copy. Reset the three descriptor bytes, invoke
`prepareOrder(defaultOrder)` and assert the resulting proof in each
iteration. Use three 500ms runs with benchmem and a CPU profile.

The scan measured 5.989, 6.069 and 6.000 µs, 0 B/op and 0 allocs/op.
CPU samples concentrate in `uniformCircles` and posting iteration.
This adds about 0.28% of one radius Build for this data. No posting
arrays are retained. The larger initial Build delta did not repeat
in reverse ABBA order at 12x. Radius Build went from 2.123 to 2.114 ms
and UUID from 121.97 to 121.61 ms. Live heap moved from 198,100 to
198,116 and 1,858,754 to 1,859,668 B/index respectively. The UUID
difference is smaller than the variation between runs of the same
binary. No new storage is created for the UUID descriptor.

Repeat UUID and the two absent-key radius cohorts in reverse ABBA
order with two 10,000-request samples per process. Mixed UUID changed
from 13.97 to 14.45 µs and broad from 17.82 to 17.65 µs, reversing the
initial direction. UUID storezero changed from 1.52 to 1.51 µs,
and broad p99 from 25.73 to 25.69 µs. Treat small UUID differences
as unresolved timing variation. No general UUID speedup is claimed.

Final focused controls at K=256 gave 1,356.49 → 489.75 µs for EBG/vary
and 1,323.30 → 58.08 µs for BE/range. All focused modes reported zero
allocations/op. Warm allocation tests also exercise Typed and Wide
without CPU profiling.

Independently run `BenchmarkWideMatrix` at 1x with verbose output
in the parent and candidate, checking public mode 4 against direct
mode 0 and timing only mode 4. Reverse binary order on seed 7919.
These are median candidate/parent ratios for widths of at least five.

| Seed | K | E | B | G | EG | BG |
| --- | --- | --- | --- | --- | --- | --- |
| 11 | 1–64 | 1.031 | 1.215 | 1.074 | 1.022 | 1.031 |
| 11 | 65–2048 | 0.867 | 0.964 | 0.958 | 0.673 | 0.490 |
| 7919 | 1–64 | 1.075 | 1.048 | 1.044 | 1.083 | 1.069 |
| 7919 | 65–2048 | 0.990 | 1.012 | 0.987 | 0.780 | 0.608 |


The short-group slowdown did not reproduce consistently. Repeat the
12,600 cells through K=64 on seed 7919 in ABBA order with the timing
numerator increased from 60,000 to 240,000. For E, B, G, EG and BG
the first pair gave 0.993, 0.992, 0.996, 0.995 and 0.999. The reverse
pair gave 1.011, 1.008, 1.009, 1.012 and 1.014. Pooling both timings
within each cell gave median ratios 1.001, 1.001, 1.003, 1.003 and
1.007. Both dispatch matrices had the same count of nonzero allocation
samples per seed (3,636), including Local paths. These counts describe
the matrix and differ from the warmed production cohorts above.
