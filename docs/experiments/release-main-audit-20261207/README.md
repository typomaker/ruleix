# Additional release/main degradation audit

See [the maintained comparison](../../release-main-20261207-comparison.md#additional-degradation-audit) for results, scope and limitations.

The frozen production revisions remain a859f9d1 (v0.10.1) and f6e355f4
(local main). The public timing helper and original dump are unchanged.
`matrix/` contains all 54 additional cases, scalar/digest verification,
calibration, raw samples, source/image hashes and exploratory statistics.
`independent-large-tails/` contains the separate five-case repeat of original
images at 100,000 calls/case. Previously repeated storezero/5 stays in the
[original archive](../release-main-20261207/README.md).

## Reproduction

Scripts preserve the original absolute paths for exact provenance. Copy them
to a fresh task directory and adjust the R/REPO constants and shared runner
path if reproducing elsewhere; provide the private dump separately. Do not
reuse an existing output directory. Original comparison binaries must be
prepared by its archived driver before running `tail-audit.py`.

Run `python3 -u -B workflow.py` from this audit's private task directory. It
prepares identical test harnesses on both revisions, verifies frozen production
hashes against the original comparison, calibrates, and runs six interleaved
samples per binary. The common runner serializes heavy work using the
nonblocking exclusive `/private/tmp/ruleix-benchmark.lock`. Run the original
image `tail-audit.py` separately under the same runner. Do not overlap runs.

`boundary_audit_test.go.txt` is a test-only probe: copy it as `.go` into both
source snapshots through the driver's compilation hook, not the live project.
The experiment only reports measurements; it makes no optimization changes.
No private dump, executable binaries or production source snapshots are
archived. Text normalization and source/archive hashes are recorded in each
`archive.json`. Full raw samples are retained, including initial outliers.
