# Immutable key-to-offset dictionary foundation


This is the historical collection-foundation checkpoint. Native integration and
subsequent corrections are tracked in [atomic publication](atomic-search-publication.md)
and the [dictionary/Search investigation](atomic-dictionary-search.md).
This standalone component supports the approved
[immutable publication plan](immutable-publication-plan.md). It is not yet
connected to native equality dictionaries or public Search. No lookup speed or
retained-memory acceptance is claimed before measured native-map controls.

Keys are stored once in fixed 16-slot group records with their uint32 offsets
and two packed control words. Group records live in the immutable paged vector;
there is no parallel Go map or reverse user-key dictionary. Each map version
retains its randomized maphash.Comparable seed, live/tombstone counts and a
power-of-two group mask. This uses the module's existing Go 1.24 minimum.

Zero control bytes are empty, 255 means deleted, and the low seven hash bits
select a nonzero fingerprint. Quadratic group probing visits a power-of-two
table. Candidate control-byte matches are verified exactly before comparing the
full key, including borrow-propagation candidates from the word match trick.
Fingerprints do not replace key equality. Lookup stops only at a group with an
empty slot. Tests exercise real seed-dependent group/fingerprint collisions.

Batch editors copy touched vector paths/pages and group records. Freeze closes
the editor; older versions retain their own read-only groups. Deletion clears
key references in the new group and leaves a tombstone preserving probe chains.
Reusing deleted slots updates counts. Excess tombstones can trigger a same-size
rehash; capacity shrinks after sufficient deletion, and empty maps reset fully.
Resizing/rehashing copies dictionary records, not posting payloads or the full
Index. This is explicit coarse work to be measured with old versions pinned.

Tests compare 3,000 operations with an independent Go map, preserve pinned old
views through replacement/deletion/growth/shrink, check early Range termination,
empty offsets versus missing keys, editor closure, deleted-slot reuse, reference
clearing, NaN and signed-zero behavior. A concurrent reader test publishes two
coupled offsets atomically while retaining an old view. It covers the storage
contract, not yet native Search/Upsert integration.

Full tests pass (14.216s, root statement coverage 94.5%); focused collection race
passes (2.742s) before the additional concurrent-map test. The additional concurrent-map test passes with collection race (3.408s),
and final lint is clean before adding the lookup benchmark. Changed production-line coverage for
both collection foundations is 284/290 (97.93%). All component files are below
500 lines. Actual map overhead, lookup cost and publication memory still need
5M-scale controls and profiles before architecture acceptance.

Initial three-pair controls at 5M keys compare the native Go map and this paged
layout. Hot uint64 lookup is 5.409/15.800ns; strided uint64 lookup 49.440/135.300ns.
Hot 16-byte UUID lookup is 8.861/12.970ns; strided UUID lookup 150.300/135.200ns.
All loops allocate zero bytes. These are isolated dictionary costs, not Search
results; no public lookup path uses this prototype yet. Native Search acceptance
requires correcting any end-to-end regression rather than assuming removed
reader atomics cover the extra lookup work.

[Exact source/binary identity, commands and samples](experiments/immutable-publication/offsets-lookup/README.md)
record the M1 Max/Go 1.27.3 environment. Key and offset arrays are currently
separate inside each group; whether their cache-line placement contributes to
the cold uint64 difference is a hypothesis requiring matched profiles and layout
controls. Receiver/directory access costs also remain to be localized. Map
retained/peak memory has not been measured, so no budget is asserted for it.

Final foundation checks: full tests 13.301s (root statement coverage 94.5%),
collection race 3.408s, lint zero issues, changed executable lines 284/290
(97.93%), and diff checks pass. These gates do not prove native integration.

## Adaptive small-dictionary correction trial

The current versioned adapter starts with a native Go map. Read-only publication
seals that map and returns a distinct box; the writer clones it on its first
subsequent change. Missing-key deletion does not clone. Above1,024 entries it
moves keys into paged storage and releases the private map. At512 entries or
less, publication may move the compacted dictionary back to a native map and
release its paged root. The thresholds provide hysteresis. The initial reserve
hint is cleared after promotion so historical large reservations do not return.

This retains one key representation per versioned box. A reader can temporarily
pin a prior representation, but no permanent second reverse-key dictionary is
added. Native map bucket overhead is measured through whole-Index retained heap;
logical entry counts alone do not measure it. Large dictionaries still clone
only affected pages, rather than a five-million-key native map.

Tests cover both transitions, values and counts, iteration, missing/existing
key deletion, old-view preservation and concurrent reads during repeated
small-map writes/publications. Full checks pass15.214s (root94.8%), full race
176.080s, compatible lint zero issues; changed executable lines156/158 (98.73%).
The later benchmark signature wrap is formatting only. Timings and memory
acceptance remain open under [released-input controls](atomic-released-input-controls.md).
