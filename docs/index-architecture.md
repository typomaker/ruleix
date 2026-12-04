# Ruleix index architecture

Ruleix is a typed inverse index: a concrete query finds the unique external IDs
whose stored constraints match it. The public lifecycle is now empty Build,
mutable Upsert, and generation cleanup through Sync. The full contract is in
[incremental synchronization](incremental-sync.md).

## Logical model

`Rule[C]` is the sealed schema interface for Include, Exclude, ordered filters,
Between, CompareBy, and All. Getters return `(value, present)`; missing stored
values are wildcards except for Exclude. Missing query values match only
wildcards. Zero values remain concrete when present is true.

Each external ID owns a complete set of constraints. Posting memberships
combine those constraints under the same internal uint32 ID, as in the former
iterator builder. All intersects child memberships; Exclude removes forbidden
IDs independently. Search deduplicates results and preserves insertion order.

`Builder[C, ID]` stores the schema and creates independent empty indexes.
`Index[C, ID]` owns the logical write tree, compiled search wrappers, external
ordered ID values, an ID-to-slot map, live/touched bitmaps, optional inspector constraint
counts, and scratch pools.
The write tree and search wrappers share physical leaves. They are not two
complete indexes, and previous index versions are not retained for readers.

## Lifecycle

1. Build creates schema state, validates policies/codecs/inspectors, and prepares
   an empty searchable index without discarding nodes needed by future inserts.
2. Upsert validates the complete batch, plans replacements/deletions and ID
   slots, and applies changes with an undo journal for affected postings.
3. Lossy policies fit the updated state. Failure restores prior contents before
   any ID table or inspector snapshot is committed.
4. Successful nonempty entries receive the next synchronization generation;
   empty constraint lists physically delete their ID immediately.
5. Search compilation refreshes optimized wrappers, exclusions, aliases,
   equality classes, interning, compact bounds, and execution descriptors over
   live postings. Large canonical bitmap aliases reuse fingerprints within this
   preparation pass; the temporary cache is discarded before publication.
   Reader access resumes only after these invariants hold.
6. Sync removes IDs not touched in the current cycle and advances the generation.
   Repeated empty cycles clear the index. Sparse historical ID tables are
   compacted by an order-preserving internal-ID rename.

The internal immutable iterator builder remains solely as an independent test
and benchmark control. There is no public iterator Build or Zip API.

## Physical representations

All postings refer to internal uint32 IDs. Equality uses singleton IDs, sorted
small arrays, and Roaring bitmaps. Concrete keys have dictionary entries, with
inline keys for very small dictionaries. Wildcards are stored independently.
Exclude uses equality postings for forbidden values and has no wildcard ban.

Ordered indexes group sorted values into blocks of 64, splitting oversized
blocks. Each value and block has a posting. Routing tables and cardinality
prefixes accelerate range lookup; selected CompareBy indexes also maintain
range-block aggregates. Removing an ID from one value cannot remove it from an
aggregate while another value still contains it.

Between owns two ordered sides: `stored.from <= query.from` and
`query.until <= stored.until`. Each side has its own wildcard. Optional
[compact bounds](between-compact-bounds.md) and
[small bounds](between-small-bounds.md) accelerate direct candidate checks.
Mutable compact blocks keep singleton IDs packed. Deletions filter those IDs;
insertions materialize only destination blocks. Publication regenerates compact
position metadata, with a shared-singleton fallback when packing costs more.

CompareBy owns wildcard postings and up to five ordered indexes for EQ, LT,
LTE, GT, and GTE. Its operator comes from the stored constraint; the query's
operator is ignored. Invalid stored operators fail Upsert validation.

All chooses among bitmap intersection, candidate scanning, and compiled batch
operations. Canonical schema aliases avoid duplicate work. Equal immutable
postings may be interned; data-dependent classes are regenerated when data
changes. See [query execution](query-execution.md) and
[strict equality antonyms](strict-equality-antonyms.md).

## Search and concurrency

Search accepts parallel condition and destination slices. It appends results,
preserves existing destination elements, and returns whether this call added
any matches. Different lengths panic before changing results. Empty batches
return false. Caller destination arrays must not overlap.

Search captures one atomically published immutable read view for the complete
batch. Its execution/capability/exclusion edges point only to captured leaves,
frozen ID/equality pages and immutable posting payloads. It does not acquire
the native writer's RWMutex. Writers remain serialized; applications join loading
workers before Sync to define a complete source generation. See
[atomic Search publication](atomic-search-publication.md) for the candidate and
its still-open performance/retained-memory gates.

Every Search owns a private cache context recycled through sync.Pool. Cached
query/results are reset before reuse. No public Local lifetime spans updates.
Search chooses candidates, intersects/validates them, applies extracted
exclusions, and materializes external IDs through the ordered value table.
A single unobserved equality query with no stored wildcard reads its complete
posting directly from that captured version. Its request starts cold, so this
avoids copying through scratch and a query cache that cannot be reused.
See [batch search](search-batch.md).

## Memory and precision

Mutation retains projected keys and postings, not complete source constraints.
Only affected posting contents are detached for rollback; ordered pointer
metadata and global compilation metadata may still be scanned or allocated.
Deletion releases empty keys. Sparse ID tables are packed without changing
result order. Global ID renaming modifies shared bitmap objects consistently,
rebuilding only one bitmap payload at a time.

Lossy preserves conservative matching under its deterministic accounting limit.
Controllers persist across updates; search uses the selected physical leaves.
Exact distinct-key counts are unavailable once original equality keys have
been discarded. Physical granularity and memory usage remain inspectable.
See [Lossy policies](lossy-index.md) and [inspection](inspect-api.md).

## Source map

| Files | Responsibility |
| --- | --- |
| builder.go, index_prepare.go | Empty construction and search compilation |
| index_mutation.go | Batch planning, generations, Upsert, Sync |
| mutable_equality.go, mutable_ordered.go | Posting mutation and rollback |
| mutable_compaction.go, mutable_universe.go | Live ID universe and slot reclamation |
| search_batch.go, index_search.go, single_search.go | Public search and private execution |
| eq.go, not.go, ordered_index.go | Core physical dictionaries and postings |
| between*.go, compare_by*.go | Composite and compact representations |
| bitmap_intern.go, equality_antonym.go | Shared postings and compiled equality |
| lossy*.go, *_streaming.go | Adaptive precision and memory accounting |
| inspect*.go, bitmap_pool.go | Diagnostics and request scratch lifecycle |

## Required invariants

- Exact matching adds no false positives or false negatives.
- Lossy matching never omits an exact match; deleted IDs never reappear.
- An ID is emitted once, in insertion order, across every search path.
- A Search batch observes one consistent state.
- Failed batches preserve previous contents, generations, and snapshots.
- No complete previous index is retained to support readers.
- Repeated replacement/deletion cycles do not retain all historical IDs or keys.

[Update contention evidence](upsert-contention.md) distinguishes Upsert call
latency from actual reader mutex wait. Resource masks and separate wildcard/
posting locks are a [proposed follow-up](incremental-locking-plan.md), not current
synchronization behavior.

The following checkpoints record the earlier RWMutex implementation; the
owner-approved immutable amendment and current candidate supersede that lock
target. [Resource update implementation](resource-update-implementation.md) tracks
the original seven-stage redesign. Stable handle directories now track mutable
postings; ordered keys are not duplicated and 64-bit equality tags use existing
padding. See [identity integration](posting-identity-integration.md) for rollback
and ownership. A writer mutex allows source validation before the Search lock;
[posting payload preparation](prepared-payload-updates.md) now runs before the
Search write lock. Dictionary publication, fitting and global preparation still
hold it. Packed reverse columns
now have a native-posting producer, but remain unconnected to Index. Their
standalone retained cost on 5M constraints is 2.54MB for regular slots and
39.88MB after a paired row/ID shuffle. Measured short publication is still pending.
Initial production-shaped controls do not establish an implemented pause reduction.

Incoming reverse memberships can now be projected with dictionary lookups for
only the batch's values; the native streaming producer remains the independent
initial/maintenance reference. Both helpers are outside the active update path
until handle/page/search preparation can finish before publication. No public
Search behavior or new retained per-ID data is introduced by this primitive.

[Prepared payload measurements](prepared-payload-evidence.md) record the current
partial lock-hold reduction, private COW normalization and the still-open final
Search/dirty-metadata/inverse-column gates. Snapshot normalization clones only a
private destination header; it never marks a published source while readers run.

[Transaction-local fingerprint preparation](fingerprint-preparation.md) now
computes large native checksums before the Search write lock and supplies the
existing interner without retaining an Index cache. Slot compaction invalidates
it; MemoryLimit roots and Sync stay explicitly coarse pending revision/dirty
integration. Global compilation remains locked and final acceptance stays open.

[Fingerprint measurements](fingerprint-preparation-evidence.md) isolate write
hold, public latency, input retention and collection pressure on 5M constraints.
The full redesign and its final acceptance gates remain active.

[Incremental entry accounting](incremental-entry-accounting.md) updates Inspect
totals only for changed IDs and Sync removals, avoiding a complete counts scan
under the Search write lock. Slot compaction preserves the aggregate.

[Unchanged Upsert](unchanged-upsert.md) marks generations without a Search
write lock when physical memberships, live IDs and slots are identical. Inspect
and MemoryLimit roots retain their existing publication behavior.

[Unchanged-batch evidence](unchanged-upsert-evidence.md) records 5M controls
for patches 1/16/256, longer real-change rechecks and paired CPU/alloc profiles.
The complete inverse/dirty-metadata and final Search gates remain open.

[Equality publication plans](equality-publication-plan.md) carry physical set
offsets from preparation to publication. Existing replacements are written
before key packing, so tail moves preserve their prepared after-images.

[Attached inverse columns](inverse-column-integration.md) now select old
equality postings by numeric membership. All native columns are maintained
under writer serialization after Search publication; their integration and
remaining dirty/ordered/keyless work are described separately.

[Integrated inverse measurements](inverse-column-evidence.md) report actual
whole-Index footprint and open Search/initial-fill investigations. Numeric
[equality preparation](equality-numeric-preparation.md) avoids old-key map
scans when all selected postings survive; erasure retains native packing.

The writer [live fingerprint cache](live-fingerprint-cache.md) reuses hashes
for current immutable native sources. Canonical mutation detaches the cache;
post-publication filtering releases retired pointers and excess map capacity.
Fitting and slot-renaming paths never consume stale source hashes.

[Bitmap preparation reuse](bitmap-preparation-reuse.md) separates content hashes
from COW readiness, skips certified sources and records actual preparation in a
publication-local context. Runtime rules never retain the context. Source cache
records preserve the previous 16-byte value size; pruned native postings may
retain a hash while their readiness flag stays false until preparation.

[Ordered aggregate deltas](ordered-aggregate-deltas.md) derive a pruned block's
aggregate by subtracting removed IDs from a detached copy of its previous
aggregate. This is exact even when an ID occupies multiple values in the block.
Single-value blocks retain posting sharing; additions and block layout keep the
existing paths. This reduces preparation outside the common Search lock while
leaving global runtime metadata compilation as unfinished redesign work.

[Ordered inverse selection](ordered-inverse-selection.md) resolves old memberships
by numeric handle and block masks during detached preparation. Exact publication
reuses its successful handle preflight; fitting/slot renaming rebind coarsely.
After write unlock the serialized writer offers awakened readers a scheduling
turn before writer-only cache maintenance. Search acquires its original RLock;
no extra reader lock, old Index version or raw constraint store is introduced.
[Trace evidence](search-writer-delay-trace.md) distinguishes lock acquisition,
runnable delay and execution. Global dirty runtime compilation remains pending.

[Ordered derived metadata](ordered-derived-metadata.md) is prepared alongside
detached exact posting changes. Aggregate identity, prefix counts, routing
boundaries and CompareBy range groups have separate reuse dependencies. Hidden
match-all leaves skip unused derived preparation; slot compaction invalidates
certificates before later revival. Bitmap COW readiness remains independent.
Equality-universe membership counts are prepared from touched-set/wildcard
deltas and published with each leaf, with rollback and precision invalidation.
No raw constraints or duplicate user-key directory are retained. The complete
dirty runtime compiler and broad Search/performance gates remain open.

[Interner identity reuse](interner-source-identity.md) treats a cached immutable
fingerprint as the cardinality certificate it already contains, without rescanning
containers first. Canonical pointer identity avoids a deep self-comparison;
different objects still undergo collision-checked content equality. Bitmap COW
readiness remains independent. No retained structure or Search instruction is
added; complete dirty class/alias/execution updates remain pending.

[Equality bitmap directories](equality-bitmap-directory.md) retain only numeric
set offsets for actual bitmap-backed equality values. Publication, packing and
rollback maintain this directory; detached preparation only reads it. Inline
values require no bitmap interning, COW preparation or bitmap class allocation.
Search dictionary lookup is unchanged. Global handle and runtime dependencies
remain pending, and Search tail regressions remain under investigation.

[Stable equality layouts](equality-layout-certificates.md) let exact prepared
updates skip global handle preflight/application when all touched keys survive
at their checked positions. A matching owner and valid inverse cache are
required; any cache invalidation discards every temporary certificate. Precision
fitting retains full preflight. The certificate checkpoint passed functional,
race and lint checks; paired evidence is linked above.

[Equality handle deltas](equality-handle-deltas.md) extend prepared layouts to
key insertion, erasure and packing. Native erasure reports numeric relocations
before publication; directory edits touch only retiring, moved and newly
reserved handles. Free-directory compaction follows Search unlock. Cache or
precision invalidation and slot compaction retain coarse rebinding. Functional,
race and lint checks pass with 99% changed-line coverage. Three paired unique-key
controls at 5M reduce mean publication hold from 245.080ms to 39.585us;
concurrent Search and full dirty compiler gates remain open.

[Fingerprint overlays](fingerprint-delta-overlay.md) keep only newly computed
content hashes per exact transaction, with direct immutable published-source
lookup during interning. Live cache filtering resolves current native pointers
from either map after Search unlocks. Fitting/slot renaming disable source reuse;
COW readiness is independent. Global interning/class compilation and live cache
filtering still require dirty dependency work.

[Stable bitmap source identities](bitmap-source-registry.md) retain a writer-only
canonical registry for executed equality/exclusion sources. Exact publications
preserve IDs; coarse fitting/slot rebinding starts fresh. Retired IDs and pointer
entries are reclaimed after Search unlocks. This foundation still performs full
source/class visitation. Measured retained growth is 77,008 bytes on the 5M
fixture; peak summary and adverse Search/hold p99 investigations remain open.

[Dirty equality binding](dirty-equality-binding.md) uses native-owner certificates
and numeric changed/singleton directories to bind and prepare only changed
sources on exact publications. Ordered/derived sources use pass-local tables;
current class compilation and live cache filtering remain global dependencies.

[Equality class certificates](equality-class-reuse.md) skip global class binding
for unchanged native owners and assignment tokens. Changed scopes still compile
in full. [Matched traces](dirty-source-search-profiles.md) distinguish publication,
parked readers and runnable scheduling; the broad Search pause gate remains open.

The owner-approved [immutable publication amendment](immutable-publication-plan.md)
replaces the common Search-lock target with atomically published shared versions.
Standalone [paged vectors](immutable-vector.md) and [key dictionaries](immutable-offsets.md)
provide tested batch editing and pinned-version contracts.
[Native paged storage](paged-native-integration.md) now holds external IDs and equality
keys/postings; compaction rebinds private payloads.
[Atomic Search views](atomic-search-publication.md) now capture compiled graphs
and freeze one version per public batch without the writer RWMutex.
Ordered [alias binding](ordered-header-publication.md) detaches changed block/item
headers and skips identical shared writes. Remaining maintenance copies use
[source-only snapshots](source-only-maintenance.md) to avoid Roaring source-flag writes.
New private afterimages seal ownership before installation; publication still
uses [native/canonical readiness certificates](native-bitmap-readiness.md) to skip
old ownership marking. Between packing/restoration preserves old headers, and
ordered read views protect shared header arrays from fitting buffer recycling.
Compiled read-graph capture and atomic Search publication are integrated as a
candidate. Publication freezes after handle installation; unchanged canonical
bindings and classes retain their record pages. Production-shaped Search,
allocation, memory and reclamation gates remain open.
The independent [single-wide cache experiment](single-wide-search.md) is parked.

The immutable ID view can attach a compact directory of pointers to frozen
256-value pages at publication. Materialization validates the bitmap maximum
once before indexing fixed arrays; writer edits invalidate only its own directory.
Full pages share data; a short final page may copy at most 255 values. Sparse
vectors retain checked zero-default lookup. See the [pilot](atomic-publication-pilot.md)
for the earlier cost that motivated this mitigation; [final validation](atomic-publication-validation.md) records its corrected performance.

The [dictionary/Search investigation](atomic-dictionary-search.md) records
component and public unique-key regressions and their ongoing correction.
The [paged storage census](paged-storage-census.md) distinguishes shared data,
allocated capacities, read directories and bounded tail metadata from heap totals.

The [retained-page census](paged-storage-census.md) measures actual capacities
and shared native/published storage. A 5M-ID retained control increases complete
Index heap by 0.2846% in the latest adaptive-offset control. [Released-input controls](atomic-released-input-controls.md)
initially reproduced an adverse unchanged-update Search p99. The later
[final validation](atomic-publication-validation.md) corrects that signal across
the complete released-input matrix and records the maintenance heap trade-off.

An unobserved one-condition public request can use the existing complete-plan
cost model and candidate filters despite owning a Local context. The request
flag is cleared before pooling. Batch requests and observed contexts keep their
prior cache policy. The focused result and remaining gates are recorded in
[released-input controls](atomic-released-input-controls.md).


For bounded Between sources, a temporary2KiB dense membership accumulator
avoids repeatedly merging growing array containers. It is enabled only with
at most16 blocks, at least2,048 indexed memberships, at least8 selected postings
and IDs below16,384. The result owns ordinary Roaring data; temporary memory
is not retained by contexts or published views. Larger/sparse sources keep their
prepared block walk. [Measured public controls](atomic-dictionary-search.md)
cover the correction; the accumulator currently escapes during FromDense.


Final publication checks pass functional/race/lint, cumulative changed-line
coverage97.31%, pinned-view consistency and historical-root reclamation.
The [validation report](atomic-publication-validation.md) separates ordinary
updates, reader-only work, global maintenance and sampled peak heap. Atomic
publication eliminates Search's writer-mutex dependency; it does not eliminate
GC pauses, allocation or the overlap of old/new data during large maintenance.


The [v0.10.1 full-rebuild comparison](release-sync-comparison.md) establishes a
different memory baseline from mutable0997375. Current5M collected state is
about308MB above the shared fixture versus130MB for the released immutable
Index; after60% retirement,230MB versus100MB. The native slots map and reverse
bookkeeping are persistent update support absent from the released Index.
Compaction clears/reuses the slots table rather than allocating a smaller map.
Avoiding a complete published-data clone does not imply lower total retained
RAM than a released immutable Index, or a cheaper full refresh. Public feeding
must be included when comparing a complete Upsert+Sync cycle with iterator Build.
