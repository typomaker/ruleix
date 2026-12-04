# Paged storage census

The test-only `TestPagedStorageCensus` supplements whole-Index heap measurements.
It counts unique native and published ID pages, equality record pages and key
lookup group pages. Pointer identity deduplicates shared nodes, pages, ownership
tokens and read directories. Allocated slice capacities are measured separately
from logical lengths, including radix child/page directories, vector editors and
key lookup boxes. Private editors and their retained frozen roots are both
included, which matters when investigating failed-update cleanup.

ID read directories and separately allocated short-tail arrays have their own
counters. Full data pages shared by the read directory are counted once. The
published Index header is reported separately. Request pool and lazy iteration
scratch metrics describe one object's size; they do not claim to enumerate the
objects inside sync.Pool.

These are structural owned-byte counts. They exclude Go size-class rounding,
GC metadata, map bucket capacity, bitmap containers, user-owned key backing
storage and other parts of the compiled graph. Whole-Index retained heap and
released-input controls remain authoritative for the complete memory budget.
Do not add structural counts to heap totals that already include those objects.

Validation checks a 300-ID public build, native/published page sharing, exact
ID directory/tail sizes, privately edited plus pinned historical roots, excess
page capacity and deduplication on repeated traversal. Offset editors are covered
before freezing. The attached-index benchmark reports the census after its heap
sample; temporary traversal maps are not part of that retained-index sample.

## Five-million-ID retained control

Three interleaved pairs of flat 0997375 and the frozen recordunique trial,
Go 1.27.3, M1 Max, GOMAXPROCS=4, GOGC=100, default GOMEMLIMIT. Run one exact
`BenchmarkResourceAttachedIndex/5000000/regular` leaf with `-benchtime=1x`.
Raw results, commands and source hashes are in
[record-retained-5m](experiments/atomic-publication/record-retained-5m/).
Two forced collections precede each retained delta; fixture input remains alive.

| Median | Flat | Immutable trial |
| --- | ---: | ---: |
| Retained Index bytes | 307,141,440 | 308,073,312 |
| Build seconds | 9.931 | 10.111 |
| Build allocated bytes | 5,769,432,360 | 5,424,619,032 |

The retained increase is 931,872 bytes (0.3034%). This is a whole-Index heap
measurement, not the input-kept process heap. Build timing is descriptive;
its cause is not established by these samples. Both versions contain 5M unique
external IDs, 40,152,508 concrete memberships and 1,489 logical postings.

The trial's unique ID data capacity equals its logical length: 5M entries and
80,000,000 bytes. It has 19,532 ID page headers (625,024 bytes), 312 radix node
headers (17,472 bytes), 158,744 directory bytes, a 156,256-byte read directory,
and one 4,096-byte read tail. Equality record capacity is 880 entries (42,240
bytes), with 755 logical records. The actual record size is 48 bytes.
This fixture has only 536 customer UUID keys and 179 store UUID keys: it cannot
stand in for a five-million-key dictionary memory control.

Offset groups have capacity 174 versus length 168 (29,232 bytes), with three
page headers and three node headers. There is no large equality record read
directory on this fixture. Structural totals exclude allocator rounding and
other graph objects as described above; do not add them to the heap delta.
Peak memory, historical-version reclamation and released-input latency remain
separate gates.

The subsequent adaptive small-map trial reports unique native-map counts,
entries and logical key/value bytes separately, deduplicating map identity
between the native and published boxes. It does not infer bucket capacity or
allocator overhead from logical entries. The whole-Index heap delta remains
the authority for that cost. Inline page headers are counted by full directory
capacity and shared value arrays by data identity, as in the vector correction.

Three interleaved flat/adaptive retained pairs subsequently measure307,146,712
versus308,020,712 bytes (+874,000,0.2846%). This includes inline page headers,
small native offset maps and the32-record directory threshold. The ID directory
now contains2,488 child-pointer bytes; inline page-header capacity is625,024
bytes. Three native maps contain749 logical keys (14,980 key/value bytes before
bucket overhead). Record read tails add24,576 bytes; their directories add40.
Whole heap includes allocator effects; these structural numbers are not added
to it. Initial fill (empty Build, Upsert and Sync together) is10.015/10.116s,
5,769,432,392/5,424,825,768 allocated bytes. This is not empty Build latency.

## Five-million-key dictionary control

The frozen adaptiveoffsets binary measures native Go maps and paged dictionaries
separately, uint64 and16-byte UUID keys,5M unique keys each. Three interleaved
exact-leaf process pairs per type; GOMAXPROCS=4,GOGC=100,default GOMEMLIMIT,
`-benchtime=1x -benchmem`. Retained deltas follow two collections and include
allocator effects; temporary census follows the heap sample.
[Exact commands, source identity and samples](experiments/atomic-publication/adaptive-dictionary-storage/).

| Retained dictionary bytes | Native | Paged |
| --- | ---: | ---: |
| uint64 | 151,328,056 | 111,863,688 |
| UUID | 178,590,920 | 201,517,064 |

The UUID table retains about12.84% more than the native control. The production
0.2846% whole-Index result must not be generalized to this unique-key layout.
Paged UUID backing capacity is176,160,768 bytes; its complete retained heap is
201,517,064 bytes. The4,096 full256-group data pages each contain43,008 bytes,
so allocator page rounding is a specific remaining investigation. The uint64
backing capacity is109,051,904 bytes. Neither structural size nor a presumed
allocator mechanism replaces matched heap profiles or a measured correction.
No universal retained-byte bound is claimed from the production fixture alone.


Final integrated two-pair whole-Index control measures307,144,108/308,015,640
bytes (+871,532,+0.2838%). After128 actual256-ID publications and collections,
final heap is308,050,628 bytes with no historical growth. Ordinary observed
extra peak is0.540/0.897/6.114MB for patches1/16/256. These do not bound global
maintenance: sampled compaction with readers and1.717GB input-kept initial heap
has2.545GB median observed extra heap versus1.693GB for flat. Data sharing
prevents a permanent full Index clone; temporary work/GC headroom and active
versions can still be large. [Final protocols and raw measurements](atomic-publication-validation.md).
