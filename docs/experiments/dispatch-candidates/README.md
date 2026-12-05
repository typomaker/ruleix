# Dispatch follow-up measurements

`run.py` extends the strict public production runner with an immutable
pre-commit production snapshot and a diagnostic-free common synthetic fixture.
It records original/projected fixture hashes, compiled production hashes,
binary hashes, parent revision and losslessly encoded source patch. It neither
modifies checked-out production nor compiles experimental strategy bridges into
the timed binaries. Both synthetic and production scalar checks precede timing.

Each completed candidate is compared with its immediate parent, then committed
separately. The maintained [candidate report](../../dispatch-candidates.md)
records exact revisions, scope, commands and results. Six interleaved acceptance
samples use small calibrated counts, capped at 20,000 calls by default. Larger
counts are permitted only for separate sampled profiles, not hidden latency runs.
