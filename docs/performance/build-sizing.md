# Build sizing measurements

Related design and context: [build-and-local-lookup](../build-and-local-lookup.md).

## Measurement protocol

Compare main `6d26df4621b345f50f5c2cd7d9d3b3c654d9f76d` with the sizing
change in this commit. Apple M1 Max, macOS 26.6.2 arm64, Go 1.27.3,
GOMAXPROCS=1, GOGC=100. Runs were sequential. Use the same private
96,630-row dump and generated Fresh mixed requests of 100 offers. House
coordinates and mixed radius profiles are synthetic. Caps bound the
number of customers grouped by identical eligibility, not the number
of returned offers. See [production workloads](../production-public-benchmark.md).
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
