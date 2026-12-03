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
