# Direct native ordered search

This experiment follows the rejected [bitmap adapter](ordered-small-postings.md).
The new consumer reads small postings directly rather than rebuilding each leaf
as a temporary Roaring bitmap. Public Build and Search signatures stay unchanged.
External IDs and user values retain their existing canonical storage.

## Representation and activation

Eligible leaves contain 1–8 internal slots. A native block stores packed leaf
descriptors, a contiguous slot pool, sorted block IDs, and a byte column mapping
those IDs to logical value positions. Singletons are embedded in descriptors.
The existing immutable Roaring block/range aggregates remain available.

Ranges additionally require monotonically ordered, disjoint ID intervals within
one block. Prefix counts then select the native boundary interval without sorting
or scanning the entire block. Ascending and descending input orders qualify.
CompareBy currently qualifies only when one stored operator is used. EQ does not
require monotonic intervals; mixed-operator nodes retain their released storage.
Blocks containing larger leaves or repeated IDs in different values stay Roaring.
Repeated IDs across blocks, fields, operators, and wildcard sources remain valid.

A build-local cost gate counts an interned bitmap as released only when every
registered owner participates. It charges native directories, descriptors, slots,
position/prefix columns, and optional small wildcard slots, with 12.5% headroom.
Heavily shared or sparse layouts can therefore retain Roaring automatically.
No per-item map or copy of user payloads is retained.

Packing happens after interning, physical preparation, and the existing Between
specializations. Unsupported direct-ID composites and inspected indexes retain
their previous representation. Between's internal ordered indexes are unchanged.
Lossy precision and outward-rounded EQ lookup remain independent of storage.

## Consumers

- Pure EQ emits a singleton or sorted list directly into the caller's result.
  Comparator-based leaf caches occupy the existing node-cache slot.
- Small wildcard lists merge with native IDs directly. Larger wildcard bitmaps
  remain immutable sources in the ordered result merge.
- Standalone ranges combine ready Roaring aggregates with a native boundary
  slice. Whole bitmap chunks use the existing ManyIterator approach; boundary
  slots merge in canonical first-insertion order with duplicate suppression.
- Selections of at most eight IDs collect ready sources and native leaves into
  bounded stack storage. No intermediate bitmap is built for that selection.
- All retains its existing ranking, learned order, equality-class handling, and
  broad intersection kernel. Its small-candidate path consumes native IDs,
  validates remaining predicates directly, and applies exclusions.
- Broad/repeated batches retain the existing Local result cache. Standalone
  cache hits emit the ready result directly and estimate cardinality only on a
  miss. Where that
  bitmap executor needs a boundary, it projects a ready aggregate using position
  information and RemoveRange; it does not reconstruct individual native leaves
  using Add or AddMany. Native candidate filters retain AndAny.

Every path preserves first-insertion order, ID uniqueness, destination prefixes,
and the Search boolean contract. Build keeps exclusions under All so standalone
native emission does not need a separate exclusion executor.

Native caches clear query values and borrowed index references at close. Their
reusable buffers live in weak sync.Pool storage, allowing GC to release them;
closed contexts do not pin a permanently enlarged cache array. Cache entries
store only posting-specific data; wildcard sources belong to their rule. Narrow
All consumes a 40-byte posting view rather than a 72-byte wildcard-capable
candidate. Its remaining-operand scratch also keeps wildcard pointers separately.

## Investigations

The initial direct implementation made ordered search faster but allocated a
480-byte plan through an interface. Returning plans by value removed that object.
A separate 1 KiB iterator buffer was also moved away from bounded candidate paths.
The final All integration reuses the established planner rather than maintaining
an independent ranking algorithm. Native cache hits preserve its warm choice to
skip redundant equality-class lookups.

Broad compatibility paths initially built a separate main bitmap and copied it
into the result. Writing aggregates into the existing destination removed that
extra union. Consecutive rejected positions are removed as ranges; monotonic
boundaries use their selected ID bounds directly. Empty candidate unions clear
the destination explicitly because Roaring AndAny with zero arguments is a no-op.

Mixed-operator and scattered-range prototypes were faster in several controls
but increased allocated bytes. Paired profiles localized the additional work to
array-container union/growth and boundary projection. Bulk processing, existing
batch caches, grouped removal, destination reuse, and AndAny preservation were
measured before selecting the narrower automatic activation policy above. This
is not evidence against a future consumer for those layouts; they keep the
released representation in this implementation.

The long-batch dispatch initially estimated cardinality before every cache
lookup. Paired profiles attribute 380ms of the recorded intermediate CPU sample
to that new call site. The final dispatch consults the cache first and emits its
ready bitmap directly, avoiding the additional estimate and result-bitmap copy.
The profile series named RangeBatch also includes AllRange and ShuffledRange
because its Go benchmark component expression matched suffixes; raw outputs
name all cohorts. Final focused profiles use anchored components.

Cold-context diagnostics found another cost: cached candidates repeated a
rule's wildcard pointer and ID slice. Keeping only posting-specific fields
reduces an int-keyed entry from 88 to 56 bytes. At seven keys, Go's growing-array
size classes account for the measured 544-byte reduction (2,185 to 1,641 B/op).
The baseline uses 1,945 B/op. These are context-lifecycle diagnostics, not steady
public Search timings. One, two, three, four, seven, eight and 100-key controls
also check open/closed retention across two GCs.

The first compact-cache follow-up reconstructed a full candidate on every hit.
Matched profiles localize the extra work to that return site (350ms/510ms flat
in the EQ/aliased controls). A pointer receiver and direct scalar cardinality
calculation fixed the alias penalty but left repeated singleton All 9.3% slower.
The final All consumer returns only the contiguous posting view. Interleaved
one-second controls then measured 18.281 to 17.389 us for singleton All and
24.109 to 18.882 us for aliased singleton All, with 13 to 4 allocations each.
The lean 56-byte cache entry and its collected-context savings are preserved.

## Matched checkpoint results

On Apple M1 Max, Go 1.27.3, GOMAXPROCS=1, baseline `ca9231c` versus
checkpoint `3398ae5`, medians of three A-B-B-A-A-B samples show:

| Workload | Baseline | Native | Search allocation change |
| --- | ---: | ---: | --- |
| CompareBy EQ, 8 slots, one condition | 218.0 ns | 192.6 ns | 0 to 0 |
| EQ, 8 slots, 100 repeated conditions | 8.67 us | 4.75 us | 9 to 0 |
| All with two native EQ operands, 8 slots, 100 repeated conditions | 85.82 us | 38.03 us | 13 to 4 |
| Ordered range, 8 slots, full 4,096-query cycles | 115.26 us | 109.29 us | 11 to 7 |

The first row uses the prior task's standalone control; the other EQ rows use
the new consumer matrix. They have different fixture sizes and query streams.
The matrix uses 200ms per sample; the standalone EQ uses one million calls and
range controls use fixed full query cycles. Raw observations are archived.
These are checkpoint observations; subsequent allocation/dispatch follow-ups
are recorded separately rather than silently attributed to the same binary.

Collected index heap for 4,096 values with eight slots per EQ leaf fell from
1,283,858 to 965,491 bytes (24.8%). Sorted ordered leaves fell from 1,182,267 to
872,677 bytes (26.2%). Singleton savings are larger. Build performs extra
ownership accounting and packing: the EQ-eight Build control allocates
6.69 to 7.32 MB and 67,912 to 68,348 objects. That is cumulative allocation,
not peak RSS; no reduction in peak Build RSS is claimed.

The production-shaped control has large CompareBy postings and does not activate
this representation. Treat its timing variation as a negative control rather
than an optimization claim. Retained index memory at five million rows remains
about 130.4 MB. The high-cardinality native control instead uses five million
distinct EQ values, and must be read as a different synthetic distribution.
For that packing checkpoint, collected heap is 980,509,832 to 335,512,672 bytes
(65.8% lower), Search is 1,360 to 1,071.5 ns/op with zero allocations, and Build
is 110.20 to 114.67 seconds. Cumulative Build allocation is 3.304 to 3.691 GB
(+11.7%). A-B-B-A scale samples use one Build/retained operation and one million
Search calls. Later changes are query-cache/All consumers, not a new packing
algorithm; those historical scale timings are not relabeled as final timings.

## Final search controls and decision

The final production checkpoint is `0ad967adc8a8c5126be5bf8f82c9d67474445b3c`.
Against `ca9231c`, three A-B-B-A-A-B samples measured:

| Final control | Baseline | Native | Allocations |
| --- | ---: | ---: | ---: |
| Standalone EQ, eight slots, one million calls | 221.2 ns | 181.0 ns | 0 / 0 |
| Ordered, eight slots, fixed 4,096-query cycles | 120.97 us | 110.29 us | 11 / 7 |
| Range, singleton leaves, 100 repeated conditions, 1s | 166.44 us | 150.71 us | 72 / 51 |
| CompareBy GTE, same batch shape, 1s | 168.55 us | 149.44 us | 72 / 51 |

The full 156-cell screen covers all fixture shapes and request modes. Its review
signals are retained rather than deleted. Repeating each signal with version
interleaving inside that cohort (1s samples) removed the apparent regressions in
unpacked EQ, skewed wildcard, mixed-operator and large-range controls. For example,
AllEQ-32 measured 810.4/811.1 ns, wide singleton All 1,412/1,342 ns, and repeated
wide All 45.549/44.518 us. Allocation counts matched on unconverted controls.
Adaptive short-run large-range counts occasionally differed by one allocation;
longer paired runs matched (1,140/1,140 and 1,746/1,746 for the two AllRange-32
modes). One large-range timing pair varied by +3.9%, with overlapping samples and
the opposite direction in the matrix; it does not establish a sustained change.
Small timing differences remain inconclusive on this shared host.

Cold-context diagnostics confirm 1/2/3/4/7/8/100-key traffic. Seven-key allocation
is 1,945/1,641 bytes, with 49/13 allocations. Open context heap is 1,520/976 bytes;
closed heap is 519/455 bytes. At 100 keys, open heap is 15,256/976 bytes.

Accept direct execution for the automatically eligible layouts above. This
replaces the earlier per-leaf bitmap adapter with actual native consumers;
large postings, unsupported layouts and Between keep their existing storage.
Packing saves retained memory and eligible controls improve Search, while the
matched investigations found no sustained Search regression. The extra Build
allocation/work is retained as the measured cost of ownership accounting and
packing. No production-wide speed or memory claim follows from the synthetic
rare-value controls, and no lower peak Build RSS is claimed.

## Evidence

Exact revisions, source/binary hashes, commands, matched measurements, profiles,
large-index controls, coverage, and final verification are maintained in the
[experiment directory](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/native-ordered-search/README.md).
