# Batch search

[Direct and cell plans](geo-cover.md) keep the point mask on the stack and preserve per-ID checks. [Independent Exact levels](independent-levels.md) contribute to the same per-point ID set before residual filtering. [Shared geographic search](shared-geo-search.md) reuses one point across the request or groups mixed points in 512-row windows. [Shared radius postings](geo-postings.md) describe exact partitions.

[Adaptive equality intersections](all-intersections.md) apply to candidate masks and whole bitmap operations.

## Contract and status

`Index.Search(conditions []T, found [][]ID) bool` appends each condition's
matches to `found[i]`, preserving first-insertion ID order and existing results.
Outer lengths must agree; a mismatch panics before any result changes. Empty
batches [return false before executor setup](releases/release-0.11.0.md#empty-requests-and-release-check). The result is true iff this call appends any match;
existing destination contents do not count and all conditions are processed.
Inner destinations must have independent backing storage
and must not overlap input storage. Getters and comparators must be stable;
callers must not concurrently mutate inputs or destinations.

The Index remains concurrently shareable with independent destinations. This is
now the only public search API; public Local and SearchBatch have been removed.
See [API migration](batch-api-migration.md) for replacements and verification.
Test-only strategy and legacy-kernel bridges are absent from ordinary builds.
Historical measurements below were collected before the API rename at acaa3db:
the reference was one public Local per request with a loop of Local.Search.

A [fresh direct v0.8.2 Local comparison](production-v082-batch-comparison.md)
measures the current API with the same full index, including five explicit
miss cohorts, independent scalar correctness checks and ordered query digests.

## Selected execution

The planner reuses the execution descriptors and physical representations
already prepared by Build. Eligible geographic roots can retain an immutable
[posting projection](prepared-groups.md) in the index. A rule's
own optional getter values and comparator semantics define its query keys.

1. Validate outer lengths. The call owns a stack-allocated private context using
   the established pool acquisition, observation and release protocol.
   Calls with fewer than five conditions use it directly. For 5–15 conditions a proved short anchor takes priority. Compiled ranges and geography may also use a measured multiword posting. The owned context and destination pointers
   are valid, so this path invokes the same internal search core without
   repeating per-condition open-context and nil-pointer checks.
2. Require Build's existing native-mask capability for the All root. This
   covers two to eight equality, compiled Between and geographic operands;
   other shapes retain Local execution before batch analysis. Choose a selective
   exact equality operand without wildcard rows. A missing key is a complete empty-result proof. A leading
   posting outside the admitted range keeps Local execution.
3. Resolve anchor postings over at most 128 offers at a time. Repeated exact
   values reuse one lookup. Group actual offers by immutable posting identity;
   missing postings drop only their associated offers. Each subgroup preserves
   its original destination index. Check every later subgroup against its own capacity.
4. For single-word groups, before decoding more than 16 candidates for a subgroup of at most four
   offers, test whether every offer has an exact global empty proof. This
   avoids wide mask preparation for very short out-of-range calls. Otherwise
   maintain a uint64 candidate mask for each offer. Start with the [adaptive group order](all-batch-order.md)
   when admitted and stop once every mask in a subgroup is empty.
5. Equality uses immutable concrete-posting identity plus its wildcard mask.
   Compiled Between uses exact boundary-position pairs from the Build dictionary,
   including presence and wildcard semantics. Equal physical result keys reuse
   one mask. This computes shared subgroup intersections without constructing
   speculative combinations or caching every unique query value.
6. Unsupported roots, ordinary ordered/uncompiled-Between matchers, absent safe
   anchors and sampled observed contexts retain Local execution. The generic
   experiment controls can still exercise direct matchers independently.
   Apply exclusions per surviving ID and append each offer's ordered results.

The 64-candidate bound is the capacity of one mask word. The 128-offer chunk bounds
analysis storage and contains the supplied 100-offer request; larger calls are
processed in chunks without changing result association. These are capacity
limits, not inferred customer semantics. Chunking does not release the owned
Local, so a call still has at most one Local context.

## Multiword groups

For an exact anchor of 65–2,048 IDs, require a compiled Between or
WithinRadiusBy operand. Equality-only intersections keep the bitmap path.
A short request without a proven short anchor must also pass the multiword
test on its first posting. An oversized leading posting takes the whole
chunk to Local. A later oversized posting sends only its group to Local.

The 2,048 limit bounds per-group ID storage to 32 words per mask and 8 KiB for
decoded IDs. This is the upper end of the measured range.

* **Direct** streams an isolated two-child compiled Between group from its bitmap.
* **Chunked Typed** runs a block of at most 64 IDs through all remaining
  predicates. Empty blocks skip the rest of the chain.
* **Wide Typed** runs one predicate across all live words, stopping on
  extinction. Use it with at least two rows and two residual predicates.
  Reuse the leading mask if its prepared key repeats, including when a
  point changes. A single residual predicate has no reusable prefix apart
  from the complete result, which both kernels already reuse.

The existing pool owns posting groups. Stack scratch belongs to one group,
independent of row count. No pointers to a query or index survive the call.
Reuse prepared IDs or decode once in increasing internal ID order. Keep the last
partial word masked. Resolve each remaining posting, compiled boundary
pair and unit vector once per row. Equality leads the fallback order. Missing values
retain the individual wildcard semantics of each operand. A disjoint
bitmap pair above the direct geographic threshold can skip all words if
the secondary equality has no wildcards. Equal prepared keys within a group
allow copying just the appended suffix to an independent destination.
Exclusions disable this route at Build. No public selector is added.

## Supporting evidence

See [batch strategies and measurements](performance/batch-measurements.md) for the detailed record.
