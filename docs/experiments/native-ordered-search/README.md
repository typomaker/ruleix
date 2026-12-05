# Direct native ordered-search evidence

Architecture, decision, and interpretation: [direct native search](../../native-ordered-search.md).
Workloads are synthetic. No production payload dump is archived.

## Contents

- `records/`: exact source and binary metadata, interleaved timing/allocation
  controls, native/production five-million-entry controls, live-context controls,
  differential digests, coverage, profile summaries, and final verification.
- `profiles/`: paired CPU/allocation profiles and heap snapshots taken while
  completed indexes remain reachable. Heap snapshots include fixture/runtime
  objects; retained-B/op performs the collected fixture subtraction.
- `sources/`: exact checkpoint patches, the shared baseline benchmark overlays,
  and the independent differential oracle. Patches are gzip-compressed Base64
  so Git whitespace checking does not misinterpret tabs in patch context lines.
- `measure-accepted.py`: serial matched commands, including the matrix gate
  before larger controls. All builds/checks must finish before this script starts.
- `summarize-matrix.py`: raw sample reduction, keeping cohort names and metrics.
- `diff-coverage.py`: changed statement-block and executable-line coverage.

## Reproduction

Verify the reconstructed production tree without building:

```sh
python3 docs/experiments/native-ordered-search/reproduce.py /tmp/native-sources --sources-only
```

Build both variants and compare the independent oracle digests:

```sh
python3 docs/experiments/native-ordered-search/reproduce.py /tmp/native-reproduction
```

Add `--measure` to run the final matrix/profiles after builds and oracle checks.
Use `--checkpoint accepted --measure` to repeat the earlier full series, including
the five-million-entry controls.
The output directory must not exist. The earlier full series takes roughly half an hour on the listed machine.
Large controls need enough memory for a
five-million-row fixture, completed indexes, and build-local interning state.
Do not overlap timings with other benchmarks, builds, tests, lint, or pprof.

The main matrix uses three samples per version in A-B-B-A-A-B order, 200ms per
cohort. Cohorts cover 1/8/32 slots, single and 100-condition batches, repeated and
unique requests, wide All, native/native and native/bitmap validation, wildcards,
shared postings, sorted ranges, fixed-operator CompareBy, and scattered ranges.
Fixed 4,096-query cycles measure standalone range bytes/allocations on identical
queries; point controls use one million calls. Three-sample production controls
remain separate from the deliberately high-cardinality native scale control.

Five-million-entry Build/retained controls use A-B-B-A, one operation per sample;
point-search scale controls use one million calls. Native scale and production
shape have different distributions and must not be presented as one workload.
Context controls strongly retain recycled pool objects across two GCs to detect
references that survive close, including permanently pinned cache capacities.

Focused final CPU profiles use two-second runs with the default sampling rate.
Allocation profiles using memprofilerate=1 are separate diagnostics; their timings
are instrumentation overhead. Historical prototype timings describe intermediate
checkpoints rather than the accepted implementation.

Read profiles using embedded function names:

```sh
go tool pprof -top docs/experiments/native-ordered-search/profiles/accept-accepted-EQ.cpu.pb.gz
go tool pprof -alloc_space -top docs/experiments/native-ordered-search/profiles/accept-accepted-Range.mem.pb.gz
```

Use the matching reconstructed source/binary for source annotation. The archived
Go toolchain/version, source hashes and binary digests identify the actual runs.

The shared desktop also runs unrelated VM/macOS activity. This task's builds,
checks, measurements and pprof analysis are serialized, but the host is not
reserved. Treat small time differences as inconclusive and keep production
negative controls separate from the substantial native-memory measurements.

Checkpoint roles: `3398ae5` measures the packing/scale series; `562613c` includes
lean cache entries and broad-cache dispatch; `a00e339` is the partial cache-copy
mitigation; `0ad967a` adds direct posting views for All and is the final candidate.
Final commands are in `measure-view-hit.py` and `measure-view.py`; summaries retain
raw samples and all review signals. `scale-and-checkpoint-summary.json` keeps the
earlier large-control series distinct from the final search-only corrections.

Raw diagnostics with trailing whitespace are gzip-compressed rather than edited;
benchmark samples otherwise remain plain text. The final raw coverage profile is
also compressed to preserve its bytes within the repository's text-file limit.

`review-view.py` repeats every matrix signal with A-B-B-A-A-B ordering inside
each individual cohort; `review-inactive.py` checks the two larger point leaves.
`summarize-review.py` preserves those medians and samples. Verify archived bytes
with `python3 docs/experiments/native-ordered-search/verify-artifacts.py`.
