# Detached ordered metadata and equality cardinality

Exact Upsert now prepares ordered derived metadata and equality-universe counts
before acquiring the common Search write lock. Writers remain serialized, the
batch remains atomic, and no raw constraints, duplicate user-key directory or
previous Index version is retained. This is an intermediate checkpoint of the
active redesign: global interning, equality classes, aliases, execution,
exclusion/Inspector dependencies and broad performance gates remain unfinished.
The measured reduction of writer hold does not yet establish Search acceptance.

## Ordered dependencies

A changed block whose union equals its previous union reuses the actual immutable
old bitmap pointer. Keys may have changed without changing that union.
Single-value blocks preserve posting/aggregate sharing. An old checksum cannot
be attached to a different representation: Roaring Checksum is representation
sensitive, so reuse preserves the old payload and its checksum together.

Prefix counts depend on aggregate cardinalities. Unchanged aggregate pointers
reuse prior prefix differences. Identical counts retain the old prefix slice;
a changed cumulative total detaches it before writing the suffix. Routing
compares the first key and block upper boundaries, preserving an unchanged table
or rebuilding changed routing during detached preparation.

CompareBy additionally prepares groups of eight range blocks. Unchanged member
aggregate pointers retain a prepared range bitmap; only changed groups are
unioned and COW-prepared. The descriptor slice detaches on its first changed
entry. Standalone ordered and Between leaves do not acquire this extra level.
A reused range level still invalidates build accounting: runtime interning can
rebind equal postings to physically smaller representations.

Two readiness flags occupy existing orderedIndex padding; its 64-bit header
remains 168 bytes. Numeric/routing/range readiness does not certify bitmap COW
readiness. Search compilation still prepares newly reachable concrete payloads
independently. The temporary mutation's planned slot count identifies parent
rules that remain match-all, avoiding unused ranges for optimized-out leaves.
Removing their wildcard later prepares the revived leaf. Slot compaction and
geometry-changing rebuilds invalidate certificates and derived slices. Policy
fitting, slot renaming and Sync retain explicit coarse preparation. Rollback
restores the complete previous ordered header and immutable metadata slices.

## Equality membership sums

Strict wildcard-complement compilation previously recomputed each equality
leaf's universe by scanning every posting for many sibling pairs. Each leaf now
stores that scalar with an independent validity flag. Detached preparation adds
touched-set and wildcard cardinality deltas; publication assigns the result
with the payloads, and rollback restores the old scalar/certificate.

This is a membership sum, not a distinct-ID count: one ID present in two concrete
keys and a wildcard contributes three. Duplicate constraints within one posting
still contribute once. Native insertion and precision merging invalidate the
cache, since merged keys can collapse overlapping memberships. A bijective slot
rename preserves the count. The ordinary Search path never consults this
writer compilation cache.

The first scalar placement shifted hot Search fields; moving it to the header
tail preserves all pre-existing offsets. Mach-O DWARF confirms the representative
eqRule[syncConstraint,int,int] grows from 152 to 160 bytes, with get=8,
wildcard=16 and values=80 unchanged. The count is at 152 and its certificate
uses padding at 4. This is a per-schema-leaf header change, not per ID/posting;
allocator rounding and complete retained/peak census remain separate gates.
The layout change was a mitigation attempt, not a proven explanation of the
observed Search-tail differences.

## Comparable normal measurements

Baseline: ce31e2d7f2e4ca70064e41ffab10cc9015621eaf. Candidates are identified by
exact Go diffs/new sources and frozen binary hashes in the experiment directory.
Hardware/environment: M1 Max 64 GiB, darwin/arm64, Go1.27.3, GOMAXPROCS=4,
5M constraints, patch16 changed and three reader goroutines. Timed jobs run
sequentially after all local checks/builds finish. Variable external Docker VM
load is sampled; this is not an idle host or a release-wide performance claim.

Three interleaved diagnostic pairs, 100 writes/process at 100ms cadence:

| Candidate | Hold p50 before/after | Hold p99 before/after | Upsert p50 before/after |
| --- | ---: | ---: | ---: |
| Ordered metadata only | 1.343/1.376ms | 1.606/1.671ms | 7.471/5.767ms |
| Equality count at front | 1.343/0.9994ms | 1.638/1.180ms | 7.340/5.767ms |
| Equality count at tail | 1.376/0.9994ms | 1.606/1.245ms | 7.995/5.898ms |

Achieved writer rates are both 10.09/s in each comparison. The scalar removes
about a quarter of the measured hold. Ordered preparation alone did not reduce
hold, despite improving total Upsert. These are separate cumulative-timer probe
builds, not normal public Search timings.

Three uninstrumented pairs, 1,000 writes/process at 25ms arrival spacing:

| Candidate | Search p50 | Search p99 | Search p999 | Median process maximum |
| --- | ---: | ---: | ---: | ---: |
| Ordered only | 5.767/5.767ms | 21.496/16.515ms | 30.933/31.982ms | 34.640/51.589ms |
| Count at front | 5.767/5.767ms | 21.496/23.593ms | 30.409/32.506ms | 43.173/38.143ms |
| Count at tail | 5.767/5.767ms | 20.447/24.117ms | 30.933/31.982ms | 35.785/48.816ms |

Values are before/after. Tail-layout throughput is 470.1/481.3 calls/s and
writer rate 40.01/40.03/s. Its p99/p999/maximum differences remain under
investigation; they are not intentionally accepted. Preserving hot field offsets
did not remove the measured normal tail difference. The variable paired samples
are retained rather than selecting only the first favorable pair.

For the tail layout, three isolated pairs of 100 writes improve Upsert p50
3.408/1.376ms, p99 3.932/1.671ms, with 804,781/803,182 B/op and 2,083/2,075
allocs/op. Primed idle Search (three pairs, two seconds) has equal p50 5.636ms,
p99 9.699/11.010ms, p999 10.224/13.369ms, throughput 509.8/512.1 calls/s and
median process maximum 15.380/33.912ms. These tail differences are open too.
Per-call allocation remains about 4,022,622 bytes and fixture-live heap about
1.717 GB in both. Those heap samples do not substitute for the complete metadata
and peak-memory acceptance gates. Earlier candidate controls remain archived.

## Publication attribution

Matched 25-second captures prime 32 replacements and perform two GCs before
CPU/allocation profiling and execution tracing. Allocation sampling is 16,384
bytes. Tracing/profiling perturbs scheduling; these figures are diagnostic.

| Nested publication stage p50 | Before | Tail candidate |
| --- | ---: | ---: |
| Interning | 0.6976ms | 0.7013ms |
| Classes and subsequent strict-antonym preparation | 0.4345ms | 0.0681ms |
| Handle preflight | 0.0777ms | 0.0787ms |
| Handle application | 0.0674ms | 0.0682ms |
| Search metadata | 0.0350ms | 0.0285ms |
| Whole publication | 1.4104ms | 1.0437ms |

Percentiles from different distributions must not be added. Interner work is
now the dominant remaining publication stage. Its source still obtains bitmap
cardinality before consulting an existing fingerprint and deeply compares even
identical canonical pointers; these are concrete next correction targets.

In the slowest 1% Search calls, mean total is 28.276/29.526ms. RLock acquisition
is 20.642/20.705ms (73.0/70.1%): Waiting is 4.885/5.440ms and Runnable
15.753/15.261ms. Execution is 7.633/8.820ms; overlapping GC assist is
0.200/0.053ms and STW 0.009/0.009ms. The writer mostly remains Go Running
while holding the lock. Running-state wall time is not measured CPU time.
Shorter publication has not removed reader waiting/wakeup/scheduling delay.
Matched trace Search p99 is 22.525/22.891ms and p999 34.091/37.328ms; these
do not replace the ordinary timing gates.

Earlier CPU labels included unlock in the preceding handles stage. Stacks showed
pthread_cond_signal from RWMutex.Unlock, not application handle updates, as
that stage's dominant sampled cost. Unlock now has its own CPU label. The first
nested-stage prototype crossed outer region boundaries and Go rejected its
writer traces; they are excluded from phase/scheduler attribution. The corrected
generator closes children before publication and emits internal trace regions
only within publication. Both revision smoke traces and all final full captures
pass parsed validation. The analyzer verifies exact goroutine-state coverage.
No profiler fields, labels or trace calls enter production Index or Search.

## Validation and reproduction

Current functional checks pass (root 15.000s, 94.2% statement coverage), full
race passes (161.670s), lint reports zero issues, and changed executable-line
coverage is 159/163 (97.55%). Lint uses GOTOOLCHAIN=go1.26.0 with golangci-lint
v2.12.2; the default installed v1 is incompatible with the v2 configuration.
Tests cover source preservation, aggregate/range reuse, changed cardinality and
bounds, splitting, hidden revival after compaction, accounting rebinding,
wildcard/concrete overlap, duplicate IDs, scalar rollback and precision merging.
Independent full-family, fitting, concurrency and Search/Sync suites pass; broad
performance/memory/maintenance requirements of the complete goal remain open.

Use compare-prepared.py BEFORE AFTER --size 5000000 --batch 16 --operation
changed --load readers --iterations 1000 --samples 3 for ordinary timings.
For diagnostic hold use matched binaries from prepare-readiness-probes.py,
add --probe, use --iterations 100, and RULEIX_RESOURCE_INTERVAL=100ms.
Change --load to isolated for 100-write Upsert comparisons. Primed idle controls
use measure-reader-only.py --size 5000000 --mode default --samples 3 with
RULEIX_RESOURCE_PRIME_UPDATES=1.

Build trace/CPU binaries with search-delay/prepare.py --revision REV
--writer-cpu-labels --output DIR. Run the exact contention leaf
5000000/16/changed/readers with -test.benchtime=1000x; the no-writer control is
SearchOnly/5000000/default with -test.benchtime=1x. Set GOMAXPROCS=4,
RULEIX_RESOURCE_SIZE=5000000, RULEIX_RESOURCE_PRIME_UPDATES=1,
GODEBUG=memprofilerate=16384 and RULEIX_SEARCH_DELAY_TRACE=PROFILE_DIRECTORY.
Analyze trace.out with search-delay/analyze.py. Filter CPU samples using
-tagfocus=ruleix.writer=publish.*; unlock is separate. Allocation comparisons
use alloc-after.pprof with alloc-before.pprof as the base.

The ordered-derived-metadata experiment directory contains paired normal/probe
samples, source/binary identity, header offsets, profiles, phase summaries and
slowest-call examples. Large raw traces/profiles remain at recorded local paths
with SHA-256 digests. Source-result comments added after freezing binaries do not
change their executable code. No complete-goal or release acceptance is claimed.
