# Changelog

All notable changes to this project will be documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The 2026-12-08 releases mark verified historical optimization checkpoints.
Intermediate fixes are included in each completed block, not released separately.
See [release selection and evidence](docs/optimization-release-checkpoints.md).

## [0.11.0] - 2026-12-16

### Added

- Match query points against stored geographic circles with `GeoPoint` and `WithinRadiusBy`. A batch can reuse lookups for repeated points.
- Use `Schema.NewBuilder`, `Add` and `Build` to route constraints into independent indexes in one pass. `WithSizeHint(n)` provides an optional estimate of the number of additions.

### Changed

- **Breaking for explicit builder types.** `New` returns `*Schema[C, ID]`. Replace explicit reusable `*Builder[C, ID]` types with `*Schema[C, ID]`. The new `Builder` is single-use. Calls using `schema := ruleix.New[C, ID](rule)` followed by `schema.Build(entries)` continue to work.
- Choose candidate checks, rule order and spatial indexes adaptively. Successful builds update smoothed sizing forecasts.
- See the [migration guide and release measurements](docs/releases/release-0.11.0.md).

### Fixed

- A compressed posting containing every ID no longer triggers a premature switch to individual candidate checks in `All`.

## [0.10.15] - 2026-12-15

### Changed

- Compact short equality postings, reuse rebuild storage and skip reset calls for empty local caches. See the [release verification](docs/production-miss-cause.md#inline-the-empty-node-check-2026-12-15).

## [0.10.14] - 2026-12-08

### Changed

- Reuse replaced small equality ID arrays within one Build. Five bounded bins activate after 1,024 eligible releases; copy before release and discard the workspace before publication.
- Against v0.10.13, the recorded production dump allocates 268,304 fewer bytes per Build. The focused Fresh broad tail comparison does not reproduce the exploratory slowdown; no Search speedup is claimed.
- [Verification and workload limits](docs/build-heap-experiments.md).

## [0.10.13] - 2026-12-08

### Changed

- Count physical equality sources during existing final interning and reuse the construction-only capacity hint, avoiding oversized All equality-class scratch allocation.
- The recorded production dump allocates about 873 KB less per Build, without a second posting scan or extra published Index fields.
- [Verification and workload limits](docs/build-heap-experiments.md).

## [0.10.12] - 2026-12-08

### Changed

- Add adaptive Between routing for tiny surviving unions and sparse surviving rows, repeated equality-posting reuse, previous Between-mask reuse and bounded stable posting grouping.
- Include the uninitialized-node-cache reset guard that corrects the inherited early-miss slowdown. Intermediate adaptive/grouping commits are not separate releases.
- [Verification and workload limits](docs/production-miss-cause.md).

## [0.10.11] - 2026-12-08

### Changed

- Choose specialized Typed Between masks by reached source/group size, preserving large-source kernels, getter budgets and singleton rejection.
- [Verification and workload limits](docs/between-optimizations.md).

## [0.10.10] - 2026-12-08

### Changed

- Prepare each reached Between endpoint once for bounded candidate groups, with cardinality rejection before capture checks and unchanged singleton validation.
- [Verification and workload limits](docs/between-optimizations.md).

## [0.10.9] - 2026-12-08

### Changed

- Reuse captured Between bounds through ordinary candidate filtering instead of retrieving them per candidate.
- [Verification and workload limits](docs/between-optimizations.md).

## [0.10.8] - 2026-12-08

### Changed

- Capture typed ordered keys and reached range bounds once for bounded All candidates. Defer preparation after empty survivors and preserve ordinary source-only kernels.
- [Verification and workload limits](docs/all-ordered-capture.md).

## [0.10.7] - 2026-12-08

### Changed

- Reuse captured native cache keys on misses and prepared small native results; preserve original bitmap/bool payloads for large results.
- [Verification and workload limits](docs/dispatch-candidates.md).

## [0.10.6] - 2026-12-08

### Changed

- Use proven specialized capability interfaces and remove the unused generic Typed execution adapter, preserving unsupported-rule fallback.
- [Verification and workload limits](docs/dispatch-candidates.md).

## [0.10.5] - 2026-12-08

### Changed

- Move six historical batch orchestration strategies into test-only implementations; retain Typed execution and the ordinary fallback. No general Search speedup is claimed for this cleanup.
- [Verification and workload limits](docs/dispatch-candidates.md).

## [0.10.4] - 2026-12-08

### Changed

- Skip exclusion checks at Typed output when the published exclusion list is empty; retain the established path when exclusions exist.
- [Verification and workload limits](docs/dispatch-candidates.md).

## [0.10.3] - 2026-12-08

### Changed

- Reuse immutable posting/wildcard cardinalities and existing native prefixes without growing published rule layouts.
- Capture reached planning getters once, preserve useful rejection order, and use Build-prepared native-root dispatch. Includes the full ordering/layout correction series.
- [Verification and workload limits](docs/cardinality-build-counts.md).

## [0.10.2] - 2026-12-08

### Changed

- Consume eligible compact ordered postings directly, preserving Roaring fallback and the shared-owner memory gate.
- Remove repeated All planning/cache work and unreusable one-condition plans. Include all empty-proof and shared request-byte corrections before release.
- The documented five-million-value native-packing control trades higher Build cost for selected Search and retained-memory gains; production benefit is workload-dependent.
- [Verification and workload limits](docs/production-public-benchmark.md).

## [0.10.1] - 2026-11-18

- `Index.Search` now returns whether this call appended any matches; empty batches and misses return false. Existing results do not count. See [release notes](docs/releases/release-0.10.1.md).

## [0.10.0] - 2026-11-18

- Breaking: replaced single-condition `Index.Search`, public `Local` and experimental `SearchBatch` with `Index.Search(conditions, found)`; one private context per call. See [migration](docs/batch-api-migration.md).
- Accelerated eligible 5–15-condition searches with a Build-prepared bounded source and early exact-key miss proofs; see [planning experiments](docs/batch-planner.md).
## [0.9.0] - 2026-11-18

### Changed

- `Local.Search` now caches every cacheable query on its first miss and retains an unbounded distinct working set until `Local.Close`. Slot admission, LRU eviction, and adaptive two-to-four-entry limits were removed from equality, ordered, `CompareBy`, `Between`, exclusion, strict-antonym, and exact `All` result caches. `Index.Search` remains the controlled-memory path for one-off queries.

- Prepared candidate masks, portable Go `Between` matching, and early empty checks accelerate related offers through one `Local`, with no API changes; see the [release report](docs/releases/release-0.9.0.md).

- Removed the unused `Visit` API; use `Search` with caller-owned buffers.

Older entries are preserved in [CHANGELOG-ARCHIVE.md](CHANGELOG-ARCHIVE.md).

[0.11.0]: https://github.com/typomaker/ruleix/compare/v0.10.15...v0.11.0
[0.10.15]: https://github.com/typomaker/ruleix/compare/v0.10.14...v0.10.15
[0.10.14]: https://github.com/typomaker/ruleix/compare/v0.10.13...v0.10.14
[0.10.13]: https://github.com/typomaker/ruleix/compare/v0.10.12...v0.10.13
[0.10.12]: https://github.com/typomaker/ruleix/compare/v0.10.11...v0.10.12
[0.10.11]: https://github.com/typomaker/ruleix/compare/v0.10.10...v0.10.11
[0.10.10]: https://github.com/typomaker/ruleix/compare/v0.10.9...v0.10.10
[0.10.9]: https://github.com/typomaker/ruleix/compare/v0.10.8...v0.10.9
[0.10.8]: https://github.com/typomaker/ruleix/compare/v0.10.7...v0.10.8
[0.10.7]: https://github.com/typomaker/ruleix/compare/v0.10.6...v0.10.7
[0.10.6]: https://github.com/typomaker/ruleix/compare/v0.10.5...v0.10.6
[0.10.5]: https://github.com/typomaker/ruleix/compare/v0.10.4...v0.10.5
[0.10.4]: https://github.com/typomaker/ruleix/compare/v0.10.3...v0.10.4
[0.10.3]: https://github.com/typomaker/ruleix/compare/v0.10.2...v0.10.3
[0.10.2]: https://github.com/typomaker/ruleix/compare/v0.10.1...v0.10.2
[Unreleased]: https://github.com/typomaker/ruleix/compare/v0.11.0...HEAD
[0.10.1]: https://github.com/typomaker/ruleix/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/typomaker/ruleix/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/typomaker/ruleix/compare/v0.8.4...v0.9.0
[0.8.4]: https://github.com/typomaker/ruleix/compare/v0.8.3...v0.8.4
[0.8.3]: https://github.com/typomaker/ruleix/compare/v0.8.2...v0.8.3
[0.8.2]: https://github.com/typomaker/ruleix/compare/v0.8.1...v0.8.2
[0.8.1]: https://github.com/typomaker/ruleix/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/typomaker/ruleix/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/typomaker/ruleix/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/typomaker/ruleix/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/typomaker/ruleix/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/typomaker/ruleix/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/typomaker/ruleix/compare/v0.4.2...v0.5.0
[0.4.2]: https://github.com/typomaker/ruleix/compare/v0.4.1...v0.4.2
[0.4.1]: https://github.com/typomaker/ruleix/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/typomaker/ruleix/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/typomaker/ruleix/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/typomaker/ruleix/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/typomaker/ruleix/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/typomaker/ruleix/releases/tag/v0.1.0
