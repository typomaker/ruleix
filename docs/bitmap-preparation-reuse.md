# Reusing published bitmap preparation

The allocation profile of 655165a3a3391473e944abd841de57569b838a77 identifies
repeated Roaring container-directory Clone calls in prepareBitmapForSearch
under the Search write lock. Existing payloads are immutable and already
prepared, so cloning their directories again is unnecessary.

Exact Upsert now passes a publication-local preparation context through native
leaves, All, observed/exclusion wrappers, strict antonyms and bounds compaction.
It skips bitmap identities explicitly certified ready by the preceding
publication, and prepares unknown bitmaps once. An identical observed/runtime
root binds metadata once; distinct inspector/runtime trees still bind both.
Sync and slot renaming collect readiness but preserve coarse preparation.
MemoryLimit/fitting keeps its existing uncached preparation path.

Content hashes and readiness are separate. A native leaf can be optimized out
because every ID has a wildcard, while its concrete postings remain indexed.
Those postings can have valid hashes and a true root COW flag without all
containers being prepared. When the leaf revives, treating a hash or that flag
as readiness would skip required preparation. A regression test constructs and
revives this state, including an unseen private container update.

The writer cache therefore stores checksum, cardinality-minus-one and a
readiness flag in a 16-byte source record, the same size as the previous hash
value. Cardinality-minus-one supports all nonempty 32-bit Roaring postings,
including 2^32 members. Tests verify the full-range round trip and record size.
Unprepared native postings still retain their content hash for fast subsequent
Upsert preparation. Readiness is inherited only from a prior certificate or
recorded after actual COW preparation, including bounds compaction.

After unlocking Search, writer-only filtering keeps the current native records
and releases retired pointers and excess map capacity. The context itself,
its completed set and temporary interner map leave at the end of publication.
It is never retained by runtime rules, Search contexts or Index. No raw user
data or complete Index version is copied. The writer mutex continues to
serialize preparation, publication and writer-cache reclamation.

The optimization skips repeated bitmap preparation, not the remaining global
metadata compilation. Aliases/classes, execution metadata, directories and
ordered dependency selection still require the remainder of the approved goal.
No Search, whole-task or maintenance acceptance is implied by this checkpoint.

Tests cover allocation-free reuse of published and already prepared private
sources, new containers despite a true root COW flag, coarse readiness,
optimized-out concrete postings, revival, observed traversal, legacy finalizers
and the cache codec. Full functional and race controls cover native rule
families, aliases, rollback, inspectors, renaming and concurrent searches.
Measurements and validation follow; the wider redesign remains active.

## Initial measurements under investigation

M1 Max, 64 GiB, darwin/arm64, Go1.27.3, GOMAXPROCS=4, 5M constraints,
patch16, 100 changed writes, three interleaved pairs. Before is 655165a;
after is the working-tree readiness change, identified by production-source
and frozen binary hashes in the local evidence pending archive. No concurrent
heavy jobs run during comparisons.

Isolated Upsert p50 is 13.107 / 12.583ms, allocation 10,455,762 / 6,286,666
B/op and 15,707 / 3,614 allocs/op. Correct cumulative-counter diagnostics at
100ms arrival spacing measure writer hold p50 2.228 / 1.376ms, p99
4.325 / 1.573ms and observed maximum 4.660 / 1.649ms. Writer wait p50 is
3.867 / 3.736ms and p99 is 6.291ms on both. Instrumented timings are separate
from public Search acceptance samples.

The first diagnostic overlay erroneously returned last-call durations while
the harness subtracts cumulative readings. Its wait/hold distributions are
invalid and remain separately preserved. Corrected overlays accumulate counters
and pass a contract test checking monotonicity and unchanged-batch behavior.
Only the corrected diagnostic figures above are usable.

Public kept-input Search p99 is 27.787 / 33.030ms at 25ms arrival spacing,
with 424.6 / 424.5 calls/s, and 17.826 / 19.399ms at 100ms spacing, with
490.6 / 489.0 calls/s. These apparent tail increases require longer interleaved
reproduction and profiles; they are not accepted or explained away by lower
allocation. Publication hold reduction alone is insufficient for completion.

An optional identical benchmark overlay releases all original rows except
copied patch rows and the probe ID, then performs two GCs before measurement.
It reports live fixture heap to verify release: about 307.46MB for either
revision. This is an additional control, preserving historical kept-input runs.
At 100ms arrivals its Search p99 is 9.175 / 8.126ms, observed maximum
14.176 / 13.264ms and throughput 523.7 / 523.4 calls/s. At 25ms arrivals
p99 is 20.972 / 13.107ms, but short idle controls differ substantially, so that
larger difference needs steady-state reproduction before attribution. Dropping
input also changes GC cadence; it does not by itself prove a specific GC cause.

Full functional tests pass (root 14.390s); full race passes (161.340s before a
mechanical helper extraction), final focused race passes (14.089s), lint reports
zero issues and changed executable-line coverage is 120/130 (92.31%). Uncovered
lines are legacy forwarding wrappers and the empty optional-interner helper
branch. The completed longer kept-input control uses 1,000 writes per process, three
interleaved pairs at 25ms arrival spacing. Search throughput is 410.2 / 443.1
calls/s; p99 is 29.360 / 28.836ms, p999 59.769 / 61.866ms and maximum
90.882 / 100.357ms. Upsert p50 is 18.874 / 17.826ms, p99 34.603 / 30.933ms.
The short-run p99 increase does not reproduce in this longer control, but
extreme tails remain noisy and broader Search acceptance is still open.

Whole-Index retained memory is 307,095,696 / 307,095,664 bytes for regular
input and 354,290,608 / 354,285,288 bytes for shuffled input. Both retain
1,489 logical postings and 40,152,508 concrete memberships. Differences of
32 / 5,320 bytes do not establish a meaningful memory change; the readiness
flag occupies padding in the previous source-cache value.

Focused allocation profiles identify about 431.95MB in aggregateOrderedItems
across the profiled benchmark lifecycle (100 timed writes plus harness calls),
including 411.57MB below the timed update loop. The principal path is Between
ordered mutation: unions allocate array and bitmap containers. This is detached
preparation before publication, rather than a Search-lock hold. Avoiding
unchanged aggregate reconstruction is the next concrete investigation.

Raw paired samples, exact source/binary hashes, commands and separated invalid
probe samples are archived in experiments/resource-updates/bitmap-readiness*.
Text profiles preserve attribution; original local binary profiles remain in
/tmp/ruleix-resource-evidence/readiness/profiles. They are evidence for this
checkpoint, not proof that all dirty-metadata or Search gates are complete.
