# f6e355f4 miss cause and correction evidence

[Maintained findings](../../production-miss-cause.md) explain the scope,
causal limits, accepted guard and all acceptance checks. No private dump,
executable binaries or source snapshots are archived.

## Reproduction

Use a new private task directory and provide the original production dump.
Scripts retain exact original R/REPO/OLD constants for provenance; change them
for a different environment, including the boundary fixture's source path.
The shared release/public runners serialize heavy work with the nonblocking
exclusive /private/tmp/ruleix-benchmark.lock. Do not overlap any steps.

Run run.py prepare, measure and profile for the common parent/main clock-control
images. clock_probe_test.go.txt is installed as a test-only source in both frozen
snapshots. It complements the original benchmark, preserving its results/tails.

trial.py takes VARIANT and PHASE. Variants move-shared and move-reset perform
only the declared source relocations. nil-cache adds the all-nil guard to main.
Use prepare, measure and profile phases with fresh output directories. full.py
nil-cache runs the full 52-case matrix on its frozen images. For nil-working,
set RULEIX_CAUSE_ORIGIN to full 4defde49492a3b7c883250edbe5a1fe09561b6a2:
trial.py nil-working prepare followed by full.py nil-working runs 106 cases.
The boundary fixture is the earlier audit's archived identical test source.

parent-confirm.py links existing matching-harness binaries into a new declared
pair and collects fresh independent samples. It never pools earlier timings.
checks.py validates actual source hashes then runs the full tests/coverage,
vet/lint, targeted race tests and diff checks under the same exclusive lock.
reset-assembly.py and final-assembly.py capture the relevant disassembly;
symbols.py reads Mach-O addresses without executing or modifying binaries.

Every prepared.json records actual production/fixture/executable identities;
origin revisions do not imply unpatched candidates. candidate-source-patch.json
contains complete changed file contents relative to its frozen origin, including
added relocation files. All full matrices and rank tests, including nonselected
cases, are in evidence/. Profiles are diagnostic, not acceptance timings. The
finite banks represent stress distributions over the real dump, not measured
live request frequencies. Archive manifests describe normalization and record
source/archive hashes. Long text is split, long JSON compacted and coverage
compressed without dropping samples.

The initial PATH-selected golangci-lint v1 failed on the v2 configuration before analysis. The existing v2.14.0 binary built with Go 1.27.3 completes lint; checks-resume.py preserves successful test/vet evidence and the initial failure, then completes the remaining checks. tail-remaining.py independently repeats every other initial p99.9 delta above 10% at 50,000 calls; mean-confirm.py separately repeats both initial main/fix mean deltas above 1%. No samples are pooled into confirmation.
