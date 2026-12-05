# Verification protocol and completed checks

Baseline: `ca9231cc5db97bfa6d3a073ceaf57f3e5bc00836`, whose production tree
matches released v0.10.1. Packing/scale checkpoint:
`3398ae57acaee7ce7a1079a97427b13964aa38b9`. Final production checkpoint:
`0ad967adc8a8c5126be5bf8f82c9d67474445b3c`.

- Full normal tests and examples pass with coverage enabled. Root-package
  statement coverage is 93.1%; added/modified executable-line coverage is 94.47%
  (717/759 lines), with changed statement-block coverage 94.64% (741/783).
- Full race tests and examples pass at the broad-batch checkpoint (root 130.773s).
  The final cache/posting-view changes also pass the complete native-feature
  race suite (16.938s), including warm ranked and broad-batch oracles.
  Final coverage-enabled tests include all tests and examples (root 12.990s).
- `go vet ./...` passes. golangci-lint v2.14.0, built using Go 1.27.3, passes the
  repository configuration with zero issues. The Makefile-pinned v2.12.2 cannot
  decode this Go toolchain's export-data format, as documented by the prior task;
  dependencies and lint configuration are unchanged.
- The independent oracle passes 48 cases and 4,800 public queries against both
  frozen baseline and final production variants. Data, query, and result SHA-256 digests match. It includes all
  operators, mixed operators, All, missing values, repeated IDs and output order.
- Added oracle tests cover existing destination prefixes, reverse insertion
  order, wildcard/concrete duplicate IDs, large wildcards, shared bitmap blocks,
  narrow range batches, exclusions, non-comparable comparator values, Lossy
  supersets, cache reuse, and clearing borrowed/query references on close.
- Build, Search, collected index heap, open/closed context heap and matched CPU/
  allocation profiles use identical inputs and binary/source hashes. Timed jobs
  run serially after builds, correctness checks and profile analysis finish.
- Canonical architecture, optimization registry, performance history and focused
  report are updated together. Text files stay within 500 lines. Gzip/Base64
  patches preserve exact source bytes without patch-context whitespace errors.
- The final isolated commit must preserve all 59 pre-existing staged Roaring
  paths. Shared canonical-document user hunks are checked separately by reversing
  only this task's additions in a shadow index. No unrelated staged content is
  included in the task commit.

Raw commands/results and final publication checks accompany this protocol in
`records/`; artifact SHA-256 hashes identify all archived files.

Final commands use GOMAXPROCS=2 and `-p 2` for tests/vet; timed controls use
GOMAXPROCS=1. Normal tests use `-count=1 -coverprofile=coverage-view.out ./...`; full race uses `-race -count=1 ./...`, the final feature suite uses
`-race -run ^TestNative -count=1 .`. Lint/vet finish before any
final timing job. Benchmark-comment updates after timing change no executable
statements; checkpoint patches retain the exact measured benchmark sources.

Implementation is isolated on `codex/native-ordered-search`, based on main's
`5ffced5` documentation checkpoint. Main's intervening `4cbd752`/`5ffced5`
commits modify governance only; measured production baseline remains `ca9231c`.
The scale series belongs to `3398ae5`; final `0ad967a` changes query-cache entries, compact posting views
and broad-batch dispatch, preserving the packing/Build implementation. Exact
checkpoint patches distinguish historical scale latency from final timings.

The warm ranked oracle initially assumed all aliased eight-slot layouts convert.
The ownership-cost gate deliberately keeps that layout Roaring; its expectation
was corrected before the final passing suite. Failed pre-verification output and
its checkpoint remain archived. Final independent-oracle digests match baseline.
