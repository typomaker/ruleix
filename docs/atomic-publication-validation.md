# Immutable publication: final validation controls

Baseline clarification: this report's+0.2838% retained-index figure compares
with mutable0997375. The later [v0.10.1 release/full-rebuild comparison](release-sync-comparison.md)
finds materially higher current retained RAM and slower complete refresh; it
must be consulted before interpreting this as a release-relative memory saving.

This report separates final candidate evidence from the earlier architecture
checkpoints. The approved scope is in [the plan](immutable-publication-plan.md).
The baseline is flat0997375; finaltrial is the frozen working candidate based
on2ecdac3, including bounded flat IDs, borrowed read access and bounded dense
Between unions. Full functional, race, lint, changed-line and source-reconstruction checks
pass; the measured global-maintenance memory trade-off is recorded below.

Exact source manifests, source reconstruction patches, commands and samples
are archived under [atomic-publication experiments](experiments/atomic-publication/).
Go1.27.3, Darwin/arm64, M1 Max64GB, default memory limit; every timed child runs
alone without builds, tests, lint, analysis or another timed process.

## Public Search and ordinary updates

Three balanced500ms rounds, GOMAXPROCS=1/GOGC=100, cover18 public leaves.
Every final leaf improves over flat. Composite100 changes4.074 to1.198ms;
Lossy1003.718 to0.852ms. Allocation counts are unchanged or lower.
[Public evidence and matched profiles](atomic-dictionary-search.md).

The full5M released-input update matrix uses three balanced pairs, patches
1/16/256, changed/unchanged/deletion cycles, isolated/three-reader modes,
100 updates per leaf and25ms intervals. All nine reader leaves improve p99
and throughput:2.228–2.818ms versus7.078–12.059ms,2.76–3.28times calls/s.
[Full table](atomic-released-input-controls.md).

Two additional balanced pairs keep the input live, use patch16 actual changes,
three readers,25ms intervals and500 updates per process. Median run metrics:

| Metric | Flat | Final |
| --- | ---: | ---: |
| Search p50 us | 5,767 | 1,802 |
| Search p99 us | 18,088 | 2,097.5 |
| Search p999 us | 33,030 | 4,358.5 |
| Search calls/s | 488.35 | 1,652 |
| Run maximum Search us | 38,016 | 21,332.5 |
| Upsert p50 us | 5,112 | 1,032 |
| Upsert p99 us | 12,059 | 15,466.5 |

Writer-tail improvement is not universal; readers no longer wait for that writer
interval. Maxima describe unequal Search sample counts, not a latency ceiling.
[Kept-input raw controls](experiments/atomic-publication/final-input-kept-changed16/).

A previous-candidate check uses frozen coldsource and finaltrial,5M released
input, patch256 unchanged,250 updates and two balanced pairs. Both have median
p99=2,195.5us. Cold/final p50=1,769/1,802us (one histogram bucket), throughput
1,679/1,664 calls/s, run maxima5,488.5/5,224us. This short control does not
establish exact equality of every cost or an extreme-tail bound.
[Raw previous-candidate control](experiments/atomic-publication/final-vs-cold-unchanged/).

## Search without writers

Two balanced pairs per shape, GOMAXPROCS=4/GOGC=100, fresh5M indexes and a
two-second three-reader window. Setup and two collections precede each window.
Input-kept and released-input modes use the same public Search query/results.

| Regular shape | Flat p99 us | Final us | Flat/final calls/s |
| --- | ---: | ---: | ---: |
| Kept input | 10,354.5 | 1,933.5 | 511.1/1,678.5 |
| Released input | 7,209 | 2,163 | 532.3/1,679 |

Released bytes/call fall4,022,688 to430,159. This is measured across the whole
reader window. The production fixture has much less query allocation after
cold-source filtering; retained context behavior is checked independently.
[Reader-only raw controls](experiments/atomic-publication/final-search-only/).

The same controls with PCG(17,29) shuffled input also improve:

| Shuffled shape | Flat p99 us | Final us | Flat/final calls/s |
| --- | ---: | ---: | ---: |
| Kept input | 29,229 | 3,440.5 | 353.25/989.75 |
| Released input | 9,699.5 | 4,391 | 383.7/982.5 |

Released bytes/call fall4,253,454.5 to701,315.5.
[Shuffled raw controls](experiments/atomic-publication/final-search-only-shuffled/).

## Retained and observed peak memory

Two balanced pairs measure complete Index heap delta after two collections,
keeping fixture input live. Flat/final retained bytes307,144,108/308,015,640:
+871,532 bytes or+0.2838%. Census records5M ID values (80MB),40,152,508 concrete
memberships and1,489 logical postings. Native/published header graphs share
paged data rather than retaining a complete second user-data representation.
[Raw whole-Index controls](experiments/atomic-publication/final-retained/).

Initial fill (empty Build+Upsert+Sync together) changes9.945 to10.517seconds;
allocation5,769,432,376 to5,424,863,872 bytes. This is not empty Build latency.
The measured fill-time cost is profiled separately before acceptance.

Two balanced memory-only pairs sample heap around one changed Upsert per leaf,
with forced collections before each operation and input held live:

| Patch | Flat observed extra bytes | Final bytes |
| --- | ---: | ---: |
| 1 | 463,992 | 539,736 |
| 16 | 812,272 | 897,088 |
| 256 | 5,672,968 | 6,113,528 |

These are observed samples, not upper bounds or concurrent-reader latency
measurements. The extra COW/publication allocation is visible; it is far smaller
than a complete second307MB Index on these small updates.
[Peak-control raw results](experiments/atomic-publication/final-refresh-peak/).

## Explicit maintenance and history

Two balanced pairs use identical benchmark-only overlays over flat0997375 and
finaltrial, GOMAXPROCS=4/GOGC=100,1x per exact leaf. Sync uses5M original IDs
plus probe; compaction retires60% and verifies2,000,001 live slots. Precision
maintenance uses4,096 IDs and verifies a changed Lossy component.

| With three readers | Flat Search p99 us | Final us | Flat/final run maximum us |
| --- | ---: | ---: | ---: |
| Sync, no retirement | 59,244.5 | 2,818 | 58,366/2,796.5 |
| Sync, retire256 | 29,884.5 | 2,720 | 80,571/3,893.5 |
| Sync, compaction | 25,428 | 3,703 | 934,388.5/27,710 |
| Lossy precision change | 430.1 | 7.679 | 3,203,366/4,270.5 |

Isolated compaction takes1.507/2.013seconds; with readers1.588/2.276seconds.
Lossy isolated takes3.238/3.269seconds, with readers3.214/3.465seconds.
Maintenance writer time does not universally improve; Search remains available.
The few baseline blocked calls can exceed p99: Lossy p999 is3.221seconds,
final60.93us. Short maintenance windows and unequal sample counts are not
universal percentile bounds. Every result/recall, generation retirement,
precision-change and slot-count invariant passes.
[Protocol](atomic-maintenance-controls.md) and
[matched raw maintenance controls](experiments/atomic-publication/final-maintenance/).

A separate memory-only control releases input and performs128 actual changed
256-ID publications with three validated readers, followed by two collections.
Flat/final final heaps307,134,448/308,050,628 bytes; retained changes
-436,120/-393,948 bytes. No accumulated historical growth is observed.
Observed extra peaks320,280,332/303,029,924 bytes illustrate normal temporary
heap/GC headroom; sharing versions does not promise a permanently near1x heap.
These sampled runs must not supply ordinary Search latency claims. The separate
129-weak-view test proves old roots collectible with the owner and pools alive.
[History memory raw controls](experiments/atomic-publication/final-history-memory/).

The initial four unique-key controls at5M use two balanced process pairs,
GOMAXPROCS=1/GOGC=100 and1s per leaf, with zero allocations on all paths.
Uint64 hot60.605/21.345ns, stride400/203.35ns; UUID hot72.56/29.98ns.
UUID stride424.05/424.5ns is a small adverse median across variable runs;
a longer exact-leaf repeat is required before classifying it or claiming parity.
[Initial raw unique-key controls](experiments/atomic-publication/final-unique5m/).

The exact UUID-stride repeat uses three balanced2s pairs on the same frozen
binaries. Flat samples418.6/423.6/411.9ns, final406.0/413.1/397.5ns: every pair
improves, median418.6/406ns (-3.0%), zero allocations. The initial small adverse
signal does not reproduce; it is not classified as an established regression.
[Exact repeat samples](experiments/atomic-publication/final-uuid-stride-repeat/).

## Global maintenance memory and load cost

Separate memory-only ABBA controls enable RULEIX_MAINTENANCE_MEMORY=1 and
sample heap before/during/after compaction or precision fitting, with two
collections before and after. Sampling perturbs scheduling and these runs do
not provide ordinary latency claims. Compaction keeps the original input live:
before-heap is approximately1.717GB on both versions.

| Operation | Flat observed extra bytes | Final bytes |
| --- | ---: | ---: |
| Compaction, isolated | 180,935,624 | 261,741,752 |
| Compaction, three readers | 1,693,357,504 | 2,544,845,344 |
| Precision, isolated | 11,696,964 | 12,271,224 |
| Precision, three readers | 12,257,308 | 15,035,136 |

Compaction after-heap is1,637,202,188/1,639,547,352 bytes with readers; both
release approximately78–80MB after collections. Candidate compaction-reader
extra peak ranges2.155–2.934GB across the two runs. This is a material temporary
heap cost of the available-reader/global-maintenance scenario. Greater completed
Search work, different writer allocation and GC headroom coexist; these samples
do not conclusively attribute the peak difference to one mechanism. There is
no universal near1x heap promise, especially for full compaction or large
updates. Ordinary small-update peaks and collected historical retention are
separate, much smaller controls. No permanent full Index/user-data clone is
introduced; old active views can overlap changed data until GC reclamation.
[Memory-only raw controls](experiments/atomic-publication/final-maintenance-memory/).

Matched initial-load ABBA CPU and allocation profiles use the original flat and
finaltrial binaries,5M regular fixture,1x,GOMAXPROCS=4/GOGC=100,512KiB allocation
sampling. New paged ID-editor work is visible: in the first candidate profile,
vectorEditor.Set has0.29seconds cumulative, including0.23seconds clearing on
growth paths; growVectorSlice ID allocation is164.07MiB. Flat Upsert's own
allocation754.88MiB changes to340.49MiB plus the new paged growth allocation;
these sampled stacks are not the complete unprofiled byte totals. They identify
added page-management work and changed allocation, without attributing every
millisecond of the measured5.75% fill-time difference to one stack.

The initial-load cost is accepted under the owner's explicit Search-pause
priority: the complete fill changes9.945/10.517seconds, retained Index grows
0.2838%, allocation falls5.769/5.425GB, and measured Search tails/throughput
improve materially. This is a scoped trade-off, not a claim that Build, Upsert
or global maintenance are universally faster.
[Matched CPU/allocation reports](experiments/atomic-publication/final-load-profiles/).

## Final checks

Full functional coverage passes (root14.301seconds,94.9% statement coverage).
Cumulative changed executable-line coverage from dd85351 is3,694/3,796=97.31%.
All20 frozen source variants reconstruct with matching complete root-file
inventory and bytes. Full race passes178.674seconds (all packages); compatible
Go1.26 lint reports zero issues. A benchmark-only lint correction adds explicit
KeepAlive calls for the already-nil construction slices, preserving their
release before GC; post-correction full tests pass14.535seconds and lint is
clean. No production executable change follows the coverage/race runs.
All changed/new files comply with the500-line limit, git diff --check passes,
and the59 unrelated staged Roaring paths remain intact. Performance manifests
preserve the exact pre-comment/lint benchmark snapshots rather than silently
claiming they contain later source-only corrections.

The implementation meets the approved ordinary-update Search and retained-data
criteria against the RWMutex baseline. Initial-load and global-maintenance
costs remain explicit trade-offs: no claim of universal near1x peak heap or
uniformly faster writer/maintenance latency is made.
