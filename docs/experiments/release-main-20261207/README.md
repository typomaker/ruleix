# Stable release/local main comparison, 2026-12-07

The maintained report is [the full comparison](../../release-main-20261207-comparison.md).
This task reports measurements; it does not change production code or resume
previously paused optimization work.

## Exact inputs

- Stable tag v0.10.1: a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4.
- Local main: f6e355f4427d22470cfe5f19795c2fda8767be2b.
- Remote main currently equals the release; local main is deliberately measured.
- Original private dump: 96,630 rows, 1,447 IDs. SHA256
  ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472.
- M1 Max, Go 1.27.3, P1/GOGC100. Both original module files are identical.
- Shared public fixture bytes from local main; the extra production range-miss
  fixture comes from 4defde49 and is identical on both binaries. Memory sampling
  is a separate test, absent from timed Search and production oracle execution.

## Scope and evidence

52 initial Search cases, six interleaved process samples per version. Counts
target 150 ms/case with a 100k ceiling. One independent six-sample confirmation
covers eight exploratory short-miss cases at 500k calls; its evidence is never
pooled with the initial selection to claim independent reproduction.
All means and p99/p99.9 rows are retained. Rank tests are exploratory, without
multiple-testing correction. No implementation is accepted or rejected here.

Memory uses 36 separate processes: three scenarios times six samples per version.
Each keeps the original rows/IDs live. Rebuild holds the old index until the new
one is constructed, then drops it before two GCs. The reusable builder remains
live. Go heap samples and external RSS samples are distinct from allocations.
Actual sampling gaps and all raw observations are stored. Exit-race zero RSS
values remain in raw files and are excluded only from live-process RSS summaries;
no latency or Go-heap samples are discarded. No measured Build stage ran an
automatic GC. Input loading is outside the measured stages.

Prepared metadata records every production-file and fixture hash, both binary
hashes, compiler commands and the Go environment. Every Search partition runs
the independent scalar/digest oracle on both sides. All 12 raw rows contain the
same selected benchmark set and PASS; all 52 cases and 156 latency metrics exist.

## Reproduction

Use a new empty directory and copy the three Python scripts there. Set
RULEIX_COMPARISON_DIR to that directory and RULEIX_COMPARISON_REPO to the local
repository containing the exact commits. Restore lifecycle_probe_test.go and
redundant_production_miss_test.go from evidence/harness-source.json into the
output directory. Provide the original dump at the repository's ignored
.codex/data/production-dump.json path. Then run:

```sh
python3 -B "$RULEIX_COMPARISON_DIR/driver.py" prepare
python3 -B "$RULEIX_COMPARISON_DIR/driver.py" memory
python3 -B "$RULEIX_COMPARISON_DIR/driver.py" search
python3 -B "$RULEIX_COMPARISON_DIR/driver.py" confirm
python3 -B "$RULEIX_COMPARISON_DIR/report.py"
```

All heavy workloads acquire /private/tmp/ruleix-benchmark.lock exclusively.
Preparation/measurement outputs refuse overwrites. Initial missing-extra-fixture
preparation is preserved separately; it produced no measurement. Corrected
preparation injected both shared fixtures before compilation.

The archive excludes the private dump, executables and extracted source trees.
Long JSON is compacted, long text split, and whitespace normalization/source
hashes are recorded in evidence/archive.json. Production sources are available
from exact Git commits; full shared harness source and module files are saved.
