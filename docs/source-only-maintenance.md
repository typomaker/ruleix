# Source-only bitmap maintenance

After native pages (e9bfbb3) and ordered header isolation (6991e42), the remaining
maintenance copies must leave source bitmap ownership flags unchanged. Roaring
v2.26 Clone writes every source container's copy-on-write marker when the source
has copy-on-write enabled. Repeating the same marker value still constitutes a
write and can race with a reader or another preparation operation.

Lossy ordered accounting, selected ordered boundary merges, posting-generation
insertion/coarsening, canonical cloneNew binding, Sync's removal set and mutable
universe construction now use snapshotPosting. This helper ORs into a fresh
private receiver, marks/clones only that private header and returns an
independently writable bitmap. Unmarked containers are copied; already prepared
containers can be shared without writing the source markers. No raw constraint
copy or permanent second key dictionary is introduced.

A concurrent test independently exercises accounting, boundary fitting,
generation fitting/insertion, canonical cloning and universe materialization.
Each operation mutates its output and verifies expected membership/cardinality;
all workers retain the original mixed-container bitmap and verify unchanged
content. This also exposes concurrent source-flag writes under race. Operation
metadata belongs to each worker; only immutable source payloads are shared.
Existing generation rollback, hard-limit, all-family and public synchronization
tests retain their independent controls.

Only two direct bitmap Clone calls remain in production: preparation's explicit
ownership marking and snapshotPosting's private destination. Preparation still
requires publication-readiness provenance before the Search lock can be removed.
A known content hash or a COW root flag alone is insufficient. Interning may bind
to an older canonical payload, so preparation must distinguish that ready source
from a new private payload, including hidden/revived leaves and coarse policies.

Full tests pass (18.375s, 94.6% root statement coverage), the new concurrent
maintenance race matrix passes (5.102s), compatible Go 1.26/v2.12.2 lint reports
zero issues, and changed executable-line coverage is 7/7 (100%). Diff checks
pass. The suite duration is a verification result, not a timed performance
comparison; local verification jobs can overlap one another. This is a correctness
precondition for immutable publication, not evidence that public Search is
already lock-free or that performance/memory gates have passed. The helper adds
private-header work; production-shaped writer allocation and Search latency
comparisons remain required by the approved plan.
