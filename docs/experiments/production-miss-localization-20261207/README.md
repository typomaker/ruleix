# Production early-miss localization evidence

See [the maintained findings](../../production-miss-localization.md) for scope,
results, uncertainty and the private correction trial. No source fix is accepted.

## Inputs and run parameters

Original production snapshot: 96,630 rows / 1,447 IDs. The private dump and test
executables are excluded. Go 1.27.3, Apple M1 Max, P1/GOGC100. Common fixtures
are pinned to f6e355f4, with the original comparison's lifecycle/range probes.
Each private source tree is extracted from its recorded revision. All source,
fixture and executable hashes, tool versions, invocations and load samples are
in prepared.json / measurement metadata. No working source is measured.

Five-miss screens use 500,000x and six interleaved samples per binary. Two
single-condition controls receive a separate immediate-parent confirmation.
Prototype hit controls use 5,000x. All full sample sets remain, including outliers.
Diagnostic profiles use five million repetitions over the fixed bank, and are
excluded from acceptance timings. Sampling limitations are in the report.

## Reproduction

Run scripts from a fresh private task directory; R/REPO/OLD constants preserve
exact original paths and must be adjusted elsewhere. Supply the original dump
and original comparison probe fixtures separately. The shared runners are
[release comparison](../../release-v0101-compare/run.py) and
[public comparison](../../public-production/run.py). Heavy work must hold the
shared nonblocking exclusive /private/tmp/ruleix-benchmark.lock and run serially.

Example: `python3 -u -B probe.py 70d89aa1 midpoint70` prepares a frozen pair and
runs the miss screen. Repeat for 198aecdf and d9aabc82, using a fresh label.
For the immediate parent comparison set RULEIX_LOCALIZATION_BASE=fb79e4e9 and
RULEIX_MISS_SINGLE_ONLY=1, and pass the full f6e355f4 revision as candidate.
`confirm-parent.py` repeats the prepared parent pair into a separate directory.
`recheck-target.py` repeats the original frozen release/main image pair.

`split-ranked.py` constructs the private prototype from the frozen main file.
Set RULEIX_LOCALIZATION_BASE to full f6e355f4 and RULEIX_SPLIT_RANKED=1 when
running probe.py with that same candidate revision and label split-ranked.
The candidate is intentionally patched before compilation; the origin revision
is not an assertion of unmodified source. Its actual production hashes and the
archived full prototype identify the measured implementation. The baseline
remains unmodified. `split-index_search.go.txt` is evidence, not live Go source.

`diagnose.py` and `diagnose-split.py` capture paired CPU/allocation profiles and
objdump text for the parent and prototype pairs respectively. `assembly-review.py`
compares disassembled instruction texts, not machine relocation bytes or semantic
execution counts. Read raw assembly around address constructions before
interpreting differences. report.py verifies sample counts/PASS and result-digest
identity before producing tables. Archive manifests record whitespace/splitting
normalization and source/archive hashes. Production source trees, executables
and private data are not archived.
