# Production path redundant-work experiments

Status: active. Approved scope, controls and acceptance gates are in
[the experiment plan](production-path-experiment-plan.md).

Original main: `f6e355f4427d22470cfe5f19795c2fda8767be2b`.
Original dump: 96,630 rows, 1,447 IDs;
SHA256 `ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
Environment: Apple M1 Max, Go 1.27.3 darwin/arm64, timed P1/GOGC100.
All Go-heavy execution uses the shared benchmark lock. Timed entry is public
Index.Search with common fixtures, generated inputs outside Search timing.
Measurements below are intermediate investigations, not accepted optimizations.

## Candidate 1: equality posting reuse

`eq-adjacent` caches each previous raw optional value. Six interleaved pairs,
10,000 calls/case, show repeated integer/string/256-byte keys improving
22.15%/35.28%/25.78%, but alternating string/large keys regressing
17.70%/24.36% and distinct large keys 11.49%. This variant is not accepted.
The paired CPU profiles attribute material work to raw memory equality,
getOptional and copying the previous large key on each change. The generic
profile runner's search-label filter has no samples for these synthetic tests;
unfiltered CPU top and line views are the relevant evidence.

`eq-initial-run` stops raw comparisons permanently after the first mismatch and
stores the previous raw value only once. The same six-pair screen reduces the
large-distinct slowdown to 1.46%, still flagged, and large-alternating to 4.27%
(unresolved). Repeated large keys improve 37.83%. The source still adds a large
query value and admission state to the ordinary hot loop. Investigate isolating
the prefix in a helper before deciding whether this design can be accepted.

The first production mixed screen is +6.01%, unresolved; the initial-run screen
is -1.68%, unresolved. No production mixed improvement is established yet.
The empty-intersection cohort improves 25.12%/30.99% in these two screens, but
this alone does not satisfy the separate no-match and full-matrix gates.

## Shared additional controls

`redundant_eq_benchmark_test.go` compares integer, long-prefix string and
256-byte array keys with repeat/distinct/alternating/missing/mixed/absent modes.
Its scalar tests check public results, destination prefixes and bool.

`redundant_miss_benchmark_test.go` covers source sizes 2/8/64/80 and widths
1/5/15/100: absent anchor, absent non-anchor equality, disjoint equality
intersection, first/later range, missing lower endpoint, exclusion of final
matches, mixed hit/miss and hit controls. Scalar checks cover each combination.
Source 80 supplies fallback coverage; original production cohorts retain actual
production-data behavior. These are supplemental synthetic controls.

`redundant_production_miss_test.go` retains the full original production index
and mutates only query Activity or SlotTime to the Unix epoch. Independent
original-row scans must prove no matches. A third control mixes unchanged
queries with SlotTime misses. All widths use the existing public production
mean/tail harness; the Repeated bank is explicit, rather than claiming unique
short requests. Existing Fresh/100 and repeated-width cohorts stay separate.

### Prefix helper checkpoint

`eq-prefix` isolates raw-value capture and one initial run in a separate helper.
Groups shorter than eight rows keep the established class loop. The helper
consumes the first mismatching row once, seeds its posting/class result, then
returns to the legacy loop; getters are not replayed. A later repeat does not
restart admission. This avoids keeping large previous values in the ordinary
loop and bounds extra raw comparisons for initially distinct groups.

Six 10,000-call screen pairs remove the initial flagged large-key regressions:
large alternating +0.68% and distinct +0.07%, unresolved; repeat -35.49%.
The full matrix gives Fresh mixed 14059.5 -> 13922.5 ns (-0.97%, unresolved),
empty intersection 4292.5 -> 3012 ns (-29.83%). Two no-match means are flagged:
source64/width100/later +2.84% and source64/width5/first +4.39%. These remain
under longer confirmation; the candidate is not yet accepted.

Full original-dump tests/examples and vet pass; changed executable coverage is
33/33 (100%). Initial lint found only fixture layout and scalar-test complexity;
these are being corrected without changing the measured production snapshot.
The supplemental non-anchor miss control keeps the first equality keys present
while failing its range, then uses missing secondary keys on later queries.
This ensures the first-query anchor choice does not bypass the intended typed
non-anchor rejection path. Entire result batches must remain empty.

The 100,000-call confirmation keeps mixed neutral (-0.16%), empty intersection
-30.20%, large distinct -0.37% and alternating +0.65% unresolved. The late miss
remains +1.55% (flagged); short first miss becomes +1.14%, unresolved. Paired
500,000-call CPU profiles reveal that the late-miss fixture takes Local fallback:
its stored ranges have one distinct endpoint, below the eight-endpoint compact
Between admission floor. Neither applyBatchMasks nor the new prefix helper has
CPU samples there. Its unchanged Local source still requires investigation;
extra raw comparisons in the new kernel do not explain this particular flag.
A free helper removes the unnecessary Eq method-set extension as a separate
correction hypothesis. No causal claim about method metadata is established.
The fixture must also gain independently verified compact-range controls rather
than using source cardinality alone as evidence of Typed dispatch.

Untimed counters on the frozen original and prefix sources show 100 -> 1 key
encodes/lookups for 100 repeated values, 100 -> 100 for alternating/distinct,
and zero on missing values; getters stay 100 in every case. Full counter source
and both outputs are preserved separately from timed binaries.

### Explicit route coverage

The supplemental compact fixture now uses eight endpoint values and omits
Exclude except in the exclusion-specific case. Build deliberately disables
narrow-mask preparation when exclusions exist; this is an additional reason
not to infer a route from source cardinality. The original Local fixture is
retained unchanged in behavior. Internal Build assertions verify compact
admission and the selected anchor's cardinality for sources 2/8/64/80; source
80 remains a capacity fallback. Public row/union-first/later miss cases exercise
sparse per-row masks with wide unions and globally tiny surviving unions.
All route assertions and supplemental scalar matrices pass. Final fixture lint
is clean. `eq-final` freezes the free-helper source with these common controls;
its full matrix and independent longer confirmations are running before any
candidate commit. Earlier variants remain archived as intermediate evidence.

### Accepted candidate 1

Accepted source: `eq-final`, original parent `f6e355f`.
The [prepared identities](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/production-path/eq-final/pair/prepared.json)
and [lossless patch](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/production-path/eq-final/pair/source.patch.json)
identify the exact production files. The helper is a free function, with no
new method capability or retained query state. A group shorter than eight rows
keeps the existing class loop; eight is a conservative amortization floor,
validated by short-group controls, not a universal optimality claim.
Initially distinct values pay one extra raw comparison; later raw repeats do
not restart admission. Complete posting-result masks remain valid for every
incoming mask. Missing values and physical posting aliases retain their meaning.

Six interleaved full-matrix samples use 10000 calls/case, with 578 mean/tail
metrics and no slower flags. Separate six-pair confirmations use 100000 calls
only for the primary workload and risk controls. The following deltas describe
these exact synthetic/stress distributions, not live traffic frequencies.

| Workload | Full matrix | Longer confirmation |
| --- | --- | --- |
| Production mixed/100 | 14011 -> 13933 ns/op (-0.56%) | 14263.5 -> 14593.5 ns/op (+2.31%, unresolved, p=0.818) |
| Production empty intersection/100 | 4374.5 -> 3064 ns/op (-29.96%) | 4263 -> 3168 ns/op (-25.69%) |
| Large alternating keys | 8673 -> 8436 ns/op (-2.73%) | 8434.5 -> 8502 ns/op (+0.80%) |
| Large distinct keys | 17934 -> 17702.5 ns/op (-1.29%) | 17622.5 -> 17926 ns/op (+1.72%) |
| Local later miss/64/100 | 18265 -> 18291.5 ns/op (+0.15%) | 18733.5 -> 18835 ns/op (+0.54%) |
| Typed intersection miss/64/100 | 3423 -> 3537 ns/op (+3.33%) | 2845 -> 2750.5 ns/op (-3.32%) |
| Missing string input | 1319.8 -> 1628.5 ns/op (+23.39%) | 970.1 -> 978.25 ns/op (+0.84%) |

All confirmation latency flags are non-slower. Read unresolved movements as
unresolved, not proof of equal latency or universal regression freedom. The
initial missing-string median had bimodal samples (about 0.96/1.65 us), so its
+23.39% unresolved full-matrix movement was explicitly included in confirmation.
The old Local flags and the newly explicit Typed intersection control were
also included rather than being hidden in mixed results.

Cold Build: 1.54718e+08 -> 1.5848e+08 ns/op (+2.43%). Repeated Build: 1.50993e+08 -> 1.50073e+08 ns/op (-0.61%). Retained probe: 1.50428e+08 -> 1.49531e+08 ns/op (-0.60%). 2.57876e+06 -> 2.57874e+06 retained-B/index (-0.00%).
These lifecycle differences do not establish a general Build or retained-memory
change. Cold allocation totals are identical; repeated allocation differences
are small pool/GC movements. Primary Typed production cases stay at zero warm
bytes/allocations; Local fallbacks retain their established allocation behavior.
No Index or recycled-context fields are added.

Full original-dump tests/examples, vet, lint and meaningful race checks pass.
Changed executable lines covered: 33/33 (100.0%).

## Candidate 4: previous Between class result

Parent: accepted candidate 1, `173fb637`.
The legacy wide kernel already compares current and previous raw endpoints.
When equal, it now reuses the previous complete result mask directly, rather
than searching class keys again. A changed raw query still resolves its boundary
class, including returning to an older class. The persistent boundary-key scalar
is replaced by a result mask; no query state is retained outside this call.

The `between-previous` six-pair 10000-call screen improves the older-class repeat
control 9.00% (4542 -> 4133 ns/request). Unique classes, equal-boundary but distinct
raw queries, empty results and full-width controls have no slower flags. Fresh
production mixed is -0.59%, unresolved; this is not yet a production speedup.
The final common controls add a 256-byte-key legacy-wide fixture. Independent
scalars check output prefixes and bool. A direct kernel test covers sparse
original slots, unknown IDs, wildcard bit 63, skipped zero masks, missing bounds,
and returning to prior classes with different incoming masks.

Untimed diagnostics on both frozen sources instrument only the class-key loop.
The ordinary repeat and empty controls reduce class comparisons 99 -> 0;
returning to an older class reduces 1464 -> 136. Distinct raw queries remain
1275 -> 1275, different raws in one class 99 -> 99, and alternating mixed
queries 148 -> 148. Endpoint reads stay 200 and result-mask evaluations are
unchanged (1/16/50/1/1/2 by control). The diagnostic source, instrumentation
recipe and scalar assertions are archived separately from timed binaries.

### Accepted candidate 4

Accepted source: `between-final`, exact parent `173fb637`.
The [prepared identities](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/production-path/between-final/pair/prepared.json)
and [lossless patch](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/production-path/between-final/pair/source.patch.json)
record the measured source. The same complete mask can be reused with different
incoming masks; cache the class result, never the filtered current-row mask.

Six 10000-call full-matrix pairs cover 590 latency metrics. Three exploratory
flags (boundary-equal/16, Local missing-anchor/5 and missing-equality/1) are
individually included in six 100000-call confirmations. The first confirmation additionally flags the production empty-intersection
mean (+1.63%) and p99 (+4.64%). One independent reproduction uses the same
binaries, complete pattern and 100000 calls, followed by a combined analysis
of all twelve samples per version. No slower combined confirmation flag remains. A changed raw value retains global boundary-class reuse, including
large keys and nonmatching queries; unchanged values avoid the class scan.

| Workload | Full matrix | Combined confirmation |
| --- | --- | --- |
| Return to earlier integer class | 4538.5 -> 4153 ns/op (-8.49%) | 4457 -> 4117.5 ns/op (-7.62%) |
| Distinct integer queries | 8759 -> 8665.5 ns/op (-1.07%) | 8546.5 -> 8623 ns/op (+0.90%) |
| Empty integer result | 3125 -> 3130 ns/op (+0.16%) | 3073.5 -> 3107.5 ns/op (+1.11%) |
| Return to earlier 256-byte-key class | 16098 -> 15757 ns/op (-2.12%) | 15811 -> 15612.5 ns/op (-1.26%) |
| Distinct 256-byte-key queries | 39421 -> 38646.5 ns/op (-1.96%) | 38122 -> 37856 ns/op (-0.70%) |
| Empty 256-byte-key result | 13106.5 -> 12706.5 ns/op (-3.05%) | 12719.5 -> 12651.5 ns/op (-0.53%) |
| Production mixed/100 | 13755.5 -> 13787 ns/op (+0.23%) | 13849.5 -> 13874.5 ns/op (+0.18%) |
| Production empty intersection/100 | 3038 -> 3049 ns/op (+0.36%) | 2974.5 -> 3020.5 ns/op (+1.55%) |

These are paired stress controls; unresolved changes do not establish equal
latency or a general production acceleration. Full raw results and p-values
include the initial flags and every selected no-match control.

Cold Build: 1.5717e+08 -> 1.56668e+08 ns/op (-0.32%).
Repeated Build: 1.50574e+08 -> 1.49716e+08 ns/op (-0.57%).
Retained heap: 2.57876e+06 -> 2.5797e+06 retained-B/index (+0.04%).

Retained heap remains about 2.58 MB/index (initial median +939 bytes,
p=0.310, unresolved). No Index, pool or query-lifetime fields are added.
Warm Typed allocations remain zero; no allocation growth is established.
Original-dump tests/examples, vet, lint and meaningful race checks pass.
Changed executable lines covered: 15/15 (100.0%).

## Candidate 3: posting grouping

Current acceptance blockers and corrections: [investigation](production-grouping-investigation.md).

Parent: accepted candidate 4, `c0f3c9db`. `grouping-hash` replaces the repeated
suffix scans with a common single-posting pass and a call-local mixed-group
identity table. First-appearance group order and original row order are kept.
The already classified prefix is carried into mixed processing; the first
proved different row is seeded once in the refined `grouping-final` source.
A cached last non-first posting avoids rehashing repeats separated by the first
posting. Exact pointer comparisons resolve collisions; a 128-row collision
correctness test also checks the row+1 encoding at row 127.

The initial six-pair 10000-call screen improves 128 distinct postings 15.60%,
128-posting Eq misses 30.45%, range misses 15.78% and nil mixes 16.53%. One/two
posting groups and production mixed have no slower flags. These are initial
controls, not final acceptance or a general production acceleration claim.

Untimed public-equivalent Search diagnostics preserve identical getter-order
hashes, getter counts, scalar outputs and bool for single/two/128/nil/tail/empty
and later-oversized modes. For 128 distinct postings, visited grouping positions
(including linked-row materialization) fall 8384 -> 255, identity comparisons
8256 -> 295 in this run; collisions can change the latter count. Single posting
visits fall 256 -> 128; two postings 383 -> 192; all-nil stays 128. No completed
filter or getter work is replayed. Mixed grouping uses 640 bytes of call-local
ordinal arrays, with no new Index or pooled-context fields. Its diagnostic peak
accounts for coexistence with operand scratch.

Later-oversized fallbacks are calibrated separately: the initial wide control
costs about 444424 ns/call, so 300 calls target about 133 ms; two-group fallbacks
use 1000 calls. Other controls retain 10000 calls. This avoids spending seconds
per sample on an unchanged expensive fallback while preserving six paired runs.

## Accepted candidate 3: bounded stable grouping

Final phase `grouping-asymmetric-clean`, exact parent `c0f3c9db`. All unsuccessful layouts,
reproductions, paired profiles and corrections remain in
[the grouping investigation](production-grouping-investigation.md).
The caller scans leading nil postings once and returns immediately for an empty
chunk. It supplies the first known posting to the non-generic helper. A single
group avoids the outer scan. For mixed low-diversity chunks, the helper completes
the first group and returns its negated size; the caller consumes it once before
the parent's remaining-group loop. Prefix marks are written during capture and
suffix marks are assigned during collection, replacing a whole-buffer clear.
Prefix nil marks are never relevant. Other groups retain bool marks and the
parent's fused grouping/filter loop. Chunks of at least
64 rows enter hash arrangement only after four distinct prefix postings or
sixteen distinct spread samples;
hash bits skip unnecessary probe comparisons but collisions still compare
pointers. Two reused prefix buckets or four reused spread buckets keep the
ordinary loop, avoiding the reproduced dense-collision table cost. Conservative probe
failure preserves that path. The helper returns its captured posting with a
negative first-group size; assembly confirms the caller no longer saves its old
reference across preparation. The overall frame did not shrink, and no such
memory improvement is claimed.

The non-generic helper compacts posting representatives in already processed
scratch slots and arranges each group's rows in original order. After hashing,
its table bytes become group ends. Each first row temporarily carries its end
above eight low ordinal bits; the caller clears the tag before passing rows to
filters. This preserves bool marks and avoids new pool fields or generic Index
dictionary entries. All-empty chunks return without a second scan. Getter and
filter order, destination prefixes, duplicates, output order and bool agree with
the independent scalar oracle. The source group still independently checks its
cardinality and keeps Local fallback when later postings exceed 64 IDs.

| Workload | Full matrix | Calibrated confirmation |
| --- | --- | --- |
| One group | 3164 -> 3149 ns/op (-0.47%) | 3182 -> 3156.5 ns/op (-0.80%) |
| Two contiguous groups | 3440 -> 3403.5 ns/op (-1.06%) | 3415.5 -> 3402.5 ns/op (-0.38%) |
| 15 groups at hash boundary | 4894 -> 4517 ns/op (-7.70%) | 4802 -> 4475.5 ns/op (-6.80%) |
| 16 groups below hash boundary | 4964 -> 4989 ns/op (+0.50%) | 4990.5 -> 4998 ns/op (+0.15%) |
| 128 groups | 29221.5 -> 24959 ns/op (-14.59%) | 29644.5 -> 25092 ns/op (-15.36%) |
| 128-group Eq miss | 14446.5 -> 10142 ns/op (-29.80%) | 14266.5 -> 10105.5 ns/op (-29.17%) |
| Production mixed/100 | 13543 -> 13538.5 ns/op (-0.03%) | 13598.5 -> 13553 ns/op (-0.33%) |
| Production empty intersection/100 | 2969.5 -> 2931.5 ns/op (-1.28%) | 2951 -> 2927.5 ns/op (-0.80%) |

Supplemental collision control: 65920 rows, 384 IDs, 32768 distinct two-ID postings; setup chooses matched collision structures rather than identical query keys across allocations. Both variants use identical fixture code and public timed Search. Six 100000-call pairs produce no slower flag for any of the eight cases. Primary production fixtures remain separate and byte-identical.

Colliding/128/empty: 14802.5 -> 14657.5 ns/op (-0.98%, unresolved).
Colliding/128/hit: 29367.5 -> 29023.5 ns/op (-1.17%, unresolved).
The before/after CPU profiles and admission rationale are recorded in the grouping investigation.

All broad-screen slower flags receive longer paired confirmation. The combined
confirmation joins disjoint calibrated case partitions, preserving each metric
and every original sample in its recorded partition. The short 100 ns anchor-miss
case uses 24 fixed independent process pairs at two million calls (~200 ms);
its earlier 10 ms pooled signal remains archived and explicitly reconciled in
the investigation. Other metrics retain six or twelve paired samples. No
confirmed slower search flag remains in the adequately timed evidence; this
does not prove equal latency or universal production acceleration. Original
exploratory flags remain archived. No-match cases form a separate acceptance
gate, including all-empty batches, nonanchor misses, first/later ranges, missing
endpoints, empty intersections, exclusions, tiny/wide/adaptive and Local paths.

Untimed single: visits 256 -> 129, pointer comparisons 128 -> 127, flag writes 256 -> 128, peak fixed live scratch 5504 -> 5504 bytes; 514 getters unchanged.
Untimed two: visits 383 -> 388, pointer comparisons 192 -> 193, flag writes 256 -> 192, peak fixed live scratch 5504 -> 5504 bytes; 514 getters unchanged.
Untimed two-contiguous: visits 320 -> 322, pointer comparisons 192 -> 192, flag writes 256 -> 192, peak fixed live scratch 5504 -> 5504 bytes; 514 getters unchanged.
Untimed three-contiguous: visits 383 -> 385, pointer comparisons 255 -> 255, flag writes 256 -> 213, peak fixed live scratch 5504 -> 5504 bytes; 514 getters unchanged.
Untimed unique: visits 8384 -> 387, pointer comparisons 8256 -> 292, flag writes 256 -> 2, peak fixed live scratch 5504 -> 5504 bytes; 514 getters unchanged.
Untimed nil: visits 5589 -> 344, pointer comparisons 5461 -> 174, flag writes 213 -> 2, peak fixed live scratch 5504 -> 5504 bytes; 384 getters unchanged.
Untimed tail: visits 257 -> 259, pointer comparisons 129 -> 129, flag writes 256 -> 129, peak fixed live scratch 5504 -> 5504 bytes; 514 getters unchanged.
Untimed eq-miss: visits 8384 -> 387, pointer comparisons 8256 -> 293, flag writes 256 -> 2, peak fixed live scratch 5504 -> 5504 bytes; 260 getters unchanged.
Untimed range-miss: visits 8384 -> 387, pointer comparisons 8256 -> 294, flag writes 256 -> 2, peak fixed live scratch 5504 -> 5504 bytes; 514 getters unchanged.
Untimed late: visits 8384 -> 387, pointer comparisons 8256 -> 288, flag writes 256 -> 2, peak fixed live scratch 5504 -> 5504 bytes; 9022 getters unchanged.
Untimed all-nil: visits 128 -> 128, pointer comparisons 0 -> 0, flag writes 128 -> 0, peak fixed live scratch 3456 -> 3456 bytes; 129 getters unchanged.
Counters include classification, probing, scattering and legacy scans; they
run only in separate diagnostic clones. Getter trace and output hashes agree.

Cold Build: 1.55043e+08 -> 1.5539e+08 ns/op (+0.22%).
Repeated Build: 1.48348e+08 -> 1.47462e+08 ns/op (-0.60%).
Retained heap: 2.57876e+06 -> 2.57968e+06 retained-B/index (+0.04%).

The explicit resource gate checks 1433 Search/fallback/retained metrics, with longer reproduction of every initial positive Search allocation movement. No confirmed increase remains; retained heap +0.036% is unresolved (p=0.132), not proof of equal memory.

Warm Typed allocations remain zero. Original-dump tests/examples, vet, lint and
meaningful race checks pass. Changed executable lines covered: 152/154 (98.7%).
