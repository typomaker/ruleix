# Geographic plans after Packed BVH

Build no longer constructs a tree. The reference builder, its median sorts,
skip pointers and reverse-link rebasing live in `geo_bvh_reference_test.go`.
The public [distance and wildcard contract](geo-radius.md) stays the same.
This decision primarily affects small indexes, broad caps and restricted
plans. All eight [House profiles](independent-levels.md) already used Exact.
Their measurements are controls for unintended changes.

## How Build chooses

1. Preserve [sharing and reuse](shared-geo-search.md), independent levels
   and the first [dense or sparse grid](geo-grid.md) when admitted. The new
   pass runs before ID chains and prepared projections are frozen. Failed
   trials publish no directory. Build errors still propagate.
2. Keep a direct scan through 12 physical circles. For 13–64, use a 4 × 4
   mask if at least one cap is ordinary and All has no proven short anchor.
   Through 32 entries intersect column and row half-words. Above 32 use a
   64-bit mask per slot. The omitted axis can reject all ordinary shapes.
   Signed caps stay in the mask even when outside those bounds.
3. For an All of up to eight supported children, a required, lossless
   equality operand whose **every** posting has at most 512 IDs permits
   direct ID chains with a root bound. The first 16 keys are only a hint
   for skipping the first grid attempt. They cannot establish this proof.
   Inspections, exclusions and memory limits disable the short-anchor
   shortcut. Existing request-local order and group selection still apply.
4. For at least 256 ordinary shapes with an eightfold radius spread,
   try [independent levels](independent-levels.md) within three quarters
   of the remaining budget. A fallback multi-level directory does not
   force point-first batching. Otherwise try a single packed directory.
   Reserve four bytes per link and a terminal offset. On overflow, retry
   up to 16 times. Double sparse widths for up to six retries before
   trying coarser dense frames. The last resort is a bounded-root scan.
5. For non-projectable pages separate whole-sphere IDs from caps requiring
   signed distance checks. Only the negative zero chord denotes a universal
   hit. The ordinary zero radius retains exact point semantics. When signed
   caps occur, also move large positive outliers at or above the larger of
   64 times the binned typical radius and 2⁻¹⁹ chord units to the residual.
   Keep the root conservative. Up to 256 universal IDs use ordered insertion
   to avoid bitmap cloning. Larger lists use union or emit into the word set.
   A single page with at least 256 identical ordinary shapes and no residual
   may precompute the matching union, including any universal IDs.
6. Beyond 8,388,607 physical offsets, split into balanced pages. Each base
   is a machine integer. Each local posting keeps its 23-bit offset, eight
   subcell bits and one full-containment bit. Search visits each applicable
   page and unions by logical ID. Work grows with pages and residuals.
   A cell hit remains a candidate unless the existing conservative
   containment proof applies. This is Exact lookup by integer cell with
   packed postings. Pages share the original circle array.

Partition unshared shapes in place before creating chains. Preserve original
offsets for interned shapes. A temporary offset map translates the latter
back into their owner lists. Query coordinates, hits and temporary words
remain request-local. A missing or invalid point never grants world IDs.

### Memory and prepared filters

The byte envelope uses the historical median split count through 12 entries
per leaf, charging two vectors and three machine integers per node. No nodes
are allocated. Deduct root and fixed overhead, charge backing capacities and
bitmap estimates, then check before publication. For memory-limited indexes
the fallback directory also has a ceiling of 12 bytes per circle. A
`MemoryLimit` belongs to its Lossy operand. It does not cap process RSS.
The tight, limited and loose fixtures put 64 KiB, 1 MiB and 64 MiB on the
neighboring equality operand. They leave shared planning and projections off.

An unshared partition of at least 1,024 circles can group physical chains by
the most selective required equality source if each posting fits 2,048
slots. Stable destinations preserve order within each group. One integer
per link suffices for the permutation. Direct makes up to 12 bytes per
link available for [prepared groups](prepared-groups.md). Paged plans
offer unused directory bytes. Fallback levels leave one quarter of their allowance available. Each path keeps an 8 KiB reserve. Existing spare
circle capacity can also fund projections if compacted. None of these
estimates makes a posting authoritative for another predicate.

## Supporting evidence

See [geographic fallback measurements](performance/cover-measurements.md) for the detailed record.
