# Live writer fingerprint cache

Each exact mutable Index retains fingerprints only for its current large native
bitmap sources. The serialized writer uses this cache during read-only Upsert
preparation. Search never reads it. Private after-images have different bitmap
identities and receive fresh checksums; unchanged old sources reuse their last
published checksums. Small sources below 256 members are hashed directly.

The interner's transaction map contains source and prepared after-image hashes.
After successful Search compilation it seeds the next cache. Once the common
Search write lock is released, native source traversal filters that map into a
fresh map containing only still-live sources with known fingerprints. This
releases retired bitmap pointers and excess hash-table capacity. Missing source
hashes remain safe: the next preparation computes them outside publication.
It does not retain historical versions or duplicate user keys/constraints.

Before canonical mutation the previous cache is detached from Index. A failed
publication leaves it unavailable, with the original canonical contents restored
by the existing journal. Subsequent preparation recomputes missing hashes. This
also prevents stale reuse after a publication panic. Validation errors before
publication preserve the old cache. Writer serialization protects all cache
reads, reclamation and replacement; no additional Search synchronization exists.

Slot compaction changes bitmap identities or payload representations. Its Search
compilation receives no prepared fingerprints, recomputes current hashes and
seeds a new cache. Sync similarly recomputes under its explicit coarse path.
MemoryLimit/fitting roots do not retain the cache and keep transaction hashing
disabled, because their in-place precision changes are not versioned here.
The bitmap checksum depends on physical representation, so tests compare every
retained hash with a fresh checksum after real publication, not just cardinality.

The cache is an optimization of unchanged-source checksums, not dirty Search
compilation. All component traversals and native compilation still occur. Full
ordered inverse selection, incremental classes/aliases/execution metadata and
remaining integrated Search/memory/maintenance gates stay required by the goal.

Tests exercise all native rule families and interned aliases through repeated
small changes, validate each cached key against the current native pointer set,
check fresh checksums after large slot renaming and Sync, drain all retained
sources, preserve cache on validation error, skip fitting roots, and prove source
reuse without a timing assertion. Independent Search differential, rollback and
concurrency controls remain part of the full suite. Full coverage tests pass (root 14.508s), with 27/27 changed executable lines
covered. Full race passes (root 166.052s) and lint reports zero issues. Paired
performance evidence is still under investigation before acceptance.

## Initial production comparison

Before is aef77a393b6828fa85338bbd7574bdce67583a0e; the candidate is that
revision plus this live cache. Three interleaved pairs use 5M constraints,
patch16, 100 real changes, GOMAXPROCS=4, M1 Max, Go1.27.3. No concurrent
heavy jobs run during timings. Source and binary hashes are retained with the
local evidence pending its archive.

| Metric | Before | Candidate |
| --- | ---: | ---: |
| Isolated Upsert p50, ms | 61.866 | 13.369 |
| Isolated B/op | 10,344,766 | 10,455,762 |
| Isolated allocs/op | 15,662 | 15,707 |
| Contended Upsert p50, ms | 66.060 | 18.350 |
| Actual updates/s | 14.35 | 40.10 |
| Busy Search p99, ms | 30.409 | 30.933 |
| Observed busy Search max, ms | 61.706 | 75.832 |
| Busy Search calls/s | 450.4 | 417.3 |

The requested arrival spacing is 25ms. The baseline is overloaded, while the
candidate reaches the requested cadence. They therefore have different update
rates, writer-publication counts per second and observation windows. These
figures do not isolate intrinsic Search regression or prove an improvement.
The increased observed tail and reduced Search throughput must not be hidden
or accepted: obtain attribution profiles and equal-cadence comparisons, then
continue reducing publication work. Reusing checksums alone does not complete
the requested short-publication design. Separate whole-Index and writer profiles now quantify those costs.

## Memory and attribution profiles

Three interleaved pairs measure the complete retained Index after two GCs,
with input alive throughout, 5M constraints, 1,489 logical postings and
40,152,508 concrete memberships. Regular data is 307,041,024 / 307,095,680 B
before/after; paired PCG(17,29) shuffle is 354,230,664 / 354,285,288 B.
The observed cache overhead is about 54.6KB in either layout. Native numeric
column counts and payload/capacity are unchanged. No bitmap payload or user
constraint copy is retained by the cache.

Initial fill is 9.898 / 9.972 seconds regular and 13.137 / 13.899 seconds
shuffled. The cache's initial-fill allocation adds about 222KB and 90/89
allocations respectively. The shuffled wall-time difference is not explained
by those small allocations alone; construction and runtime variability remain
under investigation rather than an accepted initial-fill regression.

Separate whole-process CPU/heap profiles use 100 isolated updates, the same
fixture, GOMAXPROCS=4 and memprofilerate16384. Focusing on
runResourceProductionUpdates excludes construction. Checksum sampled CPU
falls from 4.06 seconds to 0.09 seconds. Other work remains dominated by
private Roaring directory/container clones and unions. The new post-publication
cache filtering accounts for about 10.87MB over 100 updates in the sampled
allocation profile, consistent with the isolated +111KB/op allocation change.
This cache map cost is bounded and reclaimed; no whole-index snapshot exists.

Raw metrics and source/binary hashes are in
[the archive](experiments/resource-updates/live-fingerprint.jsonl) and
[metadata](experiments/resource-updates/live-fingerprint-metadata.json).
Paired profile summaries are in `experiments/resource-updates/live-fingerprint-profiles`.
The comparison uses compare-prepared.py with --size 5000000 --batch 16
--iterations 100 --samples 3, changed input, isolated/readers load. Exact
memory leaves are BenchmarkResourceAttachedIndex/5000000/{regular,shuffled},
-benchtime=1x. Writer profiles use -cpuprofile/-memprofile and the update
function filter, not an optional environment hook absent from that benchmark.
Equal-cadence runs use the identical benchmark overlay on both revisions,
RULEIX_RESOURCE_INTERVAL=100ms, with all other update parameters unchanged.


## Equal-cadence control and next publication work

Three new interleaved pairs request one update every 100ms, 100 changed
patch16 writes. Both revisions sustain about 10 updates/s. Search p99 changes
from 20.972 to 18.350ms, observed maximum from 55.418 to 41.430ms, and Upsert
p50 from 69.206 to 20.447ms. Raw Search throughput is 464.6 / 455.8 calls/s;
the preceding short idle controls are 524.8 / 514.5 calls/s. Both throughput
pairs differ by about 2%, and the busy/idle ratio is about 0.885 on both.
This control removes the large update-rate difference but does not prove
Search equivalence or final acceptance. All process metrics remain archived.

The allocation profile identifies repeated prepareBitmapForSearch calls in
locked Search compilation as a concrete remaining target. Across the complete
profile, this path allocates 410.75MB through Roaring container-directory Clone;
406.96MB is under Upsert, including initial population/reset as well as the
100 measured updates. CPU samples on the path total 0.15 seconds. The profile
supports roughly 4MB of repeated directory preparation per ordinary update,
not a claim that whole bitmap payloads are duplicated there. Previously
published immutable sources are already prepared. A publication-local context
can skip those sources and avoid repeated preparation within one compilation,
while fresh private payloads, Sync, slot renaming and fitting keep correct
copy-on-write preparation. This is the next in-scope change, followed by the
remaining dirty metadata and ordered inverse-selection work. No global compile
or final Search gate is declared complete by the checksum-cache checkpoint.
