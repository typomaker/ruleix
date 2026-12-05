# Current Typed versus Local route verification

This experiment answers whether current public Search dispatch beats its ordinary
per-condition fallback. It does not compare releases or change the shipped
production default. The maintained results are in [the report](../../batch-route-verification.md).

Both archived variants use production revision `70d89aa` and public fixtures
pinned at `da37b20`. Baseline means **Local**; candidate means **Typed**.
The only production difference is the constant in public Index.Search:
`batchTyped` becomes `batchLocal` in the baseline temporary source. Both routes
acquire and close one context per complete request. There is no SearchOne,
timed strategy bridge, counter or strategy-map lookup in these binaries.
`route.patch`, source/binary hashes and the exact commands are recorded.

## Reproduction

Use the original 96,630-row / 1,447-ID snapshot, SHA256
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
Raw input stays ignored and is never archived. Go 1.27.3, Apple M1 Max,
Darwin arm64, GOMAXPROCS=1 and GOGC=100 match the recorded host.

```sh
export RULEIX_PRODUCTION_DUMP="$PWD/.codex/data/production-dump.json"
TASK_DIR=$(mktemp -d /private/tmp/ruleix-route-repro.XXXXXX)
python3 -B docs/experiments/batch-route/run.py prepare \
  --output "$TASK_DIR" --baseline 70d89aa --candidate 70d89aa --harness da37b20
python3 -B docs/experiments/batch-route/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite long
python3 -B docs/experiments/batch-route/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite matrix
python3 -B docs/experiments/batch-route/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite short
python3 -B docs/experiments/cardinality-work/summarize.py "$TASK_DIR/long" run
python3 -B docs/experiments/public-production/significance.py "$TASK_DIR/long"
```

The user explicitly reduced the original million-call target. This wrapper
therefore defaults to 20,000 calls/process and six samples/route, including for
`--suite long` (the inherited name selects Fresh/mixed/100). It interleaves
Local/Typed/Typed/Local/Local/Typed twice. All processes replay identical inputs;
each Fresh process receives 20,000 unique complete requests, with a stable
buyer/activity tuple and 1–3 changing store/slot fields between neighbors.
Individual field values may repeat. Generation and output warming stay outside
timing. Both binaries must match an independent scalar oracle and result digests.

At 20,000 calls p99.9 has only about 20 upper-tail observations/process. It is
exploratory; these samples are not a precise production tail guarantee. Increase
iterations only for a specific unresolved case, recording the new label/count.
Short 1/5/15 controls additionally compare the default short-batch policy with
ordinary execution; they do not isolate the 100-condition mask kernel alone.

## Untimed work and profiles

The opt-in test uses the existing experimental bridge only outside timing:

```sh
RULEIX_BATCH_ROUTE_DIAGNOSTICS="$TASK_DIR/dispatch.json" \
  go test . -run '^TestBatchRouteDispatchDiagnostics$' -count=1 -v
python3 -B docs/experiments/batch-route/run.py measure \
  --output "$TASK_DIR" --dump "$RULEIX_PRODUCTION_DUMP" --suite profile \
  --iterations 100000
```

Diagnostics compare ordered results with public Search and a scalar oracle,
then count fallback offers, groups and mask work over 16 requests/cohort/route.
They do not measure allocations or latency. Profiles use 100,000 calls to
capture enough CPU samples; profiled timing is excluded from latency tables.
Darwin runtime.kevent samples can dominate profiles, so overall percentages are
not interpreted as an exact Search business-work breakdown.

All measurement tools hold the shared benchmark lock and reject competing Go
build/test processes. Preparation uses archives, not worktrees, and refuses
unexpected source differences. Measurement validates dump and binary hashes,
requires actual benchmark records and refuses existing suite output directories.
