# Production path experiments

See the [approved plan](../../production-path-experiment-plan.md) and
[maintained report](../../production-path-experiments.md).

The original cumulative parent is `f6e355f4427d22470cfe5f19795c2fda8767be2b`.
Every phase freezes the immediate parent plus an explicit candidate source
snapshot. `pair/prepared.json` records production, common fixture and binary
hashes. `pair/source.patch.json` records a lossless production source patch.
`harness-source.json` stores actual frozen test fixtures, including supplements.

Use the existing dispatch-candidates/snapshot.py and run.py tools for snapshot
preparation and interleaved measurements. The latter overlays explicit public
fixture files on both revisions and uses only public Search in timed code.
Use cardinality-work/summarize.py and public-production/significance.py for
per-case medians and exploratory rank checks. Six samples per variant are
exploratory without multiplicity adjustment; flags require investigation.

Additional orchestration is recorded alongside the phase evidence. Counts are
explicit (initial screens/full controls 10000 calls; focused confirmations use
larger counts only as needed). Build uses one cold or twelve repeated calls;
retained heap holds twelve indexes. Do not compare total Build allocation bytes
with process RSS or peak memory. Commands, input hashes and timings remain in
measurement metadata; profiles and untimed counters are separate.

All Go-heavy work is serialized using /private/tmp/ruleix-benchmark.lock.
The private dump is required externally and must match SHA256
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
Archive manifests identify normalized text, split listings and gzipped coverage.
Raw profiles are unchanged. Source trees, binaries and private input are excluded.
