# Reusing known interner sources

Publication tracing at c832776ff7b6e7e48af2dd81c87c9604854a11f6 attributes
about 0.70ms of a 1.04ms typical write section to bitmap interning. The interner
still obtained container cardinality before checking its immutable fingerprint
cache and deeply compared a canonical bitmap even when its pointer was identical.
Roaring v2.26.0 Bitmap.Equals delegates to roaringArray.equals, which traverses
keys and containers without an outer bitmap identity check.

The interner now consults an enabled fingerprint cache first. Its entries already
contain cardinality as well as a representation-sensitive checksum. Unknown
sources retain the previous cardinality/checksum path and minimum-cardinality
cache policy. Within primary and collision buckets, pointer identity proves
that the same immutable object is being reused; distinct pointers still require
Equals. Hash collisions remain collision-checked, and cloneNew ownership and
pass-scoped physical IDs retain their contracts.

This relies on the existing immutable-pass protocol, not a new lifetime
assumption: native payload edits detach before mutation, finalized private
payloads are hashed after preparation, and fitting/renaming do not reuse stale
publication fingerprints. Hash validity does not certify Roaring COW readiness;
the independent published/done readiness checks still run. No Index fields,
user-key copies, retained payloads or additional fingerprint entries are added.
Search executes its existing code over the same compiled representation.

## Matched measurements

Baseline is c832776; the candidate's exact source diff and frozen binary hashes
are preserved with the experiment. Hardware: M1 Max 64 GiB, darwin/arm64,
Go1.27.3. Checks/builds finish before timed jobs; jobs run sequentially.
External Docker VM CPU load is sampled and varies, so the machine is not assumed
idle. None of its unrelated workloads is stopped.

A focused benchmark repeats one immutable canonical source, with one or 64
bitmap containers. Three interleaved process pairs use GOMAXPROCS=1,
-benchtime=300ms -count=3, giving nine samples per version/container count:

| Containers | Before | After | Allocation |
| --- | ---: | ---: | ---: |
| 1 | 389.9ns | 12.08ns | 0 B/op, 0 allocs/op |
| 64 | 25,402ns | 12.10ns | 0 B/op, 0 allocs/op |

Setup is excluded. This isolates an existing-source hit, not complete Upsert,
fresh-source hashing, distinct-bitmap comparison or Search cost.

The production-shaped fixture has 5M constraints, patch16 changed and
GOMAXPROCS=4. Three reader goroutines use the ordinary public Search API. Three
matched cumulative-probe pairs, 100 writes/process at 100ms cadence, measure
hold p50 0.983/0.426ms, p99 1.180/0.5734ms and total Upsert p50 5.636/4.981ms.
Achieved rates are 10.09/10.10 writes/s. Probes are separate diagnostic binaries.

Three uninstrumented pairs of 1,000 writes at default 25ms arrival spacing:

| Metric | Before | After |
| --- | ---: | ---: |
| Search p50 | 5.898ms | 5.898ms |
| Search p99 | 23.069ms | 21.496ms |
| Search p999 | 32.506ms | 31.457ms |
| Median process maximum | 61.407ms | 37.096ms |
| Search throughput | 462.8/s | 469.2/s |
| Writer rate | 40.02/s | 40.03/s |

All paired samples remain available, including the first candidate process with
worse tails. These medians are conditional evidence, not a fairness guarantee or
an assertion that the complete Search acceptance matrix has passed.

Isolated Upsert (three pairs, 100 writes) improves p50 1.409/0.8847ms and p99
1.638/1.081ms, with 803,183/803,182 B/op and 2,075/2,075 allocs/op. Primed idle
Search (three pairs, two seconds) has equal p50 5.636ms, p99 11.010/9.175ms,
p999 12.321/10.224ms, throughput 514.0/512.9 calls/s and median process maximum
14.852/22.864ms. The idle maximum/throughput and broader Search gates remain
open; a favorable contention median does not discharge those requirements.
Per-call idle allocation is about 4,022,618 bytes in both.

## Checks and remaining work

Full functional tests pass (root 14.168s, 94.2% statement coverage), full race
passes (163.178s), lint reports zero issues, and changed executable-line coverage
is 6/6. Existing tests cover immutable-cache ownership, cloneNew, small-source
policy, fresh-pass hashes after mutation and physical IDs. Collision tests now
also repeat the same primary and collision aliases. The benchmark is identical
in both revision worktrees; normal timings carry no diagnostic fields.

This removes avoidable unchanged-payload reads during interning. Native
posting/dictionary traversal, global class/alias/execution preparation and
remaining Inspector/exclusion dependencies are not yet fully incremental.
The complete active redesign, memory/maintenance census and all Search modes
still require completion. No observed Search regression is intentionally
accepted and no whole-goal completion is claimed.

Matched 25-second CPU/allocation/trace captures use the corrected generator,
32 priming updates and two GCs before observation. Every final trace parses and
passes exact goroutine-state coverage checks. Allocation sampling is 16,384
bytes. This diagnostic perturbs scheduling and is separate from ordinary timing.

Interning p50 is 0.6943/0.1276ms and p99 1.2697/0.1866ms; whole publication
p50 is 1.0303/0.4527ms and p99 1.7947/0.6180ms. Other stages stay similar:
handle preflight p50 0.0789/0.0768ms and handle application 0.0680/0.0659ms.
Percentiles from different distributions must not be added.

In the slowest 1% Search calls, mean RLock acquisition is 19.736/19.138ms.
Its Waiting portion improves 5.264/2.966ms while Runnable is 14.468/16.169ms;
total Search is 29.487/27.977ms. Reducing the critical section therefore reduces
actual blocking, but does not remove reader wakeup/scheduling delay. Diagnostic
Search p99 is 22.881/22.468ms and p999 34.417/31.735ms. Reader-only controls
have p99 9.317/9.261ms and p999 18.849/18.610ms; their maxima remain variable.
No bound on worst-case scheduling or completion of all Search gates is implied.

Use the corrected search-delay generator for profiles and compare-prepared.py
with --size 5000000 --batch 16 --operation changed --load readers
--iterations 1000 --samples 3; probe controls add --probe, --iterations 100 and
RULEIX_RESOURCE_INTERVAL=100ms. Micro comparisons select only
BenchmarkBitmapInternerSharedSource and use the exact benchmark source in both
worktrees. Primed idle controls use RULEIX_RESOURCE_PRIME_UPDATES=1 with
measure-reader-only.py --size 5000000 --mode default --samples 3.
