# Optimization release checkpoints

## Selection and scope

The owner requested one release per completed optimization block after v0.10.1,
with necessary corrections included and no version for a known regressing
intermediate state. Existing history and tags remain unchanged. The reverted
Sync lineage through ccbaf435 is excluded from release selection, as is the
rejected minimum-only design at cd167584. Reverted ancestors remain in Git;
their implementations are not restored by these releases.

These are retrospective tags, dated when created. Changelog descriptions cover
the entire block since the preceding version, not only the target commit's
subject. Final v0.10.14 points to the documentation release commit whose entire
production source matches 9293b67b exactly. Other tags point to their recorded
source checkpoint. Every selected complete production file set is byte-matched
to the candidate side of its accepted benchmark manifest below.

## Release map

| Version | Production checkpoint | Completed optimization block | Accepted source evidence |
| --- | --- | --- | --- |
| v0.10.2 | `083d951f` | Native ordered execution and corrected cardinality planning | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/public-production/evidence/final/prepared.json) |
| v0.10.3 | `8f5b64db` | Immutable cardinality facts and captured planning queries | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/cardinality-counts/evidence/release-final/prepared.json) |
| v0.10.4 | `ad99dca7` | Skip empty exclusion work | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/empty-exclusions/pair/prepared.json) |
| v0.10.5 | `198aecdf` | Move historical batch strategies out of production | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/test-only-strategies-guard/pair/prepared.json) |
| v0.10.6 | `19ba54fe` | Remove generic Typed dispatch through proven capabilities | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/generic-typed-checked/pair/prepared.json) |
| v0.10.7 | `104e74c6` | Reuse captured native keys and prepared small results | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/native-captured-compact/pair/prepared.json) |
| v0.10.8 | `d9aabc82` | Capture reached ordered bounds once | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/all-ordered-capture/evidence/source-aware-inline/pair/prepared.json) |
| v0.10.9 | `501c0248` | Reuse Between bounds in ordinary search | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/captured-final/pair/prepared.json) |
| v0.10.10 | `16d2cdca` | Prepare reached Between bounds once for candidate groups | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/prepared-count-first/pair/prepared.json) |
| v0.10.11 | `3613a973` | Specialize Typed Between for tiny source groups | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/between-work/typed-group/pair/prepared.json) |
| v0.10.12 | `5dd2ad0b` | Adaptive Between and repeated posting reuse with early-miss correction | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/release-fixed-20261208/evidence/pair/prepared.json) |
| v0.10.13 | `d50a1060` | Size equality-class scratch from physical sources | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/build-heap-buffers-20261208/candidate1-fused-valid/pair/prepared.json) |
| v0.10.14 | `9293b67b` | Reuse replaced equality posting buffers during Build | [manifest](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/build-heap-buffers-20261208/candidate2/pair/prepared.json) |

## Required grouping

- v0.10.2 includes native ordered consumers, the cardinality/cache audit through
  78fd967, and the request-byte correction through 083d951f. The original real-data
  harness found production regressions in the earlier endpoint, so it receives
  no release tag. See [production acceptance](production-public-benchmark.md).
- v0.10.3 includes all immutable-count/lazy-ordering/native-dispatch corrections
  through 8f5b64db. In particular, cd167584 and its incomplete followups receive
  no independent release. See [the final acceptance](cardinality-build-counts.md).
- v0.10.4-v0.10.11 are individually accepted completed candidates. Each includes
  the corrections documented in its linked report, not any private prototype.
- v0.10.12 groups adaptive Between and subsequent equality/Between/grouping
  optimizations through 5dd2ad0b. The early-miss regression inherited from f6e355f4
  is corrected before this release. Neither f6e355f4 nor its still-affected
  descendants receive independent tags. See [localization and correction](production-miss-cause.md)
  and the [direct stable-release comparison](release-fixed-20261208-comparison.md).
- v0.10.13-v0.10.14 are the separately accepted Build heap candidates. Preserve
  every initial signal, focused confirmation and memory caveat from their
  [admission report](build-heap-experiments.md).

## Verification and publication contract

The machine-readable [manifest](releases/optimization-tags-20261208/manifest.json)
records all production SHA256 identities and the accepted candidate manifest for
each version. Full tests, vet, compatible lint, targeted race, changed-code
coverage and paired performance controls are inherited from those exact source
checkpoints and linked reports. This documentation/tagging task changes no
production source; it does not rerun benchmarks or relabel old measurements.
No claim is made that every individual change improves every workload or that
finite tests establish universal regression freedom. No confirmed slower Search path
is intentionally accepted by the selected checkpoint reports. Historical native
packing controls explicitly trade additional Build work for Search/retained-memory
gains under the owner-prioritized Search policy; the reports preserve this cost.
These releases do not promise improvement of every metric on every dataset.

Checks for this task cover exact complete source sets, ancestor order, selected
manifest identity, unchanged go.mod/go.sum, existing tag preservation, changelog
links/history, whitespace and the 500-line limit. The 13 new tags are annotated;
annotations identify the block and its source/evidence, including final-doc
indirection for v0.10.14. Publish the release commit to main and these specific
tags together with an atomic non-forced push, then compare remote main, tag
objects and peeled targets with local identities. No other tags are pushed.
Local main is fast-forwarded only if it is not checked out in another worktree.
All 59 unrelated staged user changes remain outside the release commit. The
current checkout is retained without creating a worktree or rewriting history.
