# Reusing geographic Exact results in All

[Independent Exact levels](independent-levels.md) extend the single-directory and high-overlap admission rules below for mixed radii. This is the current policy for [shared radius postings](geo-postings.md).
The [equal-output House fixture](performance/house-measurements.md#house-radius)
preserves eligibility. The preceding experiment with unrelated profiles in
one home answers a different question about changing the audience.

## Build

A cell is a regular uint64 equality key. Its posting contains offsets into a
circle array. This lets several modifiers share a distance check. It also
limits the search to nearby shapes when a single modifier covers hundreds
of distant homes. A key hit alone cannot prove containment.

* Keep the existing admission checks for 64–16,384 logical IDs, at least
  two links per ID, representable offsets and low sampled overlap. The
  density probes choose physical plans only. Never discard an ID on the
  strength of a sample.
* Intern by center vector and squared chord radius. With L original links,
  U distinct circles and N IDs, stop when the unique circle array plus
  4 × (U + N + 4 + 2L) bytes exceeds 75% of the original circle storage.
  Include both compressed adjacency tables in this estimate. This replaces
  the minimum of eight links per shape. It leaves space for a directory
  and rounding. It is an estimate, not a hard cap on allocator bytes.
* Start with four RMS chord radii for L ≥ 8U and six for weaker sharing.
  Keep the existing precision floor and widening rules, at most 64 cells
  per shape and four on average. Stop building a compact directory above
  L/6 occupied keys. Use [bounded geographic plans](geo-cover.md) for the remaining compact plans.
* When interning fails, an All with up to eight children and a required
  point can still reuse a query. Try Exact separately, charging 128 bytes
  per reserved set, backing arrays, bitmap sizes, 256 bytes per bitmap
  and 4096 bytes of slack against the displaced BVH nodes. Otherwise
  use an immutable reuse-only descriptor and the selected access path. This
  descriptor cannot hold an index-specific partition. Standalone
  unshared geography keeps the ordinary planner.
* A disjoint equality partition requires 2–256 keys, exactly one posting
  per ID and complete coverage. Use the existing group anchor proof.
  Neither projection nor grouping depends on a particular schema.

## Search

Existing capability, wildcard, first-posting, short-batch and broad-cover
guards still apply. The spatial result is request-local. There is no
cross-request cache, lock, input reordering or new public option.

1. For a common valid point, compare coordinates directly, then project,
   look up, refine and expand once across the entire request. A bit per
   logical ID removes duplicates and restores first-insertion order.
   An empty set finishes immediately. Up to 16 IDs go through the ordinary
   typed residual masks. Above 16, use a proven partition when available.
2. On a mismatch, classify valid points in bounded windows of 512 offers,
   spanning four 128-row mask chunks. Keep a linked list of original row
   numbers per point. Scan up to eight keys, then seed a 1024-slot hash
   table. Compare both coordinates after hashing, normalize signed zero
   and exclude missing or invalid required points. The uniform probe can
   read a prefix twice. Spatial work runs once per class per window.
3. For each mixed class, split the ordered result by a proven partition
   once, skip empty buckets, then apply residuals independently. Otherwise
   pass ascending blocks of 64 IDs to the typed executor. All writes append
   to the original row. Different stores, intervals or other operands may
   change the result even at identical coordinates.

A mixed request above 512 can recompute a point in the next window. This
bounds per-call workspace without allocating a map proportional to input
size. Warm Search allocations below exclude caller-owned output growth.
Stack storage and pooled buffers are still real memory costs.

## Supporting evidence

See [shared geographic search measurements](performance/sharing-measurements.md) for the detailed record.
