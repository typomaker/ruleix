# Resource-aware update planning

This is a proposed follow-up design, not the current locking implementation.
The [contention measurements](upsert-contention.md) show why moving today's
ID-only plan before the search mutex is insufficient. Search still uses one
RWMutex; masks and resource locks described here are not implemented yet.

## Target and invariants

Serialize Upsert and Sync with a writer mutex. Build the complete update delta
while Search reads the existing state. Hold search-conflicting locks only while
publishing prepared replacements and dependent metadata. Keep the existing
contract: successful batches are atomic, failed batches leave state unchanged,
Search batches observe one coherent state, and no second full index is retained.

Only changed posting payloads and their metadata may be prepared separately.
No raw source constraint copy is retained between updates. Global scans cannot
be called safe merely because the incoming batch contains a few IDs.

## Logical ID record

The logical record is `ID -> {slot, componentMask, concreteMemberships}`.
A mask selects a bounded set of schema components; concrete references identify
the actual postings within them. Physical storage may place masks and membership
vectors beside the values table, indexed by slot, to avoid Go map padding.
Measure the layout with actual ID types before choosing it.

Examples of component families:

| Rule | Components |
| --- | --- |
| Include | Wildcard and concrete postings |
| Exclude | Concrete forbidden postings; no wildcard ban |
| Ordered | Wildcard and concrete ordered memberships |
| Between | Separate lower/upper wildcard and posting components |
| CompareBy | Wildcard plus its five concrete operator families |

An ID can occupy both wildcard and concrete postings of the same rule because
it can own multiple constraints. One concrete bit can represent several keys.
Presence masks therefore do not by themselves identify exact posting locks.
They also do not show whether a key changed when the old/new masks are equal.

If locks cover entire component families, masks alone can provide conservative
locking, but unrelated keys in that family will still contend. If locks are
striped, collisions are safe but increase contention. A per-ID bit for every
physical posting or every large lock stripe set would be prohibitively dense.
Concrete membership references allow constructing a transient precise lock set.

For example, one ID can yield this publication plan:

| Component | Old memberships | New memberships | Required write locks |
| --- | --- | --- | --- |
| Rule A | Posting A | Wildcard + posting B | Wildcard, A and B |
| Rule B | Posting X | Posting Y | X and Y; no wildcard lock |
| Rule C | Wildcard + posting Z | Wildcard + posting Z | None |

Rules B and C can have equal old/new presence masks despite different change
sets. Generation marks still advance when the physical change set is empty.

## Complete plan

Under the writer mutex, without modifying search-visible state:

1. Resolve IDs to slots and validate every input constraint, preserving duplicate
   ID ordering and complete replacement semantics.
2. Project new physical memberships using the current rule/precision state.
3. Read old memberships from masks and reverse references. Determine wildcard
   presence changes and concrete posting set differences. Skip unchanged parts.
4. Identify affected blocks, aggregates, dictionaries, and execution dependencies.
   Membership differences alone are not the complete metadata write set.
5. Prepare detached changed containers, accounting updates, and dirty fingerprints.
   Reuse fingerprints of unchanged bitmaps rather than hashing the whole index.
6. Fit policies before publication. A fitting failure discards prepared changes.
7. Acquire the required resource locks in one deterministic order, publish the
   complete delta, update ID records/generation marks, and release the locks.

Stable resource handles are required. Current equality dictionaries pack arrays
and change offsets on deletion, so their present slice positions cannot be
stored as permanent posting identities. Dictionary insertion/deletion also
requires synchronization: different per-key locks do not make a Go map safe for
concurrent reads and writes.

Interned bitmaps can be shared by different logical owners. Preparation must
detach changed payloads; audit Clone/COW operations too, because marking source
container ownership can itself write metadata. A lock on one logical posting
must never allow changing
a bitmap that another unlocked owner is reading. Canonicalization registries
must release dead entries instead of retaining old posting generations.

## Reader protocol

Search must protect structures before reading them, not after encountering a
particular ID. An ID temporarily absent from a posting cannot trigger a retry,
and Go data races on bitmap internals are invalid even if the result is retried.

Readers need a coherent dictionary/handle lookup and resource read locks.
Ordered queries may require routing, boundary blocks and range aggregates.
Data-dependent aliases, equality classes and compiled execution descriptors
also belong to the dependency model. They cannot silently remain stale while
new payloads are published.

The current whole-batch guarantee must be preserved explicitly. Options include
acquiring the union of a batch's resource read locks before reading, or safe
per-condition reads plus version validation and whole-batch retry. Version
validation does not replace physical synchronization. Retrying or queuing only
conditions that encountered a changed ID cannot ensure this guarantee.

External-ID materialization also needs protection. Appending/reallocating the
values slice, clearing deleted IDs and renaming slots are shared-state changes;
protecting only bitmap payloads is insufficient.

## Exceptional operations

Keep a coherent coarse fallback for slot compaction, precision changes, and
other changes whose resource set is global. Sync participates in the same writer
serialization so it cannot invalidate a pending plan. Coarsening can affect
memberships of IDs outside the incoming batch and must update or invalidate
reverse references consistently.

The fallback must be visible in benchmarks; this proposal does not promise that
all updates, including global maintenance, become nonblocking.

## Implementation sequence and acceptance

1. Add masks and stable reverse membership metadata while retaining the existing
   RWMutex. Validate against postings after insert/replace/delete/Sync, rollback,
   duplicate IDs, wildcards, shared storage, precision changes and compaction.
   Measure bytes per live ID, historical reclamation, and initial-fill cost.
2. Split leaf mutation into read-only planning and publication. Prepare only
   affected payloads; preserve atomic rollback without cloning the full index.
   Make search preparation track dirty dependencies and cache valid fingerprints.
3. Measure how much the existing coarse publication lock can now shrink. This
   separates gains from moving work out of the lock from gains from finer locks.
4. Introduce stable wildcard/posting/block locks and synchronized dictionaries.
   Test that unrelated queries progress while overlapping queries wait safely.
   Include deadlock stress with deterministic lock ordering and concurrent Sync.
5. Re-run the exact public contention workloads, isolated Search controls,
   differential/alias/Lossy tests, race detector and changed-code coverage gate.
   Report all-request tails, conditional RLock waits, maximum observed delays,
   saturation and memory; do not infer an SLA from a small sample maximum.

No batch consistency weakening or new memory budget is assumed by this proposal.
Those would require separate explicit decisions rather than implicit consequences
of finer-grained locking.

## Active implementation boundary

The owner-approved [implementation plan](resource-update-implementation.md)
first retains a single short common publication lock. Separate wildcard/posting
locks from this broader proposal remain follow-up work. Current foundations and
baseline controls do not yet change the live Upsert path.
