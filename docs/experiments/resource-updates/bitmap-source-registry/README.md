# Stable source registry V1 controls

Parent 74b7a0d; candidate exact patch/new sources and binary hashes in
metadata.json, with split source-hash files. This is the frozen V1 registry,
excluding later dirty binding, separate temporary maps and owner certificates.
The parent source manifest is in ../fingerprint-delta-overlay/metadata.json.

Darwin/arm64 Apple M1 Max, Go 1.27.3, GOMAXPROCS=4; 5M constraints, patch16
changed, three readers and three interleaved pairs. Commands match
../fingerprint-delta-overlay/README.md: cumulative hold probes 100x at 100ms,
public binaries 1000x at 25ms, isolated 100x, primed idle two seconds.
Retained samples use BenchmarkResourceAttachedIndex/5000000/regular, 1x.
No local tests, builds or profilers overlap timed processes. External VM load
continues; full per-process host observations remain in the temporary results.

Every populated raw sample, parsed row and summary is retained here. Summary
maxima are medians of process maxima. Analysis and adverse open signals are
in ../../../bitmap-source-registry.md; no broad acceptance is established.
The original peak command accidentally selected no benchmark (PASS only),
so those files provide no peak evidence and are excluded. Correct peak runs
must select BenchmarkResourceProductionRefreshPeak before making any claim.
