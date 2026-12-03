# Resource-aware update controls

[Active implementation and initial results](../../resource-update-implementation.md).
Baseline production source: dd8535132d532a516688cf55ad200aa58c49106a.
Test-only resource controls are copied unchanged into revision worktrees.
Large workloads are opt-in through RULEIX_RESOURCE_SIZE; default is 38,098.
Always use the mutable Build/Upsert/Sync path, not the immutable test builder.

## Uninstrumented measurements

Compile a binary with the task's `resource_*test.go` controls, then run:

```sh
python3 docs/experiments/resource-updates/run-baseline.py BASELINE_BINARY \
  --size 5000000 --iterations 20 --output /tmp/ruleix-resource-evidence/baseline-5M
```

This selects one exact benchmark leaf per process: patches 1/16/256, changed,
unchanged, and alternating deletion/reinsertion, isolated and three readers.
Changed patches alternate two activity intervals. A special all-wildcard ID
ensures a successful probe; concrete customer keys of every updated ID exclude
those IDs from the probe. Every reader result, including insertion order, must
match the expected unchanged result, and the final surviving first patch ID
must match its own complete constraint. Generation/changed-posting correctness
also requires the full differential tests; this probe alone does not prove it.

Each leaf has a 100ms idle reader control. Contended writes arrive every 25ms;
late writes are not dropped. Public Search elapsed time includes scheduling,
execution and mutex waiting. All-request histogram rounding is <=3.125%; the
reported maximum is exact. Upsert calls are timed independently of arrival
pacing. Paced ns/op is not Upsert time. Contended allocations include readers.
Do not run compilers, tests, profilers or other benchmarks concurrently.
An initial single-revision sample is not a comparative improvement claim;
final comparisons require interleaved baseline/candidate repetitions.

## Direct write-lock instrumentation

Use a separate detached worktree at the exact measured revision, copy the same
test controls, and apply the diagnostic overlay:

```sh
git -C PROBE_WORKTREE apply --unidiff-zero /absolute/path/publication-probe.patch
cp /absolute/path/publication-probe.go.txt PROBE_WORKTREE/resource_publication_probe.go
```

Compile in that worktree, then run the same runner with `--probe`. This replaces
only the mutex field type with a wrapper embedding the original RWMutex. Its
RLock/RUnlock methods remain inherited. Lock records monotonic time immediately
before/after acquisition; Unlock records elapsed hold time immediately before
releasing. Atomics expose cumulative durations, sampled before/after each Upsert.
Construction and reset writes are excluded by subtraction. Diagnostic fields
change Index layout and add writer timing work, so use this binary only for
separate lock diagnostics, never the canonical uninstrumented Search or memory
comparison. The overlay is not a permanent public API or production feature.

## Isolated observed refresh peak

Compile a clean baseline with the resource test harness, then select one batch:

```sh
GOMAXPROCS=4 RULEIX_RESOURCE_SIZE=5000000 BASELINE_BINARY \
  -test.run='^TestResourceCensus' \
  -test.bench='^BenchmarkResourceProductionRefreshPeak$/^5000000$/^16$' \
  -test.benchtime=1x -test.benchmem
```

Repeat for 1M/5M and batches 1/16/256. Two GCs precede each patch, with original
input alive across the heap baseline and patch. The existing 250us sampler and
post-call HeapAlloc yield an observed extra peak, not an exact maximum. There
are no readers in this memory-only control. Its ns/op includes sampling and GC
and is not an Upsert latency result. All initial metric rows, including peaks,
are archived in `baseline.jsonl`; candidate acceptance requires repetitions.

## Identity integration controls

[Measurements](../../posting-identity-evidence.md) compare dd85351 with the
identity checkpoint. Use the same binaries and no concurrent jobs:

```sh
python3 docs/experiments/upsert-contention/controls.py BASELINE_BINARY CANDIDATE_BINARY \
  --output /tmp/ruleix-resource-evidence/identity-controls
python3 docs/experiments/upsert-contention/repeat-search.py BASELINE_BINARY CANDIDATE_BINARY \
  --output /tmp/ruleix-resource-evidence/identity-repeat \
  --case BenchmarkSyncPublicSearch/equality/16 \
  --case BenchmarkSyncPublicSearch/lossy/1 \
  --case BenchmarkSyncPublicSearch/composite/1 \
  --case BenchmarkSyncCompactPublicSearch/eight \
  --case BenchmarkSyncPublicSearch/exclusion/100
```

The --case option is repeatable; absent it, the previous default selectors are
unchanged. Repeat composite/1 independently when absolute timing drift or a
small exploratory p-value needs investigation. Source-only timing changes must
not be attributed to an unproved ABI or allocation-layout hypothesis. Final
pause-reduction acceptance is still pending the complete prepared-delta path.

## Native reverse-column layout probe

```sh
go test -c -o /tmp/ruleix-native-codec.test .
python3 docs/experiments/resource-updates/measure-native-codec.py \
  /tmp/ruleix-native-codec.test --size 5000000 --samples 3 \
  --output /tmp/ruleix-resource-evidence/native-codec
```

This alternates regular and PCG(17,29)-shuffled paired row/ID slot order. Inputs
and the mutable index remain alive across both two-GC heap samples. The timed
region constructs numeric reverse columns from native postings; it excludes
initial index construction. One iteration per process is required. Columns are
not attached to Index; measured retained bytes include their maps, page headers
and numeric payload. Capacity/payload and unique/shared page counts are separate
metrics. B/op is total allocation, not sampled peak. No Search-pause improvement
is inferred. See [the layout evidence](../../posting-identity-integration.md).

## Prepared payload controls

```sh
python3 docs/experiments/resource-updates/compare-prepared.py BEFORE_BINARY AFTER_BINARY \
  --size 5000000 --batch 16 --operation changed --load readers \
  --iterations 20 --samples 3 --output /tmp/ruleix-resource-evidence/prepared-payload
```

Select --probe only for two binaries carrying the identical diagnostic overlay.
The default uninstrumented run reports public Search latency, total Upsert time
and allocations; the overlay adds actual write wait/hold distributions. Cases
are isolated processes and revision order alternates within pairs. Reuse the
existing idle Search/retained/peak controls with the same two production sources.
The [prepared payload contract](../../prepared-payload-updates.md) distinguishes
this intermediate implementation from the complete short-publication goal.

## Long reader-only and GC diagnostics

```sh
python3 docs/experiments/resource-updates/measure-reader-only.py BEFORE_BINARY AFTER_BINARY \
  --size 5000000 --samples 3 --output /tmp/ruleix-resource-evidence/reader-only
python3 docs/experiments/resource-updates/compare-prepared.py BEFORE_BINARY AFTER_BINARY \
  --benchmark BenchmarkResourceProductionNoGCContention --size 5000000 --batch 16 \
  --iterations 20 --samples 3 --output /tmp/ruleix-resource-evidence/nogc-contention
```

Reader-only regions run three public Search workers for two seconds without
any writer. default retains fixture inputs, nogc disables collection only for
the bounded diagnostic, and released drops fixture rows/IDs after building while
keeping normal GC. It reports per-call allocation, GC cycles, aggregate STW time
and live heap before the region. All expected results must remain equal.
Use one exact leaf and -benchtime=1x. The separate no-GC update matrix is capped
at 100 writes per leaf; use 20x and one process per case. These controls distinguish
publication waits from allocation/GC/input-root pressure; disabling GC is not a
production recommendation, a retained-space result or a substitute for normal-GC
performance acceptance. Do not mix their timings with canonical default controls.

## Unchanged-batch controls

[Results and real-change investigation](../../unchanged-upsert-evidence.md)
compare 6b66d1f and 6cf60f1, including all three unchanged patch sizes:

```sh
python3 docs/experiments/resource-updates/compare-prepared.py BEFORE AFTER \
  --size 5000000 --batch 16 --operation unchanged --load readers \
  --iterations 20 --samples 3 --output /tmp/ruleix-unchanged-public
```

Repeat with --batch 1/256 and --load isolated. Changed/readers rechecks use
--operation changed --iterations 100. Separate idle controls and six-sample
1s rechecks use controls.py and repeat-search.py under upsert-contention.
The archived metadata identifies source and binary hashes; focused profiles
use 100 changed updates, three readers and memprofilerate=16384.
