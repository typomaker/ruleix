# Public production harness reproduction

The [maintained report](../../production-public-benchmark.md) defines the
workload, timing boundary, oracle and current evidence limitations.

Use Go 1.27.3 on the recorded Apple M1 Max/Darwin arm64 host. Reserve the
machine for measurement. The script holds `/private/tmp/ruleix-benchmark.lock`
and checks for competing Go/compiler/test/build processes before and after
commands. This cannot exclude uncooperative external workloads.

```sh
TASK_DIR=$(mktemp -d /private/tmp/ruleix-public-repro.XXXXXX)
python3 -B docs/experiments/public-production/run.py prepare \
  --output "$TASK_DIR" --baseline 8f71207 --candidate 083d951 --harness 23019df
python3 -B docs/experiments/public-production/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite matrix
python3 -B docs/experiments/public-production/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite short
python3 -B docs/experiments/public-production/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite long
```

Prepare archives production sources without creating a worktree and copies the
same test fixtures into both sources. The recorded common harness is pinned at
`23019df`; `--harness` reproduces it even after nearby result comments change. Binaries and prepared source
stay immutable. Hashes identify actual source and fixtures; no legacy search
bridge or experimental strategy bridge is compiled into the common harness.
The measurement phase validates the original dump SHA before running; a
missing or different dump fails instead of producing skipped benchmark evidence.
A successful Go exit without any matching benchmark samples also fails.
Raw production rows are never copied into the evidence directory.

Matrix/short defaults are 40,000 calls and one A/B/B/A/A/B cycle. Long defaults
are one million 100-condition calls and two cycles. Each suite writes into a
new directory and refuses overwrite. Test/source/dump identity, exact commands,
load averages, raw results and identical cross-version oracle digests are kept.
These new protocol numbers must not be mixed with historical Local results.

The generic summary parser retains all raw samples, medians and units:

```sh
python3 -B docs/experiments/cardinality-work/summarize.py "$TASK_DIR/matrix" run
python3 -B docs/experiments/cardinality-work/summarize.py "$TASK_DIR/long" run
python3 -B docs/experiments/public-production/significance.py "$TASK_DIR/long"
```

The optional profile suite captures both CPU and allocation profiles with the
same public request harness. CPU labels distinguish search from generation;
allocation stacks still include setup/generation. Do not compare profiled
latency with unprofiled latency. For attribution after a confirmed regression,
prepare another pair with the candidate's immediate production parent.

```sh
python3 -B docs/experiments/public-production/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite profile
```

Only bounded text reports, compact metadata and profiles belong in checked-in
evidence. Do not commit the dump, binaries, full source archives or temporary
copies of unrelated staged work. Every new/changed text artifact must stay
within the repository's 500-line limit.

For a self-contained smoke test without private data:

```sh
python3 -B docs/experiments/public-production/smoke.py \
  --prepared "$TASK_DIR" --output "$TASK_DIR/toy-smoke"
```

This generates 2,432 toy rows in the task directory and runs both oracle and
public-call checks. Its timing numbers are not real-production evidence.
The initial checkpoint preserves this smoke and synthetic public controls.
The original dump was subsequently recovered and verified; its local ignored
copy is `.codex/data/production-dump.json`. Set RULEIX_PRODUCTION_DUMP to that
absolute path when running opt-in tests or the commands above.

Focused reviews can override the pattern while preserving the same binaries,
oracle, lock, input and accounting. Reviews default to 200,000 calls and two
interleaved cycles; profile mode also accepts the override.

```sh
python3 -B docs/experiments/public-production/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite review \
  --label unrelated-review \
  --pattern '^BenchmarkProductionBatch$/^Repeated$/^unrelated$/^(1|5|15|100)$'
```

The initial production comparison used fe3e041 and exposed small unrelated-batch
regressions. Subsequent dispatch/flag candidates have separate source hashes,
raw runs and profiles; keep them separate from the initial million-call results.
Final production `083d951` matches the measured shared-byte source; see the
maintained report for acceptance measurements.
