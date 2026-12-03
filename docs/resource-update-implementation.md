# Resource-aware mutable update implementation

Status: historical RWMutex plan/checkpoints within the active seven-stage goal.
The owner-approved [immutable amendment](immutable-publication-plan.md) now leads
to the [atomic publication candidate](atomic-search-publication.md). Remaining
performance, memory and verification gates still apply. The
baseline production revision is `dd8535132d532a516688cf55ad200aa58c49106a`.
The [resource-locking proposal](incremental-locking-plan.md) remains useful for
ownership hazards; this implementation first targets a short common publication
RWMutex, not separate posting locks. Completing census or adding reverse links
alone is not completion of this task.

## Required outcome

Prioritize Search pause duration over total Upsert latency. Preserve Build,
Upsert and Sync APIs, atomic successful batches, unchanged state on validation
or fitting failure, coherent whole-batch Search, duplicate-ID order, empty-list
deletion and generation semantics. Retain neither raw source constraints nor a
second complete index. No new retained user-key reverse dictionary is assumed.

Serialize writers; prepare replacements and dependent search metadata while
readers use existing structures. Publish prepared changes under a short common
write lock. Preparation must not mutate published payloads, Go maps/slices,
compiled wrappers, or Roaring ownership/COW flags. Interned bitmap identity is
not a logical posting identity. Shared payload changes require safe detachment.

## Approved stages

1. Establish baseline on scaled production-shaped input through 5,000,000
   constraints, patches 1/16/256, changed/unchanged/deleted IDs, with separate
   write-lock wait/hold, public Search tails, idle controls, Upsert latency,
   retained heap and extra peak. Count actual logical memberships first.
2. Introduce stable logical posting handles across equality packing and ordered
   block movement. Reclaim dead handles safely; handle storage must not grow
   without bound with update history or copy every key into a reverse map.
3. Keep `ID -> uint32 slot`; add per-slot component masks and deduplicated
   numeric reverse memberships in shared pools/ranges. Omit wildcard references;
   a component mask identifies wildcard presence. Compare raw and compressed
   layouts, directory/capacity/fragmentation overhead and actual retained bytes.
4. Split read-only planning and publication, serialize Upsert/Sync with a writer
   mutex, resolve old/new memberships directly, and skip unchanged physical
   memberships while still marking the synchronization generation. Fit before
   publication; errors discard prepared state without observable mutation.
5. Replace ordinary global search preparation with dirty dependency updates:
   blocks/aggregates/routing, cardinality/fingerprints, aliases/equality classes,
   execution descriptors, exclusions and Inspect. Reclaim stale cache entries.
6. Publish prepared payload/metadata/ID/reverse-link/generation changes under
   the common RWMutex. Separately handle and benchmark mass Sync deletion,
   slot compaction and Lossy precision/global maintenance; do not hide those
   costs in a common-path claim or retain a full old snapshot.
7. Complete differential/multiple-constraint/wildcard/alias/Lossy/rollback/
   handle-movement/reuse/reclamation/concurrency tests; run race, lint, >=90%
   changed executable-line coverage and <=500-line file gates. Reproduce and
   profile apparent regressions interleaved before mitigation decisions. Update
   canonical architecture/optimization/performance summaries and commit only
   task changes, preserving the existing staged Roaring experiment.

## Initial census control

`resource_census_test.go` adds test-only introspection over the mutable logical
write tree. It counts concrete posting cardinalities per logical owner, even
when bitmaps are interned. Wildcard memberships are separate. It excludes ordered
aggregate bitmaps, compiled aliases, and repeated schema aliases from duplicate
logical counts. Packed singleton bounds contribute memberships too. The census
allocates temporary schema traversal state only; it is not production metadata.

`BenchmarkResourceProductionCensus` reuses the existing production schema and
scaled deterministic production fixture. Each input constraint initially has a
distinct 16-byte external ID. It creates the mutable index with Build/Upsert/Sync,
not the independent immutable iterator control. Input allocation precedes the
heap baseline and input remains alive across both measurements. Two GCs before
and after population measure retained index heap; census allocation happens
only after the retained sample. Use one iteration per process. Reported raw
uint32 membership bytes are a layout estimate, not allocated reverse metadata.
Neither dictionary/arena overhead nor masks/ranges are included in that estimate.

Reproduction (M1 Max, 64 GiB RAM, Go 1.27.3, darwin/arm64):

```sh
go test -c -o /tmp/ruleix-resource-baseline.test
GOMAXPROCS=4 RULEIX_RESOURCE_SIZE=38098 /tmp/ruleix-resource-baseline.test \
  -test.run='^TestResourceCensus' -test.bench='^BenchmarkResourceProductionCensus$' \
  -test.benchtime=1x -test.benchmem
```

Repeat with 1000000 and 5000000. These initial census runs do not establish
Search pause or writer hold improvements; those require the contention and
explicit lock-instrumentation controls in stage 1. Benchmark comments and this
document will be updated with verified results after the runs complete.

## First baseline census (single process per size; provisional)

| Constraints / distinct IDs | Concrete memberships | Wildcard memberships | Logical postings | Retained index bytes | Raw uint32 reverse-link bytes |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 38,098 | 305,946 | 456,014 | 1,489 | 2,855,456 | 1,223,784 |
| 1,000,000 | 8,030,507 | 11,969,493 | 1,489 | 70,058,256 | 32,122,028 |
| 5,000,000 | 40,152,508 | 59,847,492 | 1,489 | 304,484,288 | 160,610,032 |

All sizes expose 48 schema components (including potential CompareBy operators).
The 5M fixture has about eight concrete memberships per ID; storing four bytes
per membership would add 52.7% of the baseline retained heap before masks,
ranges, directory and allocator capacity. This is a raw-layout estimate, not
an accepted allocation budget. Investigate packed/shared membership records and
mask palettes before committing the permanent representation. The initial
population plus Sync took 8.593s at 5M in this single sample; that is neither a
steady-state update nor a Search pause result. Raw logs are kept outside the
repository at `/tmp/ruleix-resource-evidence/census-baseline-SIZE.txt`.

## Packed-code exploration and publication hazards

A second 5M census adds an optimistic per-component coding estimate: codes need
`ceil(log2(P))` bits for a component with P concrete postings; a singleton-key
component needs no payload code if its presence is known. Across this fixture,
unshared fixed-width code payload alone is 22,452,002 bytes, versus
160,610,032 raw uint32 bytes.
This reference estimate is not an information-theoretic lower bound for shared
or variable-width pages, an implemented representation, or a memory guarantee:
presence masks,
multiple-membership counts, per-ID locators, codec descriptions, directories,
byte alignment, spare capacity, fragmentation and reclamation are excluded.
The repeated index retained sample was 304,478,968 bytes. Full benchmark inputs
and both binary SHA256 values are saved in `/tmp/ruleix-resource-evidence`.
The baseline harness snapshot is saved there too; subsequent source-only line
wrapping does not change benchmark logic.

Investigate packed/shared records with a small mask palette. A possible arena
page freezes its own component code widths so inserting a new key does not force
all existing records to be recoded. Multi-membership records need explicit
counts/escapes; initial single-condition fixtures cannot justify assuming one
posting per component. Handles must remain logical identities independent of
page encoding, slot renaming, physical posting movement and interning. Measure
actual encoded retained capacity and decode/planning cost, not just bit counts.

Publication must account for metadata outside the posting payloads. In
particular, growing the external-ID slice can allocate/copy a large table;
preallocate its replacement outside the Search write lock when necessary and
report that temporary cost separately. A short posting-pointer swap alone does
not imply a short complete publication. Writer-only maps may be maintained under
the writer mutex only if every reader of those maps is audited. Search-visible
maps/slice headers and compiled descriptors require the publication fence.

Global slot renaming and precision coarsening can affect the complete payload
set. Keep their explicit coarse maintenance path until they can be handled
without a whole-index snapshot; benchmark the resulting pauses separately.
Ordinary updates must not silently take this path simply to reuse the existing
global preparation implementation.

## Stable-handle directory foundation (2ea1bd5 baseline)

`posting_handles.go` introduces a component-local uint32 handle directory with
256-entry pages, explicit occupancy bits, and a compressed reusable-ID set.
Physical offsets can move without changing handles. Empty pages are released;
batch cleanup compacts free ranges and shrinks an oversized page map. Releasing
the final handle drops the entire directory. This avoids a dense positions array
retained solely because one high handle survives mass deletion. No source key,
constraint, bitmap pointer or user ID is stored in this directory.

The directory is writer-owned and does not add indirection to Search. Its tests
cover movement, boundary positions/handles, exhaustion with reusable IDs, page
reclamation, duplicate retirement and complete reset. They pass with the focused race checks after baseline timing has finished. The helper is deliberately not yet
attached to equality/ordered posting owners; integration must prove reverse-link
retirement before reuse and consistency across dictionary/block movement.

Owner integration audit notes: equalitySet currently has four padding bytes
between its uint32 singleton and slice header. A uint32 handle could fit there
without changing its 48-byte layout or existing Search field offsets; verify
with actual layout checks before choosing this. OrderedItem layouts vary by key
type and do not have a universal spare handle field. Evaluate writer-only side
metadata there instead of silently enlarging every item. Rule node IDs can
identify component owners; CompareBy needs distinct operator components and
Between distinct bound components. Any inline handle writes still require the
publication fence: readers may copy whole structs even if they do not explicitly
use the handle field. Directory-only writer metadata has a different ownership
boundary from Search-visible posting structs.

Initial census unit tests pass; the new contention driver passes the race
smoke matrix (38,098 entries, patches 1/16/256, changed/unchanged/deletion cycles,
three readers, two writes), and lint reports zero issues for those controls.
Those checks preceded the standalone handle-directory foundation, whose checks now also pass. Baseline 1M and 5M measurement jobs run serially without test or
compiler interference. The direct lock overlay passed a 38,098-entry/two-write
smoke check; these small diagnostic timings are not performance conclusions.

## First uninstrumented contention samples (not a revision comparison)

Twenty actual updates per selected process, GOMAXPROCS=4, three readers and 25ms
write arrivals. Initial construction and resets are excluded. Reader results
are checked. These are single-run p50/max values, not medians across repetitions
or SLA bounds; larger workloads saturate the requested 40 writes/s.

| Constraints + probe | Patch | Upsert p50 ms | Search p99 ms | Observed Search max ms | Achieved updates/s |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 1000000 | 1 | 14.418 | 16.777 | 37.735 | 40.61 |
| 1000000 | 16 | 15.204 | 23.069 | 30.906 | 40.71 |
| 1000000 | 256 | 15.204 | 23.069 | 27.599 | 40.17 |
| 5000000 | 1 | 71.303 | 75.497 | 73.591 | 14.29 |
| 5000000 | 16 | 71.303 | 73.400 | 71.832 | 14.43 |
| 5000000 | 256 | 83.886 | 171.966 | 170.620 | 11.33 |

A separate 1M/patch-16 diagnostic sample has directly measured write-hold p50
13.369ms, hold maximum 15.999ms and writer wait p50 589.8us; Upsert p50 is
14.156ms in that instrumented process. It is not interchangeable with the
uninstrumented table. The 5M direct-lock matrix has completed. All-case raw
metrics/logs are under `baseline-SIZE` and `publication-probe-SIZE` in the local
evidence directory. Full correctness and comparative performance acceptance
remain pending; no Search pause improvement has been implemented yet.

Safe payload preparation audit: in the pinned Roaring source, Bitmap.Clone calls
roaringArray.clone, which unconditionally rewrites the source needCopyOnWrite
flags. Pre-marking them does not make concurrent Clone calls read-only. The
`posting_snapshot.go` foundation uses Or into a fresh non-COW receiver instead:
appendCopy clones unmarked source containers or shares marked containers without
writing source flags. Mutations detach destination containers as required.
Tests cover ordinary, unmarked-COW and prepared sources, mixed container shapes,
empty postings, and concurrent snapshots/mutations with source iteration and
checksum readers. These checks pass, including the race detector; no existing Upsert path has
been switched to the new primitive yet.

## Direct lock baseline, completed matrix

The initial baseline covers 72 selected processes: 1M/5M rows, uninstrumented/
diagnostic versions, patches 1/16/256, changed/unchanged/deletion cycles and
isolated/readers. Each selected process runs twenty updates; samples are still
single-revision controls, not interleaved candidate comparisons. Diagnostic
changed/readers cases at 5M show:

| Patch | Writer hold p50 ms | Writer hold max ms | Writer wait p50 ms | Upsert p50 ms |
| ---: | ---: | ---: | ---: | ---: |
| 1 | 62.915 | 70.614 | 6.029 | 69.206 |
| 16 | 67.109 | 125.170 | 12.321 | 77.595 |
| 256 | 63.963 | 97.562 | 5.898 | 71.303 |

Write-hold durations come from the overlay's direct monotonic timestamps, not
Search maxima or Upsert-minus-estimated-work. The measurements still include
runtime preemption/GC while the lock is held. They confirm that actual write
critical sections, as well as overall writer time, need to be reduced. The
first foundation tests and focused race checks pass after all timing processes
have exited. Changed executable-line coverage is 84/84 (100%), and lint reports
zero issues. Go module integrity verification passes.


[All 72 initial metric rows](experiments/resource-updates/baseline.jsonl) are
archived with the exact production revision and diagnostic kind. Reproduction
is documented in the [control README](experiments/resource-updates/README.md).
The benchmark-only heap peak driver is now added; initial isolated sampled peaks are now recorded below. Its timing will never be used
as an Upsert or Search latency result. The ordinary publication path is still
the original coarse Upsert; stages 2-6 integration and final comparative
performance/memory acceptance remain open.

## First observed refresh peaks

Isolated real activity replacements, one operation per process, two GCs before
the patch, input kept alive. A 250us sampler reads HeapAlloc and the post-call
HeapAlloc is included. These are observed extra peaks, not exact maxima or
bounds; scheduling can miss between-sample peaks. Sampler/GC timing is excluded
from canonical latency conclusions. Compilers/tests/profilers were idle.

| Constraints | Patch | Observed extra peak bytes |
| ---: | ---: | ---: |
| 1000000 | 1 | 2535920 |
| 1000000 | 16 | 2723296 |
| 1000000 | 256 | 6697144 |
| 5000000 | 1 | 9098976 |
| 5000000 | 16 | 9362392 |
| 5000000 | 256 | 24336408 |

These are initial single-revision probes; final memory acceptance requires
interleaved repetitions against the integrated candidate. Peak baseline source
is dd85351 plus the portable test harness; the production foundation helpers
are absent from that detached worktree. Source module integrity is verified.


## Posting identity integration checkpoint

The working implementation now connects stable directories to every supported
mutable leaf family. [Posting identity integration](posting-identity-integration.md)
records ownership, rollback, writer serialization, unchanged Search layouts on
64-bit equality/OrderedItem, and the packed reverse-column prototype. Earlier
statements describing unused foundations refer to checkpoint 2ea1bd5, before
this integration. The working path maintains identities, but reverse columns
are not attached and heavy mutation/preparation still hold the Search RWMutex.
The native-posting inverse producer now constructs numeric pages without raw
constraints or a full ID-to-list transpose. Three 5M samples retain 2.54MB with
regular fixture slots, 39.88MB after deterministic paired row/ID shuffle; full
construction takes 1.69/2.01 seconds respectively. These standalone measurements
must not be used as ordinary Upsert work or Search-pause results. See the linked
integration document for capacities, page sharing, exact commands and limitations.
The approved complete goal, including measured short publication, remains open.

## Detached posting payload checkpoint

Upsert now prepares touched equality/wildcard payloads and private ordered
block metadata before the Search write lock. Raw node addresses remain stable;
publication installs prepared fields with rollback. Equality deletion packing
resolves tail keys before locking, without a permanent reverse-key dictionary.
Unchanged equality/wildcard memberships retain their original payloads.
[The ownership and error contract](prepared-payload-updates.md) lists the still
locked fitting/global compilation/ID/handle work. No reverse columns are attached
yet, and this intermediate move is not the final short-publication algorithm.

## Source-only checksum preparation

Upsert now supplies transaction-local large-bitmap fingerprints to the existing
interner after read-only source/private-payload preparation. This moves the CPU
profile's dominant Checksum work before the Search write lock for exact roots.
[The lifetime/invalidation contract](fingerprint-preparation.md) records full
tests/race/lint and 100% changed-code coverage. MemoryLimit roots, Sync, slot
renaming and all remaining global/dirty metadata gates are explicitly unfinished.

## Attached inverse writer cache

[The integration checkpoint](inverse-column-integration.md) attaches numeric
columns and uses them for old equality-posting selection. Earlier unattached
statements above describe their respective commits. Search publication unlocks
before writer-only column maintenance; other writers remain serialized. All
native families are stored, but ordered selectors, keyless resolution, dirty
compilation and final integrated memory/Search gates remain unfinished.
