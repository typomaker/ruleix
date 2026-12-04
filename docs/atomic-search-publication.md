# Atomic Search publication candidate

The owner-approved [architecture amendment](immutable-publication-plan.md)
replaces the common Search RWMutex with immutable shared versions. This candidate
integrates publication into the public Build/Upsert/Sync and Search paths; it is
not acceptance of the complete performance/memory goal.

## Publication and capture

Build prepares an empty native index and publishes its first read view. Each
successful changed update completes validation, policy fitting, bitmap readiness
and search compilation before publishing a new view with atomic.Pointer.Store.
Errors keep the previous published pointer and generation. Writer serialization
and native bookkeeping remain with the owner. Native registry owners are not
replaced by cloned query leaves: dirty-source/class certificates still identify
the actual native components.

Search validates the outer slices and handles an empty batch before loading one
published pointer. Every query and result in that call uses the same captured
view. It does not reload the owner's newer version during planning, exclusions,
materialization or context cleanup, and does not acquire the writer's RWMutex.
An already-started Search can finish on the previous version after an update
returns. Standard scratch pools, allocation and GC retain their own synchronization;
this is removal of Search's writer-lock dependency, not a formal progress
claim for every runtime operation used by Search.

## Immutable graph and shared data

One capture memo covers plain/observed roots, execution descriptors, planning and
query-key capabilities, strict equality antonyms, exclusions and Inspector wrappers.
All of their rule edges bind to captured leaves, preserving physical aliases.
Finished All compilation scopes have immutable bitmap-ID tables; their providers
are rebound. Between compact/small-bound arrays share immutable storage. Pending
adaptive writer callbacks and ordered build/recycling state are not retained by
query leaves. An Index read header is constructed field by field; used mutexes
and sync.Pool values are never copied.

External IDs and equality keys/postings use frozen paged roots. Writers copy only
touched paths/pages and changed payloads, with existing coarse maintenance paths
handled separately. Ordered read views mark shared arrays so fitting cannot
clear/recycle a reader's headers. Canonical and native readiness certificates
prevent ownership-flag writes to published Roaring objects. There is no retained
raw constraint list or permanent second user-key dictionary.

Read views share their owner's plain/observed context pools and telemetry sampling
counter. Closing a context clears query results/plans, posting references and its
Index handle before returning scratch to the owner's pool. Versions do not retain
previous-version links. Active queries can retain changed old pages/payloads;
large updates and compaction can overlap substantial old/new state, so no universal
near-1x peak-memory bound is claimed.

## Verification

A controlled getter pauses Search after capture. Upsert completes and publishes
while that getter remains paused; after release, both conditions still return
results from the old version. Another check verifies validation errors preserve
the published pointer and generation.

Pinned-view tests cover all public rule families, strict complements, observed
physical aliases, exclusions, root observation, small Between bounds and Lossy
variants. A native writer deletes, compacts, inserts and clears while an old view
continues searching its original data. Context tests verify shared pools and the
64th/65th sampling transition across captures. A GC check keeps the actual recycled
context strongly alive and verifies it retains neither the old compiled root nor
its equality leaf. The first race-control fixture accidentally read mutable
native diagnostic fields to choose observation mode; it was corrected to read the
captured view before the final successful checks.

Full normal tests pass (13.743s, root statement coverage 94.8%); changed
executable-line coverage is 155/160 (96.88%). Compatible Go 1.26/v2.12.2 lint
reports zero issues. The controlled publication/error tests pass (2.038s).
The full race suite passes (175.219s for the root package). These are verification
results, not comparable performance measurements.

## Remaining acceptance work

Freeze the candidate and compare it interleaved with the native paged RWMutex
parent 424527a and the flat RWMutex baseline 0997375, retaining the original
dd85351 controls. At 5M constraints measure patches 1/16/256 including replacement,
deletion and unchanged data; public Search distributions/throughput and isolated
paths; writer time; actual metadata, retained/peak memory and history reclamation.
Update probes that previously attributed RLock intervals: public Search no longer
has that interval. Profile adverse signals on matched binaries and mitigate them
before acceptance. Persistent lookup/build cost signals and remaining global
writer preparation must not be hidden by this functional milestone.

## Final native metadata before freezing

A follow-up to b4f43c7 moves the update store from compilation to the final
successful writer fence, after posting-handle installation. Build publishes after
its own final setup. Errors and unchanged update shortcuts do not cross that
fence. Maintenance after publication edits only writer directories/caches and
inverse columns, not Search record pages. Freezing before assigning new handles
would unnecessarily detach pages that had just been exposed to readers, notably
after a large initial Upsert.

Equality interning now resolves into a local record and writes the paged record
only when the bitmap pointer or source ID changes. Class assignment likewise
writes only a changed class. A no-op Sync can enumerate/rebuild bookkeeping
without copying identical record pages. An explicit single-/two-owner test checks
published/native handle agreement, closed editors, shared record roots, and
record-root identity across the no-op synchronization. This is a structural
memory check, not a measured retained-byte or latency claim.

Follow-up full normal tests pass (14.664s, 94.8% root statement coverage), the
publication/pinned-view race controls pass (2.710s), compatible lint reports zero
issues and changed executable-line coverage is 30/30 (100%). The public atomic
protocol's preceding complete race suite passed in 175.219s. Broader performance
and memory acceptance is still pending.

The [public API pilot](atomic-publication-pilot.md) records the first balanced
production contention comparison and isolated Search regressions, with matched
profiles. Performance acceptance remains open while materialization is corrected.

The history reclamation test now exercises 128 actual Upsert publications and
Sync compaction with the Index owner and every borrowed/recycled pool kept
strongly alive. After two collections, all 129 weak historical view pointers
are cleared and only the 16 refreshed IDs remain live. This supplements the
older manual-graph/context check; it does not replace large-fixture peak and
retained-heap history measurements. Focused checks pass (1.941s).

The adaptive-offset and inline-page working correction passes full normal
coverage15.214s (root94.8%), full race176.080s, compatible Go1.26 lint with
zero issues, and changed executable-line coverage156/158 (98.73%). Those checks
verify correctness/synchronization and do not close the open Search-tail or
memory/maintenance performance gates.

One-query cold-source correction: full functional coverage15.454s/root94.8%,
changed lines163/165 (98.79%), lint0, focused race5.028s (count3). The matched
three-pair released-input control reduces Search p99 from7.078 to2.163ms.
Profiles and broader acceptance remain separate; this is a measured checkpoint.


Final integrated validation passes all functional packages (root94.9% statement
coverage), full race178.674s, compatible lint0 and cumulative changed executable
lines3,694/3,796=97.31% from dd85351. The small public-batch regression is
corrected; all18 public leaves improve versus flat0997375, and all9 production
update-reader p99 cases improve at5M. Retained Index grows0.2838%; collected
history does not grow after128 publications. Global compaction can require
substantially more temporary heap with available readers; the accepted trial
makes no universal near1x peak claim. [Exact final controls](atomic-publication-validation.md).
