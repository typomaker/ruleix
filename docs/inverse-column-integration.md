# Attached inverse column checkpoint

Index now owns packed numeric reverse columns for native concrete components.
The ID-to-slot map is unchanged. Columns contain only slots, logical posting
handles and encoded ranges, not source constraints or a second key dictionary.
Wildcard membership continues to use the native wildcard bitmap.

## Active consumer

Include and Exclude preparation decode memberships only for removed/replaced
slots, resolve handles through the current numeric directory, and select the
old physical equality sets. Existing/new input keys are also included. Native
bitmap intersection scans remain the fallback when the cache is unavailable.
Ordinary cached selection does not read unrelated posting payloads.

The constructor still walks the native key map to resolve selected old key
names. Removing that key-name dependency requires numeric rollback/erasure
planning and remains unfinished. Ordered, Between and CompareBy columns are
maintained and validated, but their mutation selectors do not yet consume them.
This checkpoint is not the final resource-directed update algorithm.

## Writer ownership and visibility

Canonical posting, ID, metadata and generation changes still publish under the
common Search RWMutex, preserving whole-batch Search consistency. After releasing
that lock, the same writer keeps the writer mutex while updating numeric columns.
Search never reads those columns or the posting directories. The next Upsert or
Sync cannot prepare against incomplete numeric maintenance. Search may observe
the complete new batch before the publishing Upsert returns, as linearizability
permits; it cannot observe a partly applied batch.

A small ordinary batch projects only its changed slots and prepares only pages
containing those slots. Bootstrap, more than 16,384 distinct pending IDs, slot
renaming and MemoryLimit fitting use the native streaming builder. Rebuilds
replace one component at a time instead of retaining a second complete inverse
map. Sync rebuilds after removals, renaming or fitting; an exact Sync with no
removed IDs preserves its numeric columns. Unchanged Upsert marks generations
without a Search write lock and repairs an unavailable cache through read-only
native construction when needed.

Before maintenance invokes user getters, the published cache field becomes
unavailable. On projection/encoding failure it stays unavailable; later writers
use canonical native scans and rebuild it. A panicking getter propagates its
panic, but cannot leave stale acceleration usable by a subsequent writer.
No new error is returned after a successful canonical publication. Validation,
policy and handle-capacity errors still preserve the old canonical index and
its generation. Failed mutations do not publish inverse changes.

The maintenance phase remains inside the Upsert call: caller inputs must stay
stable until return. Rebuilds after changed publication use native sources and release temporary
source-constraint additions before entering maintenance. Pure no-op repair
keeps its private batch scratch until return. No caller constraint
slice is retained by Index after return. Posting directories and numeric cache
storage are writer metadata; their complete memory is measured separately from
Search representation accounting in MemoryLimit/Inspect.

## Verification and remaining work

Native-column comparisons cover all rule families, multi-constraint IDs,
wildcards, duplicate IDs, generation cycles, explicit deletion, slot compaction,
bulk updates and cache eviction. Fault injection checks missing/bad bindings,
projection and page-encoding failures, rebuild failure and dead component
reclamation. Concurrent tests block post-publication projection while Search
reads the new complete batch, recover from a panicking getter and then replace
the same ID, and rebuild large native posting columns alongside three readers.

This is a writer-cache integration checkpoint. Prepublication reverse planning,
keyless old-posting handling, ordered resource selection, incremental global
Search metadata and the full measured memory/Search/maintenance gates remain
open. Standalone codec measurements from earlier commits must not be relabeled
as the complete retained Index footprint. No performance acceptance claim is
made before paired integrated measurements.

Validation on M1 Max, Go1.27.3: full coverage tests pass (root 13.642s), full
race passes (root 198.733s), and all 139 changed executable lines are covered.
golangci-lint 2.12.2 using Go1.26 reports zero issues. A concurrent-reader test
was corrected to reset its append-style Search result buffer between calls;
the corrected full suite and the focused large-posting race check both pass.
Integrated 5M memory and contention comparisons are the next acceptance work.
