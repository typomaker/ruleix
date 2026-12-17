# Roadmap

The latest [release](docs/releases/release-0.11.0.md) supports geographic matching
and building independent indexes from one input stream. Streaming memory
limits and batch search are available today. See the [user guides](docs/README.md)
and [changelog](CHANGELOG.md) for shipped behavior.

## Future work

No next release scope or delivery date has been committed here.
[Rankix](docs/proposals/rankix.md) explores ranking outside the index.
It is a proposal, separate from the public Ruleix API.

Evaluate future changes against [correctness and performance requirements](docs/project-governance.md)
and [previous experiments](docs/optimization-decisions.md). In particular,
incremental construction creates a fresh index. The earlier attempt at
[in-place updates](docs/archive/incremental-index-rollback.md) was withdrawn.
