# Cardinality planning and immutable-count experiments

The maintained report is [cardinality-build-counts.md](../../cardinality-build-counts.md).
The production baseline is `360933d`; candidate source and shared fixture hashes
are recorded per comparison in `evidence/*/prepared.json` and suite metadata.
Experiments are checkpoints, not independent accepted releases. Read the report
before interpreting a prototype's result.

## Public and focused comparisons

Go 1.27.3, Apple M1 Max/Darwin arm64, GOMAXPROCS=1, GOGC=100, test CPU=1.
The wrapper reuses the established public production runner and adds the same
cardinality/native diagnostic fixtures to both archived production revisions.
It does not create Git worktrees. It holds `/private/tmp/ruleix-benchmark.lock`,
checks for competing builds/tests, validates the original dump SHA, rejects
changed binaries and refuses to overwrite an existing suite directory.

```sh
export RULEIX_PRODUCTION_DUMP="$PWD/.codex/data/production-dump.json"
TASK_DIR=$(mktemp -d /private/tmp/ruleix-counts-repro.XXXXXX)
python3 -B docs/experiments/cardinality-counts/run.py prepare \
  --output "$TASK_DIR" --baseline 360933d --candidate 8f5b64d --harness da37b20
python3 -B docs/experiments/cardinality-counts/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite matrix
python3 -B docs/experiments/cardinality-counts/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite short
python3 -B docs/experiments/cardinality-counts/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite long
```

The original ignored snapshot has 96,630 rows and 1,447 distinct modifier IDs.
The primary test measures public `Index.Search`; generation stays outside its
timed chunks. Each fresh request is a new deterministic 100-condition batch,
with a stable buyer/activity tuple and 1–3 changing store/slot fields between
neighbors. Field values and individual offers may repeat; full batch repeats
are rejected. Index size and request count are different quantities.
A/B processes replay the same deterministic stream; uniqueness applies within
each million-call process. Both binaries must match an independent scalar oracle
and result fingerprints.

Matrix/short are screens with 40,000 calls and three samples per variant.
Long uses one million fresh mixed requests and six samples per variant.
Focused review uses 200,000 calls and six samples unless explicitly overridden.
The A/B/B/A/A/B ordering repeats twice for six-sample reviews.

```sh
python3 -B docs/experiments/cardinality-counts/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite review \
  --label count-review --iterations 500000 --pattern '^BenchmarkCardinalityCounts$'
python3 -B docs/experiments/cardinality-counts/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite review \
  --label ordering-review --iterations 1000000 --pattern '^BenchmarkCardinalityMinimum$'
python3 -B docs/experiments/cardinality-counts/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite review \
  --label memory-review --iterations 16 --pattern '^BenchmarkCardinalityCountBuild$'
python3 -B docs/experiments/cardinality-work/summarize.py "$TASK_DIR/long" run
python3 -B docs/experiments/public-production/significance.py "$TASK_DIR/long"
```

Private count/refresh diagnostics isolate planner operations. They are separate
from end-to-end public request latency. The minimum-ordering fixture does use
public Search: a four-ID source, descending broad filters, a late selective
filter and a native operand. Positive and rejecting variants expose the cost
of losing a useful rejection order. Native consumer controls use public Search;
retained-context diagnostics are explicitly private and do not claim public
request latency.

The all-unit significance report covers mean, p99 and p99.9 where present.
Tests are exploratory and have no multiplicity correction. A screen is not an
equivalence proof. Recheck suspicious cases with longer interleaved runs and
paired profiles before attributing or accepting a difference.

## Profiles

```sh
python3 -B docs/experiments/cardinality-counts/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite profile \
  --label ordering-profile --iterations 1000000 --pattern '^BenchmarkCardinalityMinimum$'
```

CPU and allocation profiles exist for both revisions. Public production CPU
labels separate search from request generation. Private/native diagnostics have
no phase label, so the wrapper also records full unfiltered top reports with
explicit setup-inclusive scope. Profiled timing must not be mixed with ordinary
latency samples. Bounded assembly excerpts localize record-copy and mode costs;
unchanged physical size alone does not establish unchanged execution work.

For broad-range byte screens, sample every allocation in the already prepared
binaries (32 iterations, setup included, sequential under the same lock):

```sh
python3 -B docs/experiments/cardinality-counts/exact_memory.py \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP"
```

This produces allocation-object/space and in-use-space tops, not ordinary latency
samples. The final archive includes a differential allocation-space top as well.

## Bitmap prefix storage model

```sh
MODEL_DIR=$(mktemp -d /private/tmp/ruleix-prefix-model.XXXXXX)
python3 -B docs/experiments/cardinality-counts/prefix_model.py prepare \
  --output "$MODEL_DIR" --revision 15952ff --fixture 2d414be
python3 -B docs/experiments/cardinality-counts/prefix_model.py measure --output "$MODEL_DIR"
```

This test-only model needs no private dump and is not production Index code.
Its lanes share routing, comparator calls and block-prefix arithmetic; only the
boundary sum differs. It checks the fixed scalar count. Storage runs retain
128 arrays across two full GCs and profile with memory sampling rate one.
The extra array's allocation stack and retained bytes are the decision evidence,
not a claim that the model's lookup number is an end-to-end production speedup.
The accepted native-prefix approach reuses already retained prefix storage.

## Evidence boundaries

`archive.py` copies only bounded raw output, source/binary identity metadata,
result summaries and profiles. Tabs/trailing whitespace are normalized and
long JSON is compacted; numeric samples are unchanged. Coverage is compressed
with a fixed gzip timestamp. Production dumps, executables, full source trees
and unrelated staged user work are excluded. The archive index records both
source-file and archived-file checksums.
