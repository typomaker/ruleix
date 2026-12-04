# Immutable paged vector foundation

This is the first component of the owner-approved
[immutable publication amendment](immutable-publication-plan.md). It is not yet
connected to public Search or mutation, and supplies no lock-free Search claim.

A frozen 24-byte vector header holds its root, length and directory height.
Each leaf stores up to 256 values; radix directory levels use six index bits.
Directories and leaf backing arrays grow lazily. Missing pages represent zero
values, so uint32 slot space, including slot 2^32-1, can be sparse. User values
are shallow records: referenced posting payloads still require their own immutable
publication protocol. The container does not copy referenced user data.

A batch editor has a unique nonzero-size ownership token. The first write to an
inherited path/page copies its metadata/value array; subsequent writes by that
editor reuse the private copies. Freeze closes and clears the editor. Editing a
frozen view starts a new token. Old views retain shared unchanged paths and old
changed pages, with no backward history chain. Truncation detaches affected paths,
clears removed references, drops obsolete directory branches and collapses height.

Tests cover page/directory boundaries, sparse maximum slot, in-batch reuse,
unchanged-page/path identity, closed editors, truncation/regrowth and historical
reference release. A 2,000-operation independent slice model checks old and new
views. Concurrent readers validate atomic publication of two coupled slots across
different branches while another pinned old view remains unchanged. This tests
the container contract, not yet integrated Upsert/Search behavior.

Focused tests pass (2.399s), focused race passes (2.995s), full tests pass
(15.100s, root statement coverage 94.4%). Final benchmark lint is clean; the frozen component build succeeds. Storage,
lookup and patch16 controls use 5M 16-byte IDs. Flat full-snapshot copying is an
explicit component comparator, not the current in-place RWMutex baseline.

BenchmarkPersistentVectorStorage uses one build per process and post-GC retained
heap, also reporting directory/page counts and backing capacity. Patch16 compares
immutable flat-array cloning with page/path copying. Lookup compares direct flat
indexing with page lookup; any added lookup cost must be addressed before public
Search acceptance. No memory budget or end-to-end speedup is asserted yet.

Three interleaved component pairs on 5M IDs give retained heap 80,003,296 bytes
for the flat array and 80,809,688 for pages (+806,392 bytes, about 1.01%). There
are 312 directory nodes and 19,532 pages; accounted backing capacity is 80,801,408
bytes, with allocator effects included only in the whole retained heap sample.
Immutable flat snapshot patch16 costs 2.845ms and 80,003,090 B/op versus 13.150us
and 78,161 B/op for page/path editing. This is not a measured Upsert acceleration.

Randomized-stride lookup costs 5.214/15.150ns flat/paged (both zero allocations).
Paged construction costs 90.739ms versus 8.789ms, allocating 159,703,264 versus
80,003,072 bytes. Repeated leaf-buffer growth is visible in the implementation,
but matched profiles and capacity-hint mitigation are required before accepting
build costs. Additional lookup work must be addressed in result materialization
and measured public Search; removing RWMutex alone is not evidence that it pays
for that work. These are open costs, not accepted Search regressions.

[Exact source/binary identity, commands and raw controls](experiments/immutable-publication/vector/README.md)
are archived. The persistent-offset dictionary and later pointer helper were
added afterward and are excluded from these frozen vector measurements.

Final foundation checks: full tests 13.301s (root statement coverage 94.5%),
collection race 3.408s, lint zero issues, changed executable lines 284/290
(97.93%), and diff checks pass. These gates do not prove native integration.

## Inline-header correction trial

The current working trial embeds page headers in each leaf directory instead
of allocating one object per page. Node copying clones those headers; unchanged
value arrays remain shared and the page's ownership token still decides whether
to copy an array before writing. A missing header has no owner. Truncation
clears removed inline headers just as it previously cleared page pointers.
Internal page-header addresses may change with a copied/grown directory;
borrowed record pointers still point into value arrays, never header storage.

This targets the extra object/indirection cost exposed by paged native storage.
On the 5M-ID fixture the prior census counts 19,532 separate page-header objects.
It is not yet a demonstrated cause of the released-input Search p99 difference.
The correction requires functional/race checks, a deduplicated array census,
matched retained heap/CPU/allocation controls and repeated public Search tails.
Census now counts the full capacity of inline header arrays, including unused
headers, and deduplicates shared value arrays independently of copied headers.

## Bounded flat ID storage trial

Only the Index ID table opts into a flat data array up to64KiB. A reserved
height tag distinguishes it from the ordinary radix tree. Its one storage
header owns the complete array. The first changed write copies that bounded
array; a larger index promotes into the paged tree and releases its private
flat representation. Old active read versions retain their own prior array.
Generic equality-record and key-group vector layouts remain unchanged.

The read view prepares a pointer-only accessor that borrows either this flat
array or the existing page directory. It does not retain a second ID copy.
Published views still contain no editor. Full functional tests pass15.730s,
root statement coverage94.9%, changed executable lines142/142 (100%). Full
race passes180.682s. The source frozen before later benchmark-only additions
is identified by the flatids manifest; [public timing comparisons](atomic-dictionary-search.md) are recorded separately.

Repeated fixed-value IDs can avoid an identical assignment. Strings, floats,
complex values and interfaces preserve replacement behavior: equal strings
can refer to different backing allocations, and equal floating values can
have different sign bits. A type classifier admits only safe fixed values,
pointer identities, and arrays/structs composed of them. Tests preserve the
latest string backing and negative-zero representation after a changed rule.
This optimization does not retain raw constraints or a second per-ID store.
