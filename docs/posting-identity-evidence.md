# Posting identity integration evidence

This is an intermediate control, not final acceptance of the full Search-pause
redesign. Baseline production source is dd8535132d532a516688cf55ad200aa58c49106a.
The candidate is 2ea1bd5 plus the posting-identity/writer-protocol changes in this
checkpoint. The packed column prototype is not attached to Index and contributes
no retained per-ID data in these measurements. Native update mutation and global
search preparation still hold the Search RWMutex. No ordinary pause reduction
is claimed by this checkpoint.

Environment: Apple M1 Max, 64 GiB, darwin/arm64, Go 1.27.3. Identical portable
resource and synchronization test drivers are compiled into both binaries.
Source-only comment/lint simplifications after compilation do not change the
measured native update/Search instructions. Module integrity verification passed.
Raw logs/profiles remain under /tmp/ruleix-resource-evidence outside the repo.
All summary rows are archived in experiments/resource-updates/identity-controls.jsonl.

## Retained index and initial population

Three interleaved one-iteration census processes per revision and size, order
baseline/candidate/candidate/baseline/baseline/candidate, GOMAXPROCS=4. Inputs
remain alive across two-GC heap baselines and post-population measurements.
Times include initial Build/Upsert/Sync; they are not patch or lock-hold times.

| Constraints | Baseline retained B | Candidate retained B | Baseline population ms | Candidate population ms |
| ---: | ---: | ---: | ---: | ---: |
| 1000000 | 70128984 | 70084216 | 1394.401 | 1334.897 |
| 5000000 | 304478936 | 304504816 | 8556.566 | 8378.472 |

At 5M the retained increase is 25,880 B, about 0.0085% of the baseline. This
covers handle directories and ordered ordinal vectors, not reverse links.
The 1M three-sample ranges overlap (baseline 69,911,064..70,145,408 B;
candidate 70,062,392..70,084,248 B); their median difference is not evidence of
memory savings. The independent 4,096-ID retained control increases from
255,160 to 262,504 B. Separate standalone reverse-column retained measurements now appear in
[the integration contract](posting-identity-integration.md); integrated retained
and peak costs remain open.

## Idle public Search controls

Three interleaved 200ms runs per revision, GOMAXPROCS=1. These are medians, not
an equivalence proof; results cover all six synchronization schemas and compact
interval shapes. Benchmark setup/population are untimed. No writer runs during
the measured Search loop. No added search algorithm is accepted on these data.

| Case | Baseline ns/op | Candidate ns/op | Baseline allocs/op | Candidate allocs/op |
| --- | ---: | ---: | ---: | ---: |
| CompactPublicSearch/one | 854.9 | 788.3 | 8 | 8 |
| CompactPublicSearch/eight | 1206.0 | 1216.0 | 9 | 9 |
| CompactPublicSearch/broad | 253865.0 | 244898.0 | 26 | 26 |
| CompactPublicSearch/shuffled | 237255.0 | 228786.0 | 25 | 25 |
| PublicSearch/equality/1 | 232.1 | 231.6 | 0 | 0 |
| PublicSearch/equality/16 | 6553.0 | 6763.0 | 26 | 26 |
| PublicSearch/equality/100 | 34969.0 | 35038.0 | 80 | 80 |
| PublicSearch/ordered/1 | 5770.0 | 4822.0 | 2 | 2 |
| PublicSearch/ordered/16 | 89642.0 | 77654.0 | 51 | 51 |
| PublicSearch/ordered/100 | 547381.0 | 470363.0 | 236 | 236 |
| PublicSearch/between/1 | 12665.0 | 12036.0 | 4 | 4 |
| PublicSearch/between/16 | 1631336.0 | 1606654.0 | 112 | 112 |
| PublicSearch/between/100 | 4320160.0 | 4325541.0 | 277 | 276 |
| PublicSearch/composite/1 | 12307.0 | 12514.0 | 8 | 8 |
| PublicSearch/composite/16 | 1552273.0 | 1548830.0 | 152 | 152 |
| PublicSearch/composite/100 | 4251735.0 | 4205269.0 | 1492 | 1492 |
| PublicSearch/exclusion/1 | 1198.0 | 1172.0 | 11 | 11 |
| PublicSearch/exclusion/16 | 17592.0 | 16902.0 | 99 | 99 |
| PublicSearch/exclusion/100 | 77934.0 | 78392.0 | 312 | 312 |
| PublicSearch/lossy/1 | 10150.0 | 10412.0 | 8 | 8 |
| PublicSearch/lossy/16 | 1525924.0 | 1517021.0 | 133 | 133 |
| PublicSearch/lossy/100 | 3808085.0 | 3836403.0 | 751 | 751 |

Sampled extra refresh peak changes from 180,792 to 187,288 B on ordinary data,
and from 2,693,224 to 3,353,608 B on unique compact bounds (65,536 IDs, patch16).
The directory/ordinal representation costs per posting, so high key cardinality
must remain a separate memory gate. Sampler ns/op includes GC and polling and
is not an update latency result. These are not retained full-index copies.

## Small apparent slowdowns remain a final gate

Five selected cases were repeated with six interleaved 1s samples per revision.
The repeat script calculates a two-sided exact permutation rank-sum test; these
are exploratory unadjusted p-values, not an equivalence or causality test.

| Case | Baseline ns/op | Candidate ns/op | Rank-sum p |
| --- | ---: | ---: | ---: |
| PublicSearch/equality/16 | 6429.0 | 6472.0 | 0.0649 |
| PublicSearch/lossy/1 | 9902.5 | 10037.5 | 0.0649 |
| PublicSearch/composite/1 | 12078.0 | 12199.5 | 0.0433 |
| CompactPublicSearch/eight | 1228.0 | 1209.0 | 0.0022 |
| PublicSearch/exclusion/100 | 74482.5 | 74364.0 | 0.9372 |

The composite/1 exploratory difference was +1.01% with p=0.0433. An independent
six-sample interleaved recheck gave 13,907/14,094.5 ns/op and p=0.6991, with a
substantial shift in absolute times. A reproducible causal regression has not
been established. It is not intentionally accepted: the final integration must
repeat Search correctness/performance/allocation/retained-context gates.
The initial ABI hypothesis is unproven: hot equality lookup functions use
pointers, and preserving sizeof/field offsets alone does not establish ABI or
instruction equivalence.

Comparable 5s CPU/allocation profiles were collected for composite/1 with
GOMAXPROCS=1 and memprofilerate=16384. Both Search allocation paths are dominated
by Roaring array-container clones and rememberLocalPlan; reported B/op and
allocs/op are identical (8713/8). Both CPU profiles traverse searchSingle,
ranked All intersection, Between and Bitmap.And. They do not conclusively
attribute the small timing difference. Absolute subtree seconds/allocated bytes
must not be compared without operation counts (381,944/435,284 operations), and
profiled timings are not mixed with unprofiled results. Source-specific cause
and any required mitigation remain part of the full-goal investigation.

## Reproduction and verification

Use experiments/upsert-contention/controls.py with the baseline and candidate
binaries; output directory identity-controls. For the longer recheck, invoke
experiments/upsert-contention/repeat-search.py with repeatable --case selectors
for equality/16, lossy/1, composite/1, compact/eight and exclusion/100. Census
commands are unchanged from resource-update-implementation.md, sizes1M/5M,
with the interleaved order stated above. For profiles select exactly
BenchmarkSyncPublicSearch/composite/1 with -test.benchtime=5s, -test.cpuprofile,
-test.memprofile and -test.memprofilerate=16384. Filter pprof CPU/alloc_space
by the searchBatch stack to exclude population.

Full go test ./... and examples pass. Full go test -race ./... and examples
pass. Golangci-lint v2.12.2 with Go1.26.0 reports zero issues. Changed executable
lines: 700/751 (93.21%) against 2ea1bd5. Randomized exact and Lossy model cycles
also check directory consistency, and focused tests cover key/block movement,
operator transitions, slot compaction, handle reuse/exhaustion, rollback,
64-bit equality layout, and blocked validation with concurrent Search/writers.
Codec tests cover scalar/multi-value/uint32 limits, cross-word packing, caller
slice independence, hash collisions, page sharing and historical reclamation.
The native streaming producer is checked against every component source and
an independent concrete-membership census after multi-constraint updates,
Lossy fitting, Sync and slot compaction.
