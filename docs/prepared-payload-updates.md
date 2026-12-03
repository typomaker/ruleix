# Detached posting payload preparation

This intermediate implementation connects source-only payload planning to
Upsert. It does not complete the approved short-publication redesign. Native
reverse columns/projection are still separate primitives. Fitting, global
search compilation and complete handle publication remain inside the Search
write lock and must be replaced or moved before final acceptance.

## Lock and ownership protocol

Upsert retains the writer mutex from validation through publication. Search
uses the existing RWMutex read lock and the existing search layouts. After
validation and ID planning, `indexMutation.prepare` walks raw leaf owners once.
It prepares a closure per distinct raw leaf before acquiring the Search write
lock. Repeated schema references do not independently prepare the same leaf.

Equality and exclusion collect projected incoming keys and affected old sets.
They retain a journal only for changed sets, with detached bitmap/small-array
payloads. Unchanged memberships preserve their original payload/source/class.
The original dictionary map and complete set array are not cloned. Any key-map
scan and identification of tail-survivor keys for deletion packing run during
source-only preparation. Publication erases the prepared keys, performs known
numeric relocations, then installs replacements/new keys. Tiny dictionary
conversion is bounded by the existing inline key capacity. Historically large
capacity shrinking remains a coarse maintenance operation.

Ordered leaves prepare private index/block-pointer metadata, copying item
headers and posting payloads only where the native mutation changes them.
Packed singleton IDs remain in their current native arena unless a changed
block is filtered or hydrated. Between prepares both side headers; CompareBy
prepares each existing operator header and private precision-controller state.
The prepared fields are installed into the same raw rule addresses under the
Search write lock. No full previous index is retained for readers.

All off-lock bitmap detachment uses `snapshotPosting`, without cloning a
published source: New.Or(source) shares already COW-marked containers or copies
unmarked ones. Only its private destination is marked COW and cloned to trim
headers and retain container sharing. A fresh posting is independently writable. Ordered pruning, aggregate coalescing and additions follow the same
source-only rule. Native precision fitting still runs under the lock; its
remaining Clone calls must not be moved off-lock without an ownership audit.

## Errors and publication

Source validation still completes before preparation. The prepared closures
are private to the writer. Search continues to observe the old complete batch
while getters and posting preparation run. Under the write lock the native
journal is applied, policies are fitted and handle capacity is checked before
IDs, generations and search roots are committed. A failed fit/capacity preflight
restores equality contents and the original ordered/Between/CompareBy fields,
then restores handle positions. Search cannot observe intermediate contents.

This is not yet a complete prepared transaction: dictionary insertion/capacity
changes, fitting, live/touched IDs, slot compaction, global compilation, bitmap
interning, classes, execution descriptors and Inspect still run under the
common write lock. Sync remains an explicitly coarse writer path. No resource
locks, lock-free reads or weaker Search batch consistency are introduced.

## Verification and measurement status

Tests verify unchanged payload identity, detached preparation without any
published native membership change, replacement rollback, wildcard ownership,
large dictionary packing/inline conversion and restoration. A blocked Include
getter specifically pauses payload preparation (its validator does not call
it); a concurrent public Search completes against the old state. Existing
independent exact/Lossy model cycles, native packed bounds, handle capacity,
concurrent writers/Search and MemoryLimit rollback remain required controls.

A previous intermediate attempt replaced raw ordered rule addresses. Internal
metadata/reclamation/identity tests exposed stale address assumptions; the
current implementation installs the prepared fields into the existing nodes.
Full `go test ./...` passes (root 12.754s), full `GOMAXPROCS=4 go test -race
./...` passes (root 159.153s), and golangci-lint v2.12.2 with Go1.26.0 reports
zero issues. Changed executable-line coverage against 6dcd734 is 215/218
(98.62%). Changed files stay within 500 lines and `git diff --check` passes.
[Paired measurements and the retained-memory correction](prepared-payload-evidence.md)
record the 60.8ms to 51.4ms diagnostic hold change and still-open final Search gates.
The complete goal, including dirty metadata and numeric inverse attachment,
stays active.

[Fingerprint preparation](fingerprint-preparation.md) now connects the next
source-only step for exact Upsert roots. Earlier statements about the dominant
locked Checksum work describe 8889/ae3c; fitting/policy paths and global compilation
remain open. No retained pointer cache or new public API is introduced.
