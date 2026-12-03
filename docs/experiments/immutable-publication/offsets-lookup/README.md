# Initial immutable offset lookup controls

Parent 0997375 plus exact new source texts, all source hashes and normal binary
identity in metadata.json. The frozen benchmark precedes its explanatory lint
suppression comment; production collection bodies are unchanged. Three
interleaved pairs use 5M keys, uint64 and 16-byte UUID shapes, hot and randomized-
stride queries, GOMAXPROCS=4, -benchtime=1s. Each exact leaf runs in its own
process and is asserted to match once. Native Go-map and paged-map fixtures use
identical key generation and capacity hints. Seeds are randomized per process.

Darwin/arm64 Apple M1 Max, Go 1.27.3. No local builds/tests/profilers/analyzers
overlap timings; no host CPU sampling is attached to these short controls.
All samples, parsed metrics and median summaries are archived. These standalone
lookup measurements do not measure Search, writer interference, map retained
heap or snapshot publication. The remaining lookup costs need mitigation and
matched profiles; the architecture is not accepted or rejected from these rows.
