# Ruleix v0.11.0

## Upgrading from v0.10.x

**Update explicit types for the reusable schema.** Replace `*ruleix.Builder[C, ID]`
with `*ruleix.Schema[C, ID]` in fields, function signatures and interfaces that
refer to the result of `ruleix.New`. The usual inferred call still works.

```go
schema := ruleix.New[Constraint, int](rule)
index, err := schema.Build(ruleix.Zip(constraints, ids))
```

For streamed input, create a fresh builder for each index. The optional
estimate counts calls to Add, including duplicates and wildcards.

```go
func build(schema *ruleix.Schema[Constraint, int], entries iter.Seq2[Constraint, int],
    estimate int) (*ruleix.Index[Constraint, int], error) {
    b := schema.NewBuilder(ruleix.WithSizeHint(estimate))
    for c, id := range entries {
        if err := b.Add(c, id); err != nil {
            return nil, err
        }
    }
    return b.Build()
}
```

Discard a builder on input failure. Its first error persists. The schema
updates its estimates only on success. A zero estimate uses those forecasts.
A negative estimate fails at Add or Build. Serialize access to the schema,
including finalization. Published indexes support concurrent Search as before.
Go 1.24, module path, dependencies and the Search signature are unchanged.
To roll back, restore the previous types and input adapter and pin v0.10.15.
Keep the UUID input path until the geographic replacement is validated.

[WithinRadiusBy](../geo-radius.md) reads a point and a radius in meters at
Build. A missing stored point is a wildcard. A present point needs a finite
nonnegative radius. Queries supply a point only. Boundaries are inclusive.
Multiple circles can share one result ID. [Geographic planning](../geo-cover.md)
chooses the spatial representation at Build. [Batch lookup](../shared-geo-search.md)
can reuse repeated coordinates within a request.

## Reservations

In the 10M UUID rebuild, v0.10.15 allocated 219.87 MB and the initial
151e6a75 candidate allocated 242.88 MB. CPU and heap profile runs reproduced
219.99 and 242.98 MB. The final profiled rebuild used 218.53 MB. The large equality index grew its key map and posting
slice repeatedly before confirming a forecast. This storage was short-lived.
The retained heaps were 205.20 and 205.21 MB.

- After 256 distinct keys, reserve the measured Include sample once. Confirm
  the full forecast at the larger of 256 keys and 1/128 of the estimate.
  The intermediate 1/64 experiment with a 1% margin above 65,536 keys took
  220.01 MB. Cold caller estimates still require the 1/32 sample and the
  duplicate check. Ten keys after a million-key build avoid a large jump.
- Without an explicit estimate, allow 1% spare equality capacity starting
  at 16,384 keys. Smaller vectors keep 5%. An unexpectedly growing input
  can outgrow that margin. Supply the new estimate when known.
- Promote the ordinary external ID map at 65,536 distinct IDs and reserve
  room for 131,072. This avoids growing the map until the old crossover.
  The temporary table uses ordinals and retains its bounded collision probes.

An unfinished sample now releases excess capacity at finalization. A test
checks the transition from a million expected keys to 257 actual keys.
The final 10M rebuild allocated 218.46 MB. Cold allocation fell from 756.24
to 749.78 MB. On the original dump, cold construction still costs an extra
1,520 bytes and seven allocations versus v0.10.15. The rebuilt index retains
about 34 KB less. See [sizing semantics](../build-and-local-lookup.md#build-sizing).

## Measurements

Apple M1 Max, macOS 26.6.2 arm64, Go 1.27.3, one Go processor,
GOGC=100, no memory limit. A = v0.10.1 (a859f9d1), B = v0.10.15
(9fb6796e), C = v0.11.0. The first screen, first paired Fresh results and size-hint
tables use the release code before the final incomplete-sample trim.
That last change affects a Build ending with an unconfirmed forecast.
The 50k and short-request controls include that trim. The subsequent
full-posting and singleton fixes affect Search only. The final public
sweep and scaled rows below include both All changes. Only the last public
sweep includes the empty-request guard. All runs used the same private dump, SHA-256
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`,
96,630 constraints, 1,447 modifiers and 25,911 customers. MB means
1,000,000 bytes. Observed peaks are Go heap samples, not process RSS.
The comparison covers this workload and hardware. It cannot certify every
possible schema or bound a future latency percentile.

### Build and Rebuild

The old index stays live through both rebuilds. Clean forces two collections
after the first Build. Warm starts immediately. Times are medians of separate
processes (A/B/C cold and clean 5/7/4 runs, warm 1/3/4). Warm A is a single
observation. Allocation counts come from a latency run. Peak and retained
heap above inputs come from separate 1 ms sampling runs. Retention includes
the current index and schema after releasing the old index.

| Phase | Rev | ms | Allocated MB | Objects | Peak MB | Retained MB |
|---|---|---:|---:|---:|---:|---:|
| Cold | A | 162.05 | 10.332 | 46,526 | 10.288 | 2.737 |
| Cold | B | 160.78 | 6.353 | 25,741 | 6.353 | 1.859 |
| Cold | C | 158.70 | 6.355 | 25,748 | 6.355 | 1.857 |
| Clean | A | 161.43 | 4.171 | 46,358 | 6.908 | 2.569 |
| Clean | B | 111.75 | 2.414 | 25,426 | 4.272 | 1.862 |
| Clean | C | 108.68 | 2.392 | 25,435 | 4.239 | 1.828 |
| Warm | A | 168.29 | 4.171 | 46,352 | 14.459 | 2.569 |
| Warm | B | 111.54 | 2.413 | 25,420 | 8.767 | 1.862 |
| Warm | C | 109.20 | 2.392 | 25,429 | 8.737 | 1.828 |

After the incomplete-sample trim, an additional C-only pass and C/B/B/C
control gave C medians of 163.53 / 116.03 / 110.54 ms (cold / clean / warm).
The clean allocation samples ranged from 2.392 to 2.436 MB against 2.414 MB
for B. Treat differences this small as unresolved. Retention was 1.828 MB.

### Ten million constraints

The [scaled fixture](../ten-million-index-memory.md) streams disjoint copies
with 150,006 IDs and 2,691,203 customer keys. These are synthetic data.
Each process checked 13 queries against a scalar reference, including
prefilled destinations. Seconds below include the 5 ms heap sampler.
Peak is above the fixture and includes any old index. Live is the index alone
after GC. Collection timing affects observed peaks and the ticker can miss
short spikes. A separate profiled C rebuild allocated 218.53 MB. CPU and
sampled heap profiles span both constructions, including input setup.

| Phase | Rev | Diagnostic s | Allocated MB | Objects | Peak MB | Live MB |
|---|---|---:|---:|---:|---:|---:|
| Cold | A | 13.84 | 1064.44 | 4,471,248 | 576.49 | 276.47 |
| Cold | B | 14.53 | 754.30 | 2,228,908 | 393.48 | 214.34 |
| Cold | C | 13.35 | 749.78 | 2,228,425 | 393.58 | 213.78 |
| Clean | A | 15.81 | 432.67 | 4,462,373 | 685.61 | 279.23 |
| Clean | B | 12.54 | 219.87 | 1,165,189 | 431.25 | 205.20 |
| Clean | C | 11.99 | 218.46 | 1,165,360 | 432.25 | 201.75 |

### Initial Search screen

Public Search used the same 124 cases, 10,000 calls per case, one sweep
for A and B/C/C/B for the latest comparison. The median of case-by-case
mean time ratios C/A was 0.682 and C/B was 0.943. Each case has equal weight,
irrespective of production frequency. No case increased reported B/op or
allocs/op. The public oracle and boundary digests matched across all versions
(SHA-256 prefixes `7f087479c5e1` and `4f736ff90053`).

Selected Fresh requests of 100 offers, µs per request. Percentiles use
individual calls. The benchmark mean includes timing overhead.

| Cohort | Rev | Mean | p50 | p95 | p99 | p99.9 | B/op | Allocations/op |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| Mixed | A | 15.495 | 15.625 | 22.083 | 27.541 | 38.417 | 0 | 0 |
| Mixed | B | 13.800 | 13.896 | 19.313 | 23.417 | 29.917 | 0 | 0 |
| Mixed | C | 11.801 | 11.729 | 15.771 | 17.979 | 33.584 | 0 | 0 |
| Broad | A | 19.348 | 18.750 | 25.584 | 28.209 | 74.125 | 1 | 0 |
| Broad | B | 17.034 | 16.501 | 21.729 | 23.729 | 59.791 | 1 | 0 |
| Broad | C | 13.927 | 13.604 | 17.042 | 18.292 | 38.250 | 0 | 0 |

The screen flagged changes over 5% in any time column. This is a repeat
trigger, not a significance threshold. The 19 flagged cases plus broad/1
and Fresh slotzero/100 ran for 50,000 calls each in A/B/C/C/B/A/B/C/C/B
order. The largest mean increase vs B in this follow-up was 2.6%
(zero/1, 180.55 to 185.20 ns). At this scale, a 42 ns clock step can move
a reported percentile by double-digit percentages.

Fresh mixed/100 confirmation, µs per request, median across processes.

| Rev | Mean | p50 | p95 | p99 | p99.9 |
|---|---:|---:|---:|---:|---:|
| A | 15.977 | 16.084 | 22.751 | 28.834 | 50.687 |
| B | 14.521 | 14.542 | 20.416 | 25.021 | 44.937 |
| C | 12.597 | 12.480 | 16.917 | 19.771 | 42.959 |

The higher initial mixed p99.9 did not repeat. At 50k, the storezero/1
p95 and p99 and the tiny/100 and zero/5 p99.9 still warranted longer runs.

### Paired search paths

The three packages share one fixture in one process. A test-only adapter
forces the internal Local strategy. Every bank checks return values and
ordered IDs across all six calls before timing. The short sweep covered
eight cohorts at widths 0, 1, 5, 15, 16, 32 and 64 (8,192 calls, three
runs). Median case ratios C/B were 0.996 public and 0.993 Local. The Fresh
bank uses 10,000 batches per cohort. The paired harness times only the call,
so means differ from the standalone benchmark.

The 1,024-row synthetic bank uses integer keys, two widths and a 32 KiB
Lossy policy. With 2,048 calls and 128-call blocks the All/1 public median
was 11.44 µs for C versus 8.87 for B. Repeating with 32,768 calls,
31-call blocks and the same inputs gave 11.576 vs 11.568 µs. This removes
the apparent penalty without changing Search code. The table uses that
longer run for All/1, Exact, Lossy and the repeated one-offer controls.
Other synthetic rows use 2,048 calls. Scaled queries sample 512 batches of
stored rows at stride 7,919 and repeat them over 10,000 calls. Scaled/1 uses
65,536 calls and Scaled/100 uses 4,096 per sample. Tail rows use the
same block size and 65,536 calls. Times are medians of three samples.

| Case / width | Public µs A / B / C | Local µs A / B / C | C public p50 / p95 / p99 / p99.9 µs |
|---|---:|---:|---:|
| Exclude/1 | 14.630 / 14.655 / 14.855 | 14.548 / 14.886 / 14.769 | 12.666 / 19.792 / 63.541 / 98.750 |
| Exclude/16 | 181.126 / 182.206 / 181.038 | 182.903 / 180.894 / 180.388 | 165.959 / 268.958 / 304.167 / 353.083 |
| Between/1 | 9.366 / 9.580 / 9.352 | 9.125 / 9.587 / 9.356 | 8.084 / 13.583 / 61.875 / 81.584 |
| Between/16 | 149.358 / 150.297 / 149.641 | 148.901 / 149.051 / 148.882 | 128.834 / 254.416 / 313.208 / 416.875 |
| CompareBy/1 | 21.450 / 21.393 / 21.541 | 21.600 / 21.591 / 21.282 | 21.500 / 29.667 / 40.458 / 91.500 |
| CompareBy/16 | 342.933 / 339.223 / 341.929 | 340.603 / 338.738 / 341.338 | 339.125 / 452.208 / 507.458 / 746.875 |
| All/16 | 149.782 / 150.641 / 149.751 | 149.058 / 149.177 / 148.812 | 136.625 / 238.833 / 277.292 / 384.375 |
| mixed/100 | 15.338 / 14.060 / 12.098 | 35.257 / 34.896 / 29.516 | 12.084 / 16.458 / 19.084 / 28.500 |
| tiny/100 | 9.956 / 9.225 / 8.827 | 21.712 / 21.497 / 19.982 | 8.625 / 10.875 / 12.208 / 19.625 |
| medium/100 | 16.567 / 15.058 / 12.883 | 38.444 / 38.169 / 30.173 | 12.792 / 15.500 / 17.666 / 28.417 |
| broad/100 | 19.206 / 17.635 / 14.503 | 45.071 / 44.749 / 40.729 | 14.167 / 18.000 / 20.875 / 46.375 |
| zero/100 | 1.505 / 1.359 / 1.349 | 5.727 / 6.194 / 5.846 | 1.333 / 1.458 / 1.666 / 4.084 |
| storezero/100 | 1.558 / 1.403 / 1.407 | 5.646 / 5.385 / 5.422 | 1.375 / 1.542 / 1.750 / 3.208 |
| slotzero/100 | 1.487 / 1.262 / 1.330 | 4.405 / 4.339 / 4.276 | 1.250 / 1.416 / 1.625 / 3.333 |
| intersectzero/100 | 4.411 / 2.938 / 2.887 | 18.469 / 18.302 / 18.387 | 2.833 / 3.125 / 5.208 / 8.083 |
| Exact/1 | 0.548 / 0.573 / 0.552 | 0.527 / 0.507 / 0.522 | 0.375 / 1.458 / 3.500 / 13.875 |
| Exact/16 | 5.386 / 5.372 / 5.329 | 5.271 / 5.231 / 5.223 | 3.917 / 8.625 / 20.500 / 82.625 |
| All/1 | 11.634 / 11.568 / 11.576 | 11.357 / 11.312 / 11.348 | 10.791 / 17.792 / 51.166 / 105.875 |
| Lossy/1 | 0.593 / 0.574 / 0.592 | 0.563 / 0.567 / 0.533 | 0.375 / 1.500 / 3.875 / 14.042 |
| Lossy/16 | 5.319 / 5.226 / 5.302 | 5.254 / 5.220 / 5.184 | 3.916 / 8.292 / 19.583 / 83.125 |
| Repeated/mixed/1 | 2.941 / 2.716 / 2.711 | 2.840 / 2.700 / 2.502 | 2.083 / 4.750 / 9.500 / 32.834 |
| Repeated/broad/1 | 3.685 / 3.380 / 3.291 | 3.587 / 3.265 / 3.391 | 2.708 / 5.042 / 12.500 / 38.917 |
| Repeated/zero/1 | 0.377 / 0.215 / 0.218 | 0.355 / 0.212 / 0.214 | 0.167 / 0.458 / 0.875 / 3.916 |
| Repeated/storezero/1 | 0.485 / 0.358 / 0.354 | 0.462 / 0.333 / 0.329 | 0.292 / 0.542 / 1.166 / 4.542 |
| Repeated/slotzero/1 | 0.549 / 0.418 / 0.404 | 0.514 / 0.389 / 0.377 | 0.334 / 0.625 / 1.292 / 4.750 |
| Repeated/intersectzero/1 | 2.464 / 2.211 / 2.283 | 2.360 / 2.201 / 2.241 | 1.625 / 4.250 / 9.625 / 32.709 |
| Tail/storezero/16 | 0.697 / 0.544 / 0.539 | 1.384 / 1.258 / 1.236 | 0.458 / 0.959 / 1.792 / 5.667 |
| Tail/storezero/32 | 0.881 / 0.729 / 0.726 | 2.239 / 2.136 / 2.084 | 0.625 / 1.042 / 1.958 / 5.375 |
| Tail/storezero/1 | 0.474 / 0.327 / 0.322 | 0.450 / 0.302 / 0.305 | 0.250 / 0.667 / 0.875 / 3.625 |
| Tail/zero/5 | 0.342 / 0.208 / 0.210 | 0.548 / 0.433 / 0.430 | 0.208 / 0.291 / 0.542 / 2.500 |
| Tail/tiny/100 | 9.479 / 8.473 / 8.013 | 21.029 / 20.997 / 19.771 | 7.417 / 12.042 / 21.542 / 43.208 |
| Tail/slot/1 | 2.046 / 1.834 / 1.829 | 1.970 / 1.803 / 1.679 | 1.584 / 2.875 / 5.042 / 28.209 |
| Tail/identical/15 | 4.907 / 3.823 / 3.188 | 9.278 / 9.108 / 8.263 | 2.917 / 3.958 / 6.667 / 14.250 |
| Scaled/1 | 5.375 / 5.088 / 4.756 | 4.503 / 4.296 / 3.876 | 3.666 / 11.625 / 20.666 / 50.625 |
| Scaled/100 | 436.461 / 405.084 / 408.025 | 408.647 / 392.720 / 381.895 | 346.792 / 575.750 / 752.833 / 1150.416 |


The follow-up screen repeated all 124 cases on the trimmed implementation.
There were no increases in B/op or allocations/op, and the median C/B time
ratio was 0.942. A six-case series at 100k showed large scheduling outliers.
For example B's storezero/16 mean varied from 452 to 1,009 ns on the same
binary. A separate VM was using about seven CPU cores during this run.
The Tail rows above repeat those cases and identical/15 in one process with
31-call rotation, 65,536 calls per case and three samples. For the seven
cases the largest public mean ratio C/B was 1.008. The timings are suitable
for checking repeatable effects, not for establishing a hard tail bound.

### Full postings

In the first 10M comparison a single matching condition took 4.29 µs in
the candidate vs 3.71 µs in B. Three longer, paired runs reproduced the
regression at 5.098 vs 4.458 µs. The same issue was visible on forced Local.
Compression makes a full posting cheap by serialized size. The planner
selected it first among the remaining operands. Skipping its AND still
triggered a decision to switch to per-ID validation. This sent extra IDs
to expensive range membership checks before a selective bitmap could run.

A standalone CPU profile of 5 × 524,288 single-condition calls measured
1.48 s cumulative in matchesCandidateRange on B and 2.86 s on the affected
code. Forcing intersectionCurrent reduced this to 1.63 s. The first correction keeps
compression and skips replanning on the identity. The same profile then
spent 1.49 s there. Median profiled times were 3.567 / 4.218 / 3.401 /
3.729 µs for B / affected / forced / fixed. This intermediate version restores B's allocation
rate of about 790 B and 10.40 objects per scalar call. The slower path
had used 768 B and 9.77 objects. These profiles include repeated searches
on a cold-built index. The paired scaled rows use a rebuilt index.

Skipping replanning alone left a 1.2% higher scalar mean in the paired
run. The allocation profile attributed about 958 MiB to rememberLocalPlan
in B. The final version excludes borrowed full postings before costing
the remaining intersections. It keeps the first source and any owned
temporaries. It also avoids creating a plan for ordinary single-condition
requests, including broad and non-native cases. Existing plan refresh,
observed requests and multi-condition admission remain available.

On the final scaled comparison, scalar Search used 422.5 B and 6.40
allocations per call vs 790.5 B and 10.40 for B. Public mean time changed
by −6.5% for one condition and +0.7% for 100. Forced Local changed by
−9.8% and −2.8%. Small differences and the highest percentiles remain
sensitive to background activity. Only compare within the same run.

### Search after the All fixes

Before adding the empty-request guard, we repeated the 124-case sweep in B/C/C/B order at 10,000
calls per case. The ordered public and boundary digests still matched.
Reported B/op and allocations/op never increased. A repeated broad
single-condition request went from 933 B / 16 allocations to 565 B / 12.
For this table, A uses the original sweep and B and C use this paired sweep.
The two samples per binary leave high percentiles sensitive to scheduling.

| Fresh / 100 | Rev | Mean µs | p50 | p95 | p99 | p99.9 | Allocations/op |
|---|---|---:|---:|---:|---:|---:|---:|
| Mixed | A | 15.495 | 15.625 | 22.083 | 27.541 | 38.417 | 0 |
| Mixed | B | 14.340 | 14.396 | 20.146 | 24.521 | 32.105 | 0 |
| Mixed | C | 11.853 | 11.729 | 16.292 | 18.896 | 31.355 | 0 |
| Broad | A | 19.348 | 18.750 | 25.584 | 28.209 | 74.125 | 0 |
| Broad | B | 18.105 | 17.251 | 23.417 | 34.917 | 67.396 | 0 |
| Broad | C | 14.355 | 13.896 | 17.938 | 21.250 | 40.500 | 0 |

An independent paired pass after the All fixes measured Fresh mixed/100
at 16.675 / 15.366 / 13.153 µs public and 37.397 / 37.040 / 31.305 µs
forced Local. Across the 56 short controls, median C/B mean ratios were
0.981 public and 0.980 Local. The final scaled scalar CPU control measured
3.158 µs per query with 1.25 s cumulative in matchesCandidateRange.

### Empty requests and release check

The public entry point now returns false when both slice lengths are zero.
A mismatch still takes the existing panic path. The arm64 disassembly showed
that even empty requests previously entered the larger batch executor.
For the direct control, build the production index, use the alternating bank
and time one loop around `ix.Search(bank[j%len(bank)][:width], dst)` with
a matching destination length. Require false on every call. Run GC before
each loop. In C/B/B/C order, the two-sample medians for B and C were
2.287 and 0.882 ns for 64 million empty calls, 117.707 and 117.526 ns for
four million one-offer misses. These loop averages include indexing overhead.

The last public sweep used C/B/B/C and 10,000 calls per case. The ordered
result and boundary digests matched both tags. Across 124 cases the median
ratio of mean times was 0.863 vs B and 0.684 vs A. No case increased
reported B/op or allocations/op against either baseline. A uses its
original sweep. Times below are µs per request, with zero allocations/op.

| Fresh / 100 | Rev | Mean | p50 | p95 | p99 | p99.9 |
|---|---|---:|---:|---:|---:|---:|
| Mixed | A | 15.495 | 15.625 | 22.083 | 27.541 | 38.417 |
| Mixed | B | 13.730 | 13.750 | 19.188 | 23.396 | 35.229 |
| Mixed | C | 11.830 | 11.729 | 15.959 | 18.271 | 34.104 |
| Broad | A | 19.348 | 18.750 | 25.584 | 28.209 | 74.125 |
| Broad | B | 16.949 | 16.437 | 21.625 | 23.958 | 59.187 |
| Broad | C | 13.970 | 13.625 | 17.104 | 18.854 | 40.917 |

Individual sub-microsecond results varied. Repeated storezero/1 was
270.4 vs 293.4 ns in the last sweep and 284.7 vs 283.7 ns in the prior
one. The difference did not persist across runs. Two samples per binary
also leave p99.9 sensitive to scheduling.

### Small synthetic builds

The first fixed-order 30-run screen put Exact rebuild at 57.62 vs
51.52 µs. To check for order effects, rotate the first package on each of
60 runs, collecting twice before each timed section and suspending automatic
GC during construction. These small builds are sensitive to cold-start cost.
The table reports median µs and decimal kB allocated per build, A / B / C.

| Rule | Cold µs | Rebuild µs | Cold kB | Rebuild kB |
|---|---:|---:|---:|---:|
| Exact | 113.812 / 117.188 / 116.854 | 45.083 / 46.459 / 47.770 | 297.992 / 276.232 / 276.432 | 142.472 / 126.248 / 126.432 |
| Exclude | 74.230 / 77.958 / 77.105 | 38.895 / 41.250 / 43.521 | 115.464 / 115.560 / 115.752 | 59.568 / 59.056 / 59.232 |
| Between | 1050.124 / 1064.354 / 1076.583 | 1048.188 / 1065.188 / 1048.042 | 1078.200 / 1078.312 / 1078.504 | 1026.544 / 1026.672 / 1026.848 |
| CompareBy | 500.771 / 500.354 / 502.541 | 471.125 / 466.916 / 472.334 | 664.776 / 665.000 / 665.192 | 618.008 / 618.232 / 618.424 |
| All | 1059.897 / 1073.625 / 1080.521 | 1029.396 / 1043.521 / 1049.500 | 928.584 / 927.088 / 927.272 | 873.072 / 870.696 / 870.896 |
| Lossy | 269.979 / 273.312 / 274.604 | 197.729 / 194.417 / 197.083 | 387.016 / 348.872 / 349.072 | 231.512 / 198.888 / 199.088 |

An additional interleaved throughput control kept the previous index alive
and repeatedly used the same factory with ordinary GC. At 400 ms per case,
four samples per version, Exact took 52.829 / 52.831 µs for B / C and
Between 1.582 / 1.525 ms. The Exact CPU samples were dominated by runtime
activity. The benchmark counters show 126,233 / 126,432 B and 35 / 34
allocations for Exact. The incremental builder has a small fixed byte cost.
Small timing differences in the cold-start screen are not consistent
enough to infer a general throughput change.

### Geography and size hints

Neither old tag provides WithinRadiusBy. These measurements compare modes
before the final Search changes. Verification on the release code checks
UUID parity and geographic reference results separately. The house projection groups up to 50 buyers with the same eligibility
at a synthetic point. Uniform circles are 30 m. Mixed assigns 30, 300 and
3,000 m to about 80%, 15% and 5% of centers. The mixed-radius result set can
differ from UUID. The same 10,000 Fresh mixed requests use 100 offers each.
The separate wide-circle fixture uses one point per request.

Pairs show first Build / repeat on a common schema. The estimate is the
number of input constraints. Build runs with automatic GC suspended.
Incremental peak therefore equals allocated bytes at the sample points.
Live is incremental heap after GC with the previous index kept alive.
Search uses normal GC. A single run describes scale and allocation costs,
with insufficient repetitions to rank small latency differences.

| Input | Estimate | Build ms | Allocated MB | Live MB | Search µs | p99 µs | p99.9 µs |
|---|---|---:|---:|---:|---:|---:|---:|
| UUID | None | 154.016 / 107.948 | 6.399 / 2.382 | 1.879 / 1.825 | 11.726 / 11.870 | 17.708 / 18.083 | 22.417 / 21.542 |
| UUID | Yes | 154.049 / 107.064 | 6.404 / 2.418 | 1.858 / 1.838 | 11.726 / 11.853 | 17.750 / 18.125 | 19.583 / 30.584 |
| Uniform | None | 52.274 / 36.061 | 6.682 / 4.770 | 0.866 / 0.858 | 12.442 / 12.534 | 19.750 / 19.792 | 21.709 / 22.000 |
| Uniform | Yes | 50.488 / 35.972 | 5.055 / 4.770 | 0.867 / 0.858 | 12.483 / 12.486 | 19.708 / 19.750 | 21.750 / 21.833 |
| Mixed | None | 51.517 / 36.931 | 6.737 / 4.825 | 0.642 / 0.633 | 29.278 / 29.280 | 39.917 / 39.750 | 53.875 / 48.000 |
| Mixed | Yes | 51.365 / 36.819 | 5.109 / 4.825 | 0.643 / 0.634 | 29.218 / 29.211 | 39.750 / 39.750 | 47.084 / 44.541 |
| 1M | None | 260.088 / 163.550 | 134.343 / 77.087 | 61.990 / 62.006 | 0.267 / 0.275 | 0.333 / 0.334 | 0.542 / 0.542 |
| 1M | Yes | 222.775 / 165.430 | 76.685 / 76.685 | 61.605 / 61.605 | 0.267 / 0.271 | 0.333 / 0.334 | 0.542 / 0.542 |
| 10M | None | 3661.350 / 3549.718 | 1458.518 / 764.241 | 638.764 / 642.762 | 0.385 / 0.404 | 0.542 / 0.583 | 0.750 / 1.042 |
| 10M | Yes | 3219.799 / 3604.377 | 760.207 / 760.207 | 638.764 / 638.764 | 0.403 / 0.407 | 0.583 / 0.625 | 0.792 / 0.833 |

House and UUID Search reported zero allocations per batch. Wide scalar
Search reported two allocations per call with and without the hint.
The estimate saved about 698 MB of construction traffic at 10M circles.
It did little for cold UUID construction because the number of additions
is a poor predictor of distinct customers in this dump.

## Release checks

Tests passed on Go 1.24.0 and 1.27.3, including separate runs with the
race detector and the ruleix_exactgrid build tag on 1.27.3. Vet and
golangci-lint 2.12.2 and 2.14.0 passed. Main package statement coverage
was 95.4%. All 35 executable lines changed since 151e6a75 were covered.

The full house tests ran before the empty-request guard. Each of eight
cohorts matched the original UUID results in order for 10,000 batches
of 100 offers. The level tests checked 10,000 batches of 100 offers per
profile against a haversine reference. Both checks compare the return
value and each ordered ID slice. The final suite repeated the default
house checks and the public sweep above.

## Reproducing the comparison

Use a clean checkout of v0.11.0 and set RULEIX_PRODUCTION_DUMP to the
absolute path of the original fixture. Run one command at a time, with
no competing builds or benchmarks. Use a fresh project-local scratch path.

```bash
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=off
out="$PWD/.tmp/release-011"
mkdir -p "$out/tmp"
export TMPDIR="$out/tmp" GOTMPDIR="$out/tmp"
bash docs/experiments/v0110/standalone.sh "$out/isolated" v0.11.0
python3 docs/experiments/v0110/prepare.py "$out/paired" v0.11.0
for mode in prod synthetic short focus tail build scale rescale miss; do
    count=3
    case "$mode" in
        build) count=60 ;;
        miss) count=5 ;;
        scale|rescale) count=1 ;;
    esac
    ONLY=$mode "$out/paired/paired.test" -test.run '^TestPairedRelease$' \
        -test.v -test.count="$count" -test.timeout=15m
done
```

The paired harness emits revision 0/1/2 for A/B/C. Search route 0/1 is
public/forced Local. Output is mean, p50, p95, p99 and p99.9 in ns, then
bytes and objects per request. Use isolated binaries for allocation
comparisons because runtime activity crosses paired measurement blocks.
Build phase 0/1 is cold/rebuild and reports ns, allocated bytes, objects
and incremental live heap. The initial paired run used both synthetic and
production cases together (omit ONLY).

For each isolated binary, set `bin` to its absolute path and use a distinct
output prefix. The standalone script combines the shared public fixture
with the four archived v0.10.14 probes and the scaled model.

```bash
RULEIX_PUBLIC_DIGEST="$bin.digest" "$bin" -test.run 'Test(Production|ScaleModel)' -test.v
for mode in cold clean-rebuild warm-rebuild; do
    RULEIX_LATENCY_SCENARIO=$mode RULEIX_MEMORY_SCENARIO=$mode \
        "$bin" -test.run '^TestLifecycle' -test.v
done
for mode in cold clean-rebuild; do
    RULEIX_SCALE_MODE=$mode "$bin" -test.run '^TestScaleTenMillionMemory$' -test.v
done
RULEIX_SCALE_MODE=clean-rebuild "$bin" -test.run '^TestScaleTenMillionMemory$' \
    -test.cpuprofile="$bin.cpu" -test.memprofile="$bin.heap" -test.v
RULEIX_SCALAR_CPU="$bin.scalar.cpu" "$bin" -test.run '^TestProfileScalar$' -test.v \
    -test.memprofile="$bin.scalar.heap"
go tool pprof -top "$bin" "$bin.scalar.cpu"
go tool pprof -top "$bin" "$bin.cpu"
go tool pprof -top -alloc_space "$bin" "$bin.heap"
go tool pprof -top -inuse_space "$bin" "$bin.heap"
"$bin" -test.run '^$' -test.benchtime=10000x -test.benchmem \
    -test.bench '^Benchmark(ProductionBatch|AuditProductionBoundary|RedundantProductionMiss)$'
```

Run the candidate-only fixtures from the repository root.

```bash
go test -run '^$' -bench '^BenchmarkSizingHouse$/^(uuid|50)$/^(uniform|plain|hint|mixed)$' \
    -benchtime=10000x -benchmem .
RULEIX_SIZE_WIDE=1 go test -run '^$' -bench '^BenchmarkSizing$/^(1000000|10000000)$' \
    -benchtime=10000x -benchmem .
RULEIX_HOUSE_FULL=1 go test -run '^TestHouse' -timeout=30m -count=1 .
```
