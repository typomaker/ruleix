# v0.10.1 versus current production source

The maintained [comparison](../../production-v0101-comparison.md) contains all
36 Search cases, lifecycle metrics, uncertainty and negative results. Production
source is unchanged by this reporting task.

## Fixed inputs

- Baseline tag `v0.10.1`: `a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4`.
- Candidate and common harness: `3613a97386a00eb90d02dda94936d3329c5d91db`.
- Original private dump: 96,630 rows, 1,447 IDs; SHA256
  `ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
- Both module files are preserved from their revisions and are byte-identical;
  Roaring remains v2.26.0. Shared generated heap-probe source is also identical.
- Apple M1 Max, Go 1.27.3, GOMAXPROCS=1, GOGC=100. No GOFLAGS or GOEXPERIMENT.

## Reproduction

Choose a new disposable output directory. Commands refuse to overwrite existing
preparation or measurement artifacts. No Git worktree is required: source is
extracted from the exact commits, without local/staged changes.

```sh
python3 -B docs/experiments/release-v0101-compare/run.py prepare /private/tmp/ruleix-v0101-new
python3 -B docs/experiments/release-v0101-compare/run.py measure /private/tmp/ruleix-v0101-new
```

The default dump path is `.codex/data/production-dump.json`; `--dump` can select
another file only if its bytes match the required snapshot. Search calibration
uses 100 untimed calls/binary and targets 150 ms/case, capped at 100,000 calls;
Build calibration uses one build and chooses 3–12 builds targeting 750 ms.
Retained memory holds 12 indexes. Every acceptance series has six interleaved
samples per binary in A/B/B/A/A/B order repeated twice. All Go-heavy workloads
and profiles run sequentially under `/private/tmp/ruleix-benchmark.lock`.

The actual counts are recorded in `evidence/iteration-plan.json`. To reproduce
exact counts rather than recalibrating, use `review` with the original metadata
label, iteration count and exact case paths, for example:

```sh
python3 -B docs/experiments/release-v0101-compare/run.py review /private/tmp/ruleix-v0101-new \
  --label build-cold --iterations 1 --case BenchmarkProductionDumpBuildProbe
python3 -B docs/experiments/release-v0101-compare/run.py review /private/tmp/ruleix-v0101-new \
  --label confirm-retained --iterations 12 --case BenchmarkProductionDumpRetainedProbe
python3 -B docs/experiments/release-v0101-compare/run.py profile /private/tmp/ruleix-v0101-new \
  --label profile-build --iterations 8 --benchmark BenchmarkProductionDumpBuildProbe
```

Repeat `--case` to run a focused matrix in the same process. The focused search
confirmation uses 100,000 calls for broad/15, intersectzero/1, slotzero/1 and
tiny/1. The repeated Build confirmation uses 12 calls. A separate retained
confirmation uses another six pairs holding 12 indexes. Profiles are diagnostic,
not acceptance timing; focused Build views exclude input loading/setup stacks.

## Archived evidence and verification

`evidence/prepared.json` records both binary hashes, every production-file hash,
shared fixture hashes, compiler commands and the Go environment. Every suite
rechecks the dump and binary hashes, executes the public scalar/digest oracle
on both sides and requires byte-identical request/result digests before timing.
Result order, multiplicity, appended sentinel prefixes and bool returns are
included. Build and memory comparisons use the same schema and original input.

Every raw sample is retained, including the primary unresolved broad/15 +5.04%,
intersectzero/1 p99.9 flag, the positive retained-build timings and all focused
follow-ups. Allocation counters show two more Build allocations among roughly
46,000; no exact equality of every metric is claimed. Search allocation counters
are unchanged in all 36 cases. Retained bytes measure additional live Go heap
with source rows/IDs and the index holder excluded, not RSS or warmed caches.

`report.py` regenerates the maintained report from the archived summaries:

```sh
python3 -B docs/experiments/release-v0101-compare/report.py \
  docs/experiments/release-v0101-compare/evidence --output /private/tmp/release-comparison.md
```

`comparison.json` preserves all selected numerical rows with their source suites;
original primary rows remain in their own directories. `archive.json` records
source and archive hashes, including split long text. No raw production rows,
binaries, temporary source trees or unrelated user changes are archived.
