# Stable equality source identities

The mutable runtime compiler now reuses a writer-owned canonical bitmap registry
for exact publications. Unchanged equality bitmaps retain their physical source
IDs; equal new payloads bind to existing immutable canonicals with collision
verification. Search still uses dense All-local class ordinals and does not read
this registry. No per-value field changes or user-key reverse dictionary are
introduced. One registry pointer is appended to Index, preserving old hot offsets.

Only equality and exclusion source identities survive a publication. Ordered,
match-all and temporary derived sources may share payloads within a pass but are
reclaimed afterward unless an executed equality owner references the same source.
Observed runtime wrappers and exclusion wrappers participate in liveness. Hidden
operands are rebound in full before revival; fitting and ID slot renaming start a
fresh registry. Error paths before compilation leave the old registry intact.

Reclamation follows Search unlock under writer serialization. It releases retired
canonical pointers, promotes surviving collision entries without changing their
IDs, reuses freed numeric IDs, compresses free ranges, and shrinks excess maps and
collision slices. An empty registry resets entirely. The registry stores references, without cloning bitmap payloads or retaining
a previous Index. Actual native/runtime sharing and capacity still require the
retained/peak controls below. The registry does not retain the transient interner,
its fingerprint overlay, preparation maps or singleton work arrays.

This establishes stable identities needed by dirty equality compilation. Current
interning and class assignment still visit every reachable equality source;
reclamation also enumerates current equality sources outside the Search lock.
Those passes remain unfinished dependencies, not an accepted final dirty compiler.

Initial full tests pass (14.623s, root statement coverage 94.3%). Focused tests
cover stable aliases, collision promotion, freed-ID reuse, exhaustion, capacity
reclamation, 100-cycle churn, independent all-rule Search controls, hidden/empty
lifecycle and fitting exclusion. Final full tests pass (14.674s, root statement coverage 94.3%), full race
passes (161.090s), focused race passes (2.339s), lint is clean and added/modified
executable-line coverage is 107/107 (100%). Test-only census reporting was
added afterward and is being checked separately.
The frozen V1 comparison uses parent 74b7a0d and the exact source patch, source
hashes and binaries in `/tmp/ruleix-source-registry/metadata.json`. It excludes
the subsequent dirty-binding implementation. On Darwin/arm64 M1 Max, Go 1.27.3,
GOMAXPROCS=4, three interleaved pairs use 5M production-shaped constraints and
16 changed IDs. Commands and populated raw output are archived in
[the controls](experiments/resource-updates/bitmap-source-registry/README.md).

| Metric (median across processes) | Parent | Registry V1 |
| --- | ---: | ---: |
| Attached retained Index bytes | 307,104,608 | 307,181,616 |
| Writer hold p50, 100 updates at 100ms | 376.8 us | 344.1 us |
| Writer hold p99 | 524.3 us | 852.0 us |
| Public Search p99, 1,000 updates at 25ms | 16.253 ms | 22.020 ms |
| Public Search maximum | 53.598 ms | 35.558 ms |
| Isolated Upsert ns/op, 100 updates | 776,175 | 889,606 |
| Isolated Upsert B/op | 685,588 | 531,475 |
| Primed idle Search p99 | 10.486 ms | 8.651 ms |
| Primed idle Search maximum | 24.544 ms | 28.734 ms |

Retained growth is 77,008 bytes (0.0251%) on this fixture, not a worst-case
budget. The measured Index header is 400 bytes, registry header 40 bytes;
760 primary sources, no collisions, 377 free IDs (20 encoded bytes), next ID
1,138. Packed source records have a 24,320-byte lower bound excluding map bucket
capacity and allocator rounding; the whole-index retained sample includes these.
Postings (1,489), concrete memberships (40,152,508), and codec payload/capacity
(1,130,624 bytes) are unchanged. The peak command selected no benchmark (PASS only); it supplies no peak
evidence. Correctly selected peak runs remain required.

The adverse hold/public p99 and idle maximum signals remain under investigation;
these samples do not establish acceptance or their cause. Comparable reproduction
and profiles are required. The dirty-binding candidate removes known global work
but has no measured performance claim yet. Earlier fingerprint-overlay samples
exclude the registry.
