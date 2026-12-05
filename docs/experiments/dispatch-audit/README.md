# Dispatch branch audit controls

This bundle extends the current Typed/Local comparison to individual dispatch
choices. It never rewrites checked-out production code: variants are generated
inside task-specific archived source directories. Baseline is current default
Typed; candidate names describe one isolated ablation. Temporary unsafe bypasses
are not shipped, and semantic guards (ID-match capability, observation, mask
capacity) are preserved unless the case explicitly validates an equivalent path.

The approved base scope is audit, documentation and inline rationale. Runtime
changes require the user's separate scope confirmation. The active plan and
case inventory distinguish performance heuristics, representation contracts,
telemetry/lifetime guards and alternatives used only by test experiments.

All timed controls call public Index.Search with one context per request. There
is no SearchOne or timed strategy bridge. The standalone synthetic fixture uses
an independent row evaluator, ordered/sentinel result checks and boundary cases;
production fixtures use the original dump and scalar oracle. Untimed facts
record Build capabilities and actual batch counters. A potential anchor is a
diagnostic calculation, not proof that the dispatcher actually reached it.

Preparation requires identical production revisions and a pinned common harness.
It records complete source/binary/fixture identities and the generated patch.
The inherited protocol locks the host, rejects competing builds/tests, checks
the original dump SHA, rejects missing benchmark samples and refuses overwrite.
Both synthetic and production correctness tests run before each measurement.

Iteration counts come from a short per-case pilot. The same chosen count is
used for both variants; long cases get fewer calls, cheap cases are capped at
20,000 by default. Six interleaved samples are the acceptance comparison.
Per-call latency percentiles come only from the public production fixture;
short synthetic controls measure mean/B/op/allocations without per-call clocks.
Profiles are separate and do not supply accepted timing samples.

Example commands, actual pinned revisions and final evidence are recorded in
the maintained [branch audit](../../batch-dispatch-audit.md). Historical study
controls remain linked rather than being presented as fresh measurements.
