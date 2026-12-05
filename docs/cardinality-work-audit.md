# Cardinality planning and redundant search work

## Scope and baseline

The audit starts at `8f7120744e2eac7c81fc9891939f60dd3738fb60`.
It covers the shared All planner, native and bitmap candidate execution,
Local caches, and the public batch API at widths one and 100. Internal
Index/Local controls also use the existing test-only legacy adapters.
After initially creating an isolated worktree, the owner requested work in
the primary checkout. The feature branch is `codex/cardinality-work-audit`;
pre-existing staged Roaring experiment changes are excluded from this task.

## Existing ordering and safeguards

The fresh All planner already checks immutable postings and cheap estimates
before expensive ordered bounds, exits on a proven empty operand, and stably
sorts known bounds. A cheap bound of at most eight avoids expensive estimates.
Local can reuse an order and refresh it when the leading bound changes or a
cached child becomes substantially more selective. The bitmap executor can
reselect subsequent operations by estimated acquisition work and switch to
direct candidate checks after narrowing.

Global posting cardinality is an upper bound on survivors, not a measurement
of overlap with the current candidates. The candidate-validation scoring
function often ties after selecting the smallest source because the other
global bounds exceed the remaining candidate count. Such a tie does not prove
that schema order is optimal, but a smaller global bound cannot establish
which equally sized or correlated posting rejects more of those candidates.
Speculative overlap calculations would themselves perform search work.
This task does not introduce an unmeasured overlap heuristic.

## Changes under verification

- Ordered and CompareBy planning bitmap hits reuse the result of the existing
  observational cache probe instead of immediately traversing the same cache
  again. One hit is recorded, speculative misses stay unrecorded, and no cache
  admission or replacement policy changes.
- After all cheap empty proofs have run, a costly bound or cached bitmap of
  exactly one candidate permits replacing later full counts with exact
  boundary empty checks. This requires direct matching support and a boundary
  checker for every remaining unknown operand. Ready Local bitmaps are still
  loaded: a cached empty Between intersection is stronger than its independent
  endpoint bounds. Unsupported representations keep full ranking, including
  native cardinality-only caches. Bounds of two through eight keep ranking,
  so a later singleton can still become the source.
- Ordered emptiness uses the relevant first/last indexed key, direction,
  inclusivity and wildcard state. It no longer counts all qualifying postings
  merely to decide whether there are any. Between composes its two checks.
- A materialized unsupported operand proving emptiness ends candidate
  validation immediately, clears the destination, and leaves owned operands
  for the caller's existing release operation. It no longer allocates the
  accepted bitmap or tests each candidate against the known empty bitmap.

Index-only planning skips Local bitmap-cache and cardinality-cache probes
altogether. Local keeps native cardinality-only cache estimates after a
bitmap miss. There are no new index or Local fields or persistent auxiliary
structures.

## Other apparent duplication

After a bitmap-cache miss, planning may still ask for a cached cardinality.
These are not interchangeable for every representation: CompareBy can retain
a native leaf cardinality without owning a cached bitmap. Removing that
fallback generically would discard useful information and can change source
selection. A representation-specific combined probe would require separate
workload evidence; no such experiment is selected here.

`materializeRankedAfterFirst` supports underestimated custom/internal rules.
Built-in cardinality bounds are conservative; reaching its fallback requires
a supposedly small source to materialize more than eight IDs. It is not a
demonstrated public-search bottleneck. Existing underestimated-rule tests
remain part of validation.

## Verification

The new tests fail on the original code for duplicate cache comparisons and
unnecessary costly estimates. Candidate tests assert one comparison per
visited cache entry, including overflow entries, missing values, speculative
miss accounting, and absent Local caches. They exercise singleton bounds at
each schema position, cached singleton sources, continued ranking for a
smaller positive bound, and cleanup after an unsupported empty operand.

`go test ./... -coverprofile=coverage.out` passed, including examples. Root
statement coverage is 93.2%; changed executable-line coverage is 89/91 (97.8%).
All correctness tests and vet passed for the preceding candidate. Final
benchmark, profile and retained-memory comparisons remain in progress.

## Corrected singleton experiment

The initial candidate `32fc88e` skipped all later costly estimates immediately
after finding a singleton. An adversarial control reproduced a regression
against its parent `8f71207`: `Candidates=1/LaterEmpty=true` changed from a
137.8 ns median to 317.4 ns (+130.3%) across three interleaved samples per
binary at 500 ms per case. Both remained allocation-free. The positive-tail
control improved from 434.2 to 324.5 ns. These are exploratory local results;
background virtualization load made some broader controls noisy.

Separate 2-second CPU and allocation profiles localized the regression:
`appendNativeRanked` appeared only in the candidate and accounted for 65.8%
of sampled CPU. It resolved/materialized the candidate source and performed
direct matching, whereas the parent returned during ranking. Allocations
remained zero; allocation profiles include normal benchmark/setup overhead.

The correction preserves ready-cache and constant-time boundary empty proofs
before skipping counts. It does not accept or dismiss the measured regression.
It also retains full ranking when a representation cannot provide a boundary
proof. Final paired repeats must verify that the added candidate acquisition
has disappeared and that the positive-tail improvement survives.

## Reproducible measurement protocol

Environment: Apple M1 Max, Darwin arm64, Go 1.27.3. Measurements use prebuilt
binaries, `GOMAXPROCS=1`, `-test.cpu=1`, no concurrent builds/tests, and a
cooperative `/private/tmp/ruleix-benchmark.lock`. The runner also checks for
other Go/build test processes before every run. Baseline/candidate execution
order is A/B/B/A/A/B; additional cycles repeat that complete sequence.

The baseline binary includes the same timed benchmark bodies added in
`cardinality_work_test.go` over the baseline production sources. Test-only
assertions added later do not change those benchmark bodies. Candidate source
identity and final revisions are recorded with the measurement evidence.

```sh
go test -c -o /absolute/task-dir/candidate.test
python3 docs/experiments/cardinality-work/run.py \
  --baseline /absolute/task-dir/baseline.test \
  --candidate /absolute/task-dir/candidate.test \
  --output /absolute/task-dir/evidence --suite focused
```

The runner's other suites are `controls`, `native`, and `memory`. Focused
controls use 500 ms per case; public-path controls use 200 ms; the full native
shape/slot/batch/reuse matrix uses 100 ms; retained-memory controls use 64 live
contexts, holding each until after two GCs. CPU/allocation profiles use the
focused suite at 500 ms per case with `-test.cpuprofile` and
`-test.memprofile`, independently for each binary. Timing under profiling is
not used as a paired latency result.

## Broad-path mitigation under verification

Longer A/B/B/A/A/B repeats (two cycles, one second per case) reproduced
1.8-2.2% slower eight/sixteen-candidate late-empty controls at `c9a7fdc`
versus its parent `32fc88e`. Paired two-second CPU profiles were collected.
Assembly inspection showed the `[2]int` All ranking frame growing from
240 to 256 bytes with a different prologue after adding the boundary helper.
That layout change is an attribution lead, not proof by itself. The next
mitigation removes the helper's redundant start-index argument and combines
zero/singleton guards so ordinary bounds need only one comparison. Paired
repeats and assembly checks must establish its actual effect.

The full native matrix also exposed allocation-count rounding at very small
adaptive iteration counts (14 versus 15 operations in one case). Fixed
64-operation controls with GC disabled are required before attributing these
differences to the candidate. No allocation regression is accepted on this
basis; paired allocation profiles remain part of the investigation.

The compact guard mitigation still left a reproducible roughly 2 ns
late-empty difference. Review found a cardinality-buffer write before the
zero exit; it is now deferred until nonzero is known. The same CPU profiles
also exposed Local-only cache-dispatch work in Index planning. Index-only
search now skips both bitmap-cache and cardinality-cache probes entirely.
A focused test proves zero such calls without Local and preserves the
cardinality-only cache fallback when Local is present. Final comparisons
will determine whether these corrections remove the measured difference.

## Final small-path corrections under verification

Long one-second repeats left the standalone Index Between controls neutral,
but exposed about 2.7-4.4% in hot Between Local controls and 3.1% for the
one-slot aliased native conjunction. Separate CPU/allocation profiles cover
the baseline, immediate parent `31fb948`, and `a4ce661`. The observed search
allocation counts and retained-memory classes did not change. CPU samples
include substantial runtime/GC activity; those profiles alone do not prove
a source-level cause for every small latency difference.

The next correction outlines costly child ranking from the shared ranking
function, keeping the cheap-only path independent of its larger cold block.
No estimate or execution decision changes in that move. This tests the hot
code-footprint hypothesis rather than declaring it established.

Between search also contained directly identifiable redundant work: it read
both Local keys even for an uncached search, then recomputed both bounds in
its bitmap executor. Local search loaded its cache, then called a helper that
loaded/type-checked that same cache again. The correction delays Local-key
reads until a Local exists and looks up the entry in the already-loaded cache.
A getter-count test verifies two reads per uncached bound instead of three;
a hit-accounting test preserves one hit, no miss and no admission on reuse.

## One-condition plans

The remaining one-slot aliased native control still used four allocations
(336 bytes) per call. Profiles and source review identified plan-map, plan
and order construction followed immediately by context teardown. A one-row
public request has no next condition that could consume that learned order.
The selected correction skips remembering a plan for a native, direct-match
source bounded by eight candidates in such a request. Broad and non-native
materialization paths preserve their existing admission behavior.

`singleQuery` is set by the batch entry point and reset on context recycling.
It fits the existing padding after `nativeBatch`: a layout test compares the
old aligned end with the actual pool size. Multi-condition requests and the
internal long-lived Local adapters continue remembering plans. Focused tests
cover singleton/eight-candidate scans, broad and non-native admission, normal
Local reuse, and flag reset. Full tests and vet pass; changed executable-line
coverage is 89/91 (97.8%), and compatible lint reports zero issues.
