# Ruleix documentation

Start with the [runnable example](../README.md#quick-start) or look up a
signature in the [Go API](https://pkg.go.dev/github.com/typomaker/ruleix).

## User guides

| Task | Guide |
| --- | --- |
| Understand wildcards, repeated IDs and exclusions | [Matching](guides/matching.md) |
| Route a stream, size a builder or refresh a live index | [Building](guides/building.md) |
| Search concurrently and reuse result buffers | [Searching](guides/searching.md) |
| Match coordinates against stored circles | [Geography](guides/geography.md) |
| Bound retained storage and check candidates | [Lossy](guides/lossy.md) |
| Read build decisions and sampled counters | [Inspection](guides/inspection.md) |

## Upgrading

| Starting version | Change |
| --- | --- |
| v0.9.x and earlier | Replace public Local loops with [batch Search](batch-api-migration.md). See [v0.10.0](releases/release-0.10.0.md). |
| v0.10.0 | [v0.10.1](releases/release-0.10.1.md) added a boolean return. Update method types and interfaces. |
| v0.10.x | [v0.11.0](releases/release-0.11.0.md) changed the reusable Builder type to Schema. |

See the [changelog](../CHANGELOG.md) for all releases, including [v0.9.0](releases/release-0.9.0.md).

## Architecture and contracts

- [Index lifecycle and source map](index-architecture.md), [build sizing](build-and-local-lookup.md#build-sizing)
- [Query execution](query-execution.md), [batch dispatch](search-batch.md), [result flag](search-bool-result.md)
- [Ordered search](native-ordered-search.md), [interval planning](architecture/between-search-planning.md), [compact bounds](between-compact-bounds.md)
- [Geographic model](geo-radius.md), [cell selection](geo-cover.md), [shared lookup](shared-geo-search.md)
- [Memory accounting](lossy-index.md), [key transitions](architecture/keys.md), [inspector API](inspect-api.md)

In technical documents, Local may denote the private single-query kernel
or a historical comparison. Only Index.Search is public today.

## Measurements and decisions

Start with the [performance history](performance-history.md) and
[optimization registry](optimization-decisions.md). Use the workload and
revision recorded with each result. Earlier controls can use removed APIs.

- [Benchmark methodology](production-public-benchmark.md) and [House workloads](performance/house-measurements.md)
- [Release checkpoints](performance/release-checkpoints.md) and [selection policy](optimization-release-checkpoints.md)
- [Memory decisions](performance/memory-decisions.md) and [ten-million-row probe](ten-million-index-memory.md)
- [Build sizing](performance/build-sizing.md), [batch comparisons](performance/batch-measurements.md) and [interval experiment](performance/between-id-experiment.md)
- Geographic [levels](performance/level-measurements.md), [sharing](performance/sharing-measurements.md) and [fallbacks](performance/cover-measurements.md)

## Proposals and archive

[Rankix](proposals/rankix.md) and [earlier Lossy alternatives](proposals/lossy-alternatives.md)
are design notes. The [update rollback](archive/incremental-index-rollback.md),
[README audit](archive/readme-audit.md) and [coverage audit](archive/rule-logic-test-coverage.md)
describe past revisions. See the [roadmap](../ROADMAP.md) for direction.

## Development checks

Use Go 1.24+, Git and Python 3.10+ from the repository root.
Run `make lint-install` to install the pinned linter and put the Go binary
directory on PATH. The pinned linter requires Go 1.25 or newer to build.
Go can fetch that build toolchain automatically. Run `make check` for lint,
tests and documentation. If golangci-lint 2.12.2 reports unsupported export
data with Go 1.27, run `GOTOOLCHAIN=go1.24.0 make lint` to match CI.
`make docs` checks local Markdown links and headings, the 500-line limit
and the Quick start output. `go test ./examples/...` verifies runnable examples.
Run `go test -race ./...` separately on a supported platform.

The default tests work without private data. For the production oracles,
set `RULEIX_PRODUCTION_DUMP` to the absolute path of the authorized JSON
fixture and run `make test-production`. A missing or unreadable configured
file is an error. Never commit the dump. The optional CI job requires a
manual run on main with the production option enabled and a trusted
self-hosted runner labeled `ruleix-production`
with the same environment variable. It does not run on pull requests.

See [project governance](project-governance.md) for evidence, scratch paths
and contribution requirements.
