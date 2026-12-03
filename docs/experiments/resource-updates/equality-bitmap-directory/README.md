# Equality bitmap directory measurements

Parent: `8434155a3e3db0a16f3ca879f8a3ed4d9a85d966`.
Candidate: that parent plus `after_patch` and `new_sources` in metadata.json.
Later equality layout certificates are excluded. Metadata includes Go version
and SHA-256 identities for ordinary and cumulative-probe binaries. Environment:
macOS arm64, Apple M1 Max, 64GB. External VM workloads were not stopped; sampled
process CPU ranges and raw host-log hashes are in host-summary.json.

## Commands and scope

Build the same benchmark source in both source trees with `go test -c`.
Focused benchmark: `GOMAXPROCS=1 BINARY -test.run=^$
-test.bench=^BenchmarkEqualityInlineMetadata$ -test.benchtime=300ms
-test.count=3 -test.benchmem`. Three process pairs alternate before/after,
after/before, before/after. Input construction is outside the timer.

Production controls use `compare-prepared.py` in the parent directory with
`BEFORE_BINARY AFTER_BINARY --size 5000000 --batch 16 --operation changed
--samples 3 --load readers --iterations 1000 --output OUTPUT`.
Its paired ordering is the same. The cumulative hold probe adds `--probe`,
uses 100 iterations and `RULEIX_RESOURCE_INTERVAL=100ms`. Public controls use
25ms intervals. Isolated controls use `--load isolated --iterations 100`.
Primed idle uses `RULEIX_RESOURCE_PRIME_UPDATES=1` and
`measure-reader-only.py BEFORE_BINARY AFTER_BINARY --size 5000000
--mode default --samples 3 --output OUTPUT` (two seconds per sample).
Production harnesses set GOMAXPROCS=4; three concurrent readers are used.
All timed processes run sequentially, without local compilation/tests/profilers.

Each subdirectory retains every benchmark sample, parsed samples and median
summaries. Summary maxima are medians of individual run maxima, not pooled
worst cases. Compare all raw samples when assessing extreme events. See
[the analysis](../../../equality-bitmap-directory.md) for limitations, open
Search regression signals, checks and scope. No whole-goal completion is claimed.
