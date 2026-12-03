# Public Search during structural replacement

Before `1b836f320bf038c5f7648d202b6c5a7dd079eca8`, after
`3ce0ad1ff67b2b7658e707e584153fa516967aea`, identical benchmark source.
Metadata records exact source and normal binary SHA-256 identities. The later
fingerprint-overlay implementation is excluded.

Command: `GOMAXPROCS=4 BINARY -test.run=^$\n-test.bench=^BenchmarkEqualityReplacementReaders$ -test.benchtime=20x\n-test.count=1 -test.benchmem`. Three process pairs alternate before/after,
after/before, before/after. Both sizes run inside each process. A 500ms idle
sample precedes updates; 20 structural replacements are paced at 500ms each.
Three public Search readers query a stable one-result key and validate every
result. Bounded per-reader histograms retain every latency sample.

Environment: macOS arm64, Apple M1 Max/64GB, Go 1.27.3. No local builds, tests
or profilers overlap timed processes. External VM workloads remained active;
host-summary.json contains sampled ranges and original host-log hashes.

Raw logs, parsed samples and median summaries are retained. Maxima in the
summary are medians of individual run maxima, not pooled extremes. See
[the analysis](../../../equality-replacement-search.md) for all results,
adverse signals and unfinished broad acceptance gates. Rare blocked calls at
this query throughput do not necessarily appear in p999. This is a focused
one-result Include path, not proof covering all Search families and modes.
