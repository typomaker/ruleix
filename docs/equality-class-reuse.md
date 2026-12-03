# Equality class dependency certificates

This working candidate follows the frozen dirty-source candidate in
`/tmp/ruleix-dirty-equality/metadata.json`. Its timings do not include this change.
Focused tests pass (1.944s), full tests pass (15.270s, root statement coverage
94.4%), lint reports zero issues and changed-line coverage against a091151 is
73/73 (100%). Full race passes (163.814s). Normal and cumulative-probe
binaries are frozen in `/tmp/ruleix-class-reuse/metadata.json`; measurements
are recorded below.

Each compiled All group records its ordered native equality owner identities,
current assignment tokens, and dense class count. The writer registry retains
only these schema-sized certificates. It retains neither posting keys nor class
maps, native setter lists, historical All runtime trees or previous Index copies.
A matching certificate skips source enumeration and class assignment completely.

Dirty equality bitmap offsets, changed wildcards and previously inactive owners
invalidate the owner's assignment token before source binding. A different
physical child order or owner set also requires compilation. Each actual class
assignment installs fresh nonzero-size binding tokens, so another All scope that
writes a shared leaf invalidates earlier scope certificates. This avoids treating
unchanged posting contents as proof that the leaf still holds the same ordinals.
Inspect wrappers resolve to their actual physical equality owner identities.

Current publication layouts replace previous layouts. The binding map is rebuilt
from current layouts, releasing hidden owners and obsolete schema groups. No
publication counters, pointer hashes or retained per-value copies are introduced.
The registry gains one optional cache pointer; retained schema metadata and
allocation costs must still be measured. Static and coarse/fitting compilation
continue to use full source/class compilation. Full recompilation resets the
All-local dense class count rather than accumulating it across invocations.

This only removes the global class walk when equality dependencies are unchanged.
Changed equality owners still trigger full class compilation for affected groups.
A complete source-pair delta compiler, execution/exclusion/Inspector dependency
updates, source/fingerprint event reclamation and whole-goal Search gates remain
unfinished. The candidate must not be presented as completion of those stages.

Three interleaved pairs on 5M production-shaped constraints, patch16 changed,
three readers, GOMAXPROCS=4 compare a091151 with the exact frozen candidate.
[Source identities, commands and raw controls](experiments/resource-updates/equality-class-reuse/README.md)
record the M1 Max/Go 1.27.3 environment. Probe writes use 100x at 100ms;
public writes use 1,000x at 25ms, maintaining 40.03 updates/s on both sides.

| Metric, median across processes | Parent | Class reuse |
| --- | ---: | ---: |
| Writer hold p50 | 327.7 us | 294.9 us |
| Writer hold p99 | 417.8 us | 385.0 us |
| Public Search p50 | 5.636 ms | 5.636 ms |
| Public Search p99 | 16.253 ms | 22.544 ms |
| Public Search p999 | 32.506 ms | 32.506 ms |
| Public Search maximum | 39.063 ms | 41.689 ms |
| Public Search calls/s | 495.4 | 494.2 |
| Isolated Upsert ns/op | 802,851 | 784,192 |
| Isolated Upsert B/op | 567,096 | 533,959 |
| Isolated Upsert allocs/op | 1,960 | 1,952 |
| Primed idle Search p99 | 10.224 ms | 10.224 ms |
| Primed idle Search maximum | 14.854 ms | 22.063 ms |
| Attached retained Index bytes | 307,140,976 | 307,146,728 |

Observed extra heap peak medians for patch1/16/256 are respectively
497,144/464,024, 845,256/812,040 and 5,706,176/5,673,312 bytes before/after.
They are sampled observations, not peak bounds. Index header remains 400 bytes;
registry header grows 48/56 bytes, including the optional class-cache pointer.
The 5,752-byte whole-index retained increase includes schema certificates and
allocator effects on this fixture, not a universal bound. Primed idle reader
allocation is 4,022,625/4,022,619 B/call, effectively unchanged at this sampling
precision; this does not prove all-context retained-memory equivalence.

Hold p50 improves 10.0% and p99 7.9%, but public p99/maximum and idle maximum
remain adverse signals requiring matched reproduction/profiles. Earlier V1/V2
profiles exclude this candidate. No Search regression is accepted and this is
not a claim that the full pause target has been achieved.
