# Fingerprint delta overlay controls

Parent `3ce0ad1ff67b2b7658e707e584153fa516967aea`, candidate parent plus
exact source patch/new sources in metadata.json. Four frozen source-hash files
and normal/probe binary identities accompany the metadata. The later stable
source registry is excluded. No hot Search code or Index layout changes here.

Commands/environment match the
[equality directory controls](../equality-bitmap-directory/README.md), excluding
its focused inline benchmark. Three interleaved pairs each for 5M/patch16 changed:
100 writes at 100ms with cumulative probes; 1,000 writes at 25ms in ordinary
binaries; isolated 100 writes; primed idle two seconds. GOMAXPROCS=4, three
readers. No local builds/tests/profilers overlap timed jobs. External VM loads
remain active; sampled host ranges and log hashes are in host-summary.json.

Every raw sample, parsed sample and median summary is retained. Summary maxima
are medians of individual maxima, not pooled extremes. See
[the analysis](../../../fingerprint-delta-overlay.md) for all results,
adverse signals, code checks and incomplete broad acceptance gates.
