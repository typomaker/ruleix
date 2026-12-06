# Adaptive Between experiment evidence

See [the maintained report](../../adaptive-between.md) for branch contracts,
interpretation, input identity, corrections and final acceptance.

Each phase is an immutable production snapshot against its recorded parent.
`pair/prepared.json` records both executable hashes, production source hashes,
the common scalar/benchmark fixture hashes, Go version and preparation commands.
`pair/source.patch.json` is a lossless patch from that parent to the snapshot.
Run metadata records exact commands, environment, order and iteration counts.
Neither the original private production dump nor executable binaries are stored.

The existing tools prepare equivalent binaries:

```sh
python3 -B docs/experiments/dispatch-candidates/snapshot.py /tmp/adaptive-phase
python3 -B docs/experiments/dispatch-candidates/run.py prepare \
  --output /tmp/adaptive-phase/pair \
  --baseline PARENT --candidate PARENT --harness 3238854 \
  --snapshot /tmp/adaptive-phase/snapshot \
  --native-fixture adaptive_batch_benchmark_test.go
```

Use the full parent hash from the desired prepared identity. For a historical
pre-commit snapshot, reconstruct its production files from the lossless patch;
use the exact common fixture captured in that phase. Every archive has a
normalized file manifest with SHA256 values. Coverage is gzip-compressed; large
text listings are split into ordered parts of at most 480 lines. CPU and memory
profiles are byte-preserving copies. Diagnostic profiles are not acceptance
latency samples.

```sh
python3 -B docs/experiments/dispatch-candidates/run.py measure \
  --output /tmp/adaptive-phase/pair --dump ORIGINAL_DUMP \
  --suite review --label focused --iterations 10000 --cycles 2 \
  --pattern '^BenchmarkProductionBatch$/^Fresh$/^mixed$/^100$'
```

Measurement tools acquire the shared benchmark lock. Search, Build, retained
heap, profiling and checks must run sequentially. The baseline uses the same
public Search harness and pre-timing GC normalization as the candidate. Fresh
generation remains outside timing, while GC during Search remains enabled.
Archive files include the untimed census source and its source hashes. Its
instrumentation is confined to a disposable clone and never enters timed code.
