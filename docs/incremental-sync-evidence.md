# Mutable lifecycle validation and evidence

## Revisions and environment

Measured on 2026-12-03, Apple M1 Max, Darwin 25.6.0 arm64, Go 1.27.3,
GOMAXPROCS=1. Baseline `2a9339958dbe119c5aebc2f9c53b9dc89009eaa8`
uses iterator Build. Candidate source `df697989fa9f79659be9eaaeeb274a9fbf55d211`
uses empty Build, Upsert, and Sync. Subsequent evidence-only edits do not change
production code. Both binaries include the same common benchmark probes;
[the reproducible harness](experiments/incremental-sync/README.md) supplies the
baseline test adapter and exact commands. Raw local logs and profiles are in
`/tmp/ruleix-sync-native-evidence`; the tables here are the maintained record.

## Public Search

4096 IDs, six schema families, batches of 1/16/100. Medians of three runs per
revision at 200ms per case, interleaved B/C/C/B/B/C. Output includes row lengths
and every ordered ID; all six SHA-256 digests match. The Lossy-decorated common
workload selects exact precision; actual approximation is checked separately.

| Schema / batch | Baseline ns/op | Candidate ns/op | Change | Allocations B / C |
| --- | ---: | ---: | ---: | ---: |
| equality/1 | 482.7 | 477.4 | -1.10% | 2 / 2 |
| equality/16 | 6639 | 6525 | -1.72% | 26 / 26 |
| equality/100 | 35369 | 35254 | -0.33% | 80 / 80 |
| ordered/1 | 11080 | 11114 | +0.31% | 2 / 2 |
| ordered/16 | 181953 | 181681 | -0.15% | 51 / 51 |
| ordered/100 | 1.12507e+06 | 1.1247e+06 | -0.03% | 236 / 236 |
| between/1 | 18756 | 18616 | -0.75% | 4 / 4 |
| between/16 | 1.70654e+06 | 1.69205e+06 | -0.85% | 111 / 111 |
| between/100 | 4.62266e+06 | 4.53935e+06 | -1.80% | 277 / 277 |
| composite/1 | 12653 | 12473 | -1.42% | 8 / 8 |
| composite/16 | 1.62412e+06 | 1.58565e+06 | -2.37% | 152 / 152 |
| composite/100 | 4.31245e+06 | 4.20988e+06 | -2.38% | 1491 / 1491 |
| exclusion/1 | 1213 | 1213 | +0.00% | 11 / 11 |
| exclusion/16 | 17534 | 17078 | -2.60% | 99 / 99 |
| exclusion/100 | 78741 | 75589 | -4.00% | 312 / 312 |
| lossy/1 | 10403 | 10155 | -2.38% | 8 / 8 |
| lossy/16 | 1.58771e+06 | 1.54476e+06 | -2.71% | 133 / 133 |
| lossy/100 | 3.93874e+06 | 3.89591e+06 | -1.09% | 751 / 751 |

Allocation counts match in every case. Small B/op fluctuations (at most 40
bytes per batch in these runs) come from amortized request-pool maintenance;
the request object allocation counts and execution representations agree.
The small positive ordered/1 median requires a longer focused repeat before
interpreting it as a change. Focused results are recorded below.

## Retained and refresh memory

| Probe | Baseline bytes | Candidate bytes | Definition |
| --- | ---: | ---: | --- |
| Retained composite | 116432 | 107346 | Per index, five live indexes after two GCs |
| Ordinary refresh | 4438352 | 167264 | Extra peak heap while replacing 16 / 65536 IDs |
| Unique compact bounds refresh | 53959784 | 2686864 | Extra peak heap, changes equality and both bounds |

Retained heap falls 7.8%; measured extra peak falls 26.5x and 20.1x.
Peak sampling is every 250us, with HeapAlloc also read on return; it can miss
short peaks and does not measure RSS. The original index is kept alive during
baseline full replacement. Candidate mutates that same index under its writer
lock. These are representative workloads, not universal memory bounds.

The retained probe's complete initial population costs 1.394 / 3.568ms,
605928 / 1850302 allocated bytes, and 8628 / 27939 allocations, baseline / candidate.
It includes the new three-operation lifecycle and batch planning. This is not
a patch-latency measurement. Peak-probe ns/op and B/op also include the original
population and sampler and must not be interpreted as update-only cost.

## Investigations and corrections

The first mutable checkpoint `58f6db62e21f995e8f7c3e065f90f4a2e519d2fc`
retained 149553.5 bytes versus 116432 in the composite control (+28.4%).
Paired allocation profiles localized 32768 bytes to the persistent compact ID
lookup arrays. The implementation now resolves a temporary batch map against
live slots and retains only live/touched bitmaps. Inspect counts are optional.
The final retained comparison above repeats the same workload after correction.

An intermediate unique-bound probe at
`d9748f77d123776fe246595f23934e3198fb9a38` showed roughly 39.9MB extra heap
versus 46.4MB for rebuilding. Paired CPU/allocation profiles attributed about
36MB to restoring all compact singleton postings during a small patch.
The native compact update now filters packed removals and hydrates destination
blocks only. Tight arenas replace padded per-block singleton arrays. Identical
lossy ordered replacements retain their grid; empty concrete domains restart
exact precision. A shared singleton fallback avoids retaining an arena when
one ID owns many repeated bounds. The stricter final probe changes both bounds
as well as equality keys; its measured peak is 2.69MB versus 53.96MB.

A large apparent intermediate Lossy Search speedup was traced to lost
MemoryLimit optimization eligibility, rather than a valid lifecycle gain.
The gate was restored, and those numbers are excluded. Regression tests verify
the gate, unchanged lossy replacement results, empty exclusion neutrality,
packed-bound fitting/rollback, local block hydration, and precision restart.

## Correctness and tools

- `go test ./... -coverprofile=/tmp/ruleix-sync.cover`: passes, package coverage 93.5%.
- `go test -race ./...`: passes, including all example packages (root 168.567s).
- `GOTOOLCHAIN=go1.26.0 go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run`: zero issues.
- Changed executable-line coverage: 1119 / 1169, 95.72%, measured against the
  original HEAD using the harness `diff-coverage.py` and the coverprofile above.
- `git diff --check`: passes. Changed repository text files remain within 500 lines.

Exact model tests cover every operator, randomized replacement/deletion cycles,
multiple constraints per ID, order, duplicate IDs, wildcards, aliases, and
compaction. An independent immutable uncompressed oracle checks packed updates.
Lossy tests check superset matching and deletion, hard-limit rollback restores
Search/Inspect/generations, and concurrent public Search/Upsert/Sync is exercised
with and without Lossy. Complete-source rollback and lock-free reads are outside
the approved contract.
