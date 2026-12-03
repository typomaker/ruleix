# Immutable vector component controls

Parent 0997375 plus exact vector source texts and normal binary identity in
metadata.json. The later pointer helper and persistent-offset map are excluded
from that frozen binary. Three interleaved pairs use 5M 16-byte IDs per leaf,
GOMAXPROCS=4, Darwin/arm64 Apple M1 Max, Go 1.27.3. Storage uses 1x, Patch16 uses
100x, Lookup uses 1s. Each leaf runs in a separate process. No local tests, builds,
profilers or analyzers overlap timings. No host CPU sampling was added to these
short component controls; this is not an end-to-end Search comparison.

Every raw sample, parsed row and median summary is retained in results/; run.py
records exact benchmark selectors and asserts exactly one matching leaf. Full
immutable flat-array cloning is a storage comparator, not the existing in-place
RWMutex implementation. Analysis and open build/lookup costs are in
../../../immutable-vector.md. No integrated Search speedup is established.
