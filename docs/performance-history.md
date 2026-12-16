# Performance history
[v0.11.0 vs v0.10.15 and v0.10.1](release-0.11.0.md) compares ordered Search, forced Local, Build and Rebuild through ten million rows. [Build sizing against 6d26df46](build-and-local-lookup.md#build-sizing) covers UUIDs, house radii, 10M circles, rebuilds with a live predecessor, forecast errors, heap samples and Search tails. [Incremental index construction](build-and-local-lookup.md#incremental-index-construction) compares both public build APIs with b4d85c39.
[BVH removal](geo-cover.md) versus ec819556 preserved House Exact and reduced 10M Build from 27.64 to 4.01 s and live heap from 932 to 885 MB in the paired screen. [Independent Exact levels](independent-levels.md) versus 1b537635 took 117.12 vs 321.29 µs on balanced House, 50.69 vs 67.81 ms to build and 673 vs 2,139 kB live. Uniform stayed single-level. [Shared geographic search](shared-geo-search.md) versus a6dea51b at limit 50 took 12.72 µs per mixed request versus 502.34 µs previously and 12.53 µs for UUID, retaining 0.907 MB versus 2.134 MB previously and 1.857 MB for UUID. [Equal-output House comparison](production-public-benchmark.md#house-radius) on d9a25a09 preserves all 96,630 links. At cap 50 adaptive retains BVH, while forced reuse with interning takes about 14 µs and 758 kB. Earlier expanded-coverage results follow. [Shared radius postings versus 81682976](geo-postings.md) cut mixed Search at 50 residents from 319.09 to 25.85 µs and live heap from 1,266 to 310 kB. The earlier House radius run on 1a05ec28 measures multiple homes per modifier. At 50 residents per home mixed Search took 315.57 µs vs 12.43 µs for UUID, Build 30.44 vs 121.45 ms, retained heap 1.27 vs 1.86 MB. [All equality intersections against 76aff187](all-intersections.md) cover both production workloads, Wide and Geo Dispatch, and 10M rows. Mixed UUID and Store Radius median means fell from 14.31/56.48 to 12.23/25.35 µs with zero Search allocations. Radius Build was 1.968 to 2.072 ms in the 12x probe. [Multiword All checkpoint against ccae5495](search-batch.md#multiword-measurements) and [prepared groups against d27ef12d](prepared-groups.md#measurements). [One radius per store](production-public-benchmark.md#one-radius-per-store) compares the same dump and public requests across two eligibility models. [Adaptive order vs 78fab1e2](all-batch-order.md#production-controls) measures both independently. [Spatial indexes vs 3c0dc627](geo-grid.md#measurement-protocol) compares both grids, BVH and Build-time selection. [Exact spatial keys vs 7eea03f1](geo-exact.md) compares standalone, batch and production workloads.
This registry compares release and experimental checkpoints. Git preserves raw output and one-off harnesses at the named revisions. Until an aggregate release benchmark exists, the changelog must avoid overall speed claims. Once defined, record it here for each release and link from the changelog. The [2026-12-04 compact ordered-posting comparison](ordered-small-postings.md) records exact release-based checkpoints, paired CPU/allocation/live-heap profiles and 5M-row controls; a 14% small-control memory saving was rejected after EQ search regressed from 198.9 to 349.0 ns with added allocations despite mitigation. The [direct native consumer comparison](native-ordered-search.md) separately measures packed singleton/list execution, mixed native/bitmap consumers and five-million-entry controls: packing reduced synthetic distinct-EQ retained heap from 980.51 to 335.51 MB, with 11.7% more cumulative Build allocation; final cache/All corrections and production negative controls remain separately identified.

## Release audit against v0.10.14 (2026-12-15)

Compare remote tag v0.10.14 (e0b52de7) with local main ab4a8875 before release. Apple M1 Max, macOS 26.6.2 arm64, Go 1.27.3, GOMAXPROCS=1, GOGC=100, GOMEMLIMIT=off, shared exclusive benchmark lock. Use the private 96,630-row, 1,447-ID dump identified below. All arrows go from tag to main. Use median process results from six alternating pairs (ABBA three times) unless noted. Workload frequencies are synthetic.

**The short-miss hold on ab4a8875 is resolved at 8252ccec.** The original audit below found slower cleanup on Go 1.27.3 arm64. The [follow-up against the tag and d181d102](production-miss-cause.md#inline-the-empty-node-check-2026-12-15) measured 52.20 / 64.31 / 32.38 ns for reset and 136.00 / 146.25 / 113.65 ns for a single absent customer. The 136-case screen and independent repeats found no confirmed public Search regression against the tag. At 10M rows clean rebuild retained 277.765 / 205.201 / 205.201 MB. See the follow-up for tail uncertainty and sampled peaks. Target-platform runtime performance remains unverified.

Both revisions passed go test ./..., go test -race ./... and go vet ./... with the dump. Main also passed Go 1.24.0 tests, Linux/amd64 cross-compilation and the CI-pinned golangci-lint v2.12.2 with Go 1.24.0 export data. No Linux runtime or live traffic test was performed.

### Public Search

Compile each revision's production Go files and module manifests with the same [public fixtures](experiments/public-production/run.py) from ab4a8875 and the four Go probes in `docs/experiments/release-fixed-20261208` at v0.10.14. Run `-test.run=^TestProduction` and repeat after another Build on the same builder. Scan comparisons passed including range misses. Byte-identical workload and ordered-result digests covered 4,509 requests (186,737 conditions) plus 3,051 boundary requests (116,464 conditions) on each pass.

Run `-test.run=^$ -test.bench='^Benchmark(ProductionBatch|AuditProductionBoundary|RedundantProductionMiss|AfterBuild)$' -test.benchtime=10000x -test.benchmem`. AfterBuild calls benchmarkPublicProductionCase on the second index with the first live, using repeated mixed, identical, zero and intersectzero banks at 1/15/100 conditions. Across 136 cases no median B/op or allocs/op increased. Times below are ns per request. Means include destination reset and clock overhead. Percentiles use individual timed Search calls.

| 100 conditions | Mean | p99 | p99.9 |
| --- | ---: | ---: | ---: |
| Fresh mixed | 13,498.5 → 13,281.5 | 22,791.5 → 22,479.5 | 25,021 → 25,249.5 |
| Fresh broad | 16,607 → 16,431.5 | 23,000 → 22,667 | 54,229 → 50,562.5 |
| Fresh absent customer | 1,366.5 → 1,361 | 1,437.5 → 1,375 | 1,979 → 1,791.5 |
| Fresh empty intersection | 2,834 → 2,763 | 3,041.5 → 2,958 | 3,833 → 3,791.5 |
| Repeated identical | 13,065.5 → 12,955 | 14,438 → 14,395.5 | 19,895.5 → 18,791.5 |
| Repeated mixed after rebuild | 11,116.5 → 10,929 | 19,687.5 → 19,271 | 20,833 → 19,812.5 |

### Short miss regression

Recheck all 19 cases where mean, p99 or p99.9 increased by more than 2% at 10,000 calls. Six independent 60,000-call pairs reproduced six mean increases above 2%. For an absent customer at width 16, mean rose from 408.7 to 430.2 ns, p99 from 417 to 458.5 and p99.9 from 500 to 542. All six means were higher. At 100,000 calls this mean gap narrowed to 405.25 → 413.30 ns. Tail samples are quantized in roughly 42 ns increments. The 42 → 83 ns empty-batch p99.9 occurred in only three of six paired increases. Avoid treating those percentages as reliable tail estimates.

For an independent control, build the original dump once, warm the entire repeated request bank, preallocate 16 output IDs per condition and force GC. Time only a loop resetting destination lengths and calling public Search with bank[i % len(bank)][:width]. No per-request clock. Six alternating 200,000-call pairs measured absent customer/store/slot at width one at 138.9 → 149.2, 231.4 → 243.45 and 270.65 → 280.25 ns. All 18 paired differences were positive. These misses returned no IDs and incurred no per-request allocations.

Six alternating forward/reverse passes across historical commits, absent customer. Timed harness at 100,000 calls, uninterrupted control at 400,000. Median ns per call.

| Width and method | v0.10.14 | 49377d83 | 20d3f42e | 5002d9ed | 736f5693 | ab4a8875 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 timed | 193.10 | 205.85 | 196.45 | 193.10 | 195.85 | 203.95 |
| 1 uninterrupted | 135.55 | 145.20 | 135.10 | 135.55 | 134.65 | 146.60 |
| 5 uninterrupted | 171.85 | 180.10 | 170.65 | 167.45 | 168.75 | 181.50 |
| 16 uninterrupted | 350.55 | 358.15 | 347.45 | 349.15 | 346.60 | 359.60 |

A separate six-pass 500,000-call width-one series from 736f5693 through 95d0d6c9, 7abf4962, 0defbea3, 341a6381, cb7d27ea, 18e8dcd0, 88a70bfc and ab4a8875 measured 135.25, 141.25, 147.85, 134.95, 135.70, 137.75, 137.10, 145.60 and 147.70 ns. The latest sustained step is between 18e8dcd0 and 88a70bfc. Similar shifts in both directions prevent attribution to a single algorithm.

CPU profiles at 3s for the uninterrupted width-one and width-16 paths, phase=search, and alloc_space profiles included the tag, intermediate revisions and main. On width one, resetLocal accounted for 1.39 of 4.84 sampled seconds on the tag versus 1.64 of 4.85 on main. Width 16 showed 0.70 of 5.07 versus 0.84 of 5.02. Allocation profiles include setup. An absent anchor returns before reading a short list. Cache cleanup source is unchanged. Sample counts alone cannot isolate the cause.

### Toolchain and layout controls

Compile the uninterrupted control with -trimpath. Six 500,000-call pairs per toolchain covered absent customer, store and slot type at 1/5/16 conditions. On Go 1.24.0 all nine median changes were within 1.5%. On Go 1.27.3 one-condition misses were 137.25 → 148.25 ns (+8.01%), 230.8 → 241.9 (+4.81%) and 269.3 → 278.65 (+3.47%). Each of the 18 paired one-condition changes on Go 1.27.3 was positive.

On Go 1.27.3 compare default linking, -ldflags=-funcalign=64 and -ldflags=-randlayout=N for N=1…8. Use six 500,000-call pairs per layout with a test-only reset benchmark linked alongside the public loop. For absent customer/1, default linking gave 137.0 → 145.05 ns. Across all 20 binaries the localNodeCache.reset entry address modulo 64 from go tool nm separated faster (16 or 48, 135.55–137.50 ns) from slower (0 or 32, 145.05–150.10 ns) samples. Seed 4 reversed the order at 150.10 → 136.15 ns. Linker settings move multiple functions. This association cannot establish a specific hardware cause or guarantee a workaround.

A separate test-only control used the actual 25-node dump context. Six interleaved pairs of 500,000 iterations each measured public Search, opening and closing a single-condition context, repeated resetLocal on its pool, and repeated private lookup of the same missing customer within one open context. The control changed the linked test binary. Times below are median ns/op. These isolated loops are diagnostic and cannot be added to predict public latency.

| Link mode | Public miss | Open and close | Reset only | Reused lookup |
| --- | ---: | ---: | ---: | ---: |
| Default | 138.70 → 146.70 | 64.50 → 76.21 | 52.19 → 64.23 | 42.86 → 42.73 |
| Function alignment 64 | 146.75 → 145.70 | 76.72 → 76.22 | 64.31 → 64.31 | 42.62 → 41.81 |
| Random layout 3 | 135.25 → 135.95 | 64.55 → 64.76 | 52.14 → 52.24 | 42.82 → 42.56 |
| Random layout 4 | 146.00 → 149.00 | 77.73 → 76.69 | 64.12 → 65.03 | 42.34 → 42.11 |

All six default pairs showed slower cleanup. The mean paired reset difference was +11.94 ns (approximate 95% t interval +11.45 to +12.43). This localizes a layout-sensitive cost in request cleanup. The isolated lookup had no consistent slowdown. Test a cleanup change across layouts and rerun the public matrix before release.

### Build and rebuild

Use TestLifecycleLatencySnapshot and TestLifecycleMemorySnapshot in separate processes with RULEIX_LATENCY_SCENARIO or RULEIX_MEMORY_SCENARIO set to cold, warm-rebuild or clean-rebuild. Warm retains the first index, clean also forces two GCs before the target. Times exclude sampling. Peak HeapAlloc includes the old index, sampled at 1 ms plus endpoints. Retention includes the builder and one index after two GCs. Both subtract live input. Decimal MB, zero median GC cycles during each timed stage.

| Dump mode | Time ms | Allocated MB | Allocations | Peak MB | Retained MB |
| --- | ---: | ---: | ---: | ---: | ---: |
| Cold | 149.63 → 150.50 | 9.147 → 6.353 | 25,742 → 25,740.5 | 9.147 → 6.353 | 2.725 → 1.859 |
| Warm rebuild | 147.09 → 101.88 | 3.030 → 2.413 | 25,573 → 25,420 | 12.177 → 8.767 | 2.557 → 1.862 |
| Clean rebuild | 150.69 → 102.47 | 3.031 → 2.414 | 25,579 → 25,426 | 5.755 → 4.272 | 2.557 → 1.862 |

Use the [scale generator](experiments/ten-million-memory/README.md) with five copies (483,150 rows). Copy the seeded builder for each scenario, keep the old index live, force two GCs before timing, sample TotalAlloc around Build and check the new index with the scalar oracle. Growth uses previous builds of four and five copies. Shift rotates customer UUIDs forward 317 rows modulo the dump. These are synthetic changes.

| Rebuild | Time ms | Allocated MB | Allocations |
| --- | ---: | ---: | ---: |
| Stable | 678.43 → 532.59 | 16.383 → 12.857 | 111,454 → 67,105 |
| Grow to six copies | 793.97 → 639.38 | 25.301 → 14.036 | 132,750 → 76,902 |
| Shrink to four | 573.41 → 430.12 | 15.825 → 12.512 | 90,166 → 56,860 |
| Shift | 705.76 → 528.47 | 16.360 → 13.532 | 111,244 → 100,939 |

Run TestScaleTenMillionMemory in three fresh pairs per mode (AB, BA, AB) with RULEIX_SCALE_MODE=cold or clean-rebuild, one pass over 10M rows and 150,006 IDs. Sample HeapAlloc every 5 ms plus endpoints. Peak above fixture can miss spikes and includes the live old index on rebuild. Retention excludes the builder after GC. The builder increment was 3,424 bytes throughout. All 156 scalar checks passed. These are heap diagnostics, not latency or RSS measurements.

| 10M mode | Allocated MB | Allocations | Sampled peak MB | Retained index MB | Median GC cycles |
| --- | ---: | ---: | ---: | ---: | ---: |
| Cold | 923.43 → 754.30 | 2,228,909 → 2,228,908 | 582.49 → 395.27 | 275.00 → 214.34 | 9 → 9 |
| Clean rebuild | 291.66 → 219.87 | 2,220,034 → 1,165,189 | 565.97 → 433.78 | 277.77 → 205.20 | 1 → 1 |

## Rebuild allocation checkpoints (2026-12-15)

Apple M1 Max, macOS 26.6.2 arm64, Go 1.27.3, GOMAXPROCS=1, GOGC=100, GOMEMLIMIT=off, exclusive sequential runs. Use the private dump identified below. Compare 736f5693 with e69db7da. [Five intermediate measurements and decisions](optimization-decisions.md#rebuild-allocation-optimization-accepted) use the same host and scale model.

Compile production sources with the public production fixtures, scale model, heapAlloc helper and [memory probe](experiments/ten-million-memory/README.md). Run `-test.run=^TestScaleTenMillionMemory$ -test.v` in a fresh process with RULEIX_SCALE_MODE=cold or clean-rebuild. Rebuild holds the old index live. Sample HeapAlloc every 5 ms, subtract fixture heap and force GC for retention. Decimal MB. Sampling can miss peaks. This measures neither RSS nor uninstrumented latency.

Three interleaved pairs per mode (AB, BA, AB), medians. All 156 sampled query checks passed.

| Mode | Allocated MB | Allocations | Retained index MB | Sampled peak MB | GC cycles |
| --- | ---: | ---: | ---: | ---: | ---: |
| Cold | 754.306 → 754.304 | 2,228,908 → 2,228,908 | 214.336 → 214.336 | 402.218 → 396.699 | 8 → 9 |
| Clean rebuild | 246.396 → 219.868 | 2,220,034 → 1,165,189 | 205.782 → 205.201 | 456.605 → 432.707 | 1 → 1 |

The post-GC difference between index plus builder and index alone was 3,424 bytes on both revisions. Both cold GC counts ranged from 8 to 9, with sampled peaks varying from 333.52 to 410.25 MB across processes. Clean rebuild saved 10.77% of cumulative bytes and 47.51% of allocations. Retained index size changed by less than 0.3%.

For distribution checks use the same stream generator. Seed a builder with ten copies (966,300 rows), copy it per case and sample TotalAlloc around Build after two GCs. Keep the old index live. For sustained growth insert two prior builds of nine then ten copies. For the shift replace each customer UUID with the one 317 rows ahead modulo the dump length. Sample 13 scalar checks per resulting index. Profile stable and repeated cases separately with StartCPUProfile and heap snapshots before and after Build, MemProfileRate=16,384, pprof -alloc_space -base. Profile estimates include instrumentation.

Allocation MB per rebuild on the ten-copy stream, baseline → candidate. Stable 27.447 → 25.111, second consecutive repeat 27.447 → 25.111, +0.5% rows after a repeat 27.490 → 25.149, growth from 9 to 10 to 11 copies 39.205 → 26.261, drop to 8 copies 26.306 → 24.310, shifted customers 27.399 → 26.597. Each case used one iterator call. These are individual observations. Changing ID overlap changes the available sharing.

Original dump, full package tests, four alternating pairs (ABBA twice), medians. Run `-test.run=^$ -test.bench='^BenchmarkProductionDump(Build|Retained)Probe$' -test.benchtime=8x -test.benchmem`. Build uses a fresh builder per process and reuses it across the eight calls. Time 149.360 → 110.525 ms/op, 3,068,213 → 2,905,799 B/op and 25,594.5 → 25,460 allocs/op. Retained 1,858,598 → 1,857,426 B/index. LegacyProductionDumpLocalRetainedProbe at 500x measured 3,427 B/Local on both. ProductionBatch/Fresh/mixed/100 at 2,000x measured 13,248.5 → 13,146 ns, 3 B/op and zero reported allocations/op on both. See the [control runs](optimization-decisions.md#cold-build-and-search-controls).

## Equality memory checkpoints (2026-12-15)

Apple M1 Max, macOS 26.6.2 arm64, Go 1.27.3, P1/GOGC100, no memory limit, shared benchmark lock. Original dump, 14c31d2f vs 49377d83, four interleaved pairs (ABBA twice), medians. Run compiled tests with `-test.run=^$ -test.bench='^BenchmarkProductionDump(Build|Retained)Probe$' -test.benchtime=8x -test.benchmem`. Build 150.031 → 149.621 ms, 3,794,769 → 3,112,749 B/op, both 25,594 allocs/op. Retained 2,573,040 → 2,125,955 B/index.
[Scale fixture](ten-million-index-memory.md) linked with the full package tests, one process per revision and mode, 13 oracle checks each. Cold/rebuilt retained MB 275.00/277.76 → 248.45/232.50. Sampled heap peaks above fixture 521.33/566.66 → 439.00/494.85 MB, cumulative allocation 923.43/291.66 → 791.38/246.40 MB, GC cycles 8/0 on both. Single observations, no RSS measurement or latency conclusion. See [decision status](optimization-decisions.md#equality-memory-optimization-accepted).

Matched [10M probe](experiments/ten-million-memory/README.md), same host and Go settings above. Compile production sources with public production fixtures, heapAlloc helper, scale model and memory tests, and applicable short-list unit tests. Run `TestScaleTenMillionMemory` in cold and clean-rebuild modes three times each in fresh processes. Adaptive first, then alternating baseline and compact. All 234 oracle checks passed. Median retained MB cold/rebuilt for 14c31d2f, 49377d83 and 20d3f42e respectively were 275.00/277.77, 248.45/232.50 and 221.73/205.78. Median sampled heap increments peaked at 582.41/564.60, 412.34/494.85 and 438.56/463.67 MB. Cumulative allocation 923.43/291.66, 791.38/246.40 and 791.38/246.40 MB. Median GC cycles 9/1, 8/0 and 8/1. GC timing affects sampled peaks. No RSS or Build latency inference.

The final 5db63d04 run used the same scale fixtures linked with the full package. Across three cold and three clean-rebuild processes (78 successful query checks), median retained heap was 214.33/205.78 MB, down 22.1%/25.9% from 14c31d2f. Sampled peaks above fixture were 399.37/458.04 MB, cumulative allocation 754.31/246.40 MB and GC cycles 8/1. Original dump, four alternating pairs with the Build and retention commands above, 14c31d2f → 5db63d04: 149.130 → 149.247 ms, 3,797,519 → 3,065,450 B/op, median 25,594.5 → 25,594 allocs/op, 2,573,070 → 1,857,213 B/index. LegacyProductionDumpLocalRetainedProbe at 500x stayed at 3,427 B/Local. These checkpoints use the same host and benchmark lock throughout.

## Measurement policy
- Compare the previous release and candidate in separate worktrees on the same
  idle machine, using identical benchmark code and data.
- Record revisions, Go and OS versions, hardware, `GOMAXPROCS`, command,
  duration/count, time, B/op, allocs/op, retained index memory, and retained
  Local memory.
- Use medians from multiple runs. Treat differences near 1–2% as noise unless
  a longer interleaved run confirms them.
- A checkpoint is not a release result until the measured code is tagged.
- Search latency, allocations, retained memory, correctness, or result quality
  may not regress. A documented build-cost increase is allowed only under the
  exception in [project-governance.md](project-governance.md).

## Production dump Local request benchmark

`BenchmarkProductionDumpLocalRequest100` builds the supplied selection schema from a November 17, 2026 JSON snapshot with 96,630 constraint rows and 1,447 distinct modifier UUIDs. Each row uses `modifier_uuid` as the result ID. Columns outside the schema are ignored. Schema fields that are NULL throughout the snapshot contribute wildcard rules, and the loader rejects non-null values in those columns. The dump stays outside Git. Its SHA-256 is `ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.

The workload cycles through 64 distinct customers. Each request starts at one observed offer for that customer and takes 100 distinct offers from the snapshot's 150 observed store and slot combinations, ordered by store, day, type, and slot midpoint. Customer UUID and activity time stay fixed within the request. The activity time is the latest activity start in the dump. Across the 6,336 adjacent offer pairs, 4,354 change one field, 1,128 change two, and 854 change three. A separate scan of the snapshot predicts 526 offers with at least one matching modifier across the 6,400 offers. These sequences are generated from indexed conditions and the actual production request distribution is unknown.

One benchmark operation opens a Local, searches the offers sequentially while reusing the result slice, and closes the Local. Loading, index construction, offer generation, and request validation run outside the timer. `TestProductionDumpLocalRequest` uses a small inline snapshot to check adjacent offer changes, hits, misses, and modifier UUID deduplication without requiring an external file.

```sh
RULEIX_PRODUCTION_DUMP=/path/to/snapshot.json GOMAXPROCS=1 \
  go test . -run '^$' -bench '^BenchmarkProductionDumpLocalRequest100$' \
  -benchtime=2s -count=3
```

On Apple M1 Max, macOS 26.6.2/arm64, Go 1.27.3, the three samples were
87,703, 87,405, and 89,939 ns/request. The median was 87,703 ns/request,
877.0 ns/offer, 2,392 B/request, and 63 allocs/request. The benchmark was
introduced on top of `f8536c9`. This is the first measurement for this
workload. Verified with `go test ./...` and `git diff --check`.

### Comparator-ordered `Between` cache overflow

The baseline was `9884d08` and the candidate was its working tree with comparator-ordered `Between` overflow. Runs used Apple M1 Max, macOS 26.6.2, Go 1.27.3, and `GOMAXPROCS=1`. Both binaries use the same snapshot and harness described above. For quantiles, record elapsed time around each complete request into a preallocated slice and compute nearest-rank percentiles after the benchmark timer stops.

Three interleaved runs of 50,000 requests each gave these per-request medians:

| Metric | Baseline | Ordered overflow |
| --- | ---: | ---: |
| Mean latency | 83.92 µs | 83.71 µs |
| p99 | 194.58 µs | 194.50 µs |
| p99.9 | 258.83 µs | 260.04 µs |
| Bytes allocated | 2,391 | 2,391 |
| Allocations | 63 | 63 |

p99.9 varied from 256.50 to 273.83 µs across the baseline runs and from 258.08 to 343.29 µs across the candidate runs. The complete request shows no consistent tail-latency improvement. The 70,000-request CPU and allocation profiles also showed that bitmap planning and candidate validation remain substantial parts of request processing.

In a separate alternating 30,000-request comparison with `v0.8.2` (`7f32ddc`), median p99.9 was 187.56 µs on the tag and 246.79 µs on ordered overflow. The same harness was built against the tag's dependencies and Go 1.23 module language version, with a Go 1.24 build constraint on the benchmark file for `testing.B.Loop`.

In `BenchmarkLocalBetweenReuse`, interleaved 250 ms Repeat, Alternate, Cycle3, and Cycle4 Local controls stayed within 1 ns/op of their baseline medians (60.7, 68.5, 71.6, and 74.0 ns/op), with 16 B/op and one allocation each. A separate `WorkingSet1024/Local` profile run with `-benchtime=3000000x -cpuprofile -memprofile` moved from 1,274 to 127 ns/op with 18 B/op and one allocation in both samples. Cumulative CPU samples inside cache lookup fell from 3.08 s in the linear scan to 0.10 s in the binary search. The fixed iteration count avoids different warmup amortization in the allocation metrics.

The retained-Local gate used `BenchmarkProductionShapeLocalRetainedMemory` with `-benchtime=100x` and two runs per binary in alternating order. Cold, warm, adaptive, and adversarial shapes held about 2,968, 94,192, 112,928, and 2,221,721 retained bytes per Local on both binaries. The index build uses the same representation in both revisions.

Broad controls used `BenchmarkProductionJoinLocal` and `BenchmarkProductionShapeLocalClose` at 200 ms and `BenchmarkProductionShapeLossySearch` at 400 ms. Cold joined batches remained near 1.20 ms with approximately 629,570 B/op, and the close control remained near 247 µs with approximately 155,930 B/op. Lossy Local search stayed near 431–435 ns/op with zero allocations.

The test suite covers comparator-equivalent timestamps, missing bounds, and insertion and lookup across the overflow cutover. The changed executable lines had 100% coverage (31 of 31) from `go test -covermode=count ./...`.

#### `All` plan refresh experiment

The first trial removed the second saved-plan lookup after ranking fresh operands. `TestCompactBetweenMatchesBaseline` found extra matches because the failed saved plan had left bitmaps in slots with a different operand order. Overwriting the bitmap on every freshly ranked operand corrected all differential tests. With that correction, removing the refresh reduced dump p99 from 191.17 to 177.54 µs and p99.9 from 263.08 to 223.13 µs in interleaved runs of 50,000 requests, with 2,391 to 2,159 B/request and 63 allocations on both variants.

The unrestricted omission increased `ProductionShapeLocalClose` from 246.45 to 412.97 µs and from approximately 155,908 to 157,694 B/op in 5,000-iteration profile runs. Cumulative CPU in `intersectRankedInOrderObserved` grew from 0.12 to 0.44 s. Candidate validation within that path grew from 0.03 to 0.26 s as broad searches lost the cheaper validation that the refreshed plan made available. The interleaved 200 ms cold joined-batch control also slowed from about 1.21 to 1.42 ms. Scope checks included warm joined batches, exact cache hits, lossy searches, and skewed equality.

Skipping refresh only when the first ranked bitmap was already available with at most eight candidates and all operands supported direct validation preserved the cold controls. That variant and ordered overflow alone had similar request times. In three 30,000-request interleaved runs, their p99.9 ranges were 246.58–275.38 and 254.88–257.04 µs, respectively. In 70,000-request profiles they measured 254.00 and 253.29 µs. Neither refresh variant is included in the candidate. Improving plan refresh remains open.

### Candidate cardinality and the request tail

At `419334a`, 51 of the 64 buyers in the dump workload had at most eight distinct modifier IDs in their customer UUID posting. The other 13 had 9–16 IDs. In a mixed 50,000-request run, 41 of the 51 observations at or above the global p99.9 came from the 13 buyers. Within the two groups, p99 was 94.42 and 214.38 µs, respectively. Group membership uses the raw customer posting before other predicates.

Separate 60,000-request profile runs selected one group at a time via a temporary benchmark overlay. Hardware, toolchain, snapshot and `GOMAXPROCS` matched the preceding checkpoint. The up-to-eight-ID group averaged 67.19 µs and 802 B/op (11 allocs/op). The larger group averaged 134.35 µs and 8,630 B/op (269 allocs/op). In the larger group's CPU profile, `validateCandidateBitmap` accounted for 3.29 of 8.18 sampled seconds, including 2.70 s in `Between.matchesID`. The second saved-plan lookup after ranking fresh operands accounted for 0.03 s.

A trial reused child bitmaps from an unsuccessful saved-plan evaluation by restoring schema order before ranking again. Across three interleaved 30,000-request samples per binary, baseline and trial medians were 85.37 and 85.88 µs mean, 205.25 and 206.29 µs p99, and 281.79 and 282.83 µs p99.9. Both allocated 2,392 B and 63 objects per request. A 60,000-request profile restricted to larger buyer postings confirmed that the trial did not remove the dominant per-ID range validation. The bitmap reuse trial did not establish a reduction in tail latency.

Two targeted validation trials also left the dominant work in place. The first applied the existing candidate filter when an unmaterialized range-like operand ranked first for 9–32 candidates. The second skipped per-posting probes after a failed whole-block membership test in descending ordered lookup. Two interleaved 35,000-request runs per binary, selected from the larger buyer group, left allocations at 8,629 B/op and 269 allocs/op. The p99 ranges were 224–247 µs for the baseline, 234–249 µs for the filter, and 231–232 µs for the whole-block probe. Their 60,000-request profiles gave 2.54, 2.53, and 2.49 sampled CPU seconds in candidate validation. Neither variant established a net speedup. Expanding the filter to other ranked operands and probing the aggregate before scanning partially covered blocks also left the larger-buyer mean near 135–143 µs with 269 allocations per request. The modified paths remained outside the production patch.

#### Direct validation of ready Local candidates

The accepted candidate takes the direct-ID path for 9–16 candidates when
the leading bitmap is already available and every operand supports direct
ID validation. It writes the matches into the existing result bitmap while
reading the leading bitmap in place. The exact-result cache keeps its
normal eligibility rules. A preliminary direct-output trial also saved
time but bypassed that cache. A trial that copied the leading bitmap
before validation preserved the cache but used 66 allocations/request in
the larger buyer group, compared with 43 for direct validation.

Three alternating 50,000-request mixed samples against `419334a` gave
these per-request medians. Tests were built with the same temporary
benchmark overlay, which selects buyers by the number of distinct
`modifier_uuid` values for their customer UUID and times every request.

| Metric | Baseline | Candidate |
| --- | ---: | ---: |
| Mean latency | 81.85 µs | 76.84 µs |
| p99 | 195.92 µs | 150.71 µs |
| p99.9 | 255.46 µs | 168.25 µs |
| p99, up to eight buyer IDs | 96.33 µs | 96.00 µs |
| p99, 9–16 buyer IDs | 221.38 µs | 158.38 µs |
| Bytes allocated | 2,391 | 921 |
| Allocations | 63 | 17 |

Two samples per binary at 22,000 requests also restricted the workload
to the larger buyer group and repeated the first one or four offers
throughout each request. With one distinct offer, p99 was 237.50 versus
210.96 µs and allocations were 612 versus 216. With four distinct offers,
p99 was 263.77 versus 241.81 µs and allocations were 428 versus 124.

The larger-buyer CPU and allocation profiles used 60,000 requests.
Mean latency fell from 135.05 to 111.77 µs, with allocations moving from
8,630 B and 269 allocations to 1,390 B and 43 allocations. Cumulative
CPU samples in request execution fell from 5.41 to 4.72 s. General bitmap
intersection within it fell from 3.88 to 0.07 s. The new direct path
still validates individual IDs and avoids the generic bitmap preparation.

Two alternating 100-iteration retained-memory runs per binary measured
approximately 2,968, 94,192, 112,928, and 2,221,722 retained bytes per
Local for the cold, warm, adaptive and adversarial shapes. The change
uses existing scratch and result bitmaps and has no index build changes.

The control suite included exact and lossy production searches, skewed
equality, extracted exclusions, warm exact hits, joined batches and
Local teardown. Larger differences in the 200 ms controls prompted
isolated repeats. At 700 ms and three runs per binary, warm joined
Local remained near 245 µs/batch with zero allocations and cold joined
Local moved from 1.266 to 1.279 ms/batch with 2,141 allocations. The
isolated 600 ms joined Index control was 1.799 vs 1.782 ms per batch
with 2,004 allocations. The isolated 500 ms Local exclusion controls
were 2.983 vs 2.983 µs for ten candidates, and 4.041 vs 3.990 µs for
100 candidates, both with four allocations. Matching CPU and
allocation profiles at 2,600 Index batches and 750,000 ten-candidate
Local exclusion searches did not reproduce the short-run slowdown.

The focused test checks the 16-entry boundary, verifies that the source
bitmap stays intact, and verifies that the remaining rule runs direct
ID checks without materializing a bitmap. The complete test suite and
`go vet ./...` passed. Changed executable line coverage was 13 of 13.

#### Reusing one intersection across Local searches

The baseline for this experiment was `21e3206`. The dump benchmark uses
the latest activity start in the snapshot as the fixed request time. At
that time all 1,447 modifier IDs match the activity rule, so intersecting
activity with a buyer posting does not reduce it. In the 13 requests whose
buyer had 9–16 candidates, the store stayed the same in 1,044 adjacent
offer pairs. Intersecting the buyer and store postings removed at least
half the candidates in 1,005 of those pairs. This analysis counts distinct
modifier IDs per posting and does not assume those two postings will
always be the leading operands in an actual search.

The prototype used one entry in the root Local plan. It observed the
leading ready bitmap and the smallest other ready bitmap. It computed
their intersection on the second consecutive use of the pair and reused
it only when it removed at least half of the leading candidates. Both
versions used the existing `Local.Search` and schema. Matching bitmap
identities was sufficient because the prototype borrowed only immutable
postings or child cache entries that live for the Local's lifetime.

The bitmap variant used the same temporary benchmark overlay, toolchain,
machine and snapshot as the preceding experiment. Three alternating
50,000-request samples gave median p99 of 162.04 vs 153.21 µs and p99.9 of
203.50 vs 214.96 µs. Bytes per request increased from 921 to 1,087 and
allocations from 17 to 23. In 60,000-request CPU and allocation profiles
of the larger buyer group, direct candidate validation fell from 3.45 to
2.78 sampled CPU seconds. Pair selection and construction added 0.41 s,
and the sampled allocation profile attributed an estimated 1.35 million
allocation objects to the new pair path, mostly Roaring array
container copies. The synthetic warm Local retained a further 32 bytes
per context in two alternating 100-iteration measurements per binary.

Replacing the cached bitmap with an inline list of at most eight IDs
removed those allocation objects. At the same 50,000-request run length,
the plan-embedded list moved p99 from 158.00 to 147.13 µs and p99.9 from
214.46 to 184.79 µs, with one outlying candidate p99.9 of 354.71 µs.
Allocations stayed at 17 per request, but allocated bytes rose from 921
to 985. The retained-Local test also showed a 64-byte increase for the
adaptive case. The next variant moved the list to the reusable bitmap
pool and removed an unused observer fallback in that pool.

The pooled variant reused the one entry until the selected pair changed
or the Local closed. Three alternate mixed runs of 60,000 requests per
binary gave these medians:

| Metric per request | `21e3206` | Pooled intersection |
| --- | ---: | ---: |
| Mean latency | 77.28 µs | 75.68 µs |
| p99 | 151.42 µs | 139.42 µs |
| p99.9 | 171.42 µs | 160.46 µs |
| p99, 9–16 buyer IDs | 159.63 µs | 147.79 µs |
| p99, up to eight buyer IDs | 96.83 µs | 96.21 µs |
| Bytes allocated | 921 | 921 |
| Allocations | 17 | 17 |

The larger-buyer CPU and allocation profiles used 70,000 requests.
Mean latency fell from 111.60 to 105.50 µs, with 1,391 B and 43 allocations
per request on both binaries. Request execution used 5.68 vs 5.64 sampled
CPU seconds. Two alternating 100-iteration retained-memory runs per
binary measured approximately 128 fewer retained bytes per Local on
the cold, warm, adaptive and adversarial shapes. The pooled list takes
less space than the unused inline observer fallback it replaces.

The 350 ms controls covered cold and warm joined searches, exact-cache
hits, exclusions, lossy search, and Local teardown. Warm joined Local
was 236.89 vs 237.34 µs per batch with zero allocations. An apparent
short-run lossy Index slowdown did not recur in three isolated 600 ms
runs or in 75,000-iteration CPU and allocation profiles. The isolated
medians were 30.70 vs 30.48 µs, with 24 allocations on both versions.

Focused tests cover admission, nonselective and empty intersections,
rejection by remaining rules, immutable source bitmaps, and Local
reset. The full suite and `go vet ./...` passed. Changed executable
line coverage was 55 of 55.

## Build-time range lookup

The [small Between endpoint dictionary](between-small-bounds.md) records
the dump-based evaluation of build-time endpoint lookup and within-block
cardinality prefixes.

## Local candidate preparation

The [Local candidate validation trials](local-candidate-validation.md)
record the Include lookup, saved-plan lookup and cached-intersection trials.

## Ordered Build and Local lookup

The [ordered Build and Local planning experiments](build-and-local-lookup.md)
record the duplicate insertion, small Between interning, and Include memo
measurements against `2f913e2`.

## Local candidate masks and Build columns

The [structural Local trials](local-candidate-structural-trials.md) compare
reusing small candidate lists, building dense predicate columns, and
projecting the existing Between endpoint dictionary against `409a51b`.

## Interval masks and narrow direct execution

The [interval and narrow trials](local-interval-and-narrow-trials.md)
compare bounded interval reuse and direct execution for up to eight IDs
against `a4ac2fd`.

The [v0.8.2 comparison](local-interval-and-narrow-trials.md#comparison-with-v082)
records the same dump harness on the tag and on `4de8383`.

## Portable prepared Between bounds

Three paired 80,000-request controls against db3ae77 measured broad mean 49.145 → 44.170 µs and mixed mean 31.867 → 31.005 µs on Apple M1 Max.
The [portable study](local-between-go.md) records p99.9 controls. Against
[v0.8.2](production-v082-portable-comparison.md), mixed mean/p99.9 improved 2.42x/2.54x; [empty-plan guards](local-zero-plan.md) subsequently restored zero-candidate parity.
[Prepared early empty checks](local-early-empty.md) then reduced missing-customer/store/slot means 12.411/20.133/24.325 → 6.323/6.037/4.670 µs against 5f6e63e. The [fresh v0.8.2 comparison](production-v082-early-empty-comparison.md) records mixed mean/p99.9 77.585/235.666 → 32.957/94.125 µs and faster missing-customer/store/slot controls on the full 96,630-row index. The [v0.9.0 release gate](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/release-0.9.0/README.md) rechecks final lint refactoring against 453f87d with identical allocation metrics. [Batch search](search-batch.md) compares complete requests with one Local.Search loop, including batch analysis and ordered per-offer outputs: mixed mean/p99.9 31.841/69.792 → 12.385/29.709 µs, 807 B/11 allocations → 0 B/0 steady allocations. The [batch API migration](batch-api-migration.md) checks the renamed entry point against acaa3db. The [direct v0.8.2 Local comparison](production-v082-batch-comparison.md) measures mixed mean/p99.9 74.605/170.542 → 12.350/30.041 µs, 3,014 B/87 allocations → 0 B/0; all five dedicated miss cohorts also improve. [Further batch planning](batch-planner.md) tested five ideas and selected a Build-bounded short path: 5/15-condition mixed means 4.465/7.491 → 2.714/3.908 µs with 10 → 0 allocations; the 100-condition engine remains unchanged. The [fresh 9c95f7d versus v0.8.2 comparison](production-v082-short-batch-comparison.md) verifies 45 cases: mixed 5/15/100-condition means 8.658/16.773/74.365 → 2.607/3.891/12.401 µs and p99.9 40.500/54.666/170.625 → 6.750/11.625/31.375 µs; all five miss cohorts improve, with zero warm allocations in all current cases. This unchanged search implementation ships as [v0.10.0](release-0.10.0.md) with the breaking batch-only API.

## ARM64 packed Between masks

The retired 46d315f ARM64 kernels measured broad mean 43.985 µs and
mixed mean 30.971 µs in paired 50,000-request controls against db3ae77.
The [historical study](local-neon-trials.md) records all controls and profiles.

## Local predicate projection

The [predicate projection trials](local-predicate-projection-trials.md)
record the exact ID census, projected equality and range controls, and
the selected narrow Include path against `4de8383`.

## Release measurements

### Immediate unbounded Local cache checkpoint

On 2026-09-12, baseline `d0e6daa` and the candidate working tree were measured
on Apple M1 Max, macOS/arm64, Go 1.26, with `-benchmem`, 300-500 ms runs, and
three to five samples. Production exact-result hits stayed at zero allocations:
the baseline medians were 188.6 and 190.5 ns/op for its first and second slots,
while the candidate's unbounded reverse-recency lookup measured about 190-192
ns/op for both queries. Repeated `Between` Local measured about 58 ns/op on
both revisions, and the four-value cycle remained about 70 ns/op. The new
1,024-value `Between` working set measured about 1.22 us/op versus 2.53 us/op
for `Index.Search`; comparable equality and exclusion caches use hash lookup
instead of a linear overflow scan. All reported warm cache paths retained their
existing allocation classes.

The joined-query checkpoint uses the identical
`BenchmarkProductionJoinLocal` harness on `v0.8.4` (`b7d0ef9`), the pre-change
main baseline `d0e6daa`, and candidate `2eb4fec`. Each Local processes a
reflected `5 x 5 x 2 x 2` Cartesian product: 100 queries where adjacent values
change exactly one of activity day, platform version, slot type, or DBS flag.
Runs were interleaved with `GOMAXPROCS=1`, `-benchmem`, `-benchtime=300ms`, and
five samples on Apple M1 Max with Go 1.26.

| Revision | Index batch, ns | Cold Local batch, ns | Warm Local batch, ns | Warm allocs/op |
| --- | ---: | ---: | ---: | ---: |
| `v0.8.4` (`b7d0ef9`) | 1,788,243 | 1,298,559 | 1,186,206 | 1,400 |
| Baseline (`d0e6daa`) | 1,729,227 | 1,271,996 | 1,155,796 | 1,400 |
| Candidate (`2eb4fec`) | 1,770,979 | 1,198,984 | 237,107 | 0 |

The candidate warm batch is 4.87x faster than the immediate baseline and
5.00x faster than the latest release. Cold Local improved 5.7% and 7.7%
respectively. Candidate cold filling retained every query immediately, changing
the measured cold allocation shape from about 934 KiB and 1,401 allocations to
628 KiB and 2,141 allocations per batch; the extra small allocations become
retained cache state rather than repeated warm work. A separate interleaved
`20x`, three-sample retained-memory run measured 241,258 B/Local for the
candidate versus 150,634 B/Local for both controls, a deliberate 60.2% increase
for the larger retained working set.

### `v0.8.3` to `v0.8.4`

Measured 2026-09-08 on Apple M1 Max, macOS arm64, Go 1.26.0,
`GOMAXPROCS=1`; five 1-second runs of the production search paths. The `v0.8.2`
control was built with the same harness.

| Path | `v0.8.2` | `v0.8.3` | `v0.8.4` | Outcome |
| --- | ---: | ---: | ---: | --- |
| `Index.Search` | 35.58 us/op | 32.45 us/op | 32.46 us/op | `v0.8.3` gain retained |
| warm `Local.Search` | 221.1 ns/op | 230.1 ns/op | 220.4 ns/op | 4.2% regression corrected |
| parallel Local, ns/search | 229.9 | 233.2 | 226.4 | parity restored |
| Index allocations | 28 | 28 | 28 | unchanged |
| Local allocations | 0 | 0 | 0 | unchanged |

`v0.8.3` improved uncached Index search by 8.8% against `v0.8.2`, but regressed
warm Local by 4.1%. CPU and compiler analysis localized the regression to
group-aware query validation added to the ordinary cache-hit loop. Commit
`a89b6de` split that path and produced `v0.8.4`. Retained index and Local
controls remained within noise. Historical reproduction details are available
at tag `v0.8.4` before the repository-history cleanup.

### `v0.8.1` to `v0.8.2`

Measured 2026-08-31 on Apple M1 Max, Go 1.26.0, `GOMAXPROCS=1`. The measured
`v0.8.2` commit was `d81c9ca`; changes before the tag affected only benchmarks,
documentation, and lint formatting.

| Path | Change from `v0.8.1` | Change from `v0.7.1` |
| --- | ---: | ---: |
| `Index.Search` | 18.4% faster | 19.7% faster |
| warm `Local.Search` | 59.5% faster | 91.4% faster |
| parallel Local | 59.0% faster | 90.8% faster |

Build time matched `v0.8.1`. Build traffic differed from `v0.8.1` by only
0.6% B/op and 0.2% allocs/op, while retained index memory rose 0.4%. Against
`v0.7.1`, build traffic was 4.9% higher in B/op and 22.0% higher in allocs/op.

### `v0.4.2` to `v0.5.0`

Production-shaped workload with 38,098 constraints on Apple M1 Max; medians of
five runs with 50 iterations.

| Scenario | `v0.4.2` | `v0.5.0` | Change |
| --- | ---: | ---: | ---: |
| `Index.Search` | 115.8 us | 93.1 us | -19.6% |
| Index memory/op | 208.2 KB | 108.3 KB | -48.0% |
| Index allocations | 74 | 33 | -55.4% |
| `Local.Search` | 36.2 us | 6.8 us | -81.2% |
| Local memory/op | 152.4 KB | 7.7 KB | -95.0% |
| Local allocations | 50 | 7 | -86.0% |
| Build | 44.6 ms | 33.3 ms | -25.4% |
| Build memory/op | 14.83 MB | 4.51 MB | -69.6% |
| Build allocations | 311,254 | 24,587 | -92.1% |

The improvement came from fewer temporary bitmaps, compact postings, and
removal of duplicate structures.

## Significant checkpoints

Historical checkpoint measurements are preserved in the
[checkpoint archive](performance-checkpoints.md).

## Cardinality planning audit (2026-12-05)

The [cardinality audit](cardinality-work-audit.md) compares `8f71207` with
`78fd967`, including the corrected late-empty experiment, paired latency and
allocation controls, native batch paths, and retained-memory checks.
The [public production harness](production-public-benchmark.md) compares `8f71207`
with `083d951` on 96,630 input rows / 1,447 IDs. Six million-call samples per
binary give 15.4665 → 15.411 µs per new 100-condition request, both 0 B/0 allocations;
confirmed initial dispatch regressions were corrected with shared request flags.
The [immutable-count and planning comparison](cardinality-build-counts.md) (`360933d` -> `8f5b64d`, common harness `da37b20`) keeps six million-call production means neutral at 15.230 -> 15.2295 us/request, both 0 B/0 allocations; focused count, ordering and native controls improve, with Build/retained-memory and complete mean/tail evidence recorded separately.
The [current Typed/Local route comparison](batch-route-verification.md) uses the same `70d89aa` production source with only the temporary strategy constant changed: six 20,000-call fresh mixed samples give 36.671 -> 15.6155 us/request (2.35x), 771 -> 0 B and 9 -> 0 allocations; Typed remains the existing default.

The [dispatch followups](dispatch-candidates.md) record four separately committed runtime candidates; [Between work reduction](between-optimizations.md) records the next checkpoint: Three Between checkpoints: repeated bound capture removed; ordinary All groups of 2/8 IDs improve 9%/26%; Typed tiny distinct batches improve 35–56%, while source-wide controls and the original production matrix remain neutral. Exact source/common-input identities, all control samples, profiles, corrected admissions and verification are linked there. The [direct v0.10.1 comparison](production-v0101-comparison.md) freezes current source 3613a97: Fresh mixed/100 14.581 -> 14.424 us, cold Build 152.915 -> 152.764 ms, and approximately 2.58 MB retained heap/index on both; short broad/1 and tiny/5 improve 10.6%/7.6%, with all primary and negative follow-ups preserved. The [adaptive Between experiment](adaptive-between.md) records bounded union-two routing: full Fresh mixed median -1.48%, longer confirmation -0.98% unresolved; zero warm allocations and neutral Build/retained heap. The [adaptive Between experiment](adaptive-between.md) records final adaptive masks: cumulative Fresh mixed -5.52%, incremental long confirmation -3.99%; zero warm allocations and neutral Build/retained heap. [Production path candidate 1](production-path-experiments.md): empty-intersection/100 4263 -> 3168 ns/op (-25.69%); mixed/100 14263.5 -> 14593.5 ns/op (+2.31%, unresolved, p=0.818); no confirmed no-match regressions, zero warm Typed allocations and neutral retained heap. [Production path candidate 4](production-path-experiments.md): older-class repeat 4457 -> 4117.5 ns/op (-7.62%); production mixed 13849.5 -> 13874.5 ns/op (+0.18%) (see exploratory resolution in the report); no confirmed no-match regressions, unchanged zero warm Typed allocations. [Production path candidate 3](production-path-experiments.md): 128 groups 29644.5 -> 25092 ns/op (-15.36%); production mixed 13598.5 -> 13553 ns/op (-0.33%); no confirmed no-match regression. The [2026-12-07 release/local-main comparison](release-main-20261207-comparison.md) freezes v0.10.1 against f6e355f: Fresh mixed/100 mean 14.609 -> 13.660 us (-6.50%), p99 -10.54%; independent short-miss controls also show 2.35-3.05% slower early rejections. First/rebuild retained heap above the input baseline is about 2.74/2.57 MB in both versions, with separate observed heap/RSS peaks and all raw data. The follow-up expands this comparison to 106 Search cases: the added 54 have at most +1.84% mean slowdown; large initial p99.9 spikes shrink in independent repeats, while Fresh slotzero/100 still has an unresolved +12.24% tail difference. All raw samples and limitations are retained in the same report. [Early-miss localization](production-miss-localization.md) reproduces zero/1 slowing 1.81-2.66% across final main f6e355f4 versus its immediate parent; changed code/data references are observed but exact cause remains unresolved. A smaller-frame prototype does not fix it and is not adopted; prior Search acceptance is qualified accordingly. [The f6e355f4 early-miss correction](production-miss-cause.md) skips resets of uninitialized node caches after controlled cleanup-placement experiments. Against its parent, fixed main Fresh mixed/100 improves 5.46% and zero/1 improves 35.30%; 52 main and 106 current-checkpoint cases plus all 16 initial large-tail and two positive-mean confirmations retain production gains, with no reproduced new slowdown or allocation increase. The [2026-12-08 stable-release/corrected-source comparison](release-fixed-20261208-comparison.md) freezes v0.10.1 against 5dd2ad0b: all106 median Search means are lower (3.26-33.53%), Fresh mixed/100 14.6785 -> 13.750 us (-6.33%), zero/1 -32.34%; the initial +40.70% SlotTime/1 p99.9 difference is -0.31% in independent confirmation. Cold/warm/clean Build timing differences are unresolved; additional peak heap is about 10.29/14.46/6.91 MB and post-GC index-plus-builder heap about 2.74/2.57/2.57 MB in both versions, with absolute heap and noisy whole-process RSS separately reported. The [Build heap buffer audit](build-heap-buffer-audit.md) profiles unchanged source at aa5a8a65: cold equality vector/map construction has 5.85 MB allocated-minus-retained growth, already largely avoided by rebuild hints; the equality-class map reserves for 25948 while visiting21 sources/18 distinct pairs and allocates0.874 MB per Build. Replaced small-ID buffers have a0.296 MB transient-site ceiling; ownership, bounded pooling and absolute-heap admission experiments are proposed, with no implementation accepted. [Build heap experiments](build-heap-experiments.md) accept fused equality-source reservation at efb93196: allocation10.2881->9.4153 MB cold and4.1717->3.2989 MB clean rebuild, incremental observed peaks10.29->9.42/14.46->12.71/6.91->6.04 MB, post-GC retention unchanged. Full106 Search screen,32 independent confirmations and a fixed24-process broad/5 check retain no confirmed slower metric; Build timing repeats are unresolved. The report retains the initial second-scan flag, falsified relocation explanation, profile limitations and all raw data. [Bounded Build buffer reuse](build-heap-experiments.md) adds a separate candidate after d50a1060: allocation 9.4153->9.1470 MB cold and 3.2989->3.0306 MB clean rebuild, incremental clean peak 6.0362->5.7581 MB, post-GC heap about 12 KB lower. Relative to the original checkpoint, adjacent comparisons imply -11.1% cold/-27.4% rebuild allocation. All 106 Search cases, 12 independent selected-case confirmations and one fixed 24-process Fresh broad tail comparison retain no confirmed slowdown; the latter mean/p99.9 differences are +0.118%/+0.082%, p=.325/.660. Warm Build confirmation is unresolved. Interrupted overlap groups and all exploratory signals remain evidence; supplemental RSS excludes terminal zero samples without rewriting raw data. [Retrospective optimization releases](optimization-release-checkpoints.md) map v0.10.2-v0.10.14 to 13 complete accepted checkpoints, grouping required corrections and excluding cancelled/unaccepted intermediate release targets. Source identity is checked against archived candidate manifests; final documentation retains9293b67b production unchanged. Existing measurements are linked with their original workload limits and Build tradeoffs, without relabeling historical timings as new results. [Ten-million-row memory measurement](ten-million-index-memory.md) freezes v0.10.14-equivalent source 1bf0f541: 10M streamed production-proportion rows / 150,006 IDs retain 275.00 MB cold and 277.77 MB rebuilt; maximum observed heap above fixture 582.55 MB, whole-process RSS 626.49 MB, including old-index coexistence in rebuild. Three processes per mode and sampled public scalar checks pass; no memory-driven need for partitions is established under the owner's index-only 2 GB budget. Changed cardinalities, application input and sampling limits are explicit.
