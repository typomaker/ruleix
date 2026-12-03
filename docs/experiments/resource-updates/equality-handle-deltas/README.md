# Structural equality handle controls

Parent: `1b836f320bf038c5f7648d202b6c5a7dd079eca8`.
Candidate: parent plus the exact source patch and new sources in metadata.json.
Both carry the same public-API-only replacement benchmark. Frozen Go source
and binary SHA-256 identities accompany the metadata. Header timing overlays
are identical; ordinary binaries contain no timing fields.

The focused benchmark constructs 100,000, 1,000,000 and 5,000,000 unique inline
keys. Each timed Upsert replaces ID 0's complete constraint set with a new key,
retiring the old key and reusing a handle. The first replacement packs a tail
survivor; subsequent replacements retire and append the current tail. Input
construction, GC, initial fill and final Search correctness checks are untimed.
This is not a concurrent Search latency benchmark or a complete retained-memory
budget. It separately reports total Upsert and diagnostic mean publication hold.

Completed matched run: `GOMAXPROCS=4 BINARY -test.run=^$
-test.bench=^BenchmarkEqualityKeyReplacement$ -test.benchtime=20x
-test.count=1 -test.benchmem`, three interleaved process pairs. No local tests,
builds or profilers overlapped timings. External VM workloads remained active;
host-summary.json records sampled CPU ranges and original host-log hashes.
Raw samples, parsed samples and median summaries are retained. The candidate
source was frozen before later benchmark-only formatting/comment changes.
See [the focused report](../../../equality-handle-deltas.md) for results and limits.
