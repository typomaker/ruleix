# Verification

The production/module tree is restored to the released implementation. The task
retains only tests, benchmarks, experiment reconstruction, profiles, and docs.

## Candidate checks

- First and bulk focused operator/range tests passed. Bulk's full root-package
  test binary passed (`bulk-full-tests.txt`).
- Separate oracle executables against baseline, first, bulk, and cached source
  trees passed 48 cases/4,800 queries with identical data/query/result digests.
  CompareBy, mixed operators, All, wildcard, repeated IDs, and output order are
  covered (`oracle-*.txt`).
- All six production trees reconstructed from release-based patches match their
  archived source SHA-256 maps. The source-only reproduction command passed.
- CPU profiles use matched two-second default-rate runs. Independent fixed-count
  allocation profiles isolate the added AddMany container allocations.
- Collected retained controls and live-index heap exports accompany both the
  baseline and compact candidate. Cached-bitmap diagnostics measure the cost of
  preserving the immutable source rather than hypothesizing it.

## Final checks

- `GOMAXPROCS=2 go test -count=1 ./...`: passed, including all example packages;
  root package 8.864s.
- `GOMAXPROCS=2 go test -race -count=1 ./...`: passed, including examples;
  root package 96.592s (`final-race.txt`).
- `GOMAXPROCS=2 go vet ./...`: passed (`final-vet.txt`, empty success output).
- Test-only lint cleanup extracted oracle helpers and wrapped a builder
  expression. Focused `TestOrderedSmall*` checks were repeated afterward; these
  changes do not modify the measured fixture, expected results, or production.
- The Makefile-pinned golangci-lint v2.12.2 cannot decode Go 1.27 export data
  version 5. This tool compatibility failure is retained in `final-lint.txt`.
  The same repository configuration is checked with golangci-lint v2.14.0 built
  using Go 1.27.3: passed with 0 issues (`final-lint-v214.txt`). No lint configuration was changed.
- 64 production Go/module files are byte-identical to peeled release v0.10.1,
  `a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4` (`final-source-identity.txt`).
- No production executable lines are added or modified, so production diff
  coverage has an empty denominator. Archived rejected patches do not ship.
- All new/modified text files are checked against the 500-line limit; the
  canonical architecture and performance documents each remain at 500 lines.
- `git diff --check` and the isolated task-index whitespace check pass.
- All 59 pre-existing staged user blobs remain untouched before the task commit.
  The isolated commit includes only task content. Afterward the same 59 user
  paths remain staged; shared-document user hunks are preserved independently
  of this task's additions.

Checks and artifact hashes are finalized before publication of the task commit.
