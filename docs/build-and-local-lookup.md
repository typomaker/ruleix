# Ordered Build and Local planning experiments

The baseline is `2f913e2`. The production fixture contains 96,630 constraint
rows and 1,447 distinct external IDs. The request benchmark has 64 customer
requests of 100 offers each and uses a distinct `Local` per request. In the
main scenario, neighboring offers change one to three store or slot fields.
The rotating control visits the same offers in stride-37 order to increase
store and slot key changes while preserving the fixed customer fields.

Measurements ran on an Apple M1 Max with macOS 26.6.2, Go 1.27.3
(`darwin/arm64`), and `GOMAXPROCS=1`. Baseline and candidate binaries
ran interleaved with the same benchmark sources and data. No dump data
is checked into Git.

## Ordered insertion

On an existing endpoint posting, the baseline updates both the posting and
its block aggregate for every row. Unconditional `CheckedAdd` dropped the
duplicate-heavy 96,000-insertion fixture from 8.91 to 5.93 ms, but slowed the
unique fixture from 3.99 to 4.12 ms. Roaring's `CheckedAdd` reads container
cardinality before and after insertion. Tracking a high-water mark in every
ordered index still cost about 0.34 ms in the all-unique fixture and added
per-index insertion state.

The implemented version reuses the external ID deduplication lookup in Build.
On existing IDs it uses `CheckedAdd` for unquantized ordered operands and
updates the aggregate when the posting gains a member. Known-new IDs retain
ordinary insertion. The flag belongs to the current Build, and rules drop its
reference on finalization. `Between` uses it for both endpoints. Quantized
ordered insertion and `CompareBy` keep their previous insertion path.

In the focused 400 ms runs, the duplicate fixture moved from 8.90 to 6.05 ms
with 624 allocations on both revisions. The unique fixture took 3.99 vs
4.09 ms with 1,607 allocations on both. The full dump confirmed the benefit.
The production-shape Build control uses 38,098 unique external IDs.

## Small Between postings

The first trial skipped clones below a posting-cardinality threshold and
saved about 180 allocations per Build. Roaring's accounting exposes logical
container sizes. It cannot establish whether the skipped clones would have
released excess backing capacity for every small posting.

The implemented version still trims the small dictionary's item pointer slice
when it has excess capacity. It defers bitmap cloning until interning chooses
a new canonical posting. The interner preserves the existing fingerprint and
equality checks, source IDs, and order. When a prior canonical instance matches,
the previous eager clone was discarded anyway. The isolated full-dump trial
reduced transient Build allocation by roughly 14–16 KiB and 91–92 allocations.
Retained index size stayed near 2.58 MB. The result and range layouts published
to Search use the same canonical postings as before.

## Include planning lookup

The initial last-key memo stored typed records in each request's node cache.
On the main dump workload it improved average latency, but raised the measured
request cost from 921 B and 17 allocations to 1,049 B and 21 allocations.
Allocation profiles located the extra objects in the typed memo creation
inside the equality planning lookup.

Reusing typed memo objects in the recyclable Local pool removed the
steady-state allocation increase. A single request on a fresh pool still
allocated 32 objects against 27 on the baseline. Full allocation profiles
located the five new objects in the planning slot slice and four typed
memo records. The smaller pool dropped first-request bytes from 4,944 to
4,496, but the extra allocation count excluded that design.

The next prototype embedded eight direct-mapped memo slots in ordinary
Local storage. Entries held the last key and immutable posting for an exact
Include node. Build selects the key representation for strings and 16-byte
arrays of bytes, including named types. The stored key uses exact equality.
Slot collisions cause replacement. Other key types, lossy equality, wildcard
postings, and sampled inspection use the existing lookup path. Closing the
Local clears key values and bitmap references. Sampled pools allocate their
first inspector counter chunk with the pool and omit the memo slots.

With 5,000 live fresh requests, the eight-slot prototype used 4,201 vs
4,844 B/request and 31 allocations on both. In three interleaved 90,000-request
runs it improved the median mean from 55.98 to 54.23 µs and median p99 from
90.79 to 89.13 µs. Median p99.9 rose from 119.92 to 123.00 µs. The
45,000-request series also had a higher median p99.9, 116.42 vs 124.46 µs.

A final prototype kept one inline slot for the leading operand in the current
Local plan. The mixed mean moved from 57.58 to 60.08 µs and p99.9 from
148.38 to 152.50 µs in three 60,000-request runs. The rotating control moved
from 59.99 to 62.19 µs and p99.9 from 148.63 to 163.42 µs in three
40,000-request runs. In the 70,000-request CPU profiles, plan refresh used
1.24 s on the baseline and 1.27 s in the one-slot candidate. The memo
variants traded ordinary posting lookup for typed dispatch and key
comparison. The aggregate profile does not localize the p99.9 increase to
one function, so the tail effect remains open. The shipped change keeps
the baseline Local planner.

## Build-only checkpoint

The combined Build change lowered full-dump Build from 166.51 to 152.37 ms
in the alternate 12-build runs. Allocation traffic fell from about
4.696 to 4.682 MB per Build and from about 46,458 to 46,366 allocations.
Live heap remained near 2.58 MB per index. The unique production-shape
fixture took 34.97 vs 34.86 ms and 30,297 allocations on both revisions.
The focused insertion control used 500 ms runs and measured 9.32 vs
6.15 ms for duplicates and 4.28 vs 4.38 ms for unique insertions.
Allocation counts were 624 and 1,607 respectively on both revisions.
In matched 20-Build profiles, cumulative `Bitmap.Add` samples dropped
from 1.16 to 0.89 s. The candidate sampled an additional 0.15 s in
`CheckedAdd`. The timed Build heap and allocation counts are reported
above because the process allocation profile also includes dump parsing.

The initial 45,000-request sweep showed 56.38 vs 56.50 µs mean and
116.54 vs 123.02 µs p99.9. The 30,000-request rotating sweep had an
outlying baseline p99.9 of 265.38 µs. In three isolated runs of 80,000
ordinary requests per revision, the p99.9 difference did not reproduce.

| Local request metric | Baseline | Build-only change |
| --- | ---: | ---: |
| Mean | 56.39 µs | 56.41 µs |
| p99 | 90.92 µs | 91.21 µs |
| p99.9 | 119.92 µs | 120.21 µs |
| Allocated bytes | 921 | 921 |
| Allocations | 17 | 17 |

Paired 60,000-request CPU and allocation profiles measured p99.9 of
122.58 vs 115.71 µs. The same search executor and plan refresh were the
leading CPU paths. The cold and warm joined Local controls were
1,236 vs 1,242 µs and 240 vs 237 µs per batch. The lossy Local control
took 494.6 vs 495.6 ns per lookup and returned 358 candidates on both
revisions. Exact Local cache hits remained near 193 ns with zero
allocations. The representative Index controls preserved their
allocation counts and lossy candidate count.

`go test -covermode=count -coverprofile=coverage.out ./...`,
`go vet ./...`, and `git diff --check` passed. Coverage was 39 of 39
changed executable production lines.

## Commands

Compile each revision with the same benchmark sources. When copying the
ordered probe to the baseline, replace the call to
`insertWithDuplicateCheck(id%60, uint32(id), row >= mode.ids)` with
`insert(id%60, uint32(id))`. The request and Build benchmarks can be copied
directly. Run the paired binaries alternately.

```bash
export GOMAXPROCS=1
export RULEIX_PRODUCTION_DUMP=/path/to/production-dump.json

go test -c -o ruleix.test .
./ruleix.test -test.run '^$' -test.bench '^BenchmarkProductionDumpLocalRequest100$' -test.benchtime 45000x -test.benchmem
./ruleix.test -test.run '^$' -test.bench '^BenchmarkProductionDumpLocalRequest100$' -test.benchtime 80000x -test.benchmem
RULEIX_PLANNER_ROTATE=1 ./ruleix.test -test.run '^$' -test.bench '^BenchmarkProductionDumpLocalRequest100$' -test.benchtime 35000x -test.benchmem
./ruleix.test -test.run '^$' -test.bench '^BenchmarkProductionDumpFreshLocal100$' -test.benchtime 5000x -test.benchmem
./ruleix.test -test.run '^$' -test.bench '^BenchmarkProductionDump(Build|Retained)Probe$' -test.benchtime 12x -test.benchmem
./ruleix.test -test.run '^$' -test.bench '^BenchmarkProductionShapeBuild$' -test.benchtime 450ms -test.benchmem
./ruleix.test -test.run '^$' -test.bench '^BenchmarkOrderedInsertProbe$' -test.benchtime 400ms -test.benchmem
./ruleix.test -test.run '^$' -test.bench '^BenchmarkProduction(JoinLocal|ShapeSearch|ShapeLossySearch|ShapeExactCacheEntryHit|ShapeEqualityOnlySearch)$' -test.benchtime 220ms -test.benchmem
./ruleix.test -test.run '^$' -test.bench '^BenchmarkProduction(ShapeLocalRetainedMemory|JoinLocalRetainedMemory)$' -test.benchtime 25x -test.benchmem
```

Use `-test.cpuprofile` and `-test.memprofile` for paired runs. The full
Build profile included JSON parsing during setup. In the profile of the
high-water candidate, cumulative bitmap `Add` samples dropped from 1.72 s
to 1.29 s and the ordered insertion path from 0.85 s to 0.60 s. In the
first lossy Local sweep, short runs suggested a slowdown. Isolated alternating
2 s profiles measured 494.4 vs 496.8 ns/op, zero allocation on both, and
the same result counts. The hot path was exact query-cache hit validation,
which bypasses the Include planning memo.

## Incremental index construction

The 2026-12-16 comparison used b4d85c3985145d8dc70d5f10999c9c8c576425e1
and the same production sources with Git blobs f740b603174a3d73b9b79a7ae65611041d67d9a4
for `builder.go` and 072dbfb5ca83ff7a541bce0c9afb430c5cc49209 for `incremental.go`.
Apple M1 Max, macOS 26.6.2 arm64, Go 1.27.3, CPU 1. Each of six rounds used
one permutation of the three variants, with a fresh process for each sample.
The 38,098-row fixture used the production_shape benchmark, memory benchmark
and public benchmark test files plus the generic pointer helper in ruleix_test.go.
Build these with `go test -c`. For the incremental variant replace each timed,
warmup and search setup build with `NewBuilder`, a checked `Add(c, ids[i])`
for each constraint in slice order and a final `Build`.

Run each binary with `-test.run '^$' -test.cpu 1 -test.benchmem` and
`-test.bench '^BenchmarkProductionShapeBuild$'` at `-test.benchtime 1x` and
`10x`. Measure process peak RSS with `/usr/bin/time -l`. Use the same flags
with `BenchmarkProductionShapeRetainedMemory` at 5x for primed builds and
`BenchmarkProductionShapeSearch` at 500ms for repeated batches. Medians follow.

| Metric | Baseline | Schema.Build | NewBuilder and Add |
| --- | ---: | ---: | ---: |
| First build ms | 39.19 | 39.19 | 39.66 |
| First build bytes / allocations | 9,130,752 / 30,480 | 9,130,760 / 30,476 | 9,130,696 / 30,474.5 |
| First build process peak MB | 27.74 | 27.75 | 27.43 |
| Ten builds ms/op | 34.17 | 33.04 | 34.45 |
| Ten builds bytes / allocations per op | 5,105,195 / 30,178 | 5,105,199 / 30,174 | 5,105,110 / 30,172 |
| Ten builds process peak MB | 40.73 | 40.23 | 39.97 |
| Primed build ms | 34.23 | 32.73 | 33.41 |
| Primed bytes / allocations per op | 4,657,983.5 / 30,146 | 4,658,006 / 30,142 | 4,657,911.5 / 30,140 |
| Retained bytes/index | 1,309,028.5 | 1,309,041.5 | 1,309,036.5 |
| Search 1 µs | 94.12 | 98.25 | 98.74 |
| Search 100 µs | 280.85 | 280.15 | 280.31 |

All variants retained 34.36 bytes per ID. Search used 14,347 B and 22 allocations
for one query and 155,839 B and 126 allocations for 100. Build allocation
counts fell. Median allocated and retained byte counts differed by less than 0.002%.

The initial single-query timing gap prompted two fixed-count repeats of
`-test.bench '^BenchmarkProductionShapeSearch$/Repeated/Batch=1$'`.
In baseline, Schema.Build and manual Add order, six rounds at 15000x gave
93.66, 94.97 and 93.92 µs. Twelve rounds at 5000x gave 94.29, 93.37 and
93.95 µs. The direction reversed and the ranges overlapped. These runs
show no consistent search slowdown on this fixture.

## Build sizing

`schema.NewBuilder(ruleix.WithSizeHint(n))` estimates the number of
`Add` calls, including repeated external IDs and wildcards. The option
belongs to that builder. Zero selects the schema forecast. Last option wins
when all are valid. A negative count or nil option makes the first and all
subsequent operations fail. Existing direct calls to `NewBuilder()` work.
Method expressions, stored method values and interfaces with a fixed
zero-argument signature need the variadic signature. There is no change
to `Zip`, iteration, accepted input sizes, query semantics or memory limits.

### State and allocation

The schema retains one forecast per counter. It also keeps the most recent
actual row count for diagnostics. A successful completion takes its own
observations and updates the then-current schema in completion order.
Failed or abandoned builders publish nothing. Concurrent schema operations
still require synchronization. A builder copies its initial sizing parameters
and never rescales the stored counters in place. Inspector snapshots use
observed counts before smoothing.

For a new count at least as large as the forecast, use the new count.
Otherwise subtract one fifth of the difference, rounded up. After
1,000,000 then repeated builds of 10 the forecasts are 800,002, 640,003,
512,004 and eventually 10. A return to 1,000,000 resets the estimate at
once. Empty builds participate. No history, peak list or input rows survive.
The old two-count equality extrapolation is superseded.

The size hint is bounded at 2²⁴ for speculative allocation. Multiply the
bounded estimate by the forecast fraction for each dimension using a full
width product, retaining at least one slot for a previously nonzero share.
A previously absent dimension may grow from zero. The hint never truncates
insertions. Ordered reservations use tighter limits.

| Component | Forecast and allocation |
| --- | --- |
| External IDs | Unique external values in insertion order. Without explicit sizing allow 5% growth. Defer above 4,096 distinct IDs or 256 on a cold hint. |
| Include and Exclude | Count distinct keys independently. Without an explicit hint, allow 5% growth below 16,384 keys and 1% above or at that threshold. For a known share below 1/16, cap explicit sizing at 5% growth. Defer above 65,536 keys or 256 on a cold hint. |
| Ordered comparisons | Smooth both distinct values and block counts. Cap the first block at 128 items and the block estimate at 1,024 before margin. A cold hint starts with at most eight estimated blocks. |
| Between | Size both ordered endpoints independently. |
| CompareBy | Each of five operators has its own pair of ordered counters. Split a cold estimate five ways. Only observed operators allocate indexes. |
| WithinRadiusBy | Count inserted circles before spatial planning and interning. Repeated IDs contribute every circle. Wildcards contribute none. |
| All and decorators | Forward estimates to the same numbered children. Canonical aliases share state. Structural nodes and match-all leaves need no extra counter. Lossy keeps its existing accounting and final checks. |

Large ID and equality reservations wait for at least 256 distinct values
and 1/32 of the forecast, except [measured Include](release-0.11.0.md#reservations), which reserves a 1/128 sample at 256 keys. On a cold Include sample, more than 1/16 extra
rows relative to the distinct keys cancel the speculative jump. Apply a
similar check to row-sized ID reservations below the ordinary map switch.
At 65,536 distinct IDs the ordinary map switches to a table sized for 131,072 IDs.
A confirmed estimate of at least 65,536 can switch earlier. Rehash from
the ordered ID array at 75% occupancy. The probe limit stays at 16 with a
map for overflow keys. Large ID slices double at exhaustion. Trim excess
above both 512 slots and a quarter of the used length. Equality trims an
oversized initial reservation and rebuilds offsets before publication.

A circle estimate above 4,096 waits until a full buffer contains at least
256 circles and 1/64 of the estimate. Without a usable estimate, grow
normally through the first few thousand, keep full chunks of up to 32,768
new circles and flatten once before compilation. Single-buffer builds
avoid the flattening copy. Release chunks and the radius getter before
publication. A level already in source order can read the original slice.
Dense grid and group packing assign stable destinations in the unused
link field and permute in place before ID chains are installed. One-based
links and heads use 32 bits. Above the link range a separate native-width
table preserves all circles for each ID. The wide path was unit-tested on
a forced small fixture. No multi-billion-row allocation was attempted.

### Measurement protocol

Compare main `6d26df4621b345f50f5c2cd7d9d3b3c654d9f76d` with the sizing
change in this commit. Apple M1 Max, macOS 26.6.2 arm64, Go 1.27.3,
GOMAXPROCS=1, GOGC=100. Runs were sequential. Use the same private
96,630-row dump and generated Fresh mixed requests of 100 offers. House
coordinates and mixed radius profiles are synthetic. Caps bound the
number of customers grouped by identical eligibility, not the number
of returned offers. See [production workloads](production-public-benchmark.md).
The wide generator uses unique integer IDs. Reuse the same input arrays
and bank within a comparison. No database or input generation time is charged.

Compile the benchmark harness against both revisions. For the baseline
omit the option and skip the hinted branch. The comparison binaries selected
the same production files and focused test fixtures. The commands below
also work with the full package. Use a writable project scratch directory
and set RULEIX_PRODUCTION_DUMP to the private fixture.

```sh
export GOMAXPROCS=1 GOGC=100
go test -c -o "$D/ruleix.test" .
run() {
  "$D/ruleix.test" -test.run '^$' -test.bench "$1" -test.benchtime="${2}x" \
    -test.benchmem -test.count="${3:-1}"
}
run '^BenchmarkSizing$' 1024 3
run '^BenchmarkSizingRules$' 1024 3
run '^BenchmarkSizingHouse$' 10000
RULEIX_SIZE_WIDE=1 run '^BenchmarkSizing$/^(838860[789]|10000000)$' 1024
RULEIX_SIZE_WIDE=1 RULEIX_SIZE_GC=1 run '^BenchmarkSizing$/^(1000000|10000000)$' 1024
RULEIX_SIZE_WIDE=1 run '^BenchmarkSizingChange$' 1024
run '^BenchmarkSizingPolicy$' 1024 3
run '^BenchmarkSizingLayout$' 1000000 5
run '^BenchmarkProductionBatch$/^Fresh$/.*/^100$' 10000
run '^BenchmarkProductionHouseRadius$/.*/^Fresh$/.*/^100$' 10000
run '^BenchmarkProductionHousePoints$' 10000
run '^BenchmarkLevelScale$/.*/.*/^adaptive$' 1024
run '^BenchmarkGeoCoverGroups$/.*/^auto$' 1024 3
```

Build time includes NewBuilder, Add and finalization. Each reported
sample measures one build. The iteration count is Search calls. Warm the
query outputs, check ordered results against the previous index for equal
inputs and time Search separately. The table uses decimal MB, incremental
TotalAlloc and post-GC live heap above the starting heap. Inputs and the
previous index stay alive. With collection disabled during Build, incremental
peak equals allocated bytes. The GC control samples after every 65,536
inserts, the last insert and finalization. It can miss intra-compile peaks.
It includes sampling overhead. Peak is heap, not RSS. To estimate overlap
above the original input baseline, add the previous index's live bytes once.
Use medians for repeats. A single tail or Build observation is descriptive.

### Isolated changes

Use the protocol above with 1M wide points (three 1024x samples) and the
two mixed production banks (10000x, one pass). Two temporary test binaries
used native or compact links. In each, switch only the stated construction
step on in the common sizing scaffold. For the control keep ordinary append,
native links, no circle forecast, the prior ID map and warmed table, copied
packing and local level slices. These are isolated effects, not additive
predictions. The all-on row predates the final promotion scheduler and
input getter lifetime adjustment. The unmodified main and final comparison
below is the reference for the shipped behavior.

A uses observed circle counts on repeat. B chunks and flattens. C narrows
links and heads. D permutes grid and group storage in place. E borrows
already ordered full levels. F promotes a growing ID map. G doubles large
ID vectors. H trims spare capacity. I scales explicit estimates by observed
shares. J delays speculative reservations until enough values have arrived.
D and E need eligible plans and H needs excess capacity. I requires an
explicit estimate. For these cases the plain control may show no change.

Each cell gives Build ms / allocated MB / live MB / mean Search time.
Search is ns per point for synthetic and µs per 100 offers for production.

| Step | 1M first | 1M repeat | UUID first | UUID repeat | House 50 first | House 50 repeat |
| --- | --- | --- | --- | --- | --- | --- |
| none | 249.60 / 385.31 / 76.47 / 267.50 | 198.52 / 284.85 / 76.42 / 279.80 | 150.87 / 6.35 / 1.86 / 11.65 | 104.10 / 2.42 / 1.86 / 11.74 | 51.07 / 11.76 / 0.92 / 12.56 | 36.01 / 11.47 / 0.91 / 12.35 |
| A | 237.13 / 385.31 / 76.47 / 269.80 | 162.88 / 82.41 / 74.01 / 275.60 | 152.63 / 6.35 / 1.86 / 11.62 | 108.49 / 2.42 / 1.86 / 11.67 | 50.25 / 11.76 / 0.92 / 12.42 | 35.72 / 5.14 / 0.91 / 12.45 |
| B | 221.94 / 232.65 / 74.05 / 268.50 | 159.36 / 132.14 / 74.01 / 275.10 | 165.25 / 6.35 / 1.86 / 12.24 | 110.51 / 2.42 / 1.86 / 11.86 | 50.55 / 7.97 / 0.92 / 12.33 | 36.00 / 7.69 / 0.91 / 12.89 |
| C | 210.70 / 346.36 / 65.41 / 269.20 | 171.89 / 245.93 / 65.37 / 277.50 | 152.87 / 6.35 / 1.86 / 11.49 | 107.24 / 2.42 / 1.86 / 11.78 | 50.44 / 10.56 / 0.87 / 12.68 | 36.03 / 10.28 / 0.86 / 12.57 |
| D | 271.01 / 385.31 / 76.47 / 276.40 | 204.11 / 284.85 / 76.42 / 299.60 | 152.35 / 6.35 / 1.86 / 11.76 | 107.30 / 2.42 / 1.86 / 11.73 | 51.16 / 11.76 / 0.92 / 12.47 | 37.33 / 11.47 / 0.91 / 12.50 |
| E | 221.41 / 385.35 / 76.47 / 272.30 | 220.03 / 284.85 / 76.42 / 289.60 | 156.19 / 6.40 / 1.88 / 11.93 | 104.28 / 2.42 / 1.86 / 11.75 | 50.15 / 11.76 / 0.92 / 12.46 | 35.94 / 11.47 / 0.91 / 12.35 |
| F | 236.15 / 335.95 / 76.47 / 271.80 | 246.69 / 284.85 / 76.42 / 295.40 | 153.64 / 6.35 / 1.86 / 11.61 | 103.94 / 2.42 / 1.86 / 11.68 | 50.82 / 11.76 / 0.92 / 12.41 | 36.39 / 11.47 / 0.91 / 12.30 |
| G | 212.72 / 362.93 / 76.93 / 268.30 | 222.21 / 284.85 / 76.42 / 276.30 | 152.12 / 6.35 / 1.86 / 11.62 | 104.30 / 2.42 / 1.86 / 11.71 | 50.44 / 11.76 / 0.92 / 12.36 | 46.14 / 11.47 / 0.91 / 12.33 |
| H | 214.48 / 385.35 / 76.47 / 268.10 | 220.17 / 284.85 / 76.42 / 283.50 | 154.28 / 6.35 / 1.86 / 11.62 | 104.21 / 2.42 / 1.86 / 11.65 | 50.49 / 11.76 / 0.92 / 12.60 | 35.98 / 11.47 / 0.91 / 12.49 |
| I | 238.43 / 385.31 / 76.47 / 271.60 | 179.89 / 284.85 / 76.42 / 275.30 | 150.41 / 6.35 / 1.86 / 11.66 | 104.04 / 2.42 / 1.86 / 11.62 | 50.45 / 11.76 / 0.92 / 12.30 | 36.05 / 11.47 / 0.91 / 12.43 |
| J | 265.60 / 385.28 / 76.47 / 275.80 | 201.85 / 288.37 / 76.42 / 283.90 | 160.25 / 6.35 / 1.86 / 12.32 | 117.42 / 2.46 / 1.88 / 12.29 | 52.16 / 11.76 / 0.92 / 12.72 | 36.15 / 11.47 / 0.91 / 12.62 |
| ABCDEFGHIJ | 281.80 / 140.06 / 62.51 / 307.30 | 247.62 / 77.09 / 62.01 / 290.00 | 158.80 / 6.35 / 1.86 / 11.70 | 110.74 / 2.42 / 1.86 / 12.41 | 50.95 / 6.68 / 0.87 / 12.74 | 36.25 / 4.77 / 0.86 / 13.43 |

With explicit row counts the corresponding allocation comparison in MB is

| Mode | UUID first | UUID repeat | House 50 first | House 50 repeat |
| --- | ---: | ---: | ---: | ---: |
| Eager row count everywhere | 73.682 | 73.845 | 27.861 | 27.926 |
| I only | 73.682 | 2.374 | 27.861 | 5.142 |
| J only | 6.404 | 7.751 | 5.476 | 26.262 |
| Combined | 6.404 | 2.374 | 5.055 | 4.770 |

Eager allocation multiplies a row count by the number of equality leaves,
including absent keys. A first attempt to delay just the ID table still
allocated 10.74 MB on UUID. Waiting for 1/8 of the expected distinct keys
alone allocated 11.03 MB and made repeat use 2.94 MB. The dump has 25,911
customer keys and 1,447 external IDs. Its first 1,024 customer keys arrive by
row 1,042. A very early sample looks almost unique. Waiting for a 1/32 sample
and testing repeats before reserving avoids the jump. Keep established
moderate equality forecasts eager to avoid rebuilding an already sized map.

### Sizing trade-offs

The sweep before the final getter lifetime adjustment used production source
fingerprint `428f4f2e2b76`, the compact version `e0579e8ff471`. Reproduce
these prefixes by hashing the sorted changed production Go files with
`git diff --name-only 6d26df46 HEAD -- '*.go' | grep -v _test | sort | xargs shasum -a 256 | shasum -a 256`
at this commit, or the corresponding working tree for the earlier sample.

On 100k stable circles, margins 0/5/10/25% used 7.55/7.83/8.04/8.64 MB
and retained 6.11/6.31/6.51/7.11 MB. At +5%, exact prior size vs a 5%
margin used 13.13 vs 7.90 MB. At +10%, 0 vs 10% used 15.97 vs 10.74 MB.
At 2×, all four used 25–26 MB. Keep zero extra circle margin for stable
builds. Supply the new row count for predictable growth.

For 100k → 10 → 100k the forecast replay retained 0/50/80/90/100% of
the difference. Recovery allocated 19.05/16.47/14.65/15.30/7.55 MB
in 15.71/14.20/14.76/16.42/13.09 ms. Full retention never adapts down.
80% was the lowest allocation among the decaying variants in this replay.
At 1M → 10, allocated bytes fell from 16,796,504 to 3,560. The return
to 1M fell from 385.34 to 135.84 MB and 288 to 179 ms. At 10M → 100k,
178.50 to 32.63 MB allocated, 91.03 to 6.69 MB live, 20.05 to 15.50 ms.
For 100k after 100k, hints 10k/100k/1M used 18.46/7.51/69.15 MB
and 15.51/13.59/18.62 ms. All retained 6.07 MB. A large overestimate
can still cost more temporary memory than no hint once thresholds are met.

A separate 1,048,576-circle strided refinement loop used 41.94 MB for
direct compact storage, 41.95 MB for 32k segments and 83.89 MB for
segments followed by flattening. The first five-run medians were
13.53/16.34/13.24 ns, the repeats 15.19/13.78/12.69 and 13.22/15.59/13.44 ns. These do not
establish a universal lookup winner. Keeping segments at runtime would
also require changing grid permutations, level slices and ordered scans.
Use chunks only for uncertain construction and skip them when sizing fits.

### Build and Search measurements

In both tables the first four values describe the first build and the next
four the repeat. Each group gives ms / allocated MB / live MB / mean Search.
Old uses main, release uses compact input lifetime, final denotes the full
sweep immediately before that last adjustment. Plain uses the schema alone.
Hint passes the actual row count. The 10M and production rows are individual
samples. Small changes in these observations should not be read as speedups.

| Rows and build | First then repeat, Search in ns | p99 ns first / repeat |
| --- | --- | --- |
| 10000 old plain | 1.603 / 3.203 / 0.796 / 262.8 / 1.648 / 2.64 / 0.787 / 258.8 | 292.0 / 292.0 |
| 10000 release plain | 1.804 / 2.502 / 0.632 / 258.3 / 1.498 / 0.969 / 0.623 / 255.8 | 292.0 / 292.0 |
| 10000 release hint | 1.492 / 0.96 / 0.615 / 249.7 / 1.492 / 0.96 / 0.615 / 253.8 | 292.0 / 292.0 |
| 100000 old plain | 16.179 / 36.218 / 7.915 / 256.8 / 14.332 / 29.28 / 7.873 / 277.9 | 292.0 / 375.0 |
| 100000 release plain | 17.761 / 20.034 / 6.071 / 264.8 / 16.133 / 7.547 / 6.112 / 294.4 | 333.0 / 375.0 |
| 100000 release hint | 16.423 / 7.506 / 6.071 / 268.8 / 16.464 / 7.506 / 6.071 / 281.7 | 334.0 / 375.0 |
| 1000000 old plain | 261.65 / 385.314 / 76.465 / 278.0 / 210.401 / 284.847 / 76.424 / 288.4 | 375.0 / 375.0 |
| 1000000 release plain | 258.919 / 140.055 / 62.514 / 280.5 / 227.758 / 77.087 / 62.006 / 279.3 | 375.0 / 334.0 |
| 1000000 release hint | 217.259 / 76.685 / 61.605 / 272.9 / 234.285 / 76.685 / 61.605 / 415.4 | 334.0 / 584.0 |
| 10000000 old plain | 4287.381 / 4231.238 / 884.787 / 562.3 / 3685.959 / 3286.234 / 870.229 / 436.5 | 916.0 / 708.0 |
| 10000000 release plain | 4492.62 / 1479.959 / 638.764 / 408.4 / 4189.567 / 769.392 / 642.762 / 585.9 | 625.0 / 1000.0 |
| 10000000 release hint | 3764.237 / 765.394 / 638.764 / 468.1 / 3480.122 / 765.394 / 638.764 / 418.7 | 750.0 / 625.0 |

| Production and build | First then repeat, Search in µs per 100 | First p50 / p95 / p99 / p99.9 µs | Repeat percentiles µs |
| --- | --- | --- | --- |
| uuid old plain | 159.034 / 6.355 / 1.857 / 11.739 / 108.203 / 2.415 / 1.857 / 11.65 | 11.62 / 15.71 / 17.92 / 37.46 | 11.58 / 15.46 / 17.58 / 23.54 |
| uuid release plain | 170.247 / 6.355 / 1.857 / 11.809 / 109.472 / 2.415 / 1.857 / 11.831 | 11.75 / 15.75 / 17.92 / 22.25 | 11.79 / 15.79 / 17.92 / 22.08 |
| uuid release hint | 157.11 / 6.404 / 1.858 / 11.785 / 110.672 / 2.374 / 1.816 / 11.786 | 11.75 / 15.75 / 17.83 / 28.54 | 11.75 / 15.71 / 17.83 / 21.83 |
| 50/uniform old plain | 53.743 / 11.756 / 0.916 / 12.547 / 36.334 / 11.475 / 0.907 / 12.698 | 12.54 / 17.42 / 20.04 / 26.46 | 12.71 / 17.50 / 20.29 / 29.08 |
| 50/uniform release plain | 50.907 / 6.682 / 0.866 / 12.596 / 36.197 / 4.77 / 0.858 / 12.675 | 12.62 / 17.29 / 19.88 / 21.79 | 12.67 / 17.50 / 20.17 / 30.67 |
| 50/uniform release hint | 50.573 / 5.055 / 0.867 / 12.653 / 37.598 / 4.77 / 0.858 / 13.136 | 12.71 / 17.42 / 20.00 / 22.38 | 13.21 / 18.04 / 20.58 / 22.83 |
| 50/mixed old plain | 53.381 / 11.852 / 0.691 / 29.278 / 39.014 / 11.57 / 0.683 / 30.47 | 29.92 / 37.67 / 40.88 / 63.42 | 31.17 / 39.21 / 42.33 / 59.58 |
| 50/mixed final plain | 53.087 / 6.737 / 0.642 / 29.606 / 36.594 / 4.825 / 0.633 / 28.99 | 30.42 / 38.12 / 40.58 / 50.38 | 29.79 / 37.17 / 39.38 / 44.21 |
| 50/mixed final hint | 51.426 / 5.109 / 0.643 / 29.145 / 36.857 / 4.825 / 0.634 / 30.475 | 29.92 / 37.42 / 39.96 / 50.88 | 30.96 / 39.29 / 45.88 / 76.96 |

The production mixed banks used zero Search allocations. Wide 10M queries
used 40 B and two allocations on both revisions. At the grid offset boundary
8,388,607/8/9 the initial plain Build fell from 3525/3510/3510 to
1112/1098/1099 MB. The single-row control initially retained 944 vs 928
bytes. Moving the Build-only pointer behind the radius input and dropping
the input before publication restored 928 bytes. Its cold setup still
allocates 1,744 vs 1,512 bytes. For 10k cold hinted Exact, ordered,
Between, CompareBy and All, allocated MB were 1.081/0.570/0.715/0.598/1.504.

The 10M GC sweep showed incremental sampled peaks of 1865/2326 MB on
main, 1322/769 MB plain and 712/765 MB hinted (first/repeat). Including
the previous live index gives roughly 3211/1408/1404 MB on repeat.
These are sampled high-water marks. In interleaved main/compact/compact/main
plain GC runs, median first/repeat times were 4.22/3.94 vs 4.14/3.16 s.
Cold time varied across runs. End-to-end allocation reduction is more
consistent than the latency change. With GC off some builds took longer.

### Variance and profiles

The first screen covered 41 rule layouts, 13 mixed production banks,
eight UUID cohorts, 40 house cohorts, 90 point mixes, 15 scale cases and
five group layouts. Repeat the plain selectors in main/compact/compact/main
order, 4096x for LevelScale and the world1, cm, long, limited, ordered,
between, compare, exact and all rule controls, 1024x for groups, 10000x
for mixed UUID and House 50, u32/u100 shuffled points and the 100k/1M
sizes. A 72% Between repeat outlier narrowed to a few percent. The two
100k repeat means in the compact run were 298 and 937 ns. Increase to
500000x in reverse order for the latter sizes. Mean first/repeat ns
were 289/285 vs 277/288 at 100k and 282/283 vs 286/286 at 1M.
At 8,388,609 cold, 500000x main/compact/compact/main gave 395 vs
396 ns, p99 729 vs 730 ns. Short-run tails remain sensitive to scheduling.

Use -test.cpuprofile and -test.memprofile with plain 1M and mixed UUID/50
at 10000x, plus ordered/between/limited. Inspect with go tool pprof -top
and -alloc_space. Across calibration and timed cold/repeat 1M runs,
circle append accounted for 953 MiB on main (72% of sampled allocation).
Compact growth and flattening accounted for 155 and 76 MiB respectively.
Grid filling and ordinal lookup accounted for 18% and 15% flat CPU in
the compact profile. Both ordered controls were dominated by Roaring
array unions and container creation in the allocation profiles.

Separate-process House miss timings varied by up to 40%. For a paired check, compile main under a second import path and build main, compact plain and compact hinted indexes from the same House 30 and 50 rows.
For each of eight Fresh cohorts run three passes of 10,000 batches of 100. Verify each ordered result, rotate the first index every 128 batches, reuse outputs and time only Search and reset.
Across 16 median means, plain changed by −0.98% to +0.19% (median −0.41%), hinted by −2.52% to +0.10% (median −1.16%). House 50 mixed means were 12.679/12.606/12.467 µs and p99 20.375/20.250/19.750 µs respectively.
The full independent reference also passed 10,000 batches per radius profile and all 45 point-order mixes. No cross-platform latency claim follows from these local measurements.
