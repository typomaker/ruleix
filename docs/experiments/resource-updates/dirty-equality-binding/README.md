# Dirty equality binding controls

Parent is the frozen V1 now committed as 08c5e80; candidate exact source patch
(relative to 74b7a0d), new sources, hashes and binary identities are recorded in
metadata.json. The later class certificate prototype is excluded. Source patch
includes the preceding registry layer; do not apply it directly atop 08c5e80.
Parent hashes and binary provenance are in ../bitmap-source-registry/metadata.json.

Darwin/arm64 M1 Max, Go 1.27.3, GOMAXPROCS=4; 5M constraints, patch16 changed,
three readers, three interleaved pairs. Commands match the parent controls:
100 probe writes at 100ms, 1,000 public writes at 25ms, isolated 100 writes,
primed idle two seconds, attached retained samples 1x. No local builds, tests or
profiles overlap timings. Background VM load remains active. A short Git
checkpoint operation occurred during the probe phase; it is not Search work.
Full per-process host observations remain in /tmp/ruleix-dirty-equality/results.

Raw samples, parsed rows and median summaries are archived here. Summary maxima
are medians of process maxima. The peak selector repeated the earlier typo and
matched no benchmarks; PASS-only logs are excluded and supply no peak evidence.
Correctly selected peak runs and matched profiles/reproduction of adverse Search
signals remain required. See ../../../dirty-equality-binding.md for analysis.
