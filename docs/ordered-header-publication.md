# Ordered header publication

This step follows the native paged-storage checkpoint e9bfbb3 and the approved
[immutable publication plan](immutable-publication-plan.md). It removes shared
ordered-header writes during bitmap alias binding; it does not yet remove the
public Search RWMutex.

Interning first resolves each aggregate and posting into a local pointer. If the
canonical pointer is unchanged, no assignment or header copy occurs. A changed
aggregate first detaches the block-header array. A changed posting also detaches
that block's item-pointer slice and the affected item header. Unchanged payloads,
items and item slices retain identity. Packed singleton items have nil bitmap
pointers and retain their original first-item directory keys.

Search preparation similarly aliases a singleton block aggregate only when its
pointer actually differs from the only posting. It detaches the block headers
before that assignment. Preparing prefix/routing headers already replaces their
arrays rather than modifying old arrays. Bitmap ownership flags remain a separate
requirement: this change does not certify that repeating preparation on a
published payload is safe.

Tests pin an old header view while another goroutine interns the current view,
checking original aggregate/item pointers and ordered results. Separate tests
cover singleton aggregate rebinding and preservation of the header slice under
identity interning or repeated metadata preparation. The test preparation context
explicitly certifies old bitmap readiness; it does not call Roaring Clone again
on those published payloads.

Full tests pass (14.552s, root statement coverage 94.6%), targeted concurrent
race tests pass (2.311s), compatible Go 1.26/v2.12.2 lint reports zero issues,
and changed executable-line coverage is 35/35 (100%). Diff checks pass. The
preceding native-storage checkpoint passed the full race suite in 173.987s;
these changed header paths receive the new targeted concurrent race controls. No latency or memory
acceptance is claimed for this intermediate change. Native leaf snapshots,
bitmap-readiness provenance, atomic Search capture, shared query infrastructure
and the complete production-shaped comparisons remain required.
