# Dirty equality binding and preparation

The next implementation uses the stable source registry to avoid rebinding and
COW-preparing unchanged equality/exclusion bitmaps. It is separate from the
frozen registry controls in bitmap-source-registry.md and has no performance
acceptance claim yet.

The registry records the unique native equality/exclusion owners reached by the
last published runtime. An exact publication can reuse a leaf's bindings only
when that same owner was active previously. Hidden/revived operands and fresh
coarse registries use full binding and COW preparation. Current runtime aliases
are deduplicated when recording owners; obsolete owners leave with the previous
owner map. No per-ID input list or publication epoch is retained.

Equality dictionaries keep lazy numeric directories for changed bitmap offsets
and forced singleton bitmap offsets. Assignment, promotion, erasure, packing and
rollback maintain them. Changed sets carry source ID zero until binding; dirty
offsets remain available until COW preparation finishes, then are released.
Singleton offsets preserve Between compaction's ownership census without
visiting every unchanged bitmap. Inline values need neither directory entry.

A changed wildcard invalidates its source ID under the Search write lock;
rollback restores the old ID. The preparation context separately records changed
wildcards, so binding a source does not incorrectly certify COW readiness. A
previously active unchanged source was prepared by the preceding publication;
new payloads still execute the actual bitmap preparation protocol. Read-only
mutation planning does not alter these published directories or owner maps.

Persistent canonical records now belong only to equality/exclusion sources.
Ordered and derived sources use a separate pass table and consume no persistent
IDs. A later equality binding can promote an equal pass canonical without
copying its payload. Static preparation retains its existing pass-local source
ID behavior. Both tables verify collisions by content equality.

Registry reclamation also avoids writing unchanged collision-free records.
This removes unnecessary persistent-map mutation; it does not establish a causal
explanation for the earlier p99 signal without matched profiles and controls.

Full tests pass after the final registry compaction extraction (13.840s, root
statement coverage 94.3%). The complete race suite passed before that mechanical
extraction (174.430s). Final lint reports zero issues; changed executable-line
coverage against 74b7a0d is 277/283 (97.88%), including the registry layer.
`git diff --check` passes. After the frozen V1 checkpoint 08c5e80, changed-line
coverage for this layer alone is 179/184 (97.28%). Paired measurements below
remain open performance investigations, rather than acceptance evidence.
Tests exercise zero-work unchanged binding, dirty packing/rollback, wildcard
invalidation rollback, singleton ownership and temporary-to-persistent promotion.

Equality classes, execution descriptors, exclusions, Inspector and live registry/
fingerprint filtering still require dependency updates. This is not completion
of the approved mutable-index redesign or permission to accept a Search regression.

The first three interleaved probe pairs compare the frozen V1 source now
committed as 08c5e80 against the exact V2 patch/source hashes in
`/tmp/ruleix-dirty-equality/metadata.json`. Darwin/arm64 M1 Max, Go 1.27.3,
GOMAXPROCS=4; 5M production-shaped constraints, patch16 changed, three readers,
100 updates at 100ms. The commands use `compare-prepared.py --probe --load
readers --iterations 100 --samples 3 --size 5000000 --batch 16 --operation
changed`. Raw samples and medians are in that directory's `results/hold/`.
Median hold p50 is 344.1/335.9 us, p99 434.2/442.4 us and maximum
1,051/444.6 us. This does not establish a material p99 hold reduction. Probe
Search metrics are not a substitute for pending public-binary comparisons.

The subsequent public-binary comparison uses 1,000 writes at 25ms with the same
fixture/readers and three interleaved pairs. Search p50 is 5.767/5.767 ms,
p99 18.350/24.117 ms, p999 31.982/31.982 ms, median maximum 57.102/40.463 ms;
throughput 494.0/482.7 calls/s. These adverse p99/throughput signals require
comparable reproduction and profiles before acceptance/rejection. Isolated
Upsert is 929,770/822,441 ns/op, 531,472/567,095 B/op, 1,950/1,960 allocs/op.
Primed idle Search p99 is 12.321/14.418 ms, maximum 20.687/23.929 ms,
throughput 498.8/495.4 calls/s; allocation 4,022,631/4,022,634 B/call.

Attached retained Index medians are 307,181,520/307,146,216 bytes, a decrease
of 35,304 bytes on this fixture, not a universal bound. The registry header grows
40/48 bytes, while next source ID falls 1,138/761 and temporary free-ID ranges
vanish. There are still 760 canonicals, 1,489 postings and 40,152,508 concrete
memberships. Index header remains 400 bytes. Codec payload/capacity is unchanged
at 1,130,624 bytes. The original peak command matched no benchmark (PASS only),
so it supplies no peak evidence and corrected runs remain required.

Exact sources, environment/commands and populated raw controls are
[archived here](experiments/resource-updates/dirty-equality-binding/README.md).
These results exclude the subsequent class dependency certificate prototype.

[Matched CPU/allocation/trace diagnostics](dirty-source-search-profiles.md)
localize most slow-tail wall time to the RLock interval, especially runnable
scheduling after wake-up; publication itself remains about 0.35 ms. They also
identify Search bitmap unions/clones as the dominant transient allocations.
These observations do not establish conclusive attribution of the p99 difference.
