# Fingerprint delta overlay

Exact Upsert preparation now keeps only newly computed fingerprints in its
transaction map. It no longer traverses the complete native tree to copy
unchanged fingerprint records into that map. The immutable previous live-source
cache is passed by reference to the publication interner. Known source pointers
resolve there first; newly detached payloads resolve in the transaction overlay.
Distinct pointers still undergo checksum collision verification and content
equality before canonicalization.

This cache proves content identity, not Roaring COW readiness. Preparation still
uses the separate published readiness flag and per-publication done set. Source
fallback is enabled only for exact reusable preparation. Fitting or slot
renaming disables it and recomputes fingerprints in the coarse path.

After Search unlocks, writer-owned cache reclamation visits current native
sources and resolves their fingerprints from the delta map or immutable previous
cache. It drops retired pointers and excess map capacity. No second index or
user-key dictionary is created. The extra interner field is transient writer
metadata; Search and the retained Index layout are unchanged.

This removes a global fingerprint-copy preparation pass, but interning, class
compilation and current-live cache filtering still enumerate sources. Ordered
changed-rule fingerprint collection also remains broader than a complete dirty
event stream. These unfinished dependencies remain in the full redesign scope.

Complete functional tests pass (13.397s, root statement coverage 94.2%);
changed executable-line coverage is 15/15 (100%). Full race passes (175.960s),
lint reports zero issues, and the sparse-delta focused test passes. Matched timings are recorded below. Existing all-family replacement/rollback/rename/Sync
controls are retained. New focused tests cover old/fresh canonical aliases,
source-cache-only retention, retirement and independent COW readiness. The
preceding Search measurements use commit 3ce0ad1 and exclude this implementation.

## Matched controls

Parent 3ce0ad1ff67b2b7658e707e584153fa516967aea versus the exact candidate
[recorded here](experiments/resource-updates/fingerprint-delta-overlay/metadata.json).
Apple M1 Max/64GB, macOS arm64, Go 1.27.3, GOMAXPROCS=4. Three interleaved
process pairs use the production-shaped 5M fixture and patch16 changed data.
The later stable source registry is excluded from all these frozen binaries.

Cumulative probes (100 writes/100ms, three readers) report hold p50
0.3768/0.3686ms and p99 0.4997ms on both sides. Isolated Upsert is
0.8894/0.8002ms, 796,323/685,589 B/op and 1,984/1,940 allocations.

Ordinary public controls (1,000 writes/25ms) report Search p50 5.767ms equal,
p99 22.020/23.069ms, p999 32.506ms equal, median run maximum
48.421/48.477ms and throughput 492.3/486.4 calls/s, at 40.02/40.03Hz.
Primed idle p50 is 5.505/5.636ms, p99 9.437ms equal, p999 10.224ms equal,
median run maximum 21.981/27.231ms and throughput 516.8/517.9 calls/s.
Reader allocation is 4,022,620 B/call equal. Adverse public p99/throughput and
idle p50/extreme signals require reproduction/profiling before acceptance.
The allocation reduction is established; broad Search acceptance is not.
No rejected experiment or complete dirty compiler is claimed.
