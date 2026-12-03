# Posting identities in mutable updates

Status: identity integration in progress, against foundation checkpoint
`2ea1bd551b6d44267b1c6394ec35edc82275b15d`. The complete approved redesign remains
tracked in [resource implementation](resource-update-implementation.md).
This stage does not claim that bitmap mutation or search compilation runs
outside the publication mutex yet.

## Connected state

Mutable Upsert and Sync now maintain stable component-local handles for Include,
Exclude, Ordered, both Between bounds and all five CompareBy operator families.
Components are keyed by existing node ID plus a bound/operator part. Wildcards
need no per-ID posting handle; their existing bitmap already stores presence.
An Index retains only numeric owner metadata, directories, ordered handle
vectors and block offsets. It does not retain transaction callbacks, old indexes,
source constraints, duplicate key dictionaries or ordered key copies.

Equality stores its handle in the existing four-byte padding on 64-bit targets:
48-byte equalitySet size and old Search field offsets are preserved and tested.
On 32-bit targets the handle adds four bytes; no 32-bit performance claim is made.
OrderedItem layout is unchanged. Its directory resolves handles through a flat
numeric ordinal vector and per-block starting offsets. A transaction temporarily
shares old sorted block headers to match unchanged keys after movement; the
retained vector contains uint32 handles only. These views do not clone payloads
or survive the transaction. Existing mutation/fitting undo state already owns
changed old payloads until validation succeeds.

Capacity is preflighted for every owner after fitting, before committing ID or
generation state. Only after successful final search preparation are identities
published. Retired IDs become reusable after logical removal; empty directories
release their pages and maps. Logical identity and bitmap interning are separate:
different keys can share payloads while retaining different posting handles.
A complete replacement that empties then refills the same key preserves its
identity. Equality precision/domain changes reset that component's identity
space and require full reverse-membership rebuilding when the next stage lands.

Rollback can restore equalities in a different packed array order. It therefore
restores directory positions by the original tags as well as payload contents.
Directories and tags are not partially committed if another owner fails its
capacity check. Ordered rollback restores its previous block headers and its
existing ordinal vector remains valid.

## Writer protocol

A separate writer mutex serializes Upsert and Sync. Validation, ID planning and
old-header capture now happen before acquiring the Search RWMutex. These reads
are stable because other writers cannot mutate them. Search continues to use
the entire batch read lock. A channel-coordinated test verifies Search can finish
while an operator validator is blocked, and other Upsert/Sync calls wait for
that preparation. The heavy mutation, fitting, identity publication and global
Search preparation are still under the RWMutex at this intermediate stage.
The earlier measured result that moving only ID planning does not materially
reduce normal update pauses still applies; this mutex is a prerequisite for
the complete prepared-delta protocol, not an accepted standalone speedup.

## Packed reverse column prototype

The new immutable membership pages are not yet attached to Index. They store
1024 slots per component, with delta bit packing relative to the page minimum.
Uniform pages have no word array. Multiple handles use sorted/deduplicated
records in a shared page-local numeric byte pool. Identical encoded pages are
collision-checked and reference-counted within a column. Replacement retires
old patterns immediately; empty columns and historically large page/pattern
maps are reclaimed. No user keys, values or caller-owned slices are retained.

Component presence is encoded transposed in the per-slot codes: zero means no
concrete membership. Together with the existing wildcard bitmaps this represents
the logical per-slot mask without allocating a dense mask or a row locator for
every ID. A lookup reads component columns; extra writer CPU is acceptable to
avoid the previously estimated 161MB raw link payload. Multiple memberships,
uint32 boundary handles, cross-word packing, error atomicity, collision checks,
immutable sharing and historical reclamation have dedicated tests. The prior
22.45MB number is an unshared fixed-width reference estimate, not an entropy
lower bound when records/pages can share. Actual retained codec measurements
are recorded below; transient peak and final integrated budgets remain open.

## Native inverse construction and measured footprint

The producer now reads the native equality, exclusion, ordered, both Between
bounds and all CompareBy operator postings. Packed singleton slots are read
from the existing native singleton table. Sources emit only numeric slot/handle
pairs. A streaming merge uses sorted tiny-source pairs and a heap of large-source
iterators; it accumulates one page at a time instead of a full ID-to-list map.
Scratch is reused between components. This exceptional/initial builder does not
retain source constraints or caller-owned slices and is not attached to Upsert.

Three processes per shape at 5M constraints, GOMAXPROCS=4, Go1.27.3, M1 Max:

| Slot ordering | Retained B, median | Construction ms, median | Allocated B/op | Pages | Unique pages | Numeric payload/capacity B |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Regular fixture | 2536112 | 1688.612 | 30285880 | 39215 | 1012 | 1130624 |
| Paired row/ID shuffle | 39875136 | 2009.996 | 46852736 | 51181 | 42352 | 30093568 |

Both shapes use the same production fixture distributions and 40,152,508 concrete
memberships. Shuffle uses PCG(17,29) and changes only slot locality. The regular
fixture has repeated pages; its 2.54MB result must not be extrapolated to arbitrary
slot order. Even the shuffled shape is synthetic, not a universal bound. Live and
allocated numeric capacities coincide for these scalar-only pages; retained heap
also counts page/owner headers, directory/pool maps and allocator size classes.
This adds numeric columns alongside the existing index: it is not an index copy.
No codec data is retained by Index yet. Full construction is seconds and cannot
be used for ordinary patches. It is not a Search-lock or peak-space measurement.

Native-source differential tests compare every decoded slot with source postings
and their total with the independent membership census, across all rule families,
multiple constraints, Lossy fitting, slot compaction and empty generations.
[Archived samples](experiments/resource-updates/native-codec.jsonl) and the
[reproduction driver](experiments/resource-updates/measure-native-codec.py)
record measured production revision 42303d6e2e656fecfc589825d3e316be790402a1.

## Incoming membership projection

The next transaction-preparation primitive resolves incoming constraints directly
through the current dictionaries and stable handle directories. It covers
Include, Exclude, both Between bounds, ordered rules and all CompareBy operators,
including outward-rounded Lossy boundaries. Missing values yield no concrete
handle. Deleted slots are explicitly cleared in every component. Numeric lists
are deduplicated by the existing page freezer; no source values are retained.

This path performs one getter/lookup per incoming value/component; it does not
walk postings or live IDs. Tests compare it with native column construction on
multi-constraint exact/Lossy populations and after Sync/slot compaction. A 4096-key
control projects two incoming values and verifies exactly two getter calls.
Unprepared/missing directories return errors without a partial projection.
For this primitive against 42303d6, full `go test ./...` passes, targeted
`go test -race -run '^TestMembershipProjection' .` passes, and golangci-lint
reports zero issues. Added executable-line coverage is 90/95 (94.74%). The
preceding connected identity checkpoint passed the full race suite as recorded
in the separate evidence document.

It is not attached to Upsert yet. Projection alone cannot publish an update:
handle assignment, Lossy precision changes, slot renaming, affected numeric pages
and search dependencies must be prepared and validated before the atomic commit.
The current native mutation still precedes handle publication under the Search
lock; attaching this helper after that publication would weaken error atomicity.

## Open integration and acceptance

The remaining work includes attaching incremental touched-ID column updates,
precision/slot-rename rebuilds, integrated retained/peak memory comparison,
detached mutation planning, dirty search dependencies and
short complete publication. Handle validation still scans dictionaries in this
intermediate implementation. It must not be presented as the final ordinary
update algorithm. No finer resource locks or weaker batch consistency are added.


[Intermediate measurements and verification](posting-identity-evidence.md)
record the 5M directory overhead, all public Search controls, the unresolved
small timing investigation and explicit final gates. MemoryLimit retains its
existing subtree-accounting contract; writer-owned address metadata, like the
ID-slot map, is measured separately in retained heap. No posting payload or
search allocation is exempted from the existing policy accounting.
