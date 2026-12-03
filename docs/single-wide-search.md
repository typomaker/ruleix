# Single wide All search experiment

This working candidate follows class certificate checkpoint 0997375. The
immutable-version design discussed with the owner remains a proposal and is
not implemented here. The approved common RWMutex, whole-batch atomicity and
writer serialization remain unchanged.

Matched dirty-source profiles identify Roaring unions and container clones as
the dominant Search allocation and show substantial reader wake-up scheduling
delay. One single-query request cannot reuse cache admissions in a subsequent
query. The experiment therefore disconnects Local node admission storage while
executing an unobserved, one-query All with more than eight physical children.
It retains the existing request-owned scratch pool and restores its node storage
before return, including Getter panic unwinding. Small All groups preserve the
existing specialized paths; observed requests and multi-query batches preserve
Local caching. No Index fields, snapshot versions or posting copies are added.

The threshold follows the existing eight-child inline/narrow-mask capacity;
this is an experiment, not evidence that every wider request benefits. Native
All execution and bitmap pool behavior can differ without Local admissions,
including the existing plain-pool size limit. Both allocation and retained
scratch effects require comparison before acceptance. Context restoration and
cached/uncached independent result checks pass in focused tests (1.774s).
Final full tests, race, lint, changed-line coverage and frozen paired benchmarks
are pending. No Search performance improvement is claimed yet.

The owner subsequently approved trying immutable versions with atomic root
publication. This independent cache experiment is parked, not rejected on
performance grounds. Full tests passed (14.509s, root coverage 94.4%); lint
reported one nested-if complexity issue; full race passed (164.381s). Frozen
normal/probe binaries and exact source metadata remain in
`/tmp/ruleix-single-wide/`; the working patch/new sources are saved in `parked/`.
No timings were run and no performance inference is justified. Its Go changes
are removed from the working tree to isolate the newly approved architecture.

The exact patch, source text and binary/source identities are also
[archived in the repository](experiments/immutable-publication/parked-single-wide/README.md).
