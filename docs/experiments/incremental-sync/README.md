# Mutable lifecycle comparison

The maintained contract and measured results are in
[the synchronization document](../../incremental-sync.md).
The baseline uses iterator Build; the candidate uses Build, Upsert, and Sync.
Both execute the same public Search workload and verify ordered-result digests.

## Reproduction

Use the revisions listed in the evidence section. Build the candidate in its
checkout. Add the common probes and the compatibility adapter to a detached
baseline worktree (these are test-only controls):

```sh
git worktree add --detach /tmp/ruleix-sync-control BASELINE_REVISION
cp sync_search_benchmark_test.go sync_retained_benchmark_test.go \
  sync_peak_benchmark_test.go sync_digest_test.go \
  sync_compact_benchmark_test.go /tmp/ruleix-sync-control/
cp docs/experiments/incremental-sync/baseline-adapter.go.txt \
  /tmp/ruleix-sync-control/sync_comparison_fixture_test.go
go test -c -o /tmp/ruleix-sync-candidate.test
(cd /tmp/ruleix-sync-control && go test -c -o /tmp/ruleix-sync-baseline.test)
python3 docs/experiments/incremental-sync/compare.py \
  /tmp/ruleix-sync-baseline.test /tmp/ruleix-sync-candidate.test \
  --output /tmp/ruleix-sync-measurements
```

Run on an otherwise idle machine. The runner sets GOMAXPROCS=1 and interleaves
baseline/candidate/candidate/baseline/baseline/candidate. It records individual
outputs and median metrics. Compare digest lines as well as timings.
Search uses 200ms per case; compact public Search uses 300ms with 32,768
unique intervals. Retained heap uses five indexes and two GCs;
peak probes use one refresh of sixteen IDs in a 65,536-ID index. Their timing
includes setup and the 250us sampler and must not be reported as patch latency.
The ordinary peak probe changes equality keys; compact peak changes both bounds
as well. The baseline intentionally keeps the previous index alive during its
replacement, matching a rebuild while an application still owns the old index.

## Focused profiles

For each binary, run identical selectors and durations, with separate files:

```sh
GOMAXPROCS=1 BINARY -test.run='^$' \
  -test.bench='^BenchmarkSyncCompactRefreshPeak$' -test.benchtime=1x \
  -test.cpuprofile=/tmp/REVISION-compact.cpu \
  -test.memprofile=/tmp/REVISION-compact.alloc -test.memprofilerate=1
go tool pprof -top -alloc_space /tmp/REVISION-compact.alloc
go tool pprof -top /tmp/REVISION-compact.cpu
```

Use the same profile commands for public ordered Search or production Lossy
Search when investigating those paths. Profiling changes heap behavior; use the
unprofiled interleaved probe for reported peak memory. Candidate-only operation
latency is measured by `BenchmarkSyncUpsert` with `-benchtime=1s -benchmem`.

To reproduce changed-code coverage against the implementation baseline:

```sh
go test ./... -coverprofile=/tmp/ruleix-sync.cover
python3 docs/experiments/incremental-sync/diff-coverage.py \
  /tmp/ruleix-sync.cover --base 2a9339958dbe119c5aebc2f9c53b9dc89009eaa8
```

## Longer controls

Use the source revisions from the evidence report. For the small-result
correction, interleave baseline/previous/candidate/candidate/previous/baseline/
baseline/previous/candidate, where previous is f9b48c0 and candidate is f8213f7.
Run the same selector once with default GC and once with automatic GC disabled:

```sh
GOMAXPROCS=1 BINARY -test.run='^$' \
  -test.bench='^BenchmarkSyncPublicSearch/equality/(16|100)$' \
  -test.benchtime=1s -test.benchmem
GOMAXPROCS=1 GOGC=off BINARY -test.run='^$' \
  -test.bench='^BenchmarkSyncPublicSearch/equality/(16|100)$' \
  -test.benchtime=500ms -test.benchmem
```

Single-query controls use B/C/C/B repeated three times (six samples per revision):

```sh
GOMAXPROCS=1 BINARY -test.run='^$' \
  -test.bench='^BenchmarkSyncPublicSearch/(composite|exclusion|lossy)/1$' \
  -test.benchtime=1s -test.benchmem
```

For peak-heap controls, repeat the standard peak selectors with `GOGC=off` and
`-test.benchtime=1x`; report only their heap metrics. Rate-1 allocation profiling
and GC-disabled runs do not establish normal operation latency.
