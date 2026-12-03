# In-place index synchronization

## Public contract

```go
func (b *Builder[C, ID]) Build() (*Index[C, ID], error)
func (ix *Index[C, ID]) Upsert(ids []ID, constraints [][]C) error
func (ix *Index[C, ID]) Sync() error
```

`Build()` creates an independent empty index and validates the rule schema,
Lossy policies, supported codecs, and inspector bindings. The former public
iterator Build and Zip APIs are removed. A schema builder has no mutable build
hints; independent Build calls may run concurrently. Getters and comparators
must themselves be safe for their documented concurrent use.

`Upsert` accepts a complete constraint set for each ID. Nonempty sets insert or
replace; empty and nil sets immediately delete. Deleting an absent ID is a
no-op. Duplicate IDs are processed in input order; the last operation wins.
Deleting and reinserting an ID assigns a new insertion position. Other
replacements retain the existing position. Search returns each matching ID
once, preserving insertion order. Removing the last concrete exclusion leaves
that operand neutral; it must not become an empty positive posting.

Parallel slices must have equal lengths. All supplied nonempty constraints are
validated before mutation, including entries overwritten later in the batch.
Validation and hard-memory-limit failures leave previous indexed contents,
ID mappings, generations, and published inspector snapshots unchanged.
Panics from user callbacks and process allocation failure are not recoverable
batch errors. Empty batches have no effect.

Input slices can be reused after Upsert returns. Ruleix retains extracted keys
and physical postings, not a second copy of the input constraints. Extracted
reference-valued keys must remain stable while indexed, as required by their
equality/comparator semantics. Input buffers must not change during Upsert.

## Generations

The index starts with synchronized generation zero. Every successful nonempty
Upsert entry receives `syncedGeneration + 1`; replacements refresh that marker
even when values do not change. Explicit deletion physically removes the ID
and needs no tombstone generation.

Sync deletes every older ID, commits the target generation, and opens the next
cycle implicitly. Empty cycles deliberately clear the index. The generation
counter is normalized under the writer lock before overflow. Since only the
current versus older distinction matters, a touched-ID bitmap stores marks
without retaining a uint64 generation per ID.

Example:

```go
index, err := builder.Build()
if err != nil { return err }

if err := index.Upsert(ids1, constraints1); err != nil { return err }
if err := index.Upsert(ids2, constraints2); err != nil { return err }
if err := source.Err(); err != nil { return err }
return index.Sync()
```

The first fill and later source refreshes use exactly this sequence. A source
failure skips Sync. Earlier successful upserts and explicit deletions remain
visible; old records not explicitly deleted remain until a successful Sync.
There is no transaction spanning the complete source traversal.

## Concurrent operations

Public Search captures one immutable version with an atomic load for its entire
batch. It does not acquire the writer's RWMutex or wait for Upsert/Sync. Writers
prepare native replacements, freeze changed pages and publish a complete search
graph with one atomic store. Active searches keep their old version; subsequent
searches see the new one. Scratch contexts and telemetry are shared by the owner
and reset before reuse. No full input/bitmap-data clone is retained. Changed
pages/payloads can overlap while readers are active; large maintenance peaks
still require measurement. See [atomic publication](atomic-search-publication.md)
for the candidate's functional checks and outstanding performance gates.

Getters and comparators must support concurrent calls. They must not recursively
invoke Upsert or Sync on the same writer from those writer operations.
Concurrent writers are allowed and serialized. Upsert chooses its generation
inside the writer lock. For overlapping IDs, the last applied writer wins.
Sync is not a worker barrier: applications must join source workers and check
all their errors before synchronization. A writer applied afterwards belongs
to the next cycle. Concurrent Sync calls commit successive cycles; a second
empty cycle clears the index.

## Physical ownership and mutation

The logical write tree preserves schema nodes even when their current data
could optimize to a match-all leaf. Search compilation builds small execution
wrappers over the same physical leaves, rather than a second complete index.
No previous published index is retained for readers: the writer waits for
current readers before changing data.

Equality and exclusion mutations scan physical keys, detach affected sets,
remove old ID memberships, install new memberships, and pack empty keys out of
the dictionary. Ordered mutations copy block-pointer metadata, detach affected
postings, remove empty values, and maintain aggregate membership correctly
when one ID occurs under multiple values. Search preparation refreshes routing,
prefix counts, and range aggregates before readers resume.

The mutation journal retains prior contents only for changed postings so a
hard-limit failure can be undone. It does not retain source constraints.
Logical policy wrappers are copied as schema metadata to isolate adaptive
controller changes until validation succeeds. Global bitmap interning and
execution compilation are refreshed over live postings; the current version
therefore still performs global metadata scans during updates. It does not
promise update time proportional only to batch size. A pass-local pointer cache
reuses checksums of canonical bitmaps with cardinality at least 256; it retains
no old payloads after preparation and is never reused across updates. See
[contention measurements](upsert-contention.md) for CPU profiles, reader waits,
temporary allocation cost and the remaining global preparation bottleneck.

Compiled aliases and data-dependent equality classes are regenerated. Shared
bitmap objects are never changed independently without detaching their logical
owner. Compact Between singleton postings remain packed during updates.
Whole-ID removal filters packed block IDs directly; insertion materializes only
the destination blocks. Adjacent small blocks coalesce without unpacking when
both are compact. Publication rebuilds tightly packed offsets and position
metadata. If packing loses its memory advantage, singleton bitmaps are restored
once per distinct ID through the shared interner, rather than once per bound.

Internal slots remain monotonically ordered between compactions. When slot
count exceeds both 64 and twice the live ID count, an order-preserving rename
packs live IDs. One replacement payload is built per old bitmap identity; aliases bind to that
same replacement. Active read versions keep their original payloads. The external
ID values and live/touched bitmaps are packed together. Per-ID constraint counts
are retained only for Inspect. External IDs are resolved through a persistent
`map[ID]uint32`. The batch
planner performs lookups only for supplied IDs; it does not scan live slots.
The map is updated after successful fitting, on deletion, and during slot
compaction. This deliberately spends retained memory to avoid the lookup scan.
See [ID-to-slot lookup](id-slot-lookup.md) for the tradeoff and validation. Empty
keys and historically oversized equality arrays are released independently.

## Lossy and diagnostics

Adaptive precision controllers remain available across Upsert calls. New values
use the current conservative representation; policy fitting may coarsen it
further, preserving the no-false-negative contract. Equivalent ordered updates
keep their existing quantization grid. Once a concrete domain becomes empty,
its next population starts with exact precision. The hard limit remains
Ruleix physical accounting, not total Go heap or RSS. Temporary batch maps, generation marks,
rollback journals, and transient optimization metadata are outside that
existing accounting definition and must be measured separately.

A successful operation republishes Inspect metadata. Approximate equality
cannot recover original distinct keys without retaining them; its exact
DistinctValueCount is unavailable after mutable fitting, while Granularity
reports physical key count. Search does not gain a precision-controller branch.
Deleted records must disappear even when they shared a lossy key with survivors.
Unselected adaptive-planning callbacks and ordered rebuild scratch are released
before publication, so speculative next generations cannot retain extra postings.

## Verification and measurements

The implementation is checked against an independent immutable test builder
for randomized exact update sequences across all public operators. Separate
Lossy cycle tests check exact-match inclusion and absence of deleted IDs.
Additional checks cover batch rollback, generations, insertion order, compact
Between, historical slot reclamation, source-buffer reuse, and public concurrent
Search/Upsert/Sync.

Validation commands, revisions, comparable measurements, profiles, and
corrections are recorded in [the evidence report](incremental-sync-evidence.md).
