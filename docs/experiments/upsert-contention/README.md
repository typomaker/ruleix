# Upsert and Search contention controls

[Results](../../upsert-contention.md) and the
[resource-planning proposal](../../incremental-locking-plan.md) are canonical.
The original staged Roaring experiment is unrelated to these controls.

## Build identical workloads

Baseline scan: c3b68bd4548d09d2b0455c0089f3befc7c5e1cc5.
Lookup: 85e2b96ed0bc6810d936cc1bfe53b9b173518d3f.
Copy the task's test harness into detached worktrees:

```sh
git worktree add --detach /tmp/ruleix-contention-scan c3b68bd
git worktree add --detach /tmp/ruleix-contention-map 85e2b96
cp upsert_contention_*test.go /tmp/ruleix-contention-scan/
cp upsert_contention_*test.go /tmp/ruleix-contention-map/
(cd /tmp/ruleix-contention-scan && go test -c -o /tmp/ruleix-contention-scan.test)
(cd /tmp/ruleix-contention-map && go test -c -o /tmp/ruleix-contention-map.test)
python3 docs/experiments/upsert-contention/run.py \
  /tmp/ruleix-contention-scan.test /tmp/ruleix-contention-map.test \
  --output /tmp/ruleix-contention-results
```

The runner sets GOMAXPROCS=4 and interleaves scan/lookup/lookup/scan/scan/lookup
within each case. Default `-benchtime=20x` produces twenty real replacements.
Sizes are 65536/262144/1048576 bulk IDs plus one unchanged probe. Patches contain
1/16 existing IDs and alternate equality keys and both numeric bounds.
Equality and Include/ordered/Between composite schemas are exact. Initial
construction is outside the measurement. Three readers use public single-query
Search; they verify that the untouched probe is emitted once on every request.
The updated query is checked after the writer loop too.

Each case first measures an idle 100ms reader control. Isolated cases then run
only Upsert. Contended cases issue twenty writes at a 25ms arrival cadence.
Late writes run immediately; they are not discarded. Therefore an overloaded
version can remain continuously write-locked. Report actual updates/s along
with the nominal 40/s demand and exclude paced ns/op from Upsert latency claims.

The latency histogram retains every sample with <=3.125% bucket rounding. Maxima
are exact observed maxima, not SLA bounds. Search elapsed time includes mutex
wait, execution, GC and scheduling. Overall p99 can hide rare writer pauses.
B/op in contended cases includes reader allocations and is not Upsert-only cost.
The idle window measures this instrumented driver, not bare Search throughput.

## Preparation experiments

Create two more 85e2b96 worktrees and copy the same harness files. Apply
`input-prepare.patch` to one and `serialized-plan.patch` to the other, then build.
The first moves only batch-ID allocation before the search mutex. The second
serializes Upsert and Sync with a writer mutex and moves the whole existing
read-only plan before the search mutex. Neither prepares leaf replacements or
avoids global search preparation.

```sh
git -C PREPARED_WORKTREE apply --unidiff-zero /absolute/path/to/input-prepare.patch
git -C WRITER_PLAN_WORKTREE apply --unidiff-zero /absolute/path/to/serialized-plan.patch
```

Use the largest size and a sixteen-ID patch for isolated/readers controls.
Interleave lookup/variant/variant/lookup/lookup/variant, 20x each, separately for
equality and composite. Select components exactly, e.g.:

```sh
GOMAXPROCS=4 BINARY -test.run='^$' \
  -test.bench='^BenchmarkUpsertSearchContention$/^composite$/^1048576$/^16$/^readers$' \
  -test.benchtime=20x -test.benchmem
```

The independent read-only planner control uses:

```sh
GOMAXPROCS=4 BINARY -test.run='^$' \
  -test.bench='^BenchmarkUpsertReadPlan$/^composite$/^1048576$/^16$' \
  -test.benchtime=100x -test.benchmem
```

It runs serially on unchanged state; it is a hot planner microbenchmark, not
whole-Upsert latency and not a prediction of validation tails for user callbacks.

## Profiles excluding initial population

Run a single selected contention case per process with:

```sh
GOMAXPROCS=4 RULEIX_UPSERT_PROFILE=/tmp/profiles/lookup-composite BINARY \
  -test.run='^$' \
  -test.bench='^BenchmarkUpsertSearchContention$/^composite$/^1048576$/^16$/^readers$' \
  -test.benchtime=100x -test.memprofilerate=16384
go tool pprof -top -cum -focus='\.Upsert$' /tmp/profiles/lookup-composite/cpu.pprof
go tool pprof -top -alloc_space \
  -base=/tmp/profiles/lookup-composite/alloc-before.pprof \
  /tmp/profiles/lookup-composite/alloc-after.pprof
go tool pprof -raw -base=/tmp/profiles/lookup-composite/block-before.pprof \
  /tmp/profiles/lookup-composite/block.pprof > /tmp/profiles/lookup-composite/block-raw.txt
```

Repeat identically for scan, lookup and both preparation variants, with separate
directories named VERSION-MODE inside OUTPUT/profiles. CPU recording and block
sampling begin after construction and idle control. Before/after profiles remove
calibration events and initial allocations. Allocation deltas include readers
and profiler startup. Profiled latency is diagnostic, not the unprofiled result.

Save CPU `-top -cum -focus='\.Upsert$'` output as `cpu-top.txt` in each directory.
Then `python3 analyze.py OUTPUT` writes conditional RLock/Lock event counts,
mean blocked duration, aggregate wait, and focused writer CPU shares. Aggregate
reader wait sums three goroutines; it can exceed wall time. This is actual
runtime-recorded RLock blocking, not an estimate from Search maxima.

## Fingerprint mitigation and independent controls

The accepted candidate is lookup plus `bitmap-fingerprints.patch`. Apply that
patch with `git apply --unidiff-zero` to another 85e2b96 worktree, copy the same test harness, and compile a
candidate binary. The patch also makes the measured production delta independent
of documentation-only commits. Repeat the focused twenty-write equality and
composite cases above, with lookup/candidate/candidate/lookup/lookup/candidate.
Use the same 100-write CPU/allocation/block protocol for both binaries; the
reported recheck directories are `recheck-lookup-MODE` and `fingerprints-MODE`.
The cache exists only within an interning pass and is enabled for mutable
preparation, not the independent immutable control.

Run independent idle Search and memory controls without other tests/profilers
running:

```sh
python3 docs/experiments/upsert-contention/controls.py LOOKUP_BINARY CANDIDATE_BINARY \
  --output /tmp/ruleix-upsert-contention-evidence/controls
```

This interleaves three samples of every six-schema public Search mode and batch
size (1/16/100), compact interval Search shapes, post-two-GC retained heap (5x),
and ordinary/unique-compact refresh peak probes (1x). GOMAXPROCS=1. Peak heap
sampling is a separate memory diagnostic, never an update latency benchmark.
Search timing uses 200ms per case; source Search functions are unchanged by this
mitigation. Retained and peak controls use the existing 4,096/65,536-ID fixtures,
so they do not establish a universal bound for larger or arbitrary schemas.

Small apparent idle timing differences are repeated independently with six
one-second samples per revision and case:

```sh
python3 docs/experiments/upsert-contention/repeat-search.py LOOKUP_BINARY CANDIDATE_BINARY \
  --output /tmp/ruleix-upsert-contention-evidence/repeat-controls
```

This targets the initial control's compact one/shuffled, Between/16 and
composite/1/100 cases, preserving the interleaved order twice. Do not run these
measurements concurrently with compilation, tests or profilers. The initial
three-sample controls alone are insufficient to establish a small regression.

Archived patches use zero context to keep embedded Go tab indentation clean
under `git diff --check`. Apply them with `--unidiff-zero` to the exact baseline.
