# Build heap buffer audit evidence

[Maintained ownership findings and experiment plan](../../build-heap-buffer-audit.md).
This audit makes no production changes and accepts no performance experiment.

## Reproduction

Use a new private task directory and provide the original private production
dump. R/REPO/OLD constants preserve original paths and must be adjusted elsewhere.
The shared public-production runner and the prior comparison's frozen public
fixtures/heap helper are required. The dump hash is checked before compilation.

run.py extracts only production Go files and module manifests from the frozen
revision, installs common public fixtures plus build_profile_test.go, and builds
one diagnostic executable. Profiling uses -test.memprofilerate=1. Cold and
clean-rebuild are separate processes, with two GCs before before/after profile
snapshots. The old index remains alive in the post-rebuild snapshot. Input,
profile-writing and other non-Build stacks are excluded through pprof focus.
Do not use these instrumented timings/absolute heap readings as normal-rate
Build latency/peak measurements; the prior release-fixed report is the baseline.

The initial source-list request for newEqualityIndex found no matching cold
allocation stack because that zero-capacity allocation is inlined/empty. Its
nonzero exit and initial workflow log are preserved. resume.py keeps the completed
cold profiles, runs clean-rebuild and treats absent optional source listings as
nonfatal. Both profile runs pass; no timed or heap sample is discarded.

census.py creates a separate copy of the same production sources and adds two
test-only census files. It verifies production hashes remain identical, then
reads counts/capacities after cold and reused-builder builds. It does not patch
production code. Copy archived .go.txt probes to .go in the private task directory
before running. extract.py produces compact byte attribution and census JSON;
report.py checks PASS/source identities and creates the maintained tables.

Heavy commands run serially under /private/tmp/ruleix-benchmark.lock. prepared.json
contains production/fixture/executable identities and Go version. run.py and
resume-commands.json preserve commands; initial optional-list failure output is
kept. Raw profiles contain function/source metadata; source listings are retained
for direct review. Profile percentages use unfiltered totals by default: use the
Build-filtered root cumulative bytes when calculating Build shares.

No private input, executables or extracted production source trees are committed.
Archive manifests record text normalization and source/archive hashes. Long text
is split, long JSON compacted and raw heap profiles preserved. Reuse candidates
and projected savings are hypotheses for future experiments, not measured fixes.
