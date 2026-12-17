# Independent Exact levels for WithinRadiusBy

[Shared search](shared-geo-search.md) can assign each physical circle to
one of several independent directories or a short Direct list. A large
delivery area no longer forces every small circle into a coarse cell.
As with CompareBy operators, the query visits each populated group and
unions the results. There is no parent lookup or inherited posting.

On the [House sweep](performance/level-measurements.md#seven-way-comparison), balanced radii cut mean
latency from 321 to 117 µs per 100 offers. The previous plan repeatedly
walked circles by modifier. Forced shared BVH already brought it to 126 µs.
At 30 m the same single directory remains in use. For the 30/300/3,000 m
mix the reduction in checks is much larger than the end-to-end gain.

## Query and storage

* Use the two Cartesian axes orthogonal to the largest aggregate absolute
  component. Map the point once to positive integer coordinates at the
  finest subcell resolution. Right shifts give every coarser coordinate.
  Each directory has its own bounds and cell origin.
* Exact here describes **cell equality**. The previous single directory
  uses the general uint64 equality index. Independent levels use the
  dense array or open-addressed full-key lookup from [geoGrid](geo-grid.md)
  with contiguous shape offsets and conservative 4 × 4 subcell masks.
  Build covers the whole projected box, with outward rounding. Replication
  across cells of the same level is possible. A point probes just one.
* Check each survivor with the original signed chord predicate before
  expanding its owners. This ensures that sharing and point reuse need
  only one check per physical circle. Caps represented by the antipodal
  predicate always use Direct in a level plan. A failed plan can use BVH.
  The shared ID set deduplicates results and restores insertion order.
  Existing All order, scalar ID checks, wildcard handling, batch grouping,
  append semantics and public getters are unchanged.
* When interning succeeds, use 16-bit owner IDs only within the existing
  16,384-ID adaptive limit. Keep the reverse shape offsets and count those
  edges for cardinality estimates. No per-request center cache is required.

## Admission at Build

1. Preserve the previous shared-posting eligibility and single-cell plan
   as a fallback. Only try levels from 128 physical circles, a chord range
   of at least 8× and a largest radius at least 8× the median bucket
   (powers of two, floor 2⁻²⁶). An antipodal cap counts as unbounded.
   Reconsider dense coverage only for reusable All requests with at least
   eight links per ID and 32× spread above the median bucket. Restore the
   original circles when that trial fails. The broad overlap guard remains.
2. Start at six times the median bucket and double up to 96 times to
   satisfy space constraints. Use six possible widths with ratio 4,
   or 8 above 1,024×. Assign to the finest width covering the diameter.
   Move groups above the finest with up to eight members to Direct. Merge
   groups of 9–31 into an occupied adjacent coarser level when possible.
   Skip empty directories and reject more than 32 Direct circles.
3. Charge directory slots, keys, references, headers and Direct capacity.
   Limit references to four per shape on average within each level. Use
   75% of the estimated BVH node bytes or, for a replaced interned index,
   48 bytes per allocated equality set plus two bytes per shape. Credit
   two bytes per narrowed owner. Retry with reusable temporary groups
   and circle storage. Failed attempts never enter the published index.
4. Against an existing single directory, sample 32 evenly spaced stored
   centers. Require fewer estimated checks after charging eight checks
   per extra lookup, one per Direct entry, one per mask survivor and
   one per four references per lookup. This is a cost estimate, never a
   membership test. A single level without Direct keeps the previous plan.
5. For standalone rules without shared postings, retain the previous
   adaptive grid or BVH except when at least 256 circles include an
   antipodal cap. There, floor the initial width at twice the estimated
   center spacing (square root of the widest projected area per circle).
   Existing limits on offsets and eligibility for index planning apply.
   The policy has no knowledge of stores, filters or query coordinates.

## Supporting evidence

See [independent geographic level measurements](performance/level-measurements.md) for the detailed record.
