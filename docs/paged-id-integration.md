# Paged external-ID integration candidate

This document records its intermediate checkpoint. The current
[atomic publication candidate](atomic-search-publication.md) supersedes its
Search-lock/pending-integration status; measured checkpoint results retain their
original attribution.


The native Index now stores external IDs in versioned pages instead of a flat
slice. There is no second retained external-ID array. Search result assembly,
ID lookup checks, cardinality/slot counts, mutation, Sync and compaction consume
this representation. Writer-only ID-to-slot lookup and reverse columns keep
existing formats. Read-only writer adapters also prepare the dictionary bridge;
the equality dictionary is now migrated as described in
[paged native storage](paged-native-integration.md).

The adapter separates a frozen root from its private next editor. Creating a
read view closes the editor and returns a root with no editor pointer. Subsequent
writes clone affected pages. Growing the logical slot range sets its last zero
slot rather than allocating/filling a whole prefix. Compaction constructs a new
paged mapping in ascending old-slot order, preserving public result ordering.
Dropping or clearing the current mapping cannot overwrite a pinned old ID view.

Native Search still holds RWMutex for the complete batch. This candidate does
not yet publish atomic Search views: mutable equality/ordered metadata and
payload rebinding must be adapted before that lock can safely be removed.
ID materialization now caches the last result page per request; the component's
lookup cost remains an explicit optimization/measurement gate. No Search
speedup or acceptance is claimed for this intermediate migration.

Full tests pass (14.186s, root statement coverage 94.6%) before the added
pinned-ID compaction test. Focused writer-adapter/pinned-ID race passes (3.263s)
and final lint reports zero issues after wrapping the longer helper signature.
Final full coverage/checks are being recorded. Existing ordering, rollback,
slot reuse, all-family and independent-build tests use the new ID representation.
A new test pins 128 original IDs, deletes 100 to trigger slot compaction, then
clears the current index through Sync while checking every old ID remains intact.

The build-capacity test now compares actual page capacity between small builds
following different histories, with a four-item initial-page bound. It no longer
asserts a flat slice capacity of one for a paged container. Pages have their own
bounded slack; directory/allocator overhead must be measured, not hidden by
reporting logical length as physical capacity. Production-shaped retained/peak
and Search measurements follow complete immutable-view integration.

Final full tests pass (14.638s, root statement coverage 94.5%); changed
executable-line coverage is 115/116 (99.14%). Diff checks pass. The complete
race suite passes (165.703s); no timing jobs overlap verification.
