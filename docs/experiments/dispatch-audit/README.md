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

## Reproduction

Run from the repository root with Go 1.27.3 on darwin/arm64; recorded runs use
GOMAXPROCS=1 and GOGC=100. Each directory is immutable after preparation. The
controller requires a new output directory and pins the same source revision
for Default and the ablation; it checks any reused baseline byte for byte.

```sh
mkdir /private/tmp/ruleix-new-dispatch-audit
printf '%s\n' f9ece41d173d5917e156767b6d290bdeadb32e27 > /private/tmp/ruleix-new-dispatch-audit/harness-revision.txt
python3 -B docs/experiments/dispatch-audit/pipeline.py /private/tmp/ruleix-new-dispatch-audit --dump "$RULEIX_PRODUCTION_DUMP"
python3 -B docs/experiments/dispatch-audit/followup.py /private/tmp/ruleix-new-dispatch-audit --dump "$RULEIX_PRODUCTION_DUMP"
python3 -B docs/experiments/dispatch-audit/profiles.py /private/tmp/ruleix-new-dispatch-audit
python3 -B docs/experiments/dispatch-audit/summarize.py /private/tmp/ruleix-new-dispatch-audit /private/tmp/ruleix-new-dispatch-audit/results.md
```

The published controllers preserve the selections/count rules used by the local
run; their parameterized output/dump paths replace task-local absolute paths.
`run.py prepare/measure --variant NAME` exposes individual controls. Synthetic
CPU profiles have no phase labels: use the unfiltered/focused profile reports,
not the inherited phase=search report (which has no matching synthetic samples).
Profiles are sampled and include fixture setup unless focused; allocation
reports include cold/warm-up context work as well as timed calls. No retained
Index layout is changed by these temporary dispatch variants.

The production follow-up checks fresh mixed/100 for Eq reuse, eligibility and
empty-exclusion-call variants. Short-2 uses repeated mixed/5 and /15 as unaffected
controls: this pinned production harness does not provide widths 2 or 4.
[Full paired results](results.md) include all synthetic and production means;
[raw evidence](evidence/archive.json) retains exact commands and identities.

Source patches are archived as `ablation.patch.json`: decode its `patch` field
to recover the exact unified diff, including tabs and blank context lines.
Other text evidence normalizes whitespace; the manifest records both original
and archived SHA256 values. Binary CPU/memory profiles are copied unchanged.
