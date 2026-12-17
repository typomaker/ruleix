# Cardinality planning and redundant search work

## Outcome and scope

Baseline production is `8f71207`; final measured production is `78fd967`.
The shared All planner already uses cheap empty proofs and cardinality ordering.
The useful changes remove repeated cache probes, unnecessary full counts,
execution after an empty proof, repeated Between work, and unreusable plans.
No speculative overlap heuristic is introduced.

The audit covers native and bitmap candidate execution, ordered/CompareBy and
Between rules, Local caches, and public batch widths one and 100. The owner
requested continuing in the primary checkout after initial worktree setup.
The dedicated branch is `codex/cardinality-work-audit`. Unrelated staged
Roaring experiments are excluded from this task's commits.

## Ordering decisions

Fresh All planning checks immutable postings and cheap estimates first,
returns on proven emptiness, and stably sorts known bounds. A cheap bound of
at most eight avoids expensive estimates. Local can reuse an order and refresh
it when the leading bound changes or another cached child is substantially
more selective. Bitmap execution can reselect subsequent operations by
estimated acquisition work and switch to direct matching after narrowing.

Posting cardinality bounds survivors; it does not measure overlap with the
current candidates. After selecting a small source, several remaining global
bounds can exceed its size and receive the same candidate-validation score.
Smaller global cardinality alone cannot determine which correlated posting
will reject more of those candidates. Measuring overlap also performs search
work, so changing those ties without workload evidence is unwarranted.

The final singleton shortcut preserves the existing empty-first policy:

1. Run cheap bounds and empty proofs as before.
2. During costly ranking, a bound or cached bitmap of exactly one can end
   full counting only when every remaining unknown operand supports direct
   matching and an exact boundary empty check.
3. Still inspect ready Local bitmaps: an empty cached Between intersection is
   stronger than its two independent endpoint checks.
4. Fall back to full ranking for unsupported representations. Bounds two
   through eight continue looking for a smaller positive source.

Ordered empty checks use the relevant first/last indexed key, direction,
inclusivity and wildcard state. Between combines its endpoint checks. These
checks avoid counting all qualifying postings merely to establish nonemptiness.

## Removed repeated work

Ordered and CompareBy planning reuse the bitmap returned by the observational
cache probe. They previously traversed the same cache again to record a hit.
The new path records one hit, keeps speculative misses unrecorded, and
preserves admission and replacement behavior.

Index planning skips Local bitmap and cardinality cache dispatch entirely.
Local retains cardinality-only cache estimates after a bitmap miss: CompareBy
native leaves can know their cardinality without owning a cached bitmap.
Removing that fallback generically would discard useful planning information.

An unsupported operand that materializes empty now stops candidate validation
immediately and clears the destination. The caller still releases owned
operands. Building the accepted bitmap and testing each candidate against a
known empty operand no longer occur.

Between reads Local cache keys only when a Local exists. An uncached search
therefore reads each bound twice rather than three times. A warm Local hit
uses its already-loaded cache instead of loading and type-checking it again;
one hit, no miss and no extra admission are preserved.

At this checkpoint, a one-condition public native request previously allocated a plan map, plan
and order, then immediately discarded them when closing its context. Plans
are now omitted only for native, complete direct matching with a source bound
of at most eight in that request. Broad and non-native paths retain admission;
multi-condition requests and long-lived internal Local adapters retain reuse.
[v0.11.0](releases/release-0.11.0.md#full-postings) extends the omission to ordinary broad and non-native single-condition requests. The transient `singleQuery` flag fits existing pool padding and resets on
recycling. A layout test verifies that the pool does not grow. Index fields
and retained auxiliary structures are unchanged.

Costly ranking is extracted into a focused helper to keep the cheap path
compact. This is part of the measured combined correction; no independent
speedup is attributed solely to outlining the function.

## Local performance results

Apple M1 Max, macOS 26.6.2 (25G83), Go 1.27.3 darwin/arm64;
`GOMAXPROCS=1`, `-test.cpu=1`. Values below are medians, baseline to final.
Focused and ordering cases use three samples per binary at 500 ms per case;
small native controls use six per binary at one second per case.

| Search or planning case | Before | After | Time change | Allocations/op |
| --- | ---: | ---: | ---: | --- |
| Ordered planning cache hit | 51.04 ns | 24.08 ns | -52.8% | 0 → 0 |
| CompareBy planning cache hit | 49.90 ns | 24.12 ns | -51.7% | 0 → 0 |
| Narrow ordered source | 433.4 ns | 326.7 ns | -24.6% | 0 → 0 |
| Unsupported empty operand | 203.9 ns | 75.44 ns | -63.0% | 2 → 2 |
| Singleton, later operand empty | 137.4 ns | 97.29 ns | -29.2% | 0 → 0 |
| Single native AllEQ | 522.15 ns | 286.1 ns | -45.2% | 4 → 0 |
| Single native AllAlias | 687.7 ns | 451.6 ns | -34.3% | 4 → 0 |
| Single native WideAllEQ | 1266.5 ns | 856.4 ns | -32.4% | 4 → 0 |

AllEQ/AllAlias bytes fall from 336 to zero, WideAllEQ from 464 to zero.
The unsupported-empty case retains its existing 32 bytes/two allocations.
Eight/sixteen-candidate positive controls changed -1.0%/-1.0%; their late-empty
controls changed -11.8%/-11.2% in the shorter ordering screen.

Long isolated controls did not establish a slowdown in the reviewed cases:
Between Index +0.07%/-0.63%, warm Between Local -1.73%/-2.16%, Flat +0.99%,
standalone EQ +0.24%, wide native batches -0.15%/-0.05%, synthetic production
Lossy Index +1.71%, Lossy Local -0.43%, Exact Index -0.41%, Exact Local +0.45%.
Exact-cache first/second controls changed -0.05%/+0.15%. Positive values here
are reported, not silently treated as wins: six-sample exact two-sided rank
permutation checks did not resolve them at p < 0.05. Flat had p=0.257 and EQ
p=0.214. These exploratory checks do not prove equivalence or tail latency.

The 156-case native screen showed 8–10% timing spikes in some cases, including
standalone range paths untouched by the planner. Longer isolated interleaved
reviews covered RangeWildcard/CompareGTE at eight slots, range batch width100,
skewed wildcard and 32-slot ranges. Deltas were -0.36%, -0.26%, +0.39%, -0.42%,
-0.36%, -0.35%, and -0.42%, without a resolved slowdown. Matrix-order effects
and external workload remain possible explanations; no physical cause such
as thermal throttling is claimed as proven. Raw screen results are retained.

Fixed 64-operation `GOGC=off` allocation controls found no allocation-count
increase in the reviewed native range/wildcard paths. Default-GC short runs
with 14 versus 15 iterations can produce misleading amortized counts.

Retained Local bytes/context are unchanged at the reported medians: cold
1,912; warm 93,136; adaptive 111,872; adversarial 2,220,664. Index medians are
1,322,036 versus 1,322,038 bytes/index (about 34.7 bytes/entry), with overlapping
samples; the two-byte difference is within GC measurement variation. The
memory suites hold 64 contexts or eight indexes through two GCs. No retained
memory regression was established by these local measurements.

## Corrected experiments and evidence

The initial `32fc88e` singleton shortcut skipped later empty proofs.
`Candidates=1/LaterEmpty=true` regressed from 137.8 to 317.4 ns (+130.3%)
against `8f71207`. Paired two-second CPU/allocation profiles localized added
candidate acquisition: `appendNativeRanked` consumed 65.8% of candidate CPU,
where the baseline returned during ranking. Allocations remained zero.
`c9a7fdc` preserved cache/boundary empty proofs and removed that extra work.
Final paired profiles and latency controls verify the corrected behavior.

Long interleaved comparisons of `c9a7fdc` with its parent `32fc88e` exposed
1.8–2.2% broad late-empty differences. Paired CPU profiles and assembly showed
the All ranking frame growing from 240 to 256 bytes. Layout was an attribution
lead, not a sufficient causal explanation. `31fb948` reduced helper arguments
and compacted guards; `a4ce661` also deferred writes until after zero exits and
removed Local-only dispatch from Index planning. The frame returned to 240
bytes, and final broad late-empty controls improve over the original baseline.

Small warm Between and aliased native differences at `a4ce661` were profiled
against both the original baseline and immediate parent `31fb948`.
`7ef9073` outlined costly ranking and removed the repeated Between key/cache
work. Alias still needed investigation: plan construction followed by context
teardown was identifiable unnecessary allocation work. `78fd967` removes it
for eligible one-condition requests. Final paired profiles include `8f71207`,
immediate parent `7ef9073`, and `78fd967`. The alias profile changes from four
allocations in the parent to zero in the final candidate. No search regression
is intentionally accepted, and no experiment is rejected on an unresolved
layout hypothesis.

## Reproduction and limitations

[Runner instructions](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/cardinality-work/README.md) describe building
the old production source with the common timed harness, exact suite patterns,
durations and profiling commands. All binaries are prebuilt. Measurements run
sequentially with a cooperative lock, compiler/test-process checks and recorded
load averages. A/B/B/A/A/B ordering is repeated twice for long controls.
CPU/allocation profiles run separately from unprofiled latency measurements.

The lock does not stop unrelated workloads. Background virtualization and
system activity were observed; they were not terminated. This limits short
matrix results. No real production dump was available (`RULEIX_PRODUCTION_DUMP`
was unset); opt-in dump tests were skipped. Synthetic production controls use
38,098 conditions. Results describe these workloads and this machine, not all
traffic or server tail latency.

[Evidence](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/cardinality-work/evidence/provenance.json) identifies
production revisions and binary hashes separately from checkout build stamps.
`evidence/final/` holds final raw runs, all samples, medians and significance
checks; `final-profiles/` holds baseline/parent/final profiles. Intermediate
stages and `investigation-profiles/` preserve failed experiments and mitigations.
No benchmark binaries or unrelated user artifacts are committed. Text trailing
whitespace is normalized; numeric samples and profile binaries are preserved.

## Correctness and final checks

Tests cover singleton position, cached singleton/empty operands, continued
ranking toward a smaller positive source, boundary directions/inclusivity,
wildcards, unsupported fallback/cleanup, cache comparisons and observer counts,
Between getter counts, plan admission, pool padding and flag recycling.
An independent public Search scan oracle covers exact/identity-Lossy modes,
repeated IDs, destination prefixes, multiple native shapes and slots1/8/32.
Existing bounded-Lossy and underestimated-rule differential tests also pass.

Final `go test ./... -coverprofile=coverage-release.out` passes, including
examples. Root statement coverage is 93.2%; executable changed-line coverage
against `8f71207` is 89/91 (97.8%). `go vet ./...` passes. Compatible
`golangci-lint` v2.14.0 reports zero issues using the project configuration;
the older installed linter and pinned v2.12.2 could not consume Go1.27 tooling
or export data. No lint configuration was weakened. Detailed logs and gzipped
coverage are in `evidence/verification/`.
