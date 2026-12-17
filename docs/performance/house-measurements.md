# House radius benchmarks

Related design and context: [production-public-benchmark](../production-public-benchmark.md).

## House radius

Use this fixture to measure the cost of replacing precomputed customer
eligibility with geographic eligibility on the same known buyers.
The engine is d9a25a09. The fixture is the commit introducing this
section's exact-profile comparison. The earlier [shared postings
experiment](../geo-postings.md) combined different profiles in one home.
Its time and output counts describe expanded coverage and cannot be
compared as equal-output overhead.

There are no addresses in the dump. For every customer take the set of
complete tuples of modifier ID, store, weekday, slot type, activity
interval and slot interval. Other indexed fields are absent in this
snapshot. Assign tuple ordinals in input order. Sort and deduplicate
each list of ordinals, group by exact list equality, break ties by UUID
and split each class independently at the occupancy limit. A small
remainder never shares a house with the next class. The number in the
benchmark name is an upper bound. At 50 the mean is 4.11 buyers per
synthetic home.

Cycle homes through four cities and eight districts per city with
centers more than 90 m apart. Use distinct deterministic resident
offsets (PCG 1234,7919) within each 30 m circle. Keep the first row
per home and tuple in original order. A modifier may cover many homes.
Missing customers map outside all circles. This construction preserves
the existing links exactly. It does not estimate the effect of new
customers or real-world spatial overlap.

The dump has 25,911 buyers and 1,447 modifiers. All five layouts preserve
96,630 distinct buyer/modifier links. The 6,400 mixed bank offers have
526 hits and 624 returned IDs for both schemas. The shortest exact
posting still averages 6.08 IDs for UUID vs 87.65 for radius, before
any reuse. TestHouseRadiusDump checks circles for disjointness, verifies
every original link and its tuple and compares ordered matches against
independent scans. TestHouseRadiusFreshParity compares Search booleans,
ordered IDs and multiplicity for cap 50 across all eight cohorts.
The full replay matched all 80,000 requests per plan in all nine modes.

Apple M1 Max, darwin/arm64, Go 1.27.3. Set RULEIX_PRODUCTION_DUMP to
the same JSON file. Run one process at a time. Fixture preparation,
projection, output allocation and parity checks are outside timing.

```sh
export GOMAXPROCS=1 GOGC=100
RULEIX_HOUSE_FULL=1 go test -run '^TestHouse' -count=1 -v .
go test -run '^$' -bench '^BenchmarkProductionBatch$/^Fresh$/.*/^100$' -benchtime=10000x -benchmem .
go test -run '^$' -bench '^BenchmarkProductionHouseRadius$/^50$/^Fresh$/.*/^100$' -benchtime=10000x -benchmem .
go test -run '^$' -bench '^BenchmarkProductionHouseRadius$/^(10|30|100|200)$/^Fresh$/^mixed$/^100$' -benchtime=10000x -benchmem .
go test -run '^$' -bench '^BenchmarkProductionHouseCost$/.*/^(Build|Retained)$' -benchtime=12x -benchmem .
go test -run '^$' -bench '^BenchmarkProductionHouseCost$/.*/^Peak$' -benchtime=1x -benchmem .
```

The measured test binary used production sources and public production
fixtures with the same heapAlloc helper. In an isolated test copy set
the private defaultGeoFeatures to 0 (off), 1 (Exact), 2 (Reuse),
4 (Intern), their sums or 8 (public adaptive policy). The run read
that value once at process startup. No library override is exposed.
Run forced modes only at cap 50. Each Search uses 10,000 deterministic
Fresh requests of 100 offers per cohort. Mixed values for UUID, adaptive
50, Reuse, Reuse+Intern and all three are medians of three runs including
two repeats in reverse order. Remaining cells use one run. Build is the
mean of 12 builds, live heap is per index after GC across 12 indexes,
peak is a single cold heap delta with GC disabled. Sizes use decimal kB.

| Plan | Mean µs | p50 | p95 | p99 | Build ms | Alloc kB | Peak kB | Live kB | Build objects |
|---|---|---|---|---|---|---|---|---|---|
| UUID | 11.42 | 11.38 | 15.21 | 17.29 | 107.90 | 2747 | 6364 | 1857 | 25457 |
| Adaptive | 453.95 | 450.79 | 595.38 | 664.12 | 59.03 | 14666 | 14941 | 2134 | 3734 |
| Off | 459.17 | 455.08 | 606.67 | 696.29 | 55.18 | 13075 | 13342 | 2134 | 3671 |
| Exact | 44.50 | 44.75 | 62.92 | 74.54 | 39.79 | 11343 | 11610 | 2271 | 25755 |
| Reuse | 13.83 | 13.75 | 20.29 | 22.67 | 54.94 | 13082 | 13349 | 2137 | 3687 |
| Intern | 42.48 | 42.38 | 59.75 | 69.67 | 41.24 | 11168 | 11435 | 755 | 3720 |
| Exact+Reuse | 13.75 | 13.67 | 20.25 | 22.58 | 40.02 | 11349 | 11616 | 2274 | 25770 |
| Exact+Intern | 39.68 | 39.71 | 55.04 | 68.00 | 38.62 | 11988 | 12255 | 1079 | 11338 |
| Reuse+Intern | 13.72 | 13.62 | 20.21 | 22.46 | 41.37 | 11174 | 11441 | 758 | 3735 |
| All three | 13.76 | 13.62 | 20.25 | 22.62 | 39.92 | 11995 | 12262 | 1082 | 11353 |
| 10 | 478.95 | 474.25 | 633.25 | 723.75 | 59.21 | 15035 | 15293 | 2224 | 3736 |
| 30 | 476.58 | 467.92 | 638.33 | 767.88 | 56.31 | 14658 | 14949 | 2142 | 3734 |
| 100 | 454.93 | 451.58 | 597.83 | 668.46 | 54.73 | 14658 | 14941 | 2134 | 3734 |
| 200 | 453.92 | 450.58 | 597.21 | 671.25 | 56.30 | 14634 | 14941 | 2134 | 3733 |

The last four rows are adaptive controls at the indicated caps.
Caps 10, 30, 50, 100 and 200 produce 7,035 / 6,350 / 6,297 / 6,277 /
6,275 homes and 31,806 / 30,069 / 30,012 / 29,992 / 29,990 input rows.
The largest modifier spans 228 homes at cap 10 and 215 at all other caps.

Mean µs per request by cohort at cap 50. E denotes Exact, R reuse and
I interning. All measured Search rows report 0 B/op and 0 allocs/op.

| Cohort | UUID | Adaptive | Off | E | R | I | ER | EI | RI | ERI |
|---|---|---|---|---|---|---|---|---|---|---|
| mixed | 11.42 | 453.95 | 459.17 | 44.50 | 13.83 | 42.48 | 13.75 | 39.68 | 13.72 | 13.76 |
| tiny | 8.42 | 467.27 | 483.49 | 29.64 | 9.90 | 31.22 | 9.67 | 28.23 | 9.66 | 9.74 |
| medium | 12.03 | 459.62 | 465.01 | 47.37 | 15.13 | 45.29 | 15.18 | 42.32 | 15.09 | 15.04 |
| broad | 13.48 | 422.10 | 427.55 | 54.95 | 16.53 | 51.97 | 16.51 | 48.23 | 16.45 | 16.41 |
| zero | 1.34 | 144.90 | 145.74 | 5.82 | 7.28 | 4.91 | 7.32 | 5.80 | 7.20 | 7.29 |
| storezero | 1.45 | 1.29 | 1.34 | 1.33 | 1.35 | 1.30 | 1.31 | 1.35 | 1.30 | 1.30 |
| slotzero | 1.26 | 1.25 | 1.23 | 1.21 | 1.20 | 1.20 | 1.20 | 1.23 | 1.20 | 1.20 |
| intersectzero | 2.73 | 49.36 | 50.84 | 31.85 | 5.80 | 30.67 | 5.82 | 27.45 | 6.00 | 5.79 |

The current adaptive gate requires at least eight links per unique
circle. At cap 50 there are only 30,012 / 6,297 = 4.77. All five
builds retain Packed BVH and bypass shared point evaluation. The
automatic Build also spends temporary memory attempting compaction.
The forced reuse plans can resolve one point across the 100 offers.
Reuse with interning takes substantially less live memory than adding
Exact for a similar mixed latency. These forced measurements describe
an opportunity for planner changes, not shipping performance.

## One radius per store

Historical fixture through 1a05ec28. Run its commands at that revision.

The opt-in BenchmarkProductionStoreRadius uses the original dump and
BenchmarkProductionBatch/Fresh request stream. It replaces only the buyer
Include with WithinRadiusBy. Each shop owns one center and one radius.
Keep the first occurrence of each (modifier ID, store, weekday, slot type,
activity interval, slot interval) tuple. The 96,630 input rows become 1,447
conditions for the same 1,447 modifier IDs at 29 stores. Different modifiers
at one store must remain independently returnable. No location or buyer
identity from the dump is published.

The dump has no coordinates. Place each distinct buyer and store in a
synthetic rectangle using PCG(1234,7919) in first-appearance order. For
each store count its k distinct buyers. Put the radius halfway between
the kth and next nearest of all 25,911 synthetic buyers, or one meter
past the last buyer if everyone qualifies. The resulting radii span
606–4,221 m. This preserves the per-store buyer count, not the identity
of buyers or the overlap between stores. All modifiers for the same
store inherit that circle, even if they had different customer lists.
Actual business eligibility and demand require real coordinates and
store radii. Deployment would supply the store circles directly.

One buyer point is shared by the 100 offers in each request. Request
generation, calibration, grouping and translation to typed rows happen
outside the timers. The index receives no customer UUID. A synthetic
absent customer maps to a point outside the city. Cohorts are selected
by the original UUID distribution. An absent customer/store intersection
can become a real hit after the substitution. Use TestStoreRadiusDump
with RULEIX_PRODUCTION_DUMP to verify counts and compare ordered results
on the 6,400 mixed bank offers with a separate great-circle scan.

### Reproduction and measurements

M1 Max, Go 1.27.3, darwin/arm64, GOMAXPROCS=1, GOGC=100, library
e3424c7f, the fixture in this section's commit. Set RULEIX_PRODUCTION_DUMP
to the original snapshot. Run each schema separately in ABBA order.
Use the following selectors with `go test -run '^$' -benchmem`.

- Search at `-benchtime=10000x` with
  `-bench '^BenchmarkProduction(Batch|StoreRadius)$/^Fresh$/.*/^100$'`.
- Build and live heap at `-benchtime=12x` with
  `-bench '^BenchmarkProduction(Dump(Build|Retained)Probe|StoreRadius(Build|Retained))$'`.

Medians of two processes per schema. The original UUID control and
new store variant share the timed loop. Times below are µs per fresh
request. Coverage and matches per offer are measured during warmup over
the original bank, before random walks. Every Search cohort reported
0 B/op and 0 allocs/op with reused output buffers.

| Cohort | Mean UUID → radius | p99 UUID → radius | Bank hit % | Bank matches/offer |
| --- | --- | --- | --- | --- |
| mixed | 13.94 → 361.46 | 23.79 → 1190.31 | 8.22 → 13.64 | 0.0975 → 3.129 |
| tiny | 9.23 → 360.59 | 12.63 → 1187.06 | 3.31 → 12.31 | 0.0331 → 2.730 |
| medium | 14.77 → 377.31 | 18.67 → 1235.69 | 9.61 → 14.96 | 0.115 → 3.451 |
| broad | 17.02 → 363.27 | 23.69 → 1227.25 | 12.69 → 14.85 | 0.158 → 3.572 |
| zero | 1.40 → 357.16 | 1.48 → 1185.27 | 0 → 0 | 0 → 0 |
| storezero | 1.47 → 1.38 | 1.60 → 3.27 | 0 → 0 | 0 → 0 |
| slotzero | 1.33 → 1.23 | 1.50 → 2.04 | 0 → 0 | 0 → 0 |
| intersectzero | 2.87 → 31.72 | 3.27 → 57.65 | 0 → 4.89 | 0 → 0.502 |

| Cost | UUID | Store radius |
| --- | ---: | ---: |
| Input conditions | 96,630 | 1,447 |
| Build ms | 114.23 | 2.03 |
| Allocated B/build | 2,744,258 | 769,674 |
| Allocations/build | 25,447 | 3,639 |
| Retained B/index | 1,859,662 | 198,095 |

On mixed requests the average latency ratio was 25.9×. The number of
results per bank offer rose 32×. The outside-city miss cost 357 µs
despite an empty output. CPU profiles at 10,000 mixed requests with
`-cpuprofile` and `go tool pprof -tagfocus=phase=search -top` showed
1.76 s in Roaring binary search out of 3.11 s of listed Search samples.
The equality-first multiword path checks residual postings before Geo.
The original customer posting is no longer available as a selective anchor.

Run the identical store-radius fixture at d27ef12d and e3424c7f in
ABBA order, 10,000 fresh mixed requests per process. The medians were
362.18 and 357.65 µs. Roaring binary search was also the largest CPU
sample at d27ef12d (1.80 s). The large difference between schemas
already exists without Build-time candidate preparation. These data
do not establish a general slowdown for a standalone radius check.

[Adaptive All order](../all-batch-order.md#production-controls) repeats
both workloads against 78fab1e2 with the same inputs and oracle.
[Spatial index selection](../geo-grid.md#production-workloads) repeats them
against 3c0dc627 under both forced grids and the adaptive planner.
