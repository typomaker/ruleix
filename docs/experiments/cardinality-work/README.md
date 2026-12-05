# Cardinality work evidence

The maintained interpretation is in [the audit](../../cardinality-work-audit.md).
Production baseline: `8f71207`; initial singleton trial: `32fc88e`;
boundary correction: `c9a7fdc`; guard/layout mitigation: `31fb948`;
costly-loop/Between correction: `7ef9073`;
final production candidate: `78fd967`.

## Reproduction

Use Go 1.27.3 on Darwin arm64 for the recorded comparison. Reserve the
machine for measurement, build both binaries first, then run them sequentially.
No linked Git worktree is required: `prepare_baseline.py` creates a plain
source archive and adds the recorded test benchmark harness. The added tests
are intentionally skipped when measuring the old implementation.

```sh
TASK_DIR=$(mktemp -d /private/tmp/ruleix-cardinality-repro.XXXXXX)
python3 docs/experiments/cardinality-work/prepare_baseline.py "$TASK_DIR/baseline-src"
go -C "$TASK_DIR/baseline-src" test -c -o "$TASK_DIR/baseline.test"
mkdir "$TASK_DIR/candidate-src"
git archive --format=tar --output="$TASK_DIR/candidate.tar" 78fd967
tar -xf "$TASK_DIR/candidate.tar" -C "$TASK_DIR/candidate-src"
go -C "$TASK_DIR/candidate-src" test -c -o "$TASK_DIR/candidate.test"
python3 docs/experiments/cardinality-work/run.py \
  --baseline "$TASK_DIR/baseline.test" --candidate "$TASK_DIR/candidate.test" \
  --output "$TASK_DIR/evidence" --suite ordering --cycles 2
python3 docs/experiments/cardinality-work/summarize.py "$TASK_DIR/evidence" ordering
```

Other suites and their exact patterns, iteration counts and environment
overrides are declared in `run.py`. Its cooperative lock is
`/private/tmp/ruleix-benchmark.lock`; checks before and after each run reject
overlapping Go/compiler/test/Docker-build processes. Per-run load averages
are recorded for later review. The lock cannot stop uncooperative external
workloads, and background virtualization load must be considered separately.

`native-allocation-review` fixes the operation count at 64 and sets `GOGC=off`
for both binaries, separating changes in search allocation work from adaptive
iteration-count rounding and GC-driven scratch-pool turnover. The ordinary
native matrix retains the default GC policy.

For coverage, run the final source with `go test ./... -coverprofile=coverage.out`
and then `python3 docs/experiments/cardinality-work/diff_coverage.py --base
8f71207 --profile coverage.out`. Raw coverage can be gzip-compressed for
storage; the changed-line report remains plain text.

## Evidence layout

Archived run directories preserve each experiment separately. Each benchmark
text file contains one process run; its metadata file records command,
execution order, source checkpoint and environment. Summary JSON files retain
all sample values as well as medians; large summaries are split into bounded
chunks. CPU/allocation profiles and their text summaries are separate from
unprofiled latency results. Full test, vet, lint and changed-line coverage
reports record final validation. No pre-existing staged Roaring artifacts are
part of this evidence set.

Long review suites use two cycles (six samples per binary). After summarizing,
run `python3 -B docs/experiments/cardinality-work/significance.py OUTPUT SUITE`
for exact two-sided rank permutation checks. Three-sample screens are marked
insufficient; a non-significant result is not proof of equivalence. These are
exploratory controls without multiple-comparison adjustment.

Capture CPU and allocation profiles separately for baseline, parent and final:

```sh
python3 -B docs/experiments/cardinality-work/profile.py \
  --binary "$TASK_DIR/candidate.test" --variant candidate-78fd967 \
  --output "$TASK_DIR/profiles"
```

The profiler uses the same lock and process checks. Repeat with the baseline
and a binary built from `7ef9073`; timings under profiling are not included in
unprofiled latency summaries. Archived `evidence/provenance.json` maps source
checkpoints and binary hashes. `evidence/final/` is the final candidate set;
earlier stage names preserve each correction separately.
