# Build heap buffer evidence, 2026-12-08

See [scope, results and limitations](../../build-heap-experiments.md).
Baseline efb93196d6fe0821179d0a27a93c1406b7998738; candidate1-fused-valid
contains the admitted production-source hashes, fixtures and binary identities.
Source patches are in source/, Go probes are text attachments, and raw profile
files are unchanged. The production dump and executable binaries are excluded.
Normal memory/latency measurements and rate1 allocation profiles are separate.
Source paths in metadata identify original private scratch locations.

candidate1 is the initial second-scan design. candidate1-preserved falsifies the
file-relocation explanation with identical shared Ruleix text/address records.
Formatting-only partial attempts remain labeled evidence, never acceptance data.
layout.out.gz losslessly stores the complete function byte/address comparison.
candidate2-trace models actual allocation/release event order; its counters are
diagnostic potential reuse, not measured allocation savings or CPU timings.

To reproduce, use the matching source/common fixture attachments with driver.py
in a fresh task directory, set its R path and RULEIX_COMPARISON_REPO, and provide
RULEIX_PRODUCTION_DUMP with the original SHA256 recorded in the report. Restore
patch/eq.go from the corresponding source attachment; restore each common probe
with its original .go name. Run driver.py prepare, latency, memory, profile and
search in order. confirm.py declares the independent selected-case repeats and
Build repeats. precision.py declares the single fixed24-process broad/5 check.
All scripts serialize heavy work via /private/tmp/ruleix-benchmark.lock. Use the
compatible v2 linter path recorded by checks.py. Do not mix independent series or
rate1 profiles with normal-rate timing. archive.json records normalization and
hashes; original source hashes in prepared.json are the acceptance authority.

[Candidate2 measurements and admission](candidate2/README.md) add bounded reuse, lazy admission, complete checks and the fixed focused tail comparison. Supplemental RSS is corrected by rss.py without changing raw data.
