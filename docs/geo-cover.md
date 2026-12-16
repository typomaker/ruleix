# Geographic plans after Packed BVH

Build no longer constructs a tree. The reference builder, its median sorts,
skip pointers and reverse-link rebasing live in `geo_bvh_reference_test.go`.
The public [distance and wildcard contract](geo-radius.md) stays the same.
This decision primarily affects small indexes, broad caps and restricted
plans. All eight [House profiles](independent-levels.md) already used Exact.
Their measurements are controls for unintended changes.

## How Build chooses

1. Preserve [sharing and reuse](shared-geo-search.md), independent levels
   and the first [dense or sparse grid](geo-grid.md) when admitted. The new
   pass runs before ID chains and prepared projections are frozen. Failed
   trials publish no directory. Build errors still propagate.
2. Keep a direct scan through 12 physical circles. For 13–64, use a 4 × 4
   mask if at least one cap is ordinary and All has no proven short anchor.
   Through 32 entries intersect column and row half-words. Above 32 use a
   64-bit mask per slot. The omitted axis can reject all ordinary shapes.
   Signed caps stay in the mask even when outside those bounds.
3. For an All of up to eight supported children, a required, lossless
   equality operand whose **every** posting has at most 512 IDs permits
   direct ID chains with a root bound. The first 16 keys are only a hint
   for skipping the first grid attempt. They cannot establish this proof.
   Inspections, exclusions and memory limits disable the short-anchor
   shortcut. Existing request-local order and group selection still apply.
4. For at least 256 ordinary shapes with an eightfold radius spread,
   try [independent levels](independent-levels.md) within three quarters
   of the remaining budget. A fallback multi-level directory does not
   force point-first batching. Otherwise try a single packed directory.
   Reserve four bytes per link and a terminal offset. On overflow, retry
   up to 16 times. Double sparse widths for up to six retries before
   trying coarser dense frames. The last resort is a bounded-root scan.
5. For non-projectable pages separate whole-sphere IDs from caps requiring
   signed distance checks. Only the negative zero chord denotes a universal
   hit. The ordinary zero radius retains exact point semantics. When signed
   caps occur, also move large positive outliers at or above the larger of
   64 times the binned typical radius and 2⁻¹⁹ chord units to the residual.
   Keep the root conservative. Up to 256 universal IDs use ordered insertion
   to avoid bitmap cloning. Larger lists use union or emit into the word set.
   A single page with at least 256 identical ordinary shapes and no residual
   may precompute the matching union, including any universal IDs.
6. Beyond 8,388,607 physical offsets, split into balanced pages. Each base
   is a machine integer. Each local posting keeps its 23-bit offset, eight
   subcell bits and one full-containment bit. Search visits each applicable
   page and unions by logical ID. Work grows with pages and residuals.
   A cell hit remains a candidate unless the existing conservative
   containment proof applies. This is Exact lookup by integer cell with
   packed postings. Pages share the original circle array.

Partition unshared shapes in place before creating chains. Preserve original
offsets for interned shapes. A temporary offset map translates the latter
back into their owner lists. Query coordinates, hits and temporary words
remain request-local. A missing or invalid point never grants world IDs.

### Memory and prepared filters

The byte envelope uses the historical median split count through 12 entries
per leaf, charging two vectors and three machine integers per node. No nodes
are allocated. Deduct root and fixed overhead, charge backing capacities and
bitmap estimates, then check before publication. For memory-limited indexes
the fallback directory also has a ceiling of 12 bytes per circle. A
`MemoryLimit` belongs to its Lossy operand. It does not cap process RSS.
The tight, limited and loose fixtures put 64 KiB, 1 MiB and 64 MiB on the
neighboring equality operand. They leave shared planning and projections off.

An unshared partition of at least 1,024 circles can group physical chains by
the most selective required equality source if each posting fits 2,048
slots. Stable destinations preserve order within each group. One integer
per link suffices for the permutation. Direct makes up to 12 bytes per
link available for [prepared groups](prepared-groups.md). Paged plans
offer unused directory bytes. Fallback levels leave one quarter of their allowance available. Each path keeps an 8 KiB reserve. Existing spare
circle capacity can also fund projections if compacted. None of these
estimates makes a posting authoritative for another predicate.

## Measurement protocol

Apple M1 Max, darwin/arm64, Go 1.27.3, GOMAXPROCS=1, GOGC=100.
Baseline `ec819556`. Candidate is the commit introducing this document.
Use a clean checkout of each revision and the same private dump.
The 96,630 original constraints and 30,012 projected rows at cap 50
represent equal eligibility under [the House model](production-public-benchmark.md#house-radius).
The 6,297 homes and their coordinates are synthetic. Each Fresh stream
uses 10,000 requests of 100 offers. No customer data is committed.

```sh
export GOMAXPROCS=1 GOGC=100
export RULEIX_PRODUCTION_DUMP="$PWD/.codex/data/production-dump.json"
run() { go test -run '^$' -bench "$1" -benchtime="$2" -count="${3:-1}" -benchmem . ; }
run '^BenchmarkProductionBatch$/^Fresh$/.*/^100$' 10000x
run '^BenchmarkProductionHouseCost$/.*/^(Build|Retained)$' 12x
run '^BenchmarkProductionHouseCost$/.*/^Peak$' 1x
run '^BenchmarkProductionHouseRadius$/.*/^Fresh$/.*/^100$' 10000x
run '^BenchmarkProductionHousePoints$' 10000x
run '^BenchmarkProductionHouseLevels$/.*/^(adaptive|bvh)$' 10000x
run '^BenchmarkLevelScale$/.*/.*/^(adaptive|bvh)$' 1024x
run '^Benchmark(GeoPostingMatrix|GridLayouts)$' 1x
run '^BenchmarkGeoSearch$' 300ms 3
run '^Benchmark(AdaptiveBatch|Eq|BatchEqualityReuse|BatchCompareByReuse|BatchBetweenReuse)$' 1000x 3
run '^BenchmarkGeoCover$/.*/^(old|combined|hybrid)$' 1024x 3
run '^BenchmarkGeoCover$/.*/.+' 256x
run '^BenchmarkGeoCover$/.*/^(old|combined|hybrid)$' 2048x 3
run '^BenchmarkGeoCover$/^(limited|tight|loose)$/^(old|combined|hybrid)$' 4096x 3
run '^BenchmarkGeoCoverGroups$' 1024x 3
run '^BenchmarkGeoCover$/^small$/.*/^(old|combined)$' 100000x 3
run '^BenchmarkGeoCoverTail$/.*/^(old|combined)$' 100000x 3
RULEIX_COVER_WIDE=1 run '^BenchmarkGeoCover$/^wide$/.*/^(old|auto)$' 50000x
RULEIX_HOUSE_FULL=1 go test -timeout 30m -run '^TestHouse' .
```

Local timing used sequential precompiled test binaries with the relevant
fixtures, no concurrent tests, instrumentation or builds. Old and combined
are the original and new admission rules in one harness. Hybrid permits
the historical tree if bounded planning fails. The raw BVH control disables
sharing. House and LevelScale BVH keep interning and reuse. To force the
latter on the earlier public fixtures use the baseline with
`geo: geoIntern | geoReuse` instead of `defaultGeoFeatures` in buildIndex.
No production switch exists. The first wide and small trials
preceded extraction of the tree to test code. Results from the final
directory are identified separately.

Times are µs per request unless marked. Five numbers mean mean/p50/p95/p99/p99.9.
The timed loop includes destination reset and clock overhead in ns/op.
Percentiles time Search itself. Repeats use per-metric medians. Short
runs give especially noisy extreme quantiles. Costs use decimal ms/MB/kB
for build time, allocated bytes and retained heap. The sampled Build
disables GC after two collections. Peak is the pre-GC heap increment,
normally equal to allocated bytes. Live is the post-GC increment and
objects count allocations. HouseCost measures peak separately. No figures
estimate RSS. Candidate and check counts probe the first point outside the
timer, before other predicates and request-level reuse. For Direct they
are the full spatial scan bound. Actual All checks depend on the anchor.

## Equal-output production controls

Build ms / allocated MB / peak MB / live kB / allocations. Cap denotes the maximum number of eligible residents per home.

| Cap | Baseline | Forced shared BVH | Candidate |
| :--- | ---: | ---: | ---: |
| UUID | 118.74/2.75/6.35/1856.6/25457 | — | 116.44/2.74/6.35/1856.6/25457 |
| 10 | 46.39/12.44/12.81/1051.5/10379 | 45.85/12.23/12.44/907.2/3749 | 43.05/12.43/12.68/1053.0/10378 |
| 30 | 43.78/11.51/11.77/916.1/9771 | 42.93/11.32/11.58/807.4/3736 | 40.37/11.51/11.77/916.1/9771 |
| 50 | 43.57/11.50/11.76/907.4/9712 | 43.40/11.17/11.43/758.3/3735 | 40.39/11.50/11.76/907.4/9712 |
| 100 | 42.78/11.50/11.76/907.1/9693 | 43.39/11.17/11.43/758.3/3735 | 39.97/11.50/11.76/907.2/9693 |
| 200 | 41.87/11.50/11.76/907.2/9692 | 43.34/11.17/11.43/758.3/3735 | 40.13/11.50/11.76/907.2/9692 |

Fresh batches stayed at zero query bytes and allocations. The first table uses the full stream. The following point mixtures change buyers within a request. Each entry there is runs/rotate/shuffle mean µs.

| Cap and cohort | Baseline mean | Forced BVH mean | Candidate mean/p50/p95/p99/p99.9 | Rows |
| :--- | ---: | ---: | ---: | ---: |
| UUID mixed | 12.05 | — | 12.06/11.96/16.12/18.75/27.71 | 96630 |
| UUID tiny | 9.09 | — | 9.10/8.79/11.04/12.42/23.29 | 96630 |
| UUID medium | 13.30 | — | 13.11/12.92/15.62/17.25/33.96 | 96630 |
| UUID broad | 14.19 | — | 14.58/14.12/17.88/20.50/45.71 | 96630 |
| UUID zero | 1.36 | — | 1.47/1.29/1.42/3.04/7.04 | 96630 |
| UUID storezero | 1.41 | — | 1.56/1.38/1.62/1.92/8.29 | 96630 |
| UUID slotzero | 1.27 | — | 1.77/1.25/2.92/3.62/24.83 | 96630 |
| UUID intersectzero | 2.76 | — | 3.03/2.83/3.21/3.67/14.88 | 96630 |
| 10 mixed | 13.40 | 12.75 | 12.81/12.75/18.00/20.92/27.42 | 31806 |
| 10 tiny | 9.23 | 8.92 | 9.42/8.92/12.04/17.17/36.17 | 31806 |
| 10 medium | 13.91 | 13.65 | 14.13/13.83/17.83/21.29/29.58 | 31806 |
| 10 broad | 16.26 | 14.90 | 15.60/15.17/20.21/23.29/31.17 | 31806 |
| 10 zero | 1.25 | 1.08 | 1.15/1.00/1.12/2.29/8.79 | 31806 |
| 10 storezero | 1.36 | 1.32 | 1.39/1.25/1.33/2.46/9.38 | 31806 |
| 10 slotzero | 1.27 | 1.22 | 1.24/1.12/1.21/1.38/6.33 | 31806 |
| 10 intersectzero | 2.85 | 2.77 | 2.71/2.50/2.88/5.79/11.62 | 31806 |
| 30 mixed | 12.53 | 12.53 | 12.90/12.75/18.50/22.29/34.00 | 30069 |
| 30 tiny | 9.98 | 8.87 | 9.21/8.75/11.83/14.50/32.17 | 30069 |
| 30 medium | 13.71 | 13.41 | 13.88/13.58/17.42/20.17/35.33 | 30069 |
| 30 broad | 15.69 | 14.90 | 15.20/14.75/19.58/22.92/37.00 | 30069 |
| 30 zero | 1.19 | 1.08 | 1.11/1.00/1.08/1.21/5.58 | 30069 |
| 30 storezero | 1.65 | 1.31 | 1.31/1.21/1.29/1.42/4.46 | 30069 |
| 30 slotzero | 1.38 | 1.22 | 1.25/1.12/1.25/1.38/6.71 | 30069 |
| 30 intersectzero | 3.85 | 2.78 | 2.72/2.50/2.96/5.83/10.12 | 30069 |
| 50 mixed | 13.46 | 12.59 | 12.30/12.29/17.04/19.67/23.25 | 30012 |
| 50 tiny | 10.62 | 8.88 | 8.76/8.42/11.04/12.21/18.50 | 30012 |
| 50 medium | 15.83 | 13.40 | 13.56/13.33/16.83/18.88/27.54 | 30012 |
| 50 broad | 14.83 | 14.76 | 15.09/14.62/19.38/22.17/42.12 | 30012 |
| 50 zero | 1.08 | 1.07 | 1.11/0.96/1.04/1.17/5.29 | 30012 |
| 50 storezero | 1.33 | 1.31 | 1.30/1.21/1.29/1.38/4.88 | 30012 |
| 50 slotzero | 1.36 | 1.23 | 1.22/1.08/1.17/1.38/6.50 | 30012 |
| 50 intersectzero | 2.90 | 2.70 | 2.73/2.50/2.96/5.71/11.67 | 30012 |
| 100 mixed | 13.30 | 12.62 | 12.96/12.79/18.21/22.29/40.21 | 29992 |
| 100 tiny | 10.63 | 8.86 | 8.91/8.54/11.29/12.75/21.83 | 29992 |
| 100 medium | 13.53 | 13.51 | 13.51/13.25/16.83/19.08/29.67 | 29992 |
| 100 broad | 14.79 | 14.90 | 14.89/14.54/18.92/20.96/30.54 | 29992 |
| 100 zero | 1.15 | 1.07 | 1.22/1.00/2.46/2.62/16.50 | 29992 |
| 100 storezero | 1.38 | 1.32 | 1.32/1.21/1.25/1.38/4.42 | 29992 |
| 100 slotzero | 1.27 | 1.21 | 1.52/1.12/2.71/2.79/11.96 | 29992 |
| 100 intersectzero | 2.69 | 2.71 | 3.46/2.62/6.58/7.71/27.79 | 29992 |
| 200 mixed | 13.01 | 12.55 | 15.15/13.67/30.17/42.88/92.83 | 29990 |
| 200 tiny | 9.16 | 8.88 | 11.66/9.33/22.25/32.08/89.21 | 29990 |
| 200 medium | 13.75 | 13.49 | 16.61/14.25/32.38/43.46/100.12 | 29990 |
| 200 broad | 14.99 | 15.53 | 16.53/15.21/25.08/40.92/86.21 | 29990 |
| 200 zero | 1.19 | 1.08 | 1.90/1.00/2.54/3.71/23.54 | 29990 |
| 200 storezero | 1.42 | 1.33 | 1.86/1.25/3.12/3.33/26.62 | 29990 |
| 200 slotzero | 1.28 | 1.21 | 1.47/1.12/2.71/2.79/9.54 | 29990 |
| 200 intersectzero | 2.86 | 2.71 | 2.99/2.54/6.08/6.96/16.42 | 29990 |

| Buyers | UUID | Radius baseline | Forced BVH | Radius candidate | Shuffle candidate p99 |
| :--- | ---: | ---: | ---: | ---: | ---: |
| one | 12.03/11.94/12.00 | 16.76/14.57/14.22 | 12.67/12.65/12.70 | 12.86/13.10/12.73 | 20.12 |
| 99-1 | 12.54/12.35/12.66 | 14.74/13.59/14.11 | 14.09/13.48/14.02 | 14.20/13.59/14.11 | 23.54 |
| 95-5 | 12.86/13.15/13.88 | 13.93/13.24/13.58 | 14.13/13.41/13.49 | 14.48/13.74/13.96 | 23.96 |
| 90-10 | 13.27/13.79/13.64 | 13.97/13.68/13.83 | 14.07/13.40/13.41 | 14.36/13.72/14.01 | 23.58 |
| 75-25 | 13.62/14.70/14.48 | 13.85/13.31/13.14 | 13.83/13.38/13.28 | 14.18/13.57/13.55 | 21.58 |
| 50-50 | 14.50/16.42/14.53 | 13.41/12.81/12.86 | 13.29/12.95/13.03 | 13.79/14.50/13.14 | 20.88 |
| 80-15-5 | 13.80/14.39/14.61 | 13.97/13.58/13.76 | 14.24/13.83/13.69 | 14.37/13.73/13.76 | 21.83 |
| u4 | 15.24/16.84/16.92 | 13.02/13.16/12.42 | 13.43/13.17/13.29 | 13.18/13.15/13.25 | 21.62 |
| u8 | 18.35/19.74/20.07 | 13.56/13.56/14.66 | 14.87/14.80/14.71 | 14.50/14.71/14.73 | 22.96 |
| u10 | 18.86/20.48/20.41 | 14.15/14.32/14.17 | 15.51/15.40/15.36 | 14.91/14.67/15.00 | 22.83 |
| u16 | 21.35/21.78/22.15 | 15.94/17.27/16.37 | 17.78/17.74/17.80 | 16.61/16.64/17.05 | 25.58 |
| u32 | 24.09/25.14/25.14 | 21.84/21.08/20.89 | 23.81/23.97/24.21 | 21.36/21.36/21.83 | 31.83 |
| u50 | 26.56/27.07/29.53 | 24.46/25.78/25.27 | 30.40/30.46/30.76 | 25.84/26.63/26.77 | 38.83 |
| u64 | 29.65/29.39/29.90 | 30.12/29.88/28.59 | 35.87/35.49/35.48 | 32.98/30.03/30.22 | 40.71 |
| u100 | 33.09/33.39/32.70 | 39.17/42.11/42.48 | 47.79/47.68/47.89 | 39.87/39.48/40.16 | 56.25 |

## Independent scales

The forced control here uses the baseline shared tree. Costs use ms / MB allocated / MB peak / kB live / objects. Counts give levels/pages/keys/links/links per physical circle. Work gives candidates/checks.

| House profile | Plan | Mean/p50/p95/p99/p99.9 | Build | Counts | Work | B/allocs |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| uniform | prior | 13.09/13.08/18.00/20.71/36.38 | 52.77/11.76/11.76/912.1/9913 | 1/0/3057/11237/1.78 | 4.41/4.41 | 0/0 |
| uniform | BVH | 13.12/13.12/18.04/20.54/32.08 | 55.80/11.43/11.43/762.8/3935 | 0/0/0/0/0.0 | 11.21/11.21 | 0/0 |
| uniform | single | 13.04/13.04/18.00/20.75/37.71 | 53.06/11.76/11.76/912.0/9912 | 1/0/3057/11237/1.78 | 4.41/4.41 | 0/0 |
| houses | prior | 13.18/13.21/18.12/20.96/35.62 | 52.95/11.45/11.45/804.3/7428 | 1/0/1150/10789/1.71 | 16.57/16.57 | 0/0 |
| houses | BVH | 13.30/13.33/18.33/21.17/36.33 | 56.06/11.43/11.43/762.8/3935 | 0/0/0/0/0.0 | 13.84/13.84 | 0/0 |
| houses | single | 12.80/12.79/17.75/20.54/26.42 | 51.81/11.45/11.45/804.2/7427 | 1/0/1150/10789/1.71 | 16.57/16.57 | 0/0 |
| mixed | prior | 30.65/31.29/39.42/42.58/67.29 | 53.68/11.85/11.85/687.2/5336 | 3/0/722/8410/1.34 | 73.95/34.95 | 0/0 |
| mixed | BVH | 31.41/32.08/40.21/43.04/60.62 | 56.18/11.43/11.43/762.8/3935 | 0/0/0/0/0.0 | 156.8/156.8 | 0/0 |
| mixed | levels | 30.45/31.00/39.54/44.50/65.92 | 53.44/11.85/11.85/687.2/5336 | 3/0/722/8410/1.34 | 73.95/34.95 | 0/0 |
| rare | prior | 23.84/24.46/33.33/36.12/78.79 | 53.32/11.90/11.90/702.0/5729 | 2/0/1464/9194/1.46 | 19.71/9.45 | 0/0 |
| rare | BVH | 24.26/25.00/33.79/36.21/58.58 | 56.70/11.43/11.43/762.8/3935 | 0/0/0/0/0.0 | 67.12/67.12 | 0/0 |
| rare | levels | 23.18/23.83/32.54/35.21/47.46 | 52.63/11.90/11.90/702.0/5728 | 2/0/1464/9194/1.46 | 19.71/9.45 | 0/0 |
| extreme | prior | 19.15/19.08/28.42/30.17/32.38 | 52.94/11.78/11.78/674.3/4366 | 1/0/1447/9138/1.45 | 16.18/8.53 | 0/0 |
| extreme | BVH | 19.43/19.38/28.79/30.83/48.58 | 55.43/11.43/11.43/762.9/3936 | 0/0/0/0/0.0 | 26.72/26.72 | 0/0 |
| extreme | levels | 18.69/18.71/27.79/30.62/47.38 | 51.89/11.78/11.78/674.3/4366 | 1/0/1447/9138/1.45 | 16.18/8.53 | 0/0 |
| balanced | prior | 120.85/121.08/139.88/152.62/185.00 | 53.64/11.63/11.63/672.8/4260 | 3/0/52/9661/1.53 | 1192.0/654.9 | 0/0 |
| balanced | BVH | 126.56/126.92/144.54/154.79/217.42 | 56.74/11.43/11.43/762.8/3935 | 0/0/0/0/0.0 | 1511.0/1511.0 | 0/0 |
| balanced | levels | 114.56/115.04/131.46/138.50/174.42 | 51.13/11.63/11.63/672.8/4260 | 3/0/52/9661/1.53 | 1192.0/654.9 | 0/0 |
| center | prior | 138.93/138.17/160.79/181.12/219.88 | 56.72/18.72/18.72/1872.5/4314 | 3/0/92/52853/1.76 | 3542.0/3100.0 | 0/0 |
| center | BVH | 165.43/165.21/185.54/203.71/238.21 | 64.70/18.92/18.92/1620.3/4042 | 0/0/0/0/0.0 | 4487.0/4487.0 | 0/0 |
| center | levels | 136.45/135.96/157.46/172.00/209.50 | 55.23/18.72/18.72/1872.5/4314 | 3/0/92/52853/1.76 | 3542.0/3100.0 | 0/0 |
| global | prior | 38.35/38.38/42.75/45.83/77.75 | 51.42/11.77/11.77/700.7/3965 | 2/0/1461/9224/1.47 | 29.69/22.11 | 0/0 |
| global | BVH | 40.88/40.83/45.62/51.75/81.54 | 55.26/11.43/11.43/762.8/3935 | 0/0/0/0/0.0 | 213.8/213.8 | 0/0 |
| global | levels | 39.17/39.12/43.04/45.21/103.62 | 52.99/11.77/11.77/700.7/3965 | 2/0/1461/9224/1.47 | 29.69/22.11 | 0/0 |

| Standalone scale | Plan | Prior/BVH mean | Mean/p50/p95/p99/p99.9 | Prior → candidate build | Counts | Work | B/allocs |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 1000/standard | dense | 0.35/0.49 | 0.36/0.29/0.42/0.46/0.71 | 0.20/0.28/103.3 → 0.28/0.28/103.3 | 1/0/459/3692/3.69 | 10.36/4.73 | 34/2 |
| 1000/mixed | dense | 0.25/0.35 | 0.27/0.21/0.29/0.38/2.96 | 0.19/0.27/94.6 → 0.18/0.27/94.6 | 1/0/641/1025/1.02 | 2.0/1.06 | 32/2 |
| 10000/standard | dense | 1.56/1.83 | 1.41/1.38/1.67/1.88/4.83 | 1.94/3.24/829.7 → 1.85/3.24/829.7 | 1/0/313/30115/3.01 | 120.5/43.52 | 135/4 |
| 10000/compact | dense | 0.32/0.48 | 0.28/0.25/0.29/0.38/0.96 | 1.83/3.24/836.5 → 1.94/3.24/836.5 | 1/0/8766/20874/2.09 | 3.07/1.56 | 32/2 |
| 10000/islands | sparse | 0.73/0.78 | 0.74/0.67/1.00/1.17/1.62 | 1.89/3.25/846.0 → 2.05/3.25/846.0 | 1/0/821/27535/2.75 | 55.24/21.63 | 54/3 |
| 10000/global | dense | 0.30/0.41 | 0.30/0.25/0.38/0.50/3.04 | 1.69/3.20/795.6 → 1.66/3.20/795.5 | 1/0/5388/10524/1.05 | 2.88/1.23 | 32/2 |
| 10000/overlap | dense | 135.53/488.39 | 130.32/121.25/193.75/217.17/242.88 | 2.17/3.24/828.4 → 1.82/3.24/828.3 | 1/0/9/29052/2.9 | 10000.0/9521.0 | 34353/18 |
| 10000/skew | dense | 0.60/1.21 | 0.50/0.46/0.54/0.62/5.62 | 1.73/3.25/844.7 → 1.71/3.25/844.7 | 1/0/3559/28692/2.87 | 28.96/3.45 | 74/3 |
| 10000/mixed | dense | 0.29/0.46 | 0.27/0.21/0.29/0.38/0.42 | 1.60/3.20/795.6 → 1.53/3.20/795.5 | 1/0/6679/10921/1.09 | 2.1/1.1 | 32/2 |
| 10000/extreme | dense | 0.28/0.45 | 0.27/0.21/0.29/0.38/0.50 | 1.58/3.20/795.6 → 1.55/3.20/795.5 | 1/0/6553/11037/1.1 | 2.28/1.13 | 32/2 |
| 10000/caps | levels | 0.59/1.32 | 0.56/0.50/0.62/0.71/0.88 | 1.83/3.79/758.9 → 1.80/3.79/758.9 | 2/0/2544/10149/1.01 | 19.58/12.62 | 80/4 |
| 100000/standard | dense | 11.36/17.77 | 10.28/10.38/11.38/13.29/17.46 | 20.89/41.38/7702.8 → 20.07/41.38/7702.8 | 1/0/324/301759/3.02 | 1197.0/430.2 | 1383/14 |
| 100000/mixed | dense | 0.44/0.66 | 0.35/0.29/0.42/0.50/5.25 | 18.27/36.33/8029.1 → 16.62/36.33/8029.1 | 1/0/75029/139797/1.4 | 2.36/1.22 | 33/2 |
| 1000000/standard | dense | 116.62/193.51 | 113.86/115.92/129.88/140.17/162.79 | 283.17/438.67/79399.8 → 276.67/438.60/79399.8 | 1/0/484/3733967/3.73 | 9591.0/3899.0 | 13905/121 |
| 1000000/mixed | dense | 0.84/1.26 | 0.80/0.83/1.21/1.33/1.54 | 273.58/392.84/83993.5 → 245.53/392.88/83993.5 | 1/0/957531/3275645/3.28 | 4.25/1.97 | 65/4 |

## Small directories

Median of three 100,000-query passes. Hit and signed-cap miss means in ns. Signed misses aim at the far side of the sphere. Build µs and live bytes are for hits. The 1 and 12 controls scan, and the 512 control already uses a grid.

| N | Plan | Prior → hit | Prior → miss | Build µs | Live B | Work | B/allocs |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | direct | 210.5 → 212.6 | — | 4.75 → 5.67 | 672 → 672 | 1.0/1.0 | 32/2 |
| 12 | direct | 258.9 → 262.6 | — | 11.5 → 7.83 | 1584 → 1584 | 12.0/12.0 | 32/2 |
| 13 | tiny | 278.3 → 264.1 | 163.2 → 157.2 | 26.54 → 11.25 | 1912 → 1840 | 1.61/1.61 | 32/2 |
| 16 | tiny | 282.3 → 262.3 | — | 8.71 → 11.92 | 1928 → 1856 | 1.46/1.46 | 32/2 |
| 24 | tiny | 291.8 → 273.8 | 173.0 → 155.6 | 11.38 → 10.88 | 2888 → 2816 | 2.21/2.21 | 32/2 |
| 32 | tiny | 299.6 → 274.9 | 165.0 → 156.1 | 19.58 → 14.67 | 3240 → 2880 | 2.76/2.76 | 32/2 |
| 48 | tiny | 302.4 → 284.2 | 174.2 → 161.2 | 44.92 → 19.62 | 5160 → 4928 | 3.96/3.96 | 32/2 |
| 64 | tiny | 305.2 → 296.1 | 167.3 → 156.6 | 28.33 → 23.42 | 5864 → 5056 | 4.99/4.99 | 32/2 |
| 96 | sparse | 312.0 → 281.6 | 179.4 → 155.1 | 39.38 → 36.75 | 9704 → 9520 | 9.67/1.62 | 32/2 |
| 128 | sparse | 322.6 → 277.8 | 211.4 → 165.3 | 62.25 → 41.71 | 11112 → 10336 | 4.67/1.22 | 32/2 |
| 192 | dense | 323.9 → 265.7 | 229.3 → 164.1 | 86.79 → 59.58 | 18792 → 18560 | 2.13/1.05 | 32/2 |
| 255 | dense | 328.5 → 264.5 | 256.9 → 170.3 | 122.79 → 59.08 | 21864 → 19584 | 1.79/1.08 | 32/2 |
| 256 | cells | 335.6 → 291.6 | 188.7 → 184.9 | 126.54 → 87.5 | 21864 → 20048 | 7.75/1.64 | 32/2 |
| 512 | dense | 267.0 → 258.7 | 193.8 → 195.0 | 106.67 → 105.54 | 38144 → 38144 | 2.09/1.1 | 32/2 |

## Page boundaries

The paired boundary pass used 1,024 iterations. At 10M the first pass varied from 1.48 to 1.52 µs, so both modes were repeated for 50,000 iterations on the same 1,024-point bank. The final auto column uses 50,000 iterations throughout. The 8,388,607 control is an ordinary grid. Build columns give ms/allocated MB/peak MB/live kB/objects.

| N | Paired prior/new | Auto mean/p50/p95/p99/p99.9 | Prior build | Auto build | Counts | Work | B/allocs |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 8388607 | 0.99/0.85 | 0.38/0.29/0.58/1.00/6.12 | 3769.97/3524.82/3524.82/727180.1/65683 | 3456.91/3524.82/3524.82/727180.0/65683 | 1/0/7554609/19422974/2.31 | 3.19/1.55 | 39/2 |
| 8388608 | 1.50/0.96 | 0.41/0.33/0.46/0.96/1.75 | 23035.40/4238.93/4238.93/781460.0/65722 | 3034.20/3510.04/3510.04/712393.8/65689 | 0/2/7095907/15716825/1.87 | 4.64/1.79 | 38/2 |
| 8388609 | 1.38/0.90 | 0.40/0.33/0.46/0.96/1.58 | 23668.26/4238.94/4238.94/781468.2/65722 | 3070.68/3510.05/3510.05/712402.0/65689 | 0/2/7096106/15717212/1.87 | 4.78/1.78 | 38/2 |
| 10000000 | 0.87/0.46 | 0.39/0.33/0.46/0.96/1.54 | 27637.16/4937.85/4937.85/931578.4/65724 | 3675.64/4231.24/4231.24/884786.3/65691 | 0/2/8596267/19674478/1.97 | 4.86/1.79 | 39/2 |

## Fallback matrix

10,000 rows and three passes. After the 1,024-request screen the affected cases ran for 2,048 requests and the three memory limits for 4,096. Standalone and the short equality probes (mixed, dispersed, clustered and overlap) use one condition. Long and restricted All, shared and chain batches use 100. World suffixes are per thousand. Partial covers 10% at 14,000 km. Signed uses 12,000 km throughout. Hybrid and combined have the same plan whenever the directory or anchor fits.

| Layout | Prior → plan | Prior mean/p99 | Hybrid mean | Combined mean/p50/p95/p99/p99.9 | Speedup | B/allocs prior → new |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| regional | bvh → global | 14.75/22.75 | 4.21 | 4.05/3.62/6.00/7.71/28.92 | 3.64× | 1040/8 → 1040/8 |
| remote | bvh → global | 8.22/13.12 | 1.64 | 1.65/1.50/1.83/2.96/6.21 | 4.98× | 528/7 → 528/7 |
| linear | bvh → global | 6.50/7.21 | 1.46 | 1.49/1.42/1.62/1.79/5.42 | 4.38× | 528/7 → 528/7 |
| empty | bvh → global | 4.60/4.67 | 0.49 | 0.46/0.42/0.46/0.50/0.58 | 9.91× | 0/0 → 0/0 |
| compact | bvh → global | 8.05/10.62 | 1.45 | 1.51/1.46/1.62/1.75/3.96 | 5.33× | 528/7 → 528/7 |
| identical | bvh → global | 149.79/279.33 | 35.44 | 35.32/34.96/36.21/39.33/50.21 | 4.24× | 34353/18 → 1152/2 |
| outliers | bvh → global | 14.79/22.83 | 4.48 | 4.37/3.62/7.46/7.71/28.88 | 3.39× | 1040/8 → 1040/8 |
| polar | bvh → global | 15.51/34.58 | 4.59 | 4.47/3.58/7.46/7.67/32.25 | 3.47× | 1040/8 → 1040/8 |
| islands | bvh → global | 8.00/12.96 | 4.16 | 3.98/3.58/6.75/7.71/26.92 | 2.01× | 974/7 → 974/7 |
| world1 | levels → levels | 0.49/0.71 | 0.48 | 0.48/0.46/0.50/0.58/0.75 | 1.02× | 80/4 → 80/4 |
| world10 | bvh → global | 8.19/9.54 | 1.48 | 1.47/1.42/1.54/1.75/6.88 | 5.56× | 528/7 → 528/7 |
| world100 | bvh → global | 87.03/138.25 | 3.36 | 3.46/2.96/4.42/9.46/59.75 | 25.17× | 6544/11 → 4667/2 |
| world500 | bvh → global | 473.87/629.62 | 19.30 | 19.78/18.67/22.29/31.67/99.38 | 23.95× | 34354/18 → 5224/2 |
| world1000 | bvh → global | 472.70/634.38 | 35.32 | 35.87/35.62/36.38/41.54/56.54 | 13.18× | 34353/18 → 1152/2 |
| partial | bvh → global | 87.34/124.62 | 16.32 | 15.30/12.67/21.38/32.12/70.88 | 5.71× | 6544/11 → 6544/11 |
| signed | bvh → global | 451.64/609.71 | 150.52 | 150.09/139.54/227.62/263.33/345.25 | 3.01× | 34353/18 → 34353/18 |
| mixed | bvh → direct | 1.28/1.46 | 1.14 | 1.12/1.08/1.17/1.25/1.29 | 1.15× | 0/0 → 0/0 |
| cm | bvh → global | 8.60/11.83 | 1.56 | 1.50/1.42/1.67/1.88/5.42 | 5.72× | 528/7 → 528/7 |
| dispersed | bvh → direct | 1.25/1.38 | 1.12 | 1.17/1.12/1.21/1.25/1.33 | 1.07× | 0/0 → 0/0 |
| clustered | bvh → direct | 1.24/1.38 | 1.19 | 1.14/1.08/1.17/1.25/1.38 | 1.09× | 0/0 → 0/0 |
| overlap | bvh → direct | 1.30/1.46 | 1.22 | 1.22/1.17/1.25/1.29/1.46 | 1.07× | 0/0 → 0/0 |
| short | bvh → direct | 16.02/18.71 | 15.54 | 15.60/15.46/16.12/16.92/30.62 | 1.03× | 0/0 → 0/0 |
| medium | bvh → direct | 65.29/79.08 | 60.39 | 60.63/60.21/65.79/69.50/99.88 | 1.08× | 0/0 → 0/0 |
| long | bvh → cells | 107.76/123.79 | 97.96 | 98.90/98.62/105.17/114.33/143.54 | 1.09× | 0/0 → 0/0 |
| tiers | bvh → levels | 108.16/130.88 | 104.05 | 104.33/104.25/110.46/122.00/148.29 | 1.04× | 0/0 → 0/0 |
| full | dense → dense | 67.68/110.04 | 65.46 | 67.33/62.00/90.50/104.62/179.83 | 1.01× | 24336/1204 → 24336/1204 |
| nested | bvh → direct | 448.17/519.04 | 437.10 | 436.96/435.79/466.88/496.33/549.29 | 1.03× | 0/0 → 0/0 |
| inspect | bvh → cells | 57.28/65.92 | 55.31 | 56.00/55.67/60.29/66.21/88.17 | 1.02× | 121/7 → 121/7 |
| exclude | bvh → cells | 47.25/67.79 | 43.81 | 43.98/40.54/60.79/64.25/125.00 | 1.07× | 7741/449 → 7741/449 |
| wild | bvh → direct | 69.78/89.58 | 52.55 | 52.49/52.00/56.75/64.50/95.42 | 1.33× | 0/0 → 0/0 |
| limited | bvh → cells | 105.69/125.88 | 95.89 | 95.80/95.08/98.50/103.46/124.38 | 1.10× | 0/0 → 0/0 |
| tight | bvh → cells | 106.44/127.46 | 95.67 | 96.02/95.17/98.33/102.17/127.21 | 1.11× | 0/0 → 0/0 |
| loose | bvh → cells | 105.23/122.79 | 95.41 | 95.80/95.08/97.75/101.88/130.62 | 1.10× | 0/0 → 0/0 |
| shared | levels → levels | 5.45/5.58 | 5.45 | 5.46/5.38/5.46/5.62/6.04 | 1.00× | 0/0 → 0/0 |
| chains | bvh → global | 598.05/710.96 | 157.30 | 155.12/150.92/180.75/248.96/311.50 | 3.86× | 8000/400 → 8000/400 |
| cluster groups | bvh → direct | 231.66/261.67 | 181.24 | 181.23/179.67/205.83/210.50/217.71 | 1.28× | 0/0 → 0/0 |
| scatter groups | bvh → direct | 150.52/185.71 | 132.20 | 133.80/131.79/138.79/151.21/208.83 | 1.12× | 0/0 → 0/0 |
| radii groups | bvh → direct | 171.91/185.21 | 123.97 | 123.94/122.67/134.17/140.42/155.50 | 1.39× | 0/0 → 0/0 |
| blocks groups | bvh → direct | 68.22/78.04 | 56.31 | 57.02/56.92/63.71/71.79/112.96 | 1.20× | 0/0 → 0/0 |
| mixed groups | bvh → direct | 322.31/352.71 | 315.06 | 311.43/309.92/334.04/338.88/361.50 | 1.03× | 0/0 → 0/0 |

Build ms / allocated MB / peak MB / retained kB / objects. Group fixtures use 16,384 rows. Counts exclude separate global IDs and residuals.

| Layout | Prior build | Combined build | Work prior → new | Counts | World/residual | Prepared keys |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| regional | 12.93/4.59/4.59/893.5/236 | 4.68/4.16/4.16/846.1/250 | 1844.0/1844.0 → 103.4/101.7 | 0/1/8857/22943/2.29 | 100/100 | 0 |
| remote | 11.95/4.54/4.54/893.5/212 | 4.86/4.15/4.15/814.4/225 | 962.7/962.7 → 10.92/2.31 | 0/1/2928/13397/1.34 | 100/0 | 0 |
| linear | 5.03/4.52/4.52/893.5/212 | 4.31/4.05/4.05/804.1/218 | 984.0/984.0 → 1.3/0.99 | 0/1/9058/10453/1.04 | 100/0 | 0 |
| empty | 11.93/4.59/4.59/893.5/212 | 4.69/4.16/4.16/845.7/211 | 958.0/958.0 → 100.0/100.0 | 0/1/9001/23316/2.33 | 0/100 | 0 |
| compact | 12.66/4.59/4.59/893.5/212 | 4.96/4.16/4.16/845.1/218 | 968.8/968.8 → 3.6/1.69 | 0/1/9001/23316/2.33 | 100/0 | 0 |
| identical | 4.26/4.32/4.32/893.5/207 | 3.16/3.78/3.78/714.0/230 | 10000.0/10000.0 → 1.0/1.0 | 0/0/0/0/0.0 | 100/0 | 0 |
| outliers | 12.00/4.59/4.59/893.5/227 | 4.63/4.16/4.16/846.1/241 | 1844.0/1844.0 → 103.4/101.7 | 0/1/8857/22943/2.29 | 100/100 | 0 |
| polar | 11.60/4.56/4.56/893.5/236 | 4.32/4.09/4.09/805.2/250 | 1773.0/1773.0 → 103.5/101.3 | 0/1/5406/13671/1.37 | 100/100 | 0 |
| islands | 10.61/4.53/4.53/893.5/243 | 4.44/4.30/4.30/862.5/270 | 836.2/836.2 → 107.3/101.7 | 0/1/2283/10656/1.07 | 100/100 | 0 |
| world1 | 1.78/3.79/3.79/757.5/162 | 1.79/3.79/3.79/757.5/162 | 15.09/11.24 → 15.09/11.24 | 1/0/2501/10043/1.0 | 0/0 | 0 |
| world10 | 12.66/4.54/4.54/893.5/212 | 4.41/4.05/4.05/787.7/218 | 956.0/956.0 → 2.18/1.06 | 0/1/6288/10005/1.0 | 100/0 | 0 |
| world100 | 12.37/4.55/4.55/893.5/232 | 4.16/4.06/4.06/790.2/242 | 6289.0/6289.0 → 1.95/0.98 | 0/1/5742/9088/0.91 | 1000/0 | 0 |
| world500 | 12.04/4.48/4.48/893.5/250 | 3.44/3.98/3.98/754.7/265 | 9980.0/9980.0 → 1.59/0.59 | 0/1/3217/5038/0.5 | 5000/0 | 0 |
| world1000 | 10.71/4.39/4.39/893.5/229 | 2.05/3.85/3.85/713.6/240 | 10000.0/10000.0 → 0.0/0.0 | 0/0/0/0/0.0 | 10000/0 | 0 |
| partial | 12.16/4.55/4.55/893.5/232 | 4.09/4.08/4.08/797.6/235 | 6471.0/6471.0 → 1002.0/1001.0 | 0/1/5753/9082/0.91 | 0/1000 | 0 |
| signed | 10.38/4.39/4.39/893.5/229 | 2.14/4.18/4.18/803.5/235 | 10000.0/10000.0 → 10000.0/10000.0 | 0/0/0/0/0.0 | 0/10000 | 0 |
| mixed | 10.81/4.57/4.57/929.1/3317 | 2.03/4.00/4.00/841.0/3307 | 294.7/294.7 → 10000.0/10000.0 | 0/0/0/0/0.0 | 0/0 | 128 |
| cm | 12.83/4.54/4.54/893.5/212 | 4.51/4.05/4.05/787.7/218 | 967.1/967.1 → 2.14/1.05 | 0/1/6311/9900/0.99 | 100/0 | 0 |
| dispersed | 10.69/4.57/4.57/929.1/3317 | 2.21/4.00/4.00/841.0/3307 | 9.79/9.79 → 10000.0/10000.0 | 0/0/0/0/0.0 | 0/0 | 128 |
| clustered | 6.46/4.57/4.57/929.1/3317 | 2.12/4.00/4.00/841.0/3307 | 19.26/19.26 → 10000.0/10000.0 | 0/0/0/0/0.0 | 0/0 | 128 |
| overlap | 10.65/4.57/4.57/929.1/3317 | 2.08/4.00/4.00/841.0/3307 | 10000.0/10000.0 → 10000.0/10000.0 | 0/0/0/0/0.0 | 0/0 | 128 |
| short | 10.71/3.92/3.92/1012.1/2506 | 2.07/3.44/3.44/823.7/2495 | 9.78/9.78 → 10000.0/10000.0 | 0/0/0/0/0.0 | 0/0 | 0 |
| medium | 10.64/4.49/4.49/898.1/2116 | 2.23/3.90/3.90/801.9/2106 | 9.78/9.78 → 10000.0/10000.0 | 0/0/0/0/0.0 | 0/0 | 78 |
| long | 10.55/4.44/4.44/882.4/504 | 2.40/3.93/3.93/859.5/499 | 9.78/9.78 → 1.99/1.05 | 0/1/6397/10112/1.01 | 0/0 | 10 |
| tiers | 10.36/4.44/4.44/882.4/504 | 2.70/4.41/4.41/813.1/505 | 37.4/37.4 → 23.14/7.38 | 2/0/2604/16236/1.62 | 0/0 | 10 |
| full | 2.19/3.23/3.23/788.0/222 | 2.21/3.23/3.23/788.0/222 | 1.99/1.05 → 1.99/1.05 | 1/0/6397/10112/1.01 | 0/0 | 0 |
| nested | 11.23/4.65/4.65/954.2/3441 | 2.54/4.09/4.09/880.5/3431 | 9.78/9.78 → 10000.0/10000.0 | 0/0/0/0/0.0 | 0/0 | 128 |
| inspect | 10.94/4.58/4.58/929.7/3348 | 2.62/4.03/4.03/864.5/3341 | 9.78/9.78 → 1.99/1.05 | 0/1/6397/10112/1.01 | 0/0 | 128 |
| exclude | 10.88/3.96/3.96/983.6/3402 | 2.73/3.55/3.55/877.4/3396 | 9.78/9.78 → 1.99/1.05 | 0/1/6397/10112/1.01 | 0/0 | 0 |
| wild | 10.61/4.55/4.55/901.0/3329 | 2.39/3.99/3.99/835.5/3319 | 9.58/9.58 → 9863.0/9863.0 | 0/0/0/0/0.0 | 0/0 | 128 |
| limited | 10.33/3.94/3.94/958.4/4221 | 2.48/3.53/3.53/852.2/4215 | 9.78/9.78 → 1.99/1.05 | 0/1/6397/10112/1.01 | 0/0 | 0 |
| tight | 10.28/3.94/3.94/958.4/4221 | 2.44/3.53/3.53/852.2/4215 | 9.78/9.78 → 1.99/1.05 | 0/1/6397/10112/1.01 | 0/0 | 0 |
| loose | 10.32/3.94/3.94/958.4/4221 | 2.43/3.53/3.53/852.2/4215 | 9.78/9.78 → 1.99/1.05 | 0/1/6397/10112/1.01 | 0/0 | 0 |
| shared | 1.27/2.60/2.60/119.7/126 | 1.26/2.60/2.60/119.7/126 | 5.99/5.99 → 5.99/5.99 | 1/0/734/734/1.47 | 0/0 | 0 |
| chains | 13.27/5.62/5.62/731.8/212 | 4.77/5.14/5.14/626.6/211 | 966.9/966.9 → 102.0/101.0 | 0/1/6293/10007/1.0 | 0/100 | 0 |
| cluster groups | 10.73/7.86/7.86/1464.4/1910 | 3.30/6.62/6.62/1247.6/1899 | 197.2/197.2 → 16384.0/16384.0 | 0/0/0/0/0.0 | 0/0 | 64 |
| scatter groups | 7.63/7.86/7.86/1464.4/1910 | 3.37/6.61/6.61/1244.5/1898 | 8.5/8.5 → 16384.0/16384.0 | 0/0/0/0/0.0 | 0/0 | 64 |
| radii groups | 10.87/7.86/7.86/1464.4/1910 | 3.44/6.62/6.62/1247.6/1899 | 3151.0/3151.0 → 16384.0/16384.0 | 0/0/0/0/0.0 | 0/0 | 64 |
| blocks groups | 10.34/7.82/7.82/1420.6/1911 | 3.36/6.63/6.63/1256.8/1899 | 215.0/215.0 → 16384.0/16384.0 | 0/0/0/0/0.0 | 0/0 | 64 |
| mixed groups | 15.06/8.41/8.41/1594.5/3216 | 8.53/7.22/7.22/1430.7/3204 | 198.8/198.8 → 15917.0/15917.0 | 0/0/0/0/0.0 | 0/0 | 64 |

## Isolated changes

One change at a time with the historical fallback enabled. Each cell gives plan, mean µs and build ms/allocated MB/live kB. The 256-iteration screening pass preceded the in-place Build changes. Small uses the early direct screen. Groups use three 1,024-iteration passes. The groups switch disables independent funding, and unpacked disables physical grouping.

| Input | Switch | Baseline | Isolated | Combined |
| :--- | ---: | ---: | ---: | ---: |
| mixed | levels | bvh 1.18 · 10.40/4.57/929.1 | levels 1.26 · 2.58/4.47/849.7 | direct 1.38 · 1.99/4.48/841.1 |
| short | anchor | bvh 17.23 · 10.74/3.92/1012.1 | direct 15.13 · 1.89/3.35/823.8 | direct 15.13 · 1.99/3.92/823.8 |
| medium | anchor | bvh 63.10 · 10.39/4.49/898.1 | direct 66.83 · 1.89/3.75/734.5 | direct 58.66 · 2.09/4.39/801.9 |
| long | cells | bvh 104.78 · 10.57/4.44/882.4 | cells 105.54 · 2.19/3.79/804.6 | cells 98.77 · 2.33/4.41/859.6 |
| remote | global | bvh 7.87 · 11.62/4.54/893.5 | bvh 7.98 · 11.75/5.09/893.5 | global 1.54 · 4.79/4.68/814.4 |
| world100 | global | bvh 89.39 · 12.16/4.55/893.5 | global 3.62 · 4.16/4.54/790.2 | global 4.58 · 4.19/4.54/790.2 |
| partial | global | bvh 89.38 · 12.09/4.55/893.5 | global 15.49 · 4.05/4.56/797.6 | global 15.37 · 4.10/4.56/797.6 |
| signed | global | bvh 451.05 · 10.51/4.39/893.5 | global 146.90 · 1.97/4.18/803.6 | global 146.83 · 1.95/4.18/803.6 |
| islands | global | bvh 7.04 · 10.85/4.53/893.5 | bvh 6.89 · 10.82/5.08/893.5 | global 3.27 · 4.71/4.82/862.5 |
| exclude | cells | bvh 42.87 · 10.80/3.96/983.6 | cells 38.70 · 2.41/3.47/877.5 | cells 38.85 · 2.53/4.03/877.5 |
| inspect | widen | bvh 55.99 · 10.74/4.58/929.7 | cells 62.36 · 2.34/3.93/843.2 | cells 53.97 · 2.51/4.51/864.5 |
| limited | limited | bvh 107.42 · 10.46/3.94/958.4 | cells 112.28 · 2.49/3.45/852.3 | cells 108.75 · 2.54/3.45/852.3 |
| tight | limited | bvh 112.16 · 11.04/3.94/958.4 | cells 111.00 · 2.55/3.45/852.3 | cells 108.81 · 2.37/3.45/852.3 |
| loose | limited | bvh 110.89 · 10.62/3.94/958.4 | cells 109.17 · 2.44/3.45/852.3 | cells 108.89 · 2.40/3.45/852.3 |
| shared | bvh | levels 5.51 · 1.40/2.60/119.7 | bvh 195.97 · 5.62/2.76/731.7 | levels 5.60 · 1.28/2.60/119.7 |
| chains | global | bvh 557.70 · 12.82/5.62/731.7 | global 135.63 · 4.65/5.66/626.6 | global 135.57 · 4.68/5.66/626.6 |
| tiers | levels | bvh 107.96 · 9.76/4.44/882.4 | levels 106.71 · 2.54/4.41/800.5 | levels 106.36 · 2.58/4.58/800.5 |
| cluster | groups | bvh 231.66 · 10.73/7.86/1464.4 | direct 234.07 · 3.16/6.52/1151.1 | direct 181.23 · 3.30/6.62/1247.6 |
| radii | groups | bvh 171.91 · 10.87/7.86/1464.4 | direct 174.51 · 3.30/6.52/1151.1 | direct 123.94 · 3.44/6.62/1247.6 |
| mixed | groups | bvh 322.31 · 15.06/8.41/1594.5 | direct 346.64 · 8.59/7.06/1266.9 | direct 311.43 · 8.53/7.22/1430.7 |
| cluster | unpacked | bvh 231.66 · 10.73/7.86/1464.4 | direct 192.60 · 3.13/6.49/1247.6 | direct 181.23 · 3.30/6.62/1247.6 |
| radii | unpacked | bvh 171.91 · 10.87/7.86/1464.4 | direct 128.92 · 3.28/6.49/1247.6 | direct 123.94 · 3.44/6.62/1247.6 |
| mixed | unpacked | bvh 322.31 · 15.06/8.41/1594.5 | direct 313.40 · 8.40/7.09/1430.7 | direct 311.43 · 8.53/7.22/1430.7 |
| 32 | scan | bvh 0.26 · 0.01/0.01/3.2 | direct 0.30 · 0.01/0.01/2.7 | direct 0.30 · 0.01/0.01/2.7 |
| 96 | scan | bvh 0.29 · 0.04/0.02/9.7 | direct 0.44 · 0.02/0.02/8.6 | direct 0.45 · 0.03/0.02/8.6 |
| 96 | cells | bvh 0.29 · 0.04/0.02/9.7 | bvh 0.29 · 0.14/0.02/9.7 | direct 0.45 · 0.03/0.02/8.6 |
| 192 | widen | bvh 0.31 · 0.08/0.05/18.8 | cells 0.25 · 0.05/0.04/18.7 | cells 0.26 · 0.04/0.04/18.7 |

## Search controls

Median ns/op across alternating baseline/candidate runs in ABBAAB order. Equality used 150 ms, other synthetic controls 200 ms. The two small All cases and high-cardinality equality showed outliers in the original 1,000-iteration screen. Per-operation byte counts can include amortized setup.

| Control | Prior ns | New ns | Prior B/allocs | New B/allocs |
| :--- | ---: | ---: | ---: | ---: |
| Eq/LowCardinality/Hit | 359.9 | 356.1 | 304/5 | 304/5 |
| Eq/LowCardinality/Miss | 285.6 | 283.0 | 272/3 | 272/3 |
| Eq/HighCardinality/Hit | 561.2 | 564.1 | 272/3 | 272/3 |
| Eq/HighCardinality/Miss | 269.3 | 278.4 | 272/3 | 272/3 |
| Eq/Wildcard | 34767.0 | 35189.0 | 1168/3 | 1168/3 |
| AdaptiveBatch/Source32/Remain32/repeat/16 | 3468.0 | 3474.0 | 0/0 | 0/0 |
| AdaptiveBatch/Source32/Remain32/range-narrow/16 | 1990.0 | 2035.0 | 0/0 | 0/0 |
| AdaptiveBatch/Source64/Remain64/repeat/16 | 5007.0 | 5061.0 | 0/0 | 0/0 |
| AdaptiveBatch/Source64/Remain64/range-narrow/16 | 2459.0 | 2503.0 | 0/0 | 0/0 |
| BatchEqualityReuse/Batch=1 | 1867711.0 | 1894017.0 | 2550792/1405 | 2550791/1405 |
| BatchCompareByReuse/Repeat/Batch=100 | 1824227.0 | 1841528.0 | 146138/208 | 146142/208 |
| BatchBetweenReuse/Repeat/Batch=100 | 8221.0 | 8238.0 | 8251/4 | 8251/4 |
| GeoSearch/1000 | 209.7 | 209.3 | 32/2 | 32/2 |
| GeoSearch/10000 | 594.3 | 586.2 | 144/5 | 144/5 |
| GeoSearch/100000 | 3947.0 | 3948.0 | 1568/15 | 1568/15 |
| GeoSearch/1000000 | 65445.0 | 63208.0 | 14859/124 | 14858/124 |

## Decision and profile evidence

Remove the production tree. Among 35 stress layouts, the hybrid never
needed the last-resort tree. The 10M paired run reduced Build from
27.64 to 4.01 s, retained heap from 931.6 to 884.8 MB, checks from
11.73 to 1.79 and p99 from 1.75 to 1.21 µs. Each page can require another lookup
per query. A large residual or complete overlap can still cost linear
time. These measurements do not prove dominance on unseen distributions.

The production choice stays single Exact for uniform and houses, and
independent levels for the other six. Shared BVH can use less memory
at cap 50 (758 vs 907 kB) but checks 11.21 shapes versus 4.41 on uniform.
It uses more memory on balanced and checks 1,511 versus 655. Alternating
runs on mixed put UUID at 11.99/11.88 µs and cap 50 at 13.36/12.99 µs.
Do not attribute single-pass differences to a new House plan. Cap 200
ranged from 12.86 to 15.15 µs on the same candidate path. The one-point
rotation control ranged from 12.92 to 22.07 µs on baseline and 13.50
to 24.65 µs on candidate in four additional BAABBAAB runs. No change
to the production eligibility model or the reported hit rate was intended.

Profile with the same filters, `-cpuprofile`, `-memprofile` and
`-memprofilerate=16384` (32768 for House). Inspect `go tool pprof -top`
and `-alloc_space`. Temporary checkpoints below use the first 16 hex digits
of SHA-256 over concatenated default non-test Go sources in filename order.
The final production diff from `git diff --cached -- '*.go' ':!*test.go'`
is `e3fc7c54ba3f0118ebd5af824fdeb1b36a48c3025248a9a0446856b041705f14`.

* Direct through 96 (4176318bd1de1054) spent about 450 ns on a hit. Masking and the third-axis miss test brought signed misses at 48 from about 246 to 161 ns. An unfiltered 1% large positive tail caused 9,900 checks. Splitting it reduced this to about 102. Widening sparse frames before falling back to dense avoided a collapsed remote grid. Precomputing the identical union reduced 242 to 35 µs.
* The early group trial (8483513abaab5fd7) bypassed a prepared 256-ID posting and rose from 176 to 8,553 µs. In the 512-iteration profile equality membership accounted for 62.9% cumulative and Roaring binary search for 43.4% flat. Keeping the anchor and funding projections independently (a2efda36b43f2264) restored 125 µs.
* The 256-iteration ablation matrix used 3a587a92422499a6, before extracting the test reference. A dynamic output call (3654fa90213982ea) then made the 2 KiB point vector escape. House mixed allocated 2,048 B per request and onePoint sampled 19.92 MB across 10,000 calls. Passing runs back to the caller restored zero B/op (b4452833e62b14d6). TestCoverStack guards that property.
* Four 4,096-query regional and exclusion profiles localized transient copies to split and packCoverGroups. Partitioning in place (72be27efbdfd1d57) reduced regional Build allocation from 4.68 to 4.16 MB. In partial this disturbed Roaring insertion order. At 12,000 iterations binary search took 28.3% flat and memmove 7.5%. Sorting residual offsets by logical ID (00042c34d7aa3bf7) cut array insertion from 330 to 20 ms cumulative and the profiled request from 50.06 to 16.67 µs.
* Tiers uses 1,024-ID postings, 30 m and 1 km. Reserving a quarter for group preparation restored 10 prepared keys from seven. The 12,000-request profiles improved from 110.02 to 103.55 µs. Build profiles showed level assignment and permutation arrays. Reserving the finest bucket and using 32-bit destinations (0becdc14882dd533) cut allocations from 4.59 to 4.41 MB against 4.44 MB before replacement.
* Under limits the 14,000-iteration profile spent over half its samples checking IDs. Unpacked cells took 114.70 vs 110.09 µs with the tree. Physical grouping alone (0bb73cdd6b753813) brought this to 95.86 vs 110.55 µs. The packed run spent 250 vs 420 ms cumulatively in geoTree.matches. Coarse posting order affects locality only. The original filter still verifies membership.

The differential tests compare ordered IDs, repeated owners, nonempty
destinations, invalid points, boundaries, pagination, constrained plans,
nested rules, exclusions and inspections. The wide run checks a full
independent scan on the first query. Smaller synthetic cases check up to
32 banks of conditions. House profiles check 64 requests before timing
and use a separate full-stream oracle in the gated tests. Reverting the
change restores prior planning without data migration.

The separate `ruleix_exactgrid` experiment retains its original mask slice.
On 64-bit platforms its posting occupies 56 bytes, including the 24-byte
slice header. The ordinary posting still occupies 32 bytes. Verify both
with `go test ./...` and `go test -tags ruleix_exactgrid ./...`.
