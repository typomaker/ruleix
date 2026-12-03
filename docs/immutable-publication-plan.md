# Immutable publication: approved architecture amendment

The owner approved trying the immutable-version proposal after the explanation
of the current RWMutex algorithm and its measured reader wake-up delays. This
amends the active mutable-index goal: immutable shared state and one atomic root
publication replace its common Search RWMutex publication requirement. The
remaining API, correctness, memory, benchmarking and verification requirements
of that goal remain in force. This is not completion or a smaller substitute.

## Required behavior and scope

Build/Upsert/Sync public signatures remain unchanged. Writers remain serialized.
Search captures one published version for its entire conditions batch and does
not wait for a writer. Every Search-visible posting, dictionary, ID mapping,
ordered aggregate/routing field, exclusion and execution descriptor belongs to
that version. No retries or mixture of versions may escape into results.
Errors preserve the published state and generation. Duplicate-ID ordering,
empty-list deletion, Sync semantics, policy validation/fitting and Inspector
behavior remain covered by independent controls.

Unchanged data is shared between versions. Only touched pages/tree paths and
changed bitmap payloads are copied. No retained raw constraint lists, full
Index data clone or permanent second user-key dictionary is permitted. Writer-
only ID lookup, reverse memberships and source bookkeeping can stay mutable;
they must not become reachable mutable dependencies of a published Search view.
Old changed pages remain alive for active readers and then become collectible.
Large updates/Sync can overlap substantial old/new state; memory must be measured
rather than claiming a universal near-1x bound. GC reclamation comes first;
manual RCU/epochs and concurrent multi-writer publication are outside this trial.

## Implementation sequence

1. Add immutable paged vectors with batch editors. Untouched pages and paths
   share identity; an editor cannot mutate a previously published version.
   Cover boundary growth, shrinking, default slots, retained old views and
   independent concurrent readers before integration.
2. Add a persistent equality lookup/value layout and paged external-ID storage.
   Keep user keys and posting payloads in one current representation. Measure
   page-directory overhead and lookup costs; preserve collision correctness.
3. Adapt mutation and preparation to edit private versions. Make ordered block
   headers/items and bitmap preparation truly immutable after publication.
   Coarse Sync, slot compaction and fitting must rebind new payloads rather than
   overwrite old bitmap objects or shared small-ID arrays.
4. Construct immutable Search views sharing scratch-pool infrastructure and
   telemetry identities, then publish with atomic.Pointer. Capture the view
   once per whole Search batch. Search-visible metadata must not refer back to
   mutable native writer leaves. Remove Search dependence on the writer mutex.
5. Finish dirty preparation/reclamation dependencies from the original goal.
   Preserve stable posting handles, compact reverse columns, alias ownership
   and safe numeric reuse. Full compilation/copying is not an ordinary patch
   solution; explicit maintenance paths remain separately measured.
6. Validate all families, multiple constraints per ID, aliases, policy rollback,
   errors/generations, compaction, reclamation and concurrent Search/Upsert/Sync.
   Add a controlled test that pins an old read view while a writer publishes
   and proves both versions remain coherent without blocking that writer.
7. Compare exact frozen revisions interleaved at 5M constraints, patches 1/16/256
   changed/unchanged/deletion. Measure Search distributions/throughput and idle
   costs, total writer time, retained/observed peak memory, actual metadata and
   history reclamation. Preserve dd85351 and latest RWMutex baselines. Collect
   matched profiles for adverse signals and correct them before acceptance.

## Deliverables and gates

Deliver integrated code and meaningful independent/differential/concurrency
checks, reproducible benchmark/profile artifacts, maintained architecture,
optimization and performance docs, and task commits preserving the unrelated
staged Roaring work. Changed executable-line coverage must be at least 90%; all
changed files at most 500 lines. Run full tests/race/lint and diff checks.
No Search correctness, latency, allocation or retained-context regression is
accepted. Material Search-tail improvement must be demonstrated on production-
shaped data, including updates, with the original memory motivation preserved.

The main risks are slower persistent lookups, retained old pages during long
Search calls, accidental mutation through interned aliases or Roaring COW
metadata, dense metadata rewrites, and policy/compaction paths that still mutate
old objects. They require direct tests and measured controls. Keep the last
RWMutex checkpoint (0997375) and frozen binaries as the review/rollback baseline;
do not call the alternative successful until these gates pass.
