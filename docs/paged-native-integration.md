# Native paged storage integration

This document records its intermediate checkpoint. The current
[atomic publication candidate](atomic-search-publication.md) supersedes its
Search-lock/pending-integration status; measured checkpoint results retain their
original attribution.


This intermediate implementation follows the approved
[immutable publication amendment](immutable-publication-plan.md). The native
Index uses paged external IDs, equality posting records and equality key-to-slot
dictionaries. Each writer adapter separates a frozen root from its next private
editor. Read views close the editor and receive a separate editor-free header;
later changes copy affected paths/pages. User keys have one current dictionary
representation, and external IDs have one current value representation.
Writer-only ID-to-slot lookup, reverse memberships and counts remain mutable.

Equality lookup preserves the three-key inline representation and promotes to
paged offset groups. Packing, demotion, erasure, source/class updates and stable
handle movement use page edits. A record's bitmap and small-ID slice still need
payload detachment: copying a record page alone does not make referenced objects
private. The cold insertion helper detaches existing frozen payloads before
mutation, preserves the old source long enough to track invalidation, and then
clears the new source/class. Prepared ordinary mutations install afterimages.

Slot compaction creates one replacement bitmap per original identity and rebinds
all aliases to that replacement. It never overwrites the original bitmap object.
Small-ID arrays are copied before remapping. Ordered compaction copies block and
item headers, rekeys packed singleton metadata to the new first item, and leaves
old prefix/routing/payloads untouched. Private ordered Build clones use
snapshotPosting rather than Roaring Clone on a source: Clone writes source COW
metadata even if its flags were already set.

Result materialization uses a request-local last-page reader. Sorted result slots
on the same page reuse a page pointer, avoiding repeated directory traversal.
The small-bitmap preallocated-output test asserts zero additional allocations;
this is a functional allocation check, not an end-to-end performance claim.

## Verification and remaining gates

Pinned-view tests cover ID compaction/clearing, equality packing/demotion and
rollback, bitmap/small-ID aliases, ordered compaction and packed singleton keys.
Independent all-family public tests continue to exercise the new native storage.
Concurrent ordered cloning tests exercise source ownership flags under race.
Four pinned equality readers also retain their complete old dictionary and
payloads while the writer replaces, erases, packs and refills its current view.
A map-key assertion uses Go pointer-key membership directly: deep equality of
pointed-to records cannot distinguish old/new singleton item identities.

Full tests pass in 14.237s with 94.6% root statement coverage; changed
executable-line coverage is 284/285 (99.65%). Targeted race checks pass for
ordered cloning/pages (3.248s) and pinned equality readers (3.271s). Lint reports
zero issues using GOTOOLCHAIN=go1.26.0 and golangci-lint v2.12.2: that pinned
analyzer cannot decode Go 1.27 export data. Normal tests use Go 1.27.3. The first
full race run also requested atomic coverage instrumentation; it was stopped
after 6m38s of root-test execution and replaced by a plain full race run on the
final source. This interrupted run is not reported as a pass. The final plain full race suite passes (173.987s for the root package),
including the final concurrent equality test. No timing jobs overlap verification.

Public Search still holds RWMutex. This checkpoint does not yet publish atomic
Search roots. Ordered preparation/interning still needs immutable header and
payload-readiness provenance, followed by Search view construction, shared
scratch/telemetry infrastructure and one atomic capture per complete batch.
Repeated Roaring preparation on published payloads is unsafe: both COW root and
container ownership flags must remain read-only. Source hashes alone do not
prove preparation. Coarse policy fitting, hidden leaves and compaction must obey
the same rule before removing the Search lock.

No latency or retained-memory acceptance is claimed. Persistent lookup overhead,
large-build allocation cost, reclamation and complete 5M-constraint comparisons
remain required by the approved plan. The previous standalone component controls
remain separately attributed to their frozen sources.
