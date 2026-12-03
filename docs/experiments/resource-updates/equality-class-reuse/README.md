# Equality class reuse controls

Parent a091151; exact candidate source patch, two new sources, source and binary
hashes are in metadata.json and split source-hash files. Commands match
../dirty-equality-binding/README.md: 5M constraints, patch16 changed, three
readers, three interleaved pairs, GOMAXPROCS=4; 100 probe writes at 100ms,
1,000 public writes at 25ms, isolated 100 writes, primed idle two seconds,
attached retained 1x. Darwin/arm64 M1 Max, Go 1.27.3. No local builds/tests/
profilers/analyzers overlap timing. External VM load stays active.

Unlike the earlier typo, peak selection is now verified: select
BenchmarkResourceProductionRefreshPeak/5000000 with -test.benchtime=1x and
assert all three leaves (patch1/16/256) occur in every process. These are
observed extra heap peaks with a sampler, not bounds or latency measurements.

Every populated raw benchmark sample, parsed row and median summary is archived.
Maxima are medians of process maxima. Analysis/open Search gates are in
../../../equality-class-reuse.md. Profiles in the preceding dirty-source
comparison exclude this class reuse candidate; they are not its regression profile.
