# Posting-group investigation

Status: active; candidate 3 has not passed acceptance and is not committed.
Immediate parent: `c0f3c9db0fdc6be17c10659d50c487505e33d0b7`.
See the [approved plan](production-path-experiment-plan.md) and
[main report](production-path-experiments.md). This is an investigation record,
not a claim that the current working source is ready for production.

## Reproduced costs and corrections

- `grouping-hash`: the first single-posting/identity-table screen improves 128
  distinct groups about 15.6% and their Eq misses about 30.5%.
- `grouping-final`: the initial full matrix flags two contiguous groups.
  A separate six-pair 100000-call reproduction confirms +3.13% (p=0.004329).
  Paired 750000-call CPU profiles locate 100 ms in linked-row materialization
  versus about 30 ms of the parent's grouping scan. This variant is not accepted.
- `grouping-pair`: exactly two groups use opposite ends of existing row scratch;
  the table is created only on a third identity. The corrected two-contiguous
  screen improves 2.57%; its helper has 40 ms sampled flat CPU versus 140 ms in
  the earlier helper. A full 667-metric matrix has no slower flags, but longer
  confirmation finds three contiguous groups +2.12% (p=0.041126).
- A separately calibrated 1000000-call three-contiguous profile takes about
  3.58 seconds CPU. It locates 50 ms in converting the captured second prefix
  into links and 80 ms in linked-row materialization. This profile count targets
  usable CPU samples; it is not the default search benchmark iteration count.
- `grouping-prefix`: keep the second prefix in row scratch until group one is
  consumed; restore its order with reversal and overlap-safe copy, then append
  only later linked additions. Untimed three-contiguous linked traversal falls
  85 -> 42. Getter-order/output hashes, getter counts and bool stay identical.
  Large overlapping prefixes and returning to the second group are checked
  against both parent and candidate. The long screen has no slower flags,
  but small positive movements for three groups remain under investigation.

Source/input/binary identities, lossless patches, raw measurements, scalar
checks, counter recipes and paired profiles are archived under
`docs/experiments/production-path/grouping-{hash,final,pair}/`.
The current `grouping-prefix` evidence remains in its task directory until its
outcome is final. No private dump or executable binary is committed.

## External-load evidence and confirmation

The next full matrix produces 98 exploratory slower latency flags, including
unchanged Local and short paths. These are not dismissed as noise. A following
fallback stage detects an external Docker build and stops. A later confirmation
also overlaps external Docker work; its interrupted records are preserved.
Host snapshots then show StorageManagement services consuming about 1.5-2 cores
and Docker VM activity. These observations identify inadequate isolation, not
proof that any particular latency movement is caused by that background work.

An initial blanket host-CPU cutoff (40% for one external process or 80% in
aggregate, percentages of one core) stopped measurements even for ordinary
macOS services. Its necessity was tested with an A/A control: both labels use
hardlinks to the exact same frozen parent binary. Fifteen preselected changed-
and unchanged-path controls produce 23 latency metrics, each with six pairs.
None has a resolved label difference. Mean movements range -1.35% to +1.25%,
while median external CPU is about 159-163% and the observed maximum 266.5%.
This does not prove equivalence or exclude smaller effects; it gives no basis
for making that arbitrary blanket cutoff an acceptance condition.

The observed-load driver retains external build/test isolation, including
Docker exec/run/build commands. It samples host activity once per second,
excluding its own process tree, and records ordinary OS activity in each run.
An observed build/test overlap stops only this task's child process group;
stdout and overlap metadata remain, and the same command is retried.
Interrupted filenames are excluded by the summarizer's accepted
baseline/candidate suffix check. No selection depends on measured speed.
All candidate slow flags still require independent confirmation and correction;
the A/A control does not clear a candidate flag.

All original full-matrix flags and focused three-group controls remain selected.
Counts are calibrated solely from frozen baseline medians toward 200 ms:
23 cases use 20000 calls, 15 use 50000, and 67 use 100000. Counts are at least
twice the full-matrix count; primary mixed and empty-intersection production
controls retain 100000. Each case gets six interleaved pairs. Their disjoint
case summaries are combined without pooling samples or changing p-values.

Acceptance still requires resolving reproduced slowdowns, lifecycle probes,
original-dump tests/examples, vet, lint, meaningful race checks, changed-line
coverage of at least 90%, documentation, and preservation of unrelated changes.
Candidates 2 and 5, cumulative comparison and the main merge remain pending.

## Correctness checkpoint

Original-dump tests and examples, vet, lint and meaningful race checks pass on
the unchanged `grouping-prefix` production snapshot. Changed executable-line
coverage is 109/109 (100%). Lint initially found excessive nesting in the
getter-order test; extracting query construction and expected-order helpers
preserves all six cases. The full checks were repeated after that test change.
Performance acceptance and candidate 3's separate commit remain pending.


## Prefix confirmation and bounded-probe correction

Pooling the original and one independently repeated calibrated run gives seven
resolved slower metrics for `grouping-prefix`: Local missing/100 mean +1.09%,
Repeated tiny/15 p99.9 +140.68%, three-group contiguous means +0.78% (100 rows)
and +2.79% (16 rows), three-group interleaved/16 +1.83%, nonanchor source64/1
+1.79%, and typed source8/15 row-later rejection +0.89%. These results fail the
acceptance gate; they are not cleared by the separate correctness checkpoint.
The retained initial six-pair and pooled summaries distinguish exploratory
selection from the final comparison.

Paired CPU/memory profiles show group-link materialization work. The Local
profile spends time mainly in unchanged ranking and lookup planning; its exact
latency cause remains unresolved. Runtime traces of Repeated tiny/15 contain
1580 read-mem-stats stop-the-world events per version with similar median
length (about 12.6 microseconds). Go's benchmark timer reads memory statistics
on both StartTimer and StopTimer; that common work alone does not establish a
candidate-specific tail cause. Generic Index dictionaries grow 864 to 896
bytes in ten instantiations; this is a measured layout difference, not causal
proof for every slowdown.

`grouping-arrange` removes generic forwarding and linked traversal. A
non-generic helper builds contiguous stable row groups, reuses the existing
128-byte used buffer for group ends, and returns before operand scratch is
live. The pool remains 3456 bytes; measured peak scratch remains 5504 bytes.
Unique-posting visits fall 8384 to 255 and pointer comparisons 8256 to 295,
with identical scalar results and getter traces. Its initial screen still
flags three-group/16 and four-group/128 cases, so it is not accepted.

`grouping-probe` keeps the original fused filtering loop for low diversity,
reuses the initial same-posting run, and hashes only chunks of at least 64 rows
where a bounded probe proves sixteen distinct postings. Compact posting
representatives occupy already processed scratch slots. Its first screen
shows benefits for many groups but slower low-diversity cases: 15 groups at
widths 63/64/128, 16 groups at width63, and 8 groups at width128. Longer paired
reproduction and focused profiles are pending. Width63 never enters the probe;
its movement cannot be attributed to probe comparisons without further evidence.


The `grouping-probe` independent 100000-call reproduction confirms all five
screen flags: +6.35% (15 groups/128), +6.30% (15/63), +6.55% (15/64), +3.83%
(16/63), and +4.40% (8/128), all interleaved. Paired 500000-call CPU profiles
cover 15/128 and 16/63. The latter cannot execute either diversity helper; its
chunk flat CPU rises 260 to 420 ms while grouped-filter cumulative CPU is
1760 versus 1780 ms. ARM64 assembly shows the enlarged chunk frame (288 to
336 bytes); Index dictionary sizes remain 864 bytes. These observations
localize additional grouping/dispatch cost but do not by themselves prove
that the frame size causes the latency change. In 15/128, the sixteen-pointer
linear probe also has 30 ms of flat sampled CPU.

The next correction, `grouping-select`, moves classification into a
non-generic helper and restores the original fused fallback loop's structure.
A positive sixteen-distinct proof uses four hash-bit words to bypass exact
pointer scans for unseen buckets; hash collisions still receive exact checks.
Single-posting batches return one stable group without an outer mark scan.
The pool and Index dictionaries do not grow. This variant must pass the same
previously failing cases and the complete production/no-match matrix before
acceptance; it is not an accepted replacement yet.


## Bool-preserving row-end correction

The `grouping-select` screen still flags interleaved 8/15/16-group cases.
The paired `grouping-probe` ARM64 listings identify extra instructions in the
uint8-mark loop: a nonzero mark or unequal posting branches through an added
ORR/JMP block, whereas the parent bool loop branches directly to its increment.
This changes the frequently visited suffix loop even when no hash/probe runs.
Moving classification alone therefore does not remove all added work.

`grouping-tags` restores bool marks and the original fallback source loop.
After arranging hashed rows, the no-longer-needed hash table stores group ends.
Each group's first row temporarily encodes its end above eight ordinal bits;
the caller strips the tag before invoking any filter. No invalid bool or pointer
representation is used and no field is added to scratch. A zero-group result
also distinguishes an entirely empty chunk from the negative fallback sentinel,
removing the double empty-chunk scan found in `grouping-select` counters.

Untimed counts for the frozen tagged source: single-posting visits 256 to 128,
128-distinct input/probe/scatter visits 8384 to 271 and pointer comparisons 8256 to 293, all-empty
visits 128 to 128. Peak fixed live scratch stays 5504 bytes (3456 all-empty),
with identical scalar outputs, getter counts and getter trace hashes. Pointer
hash collisions depend on allocation addresses; these counts describe the
recorded diagnostic run, not an invariant timing counter.

Its six-pair 20000-call screen no longer flags the reproduced 8/15 interleaved
slowdowns. Two exploratory slower flags remain: 15 contiguous groups/63 and
unchanged nonanchor source64/1. Neither is dismissed or cleared here. The full
production, no-match, grouping and fallback matrix, lifecycle probes and
calibrated confirmations are now running on this immutable source snapshot.


The tagged variant's calibrated confirmation retains seven slower grouping
means: 15 groups at widths 100 (range miss, +1.78%) and 64 (contiguous +2.40%,
interleaved +2.72%); 8 groups/128 (contiguous +0.94%, nil mix +1.30%); and
one different final query at widths100/128 (+2.91%/+2.44%). It therefore fails
acceptance. Other flagged no-match controls did not remain slower. Production
mixed/100 is -0.30%, unresolved; 128 distinct groups improve 13.42%. Retained
heap medians are identical (2578752.5 bytes/index); warm search allocations stay
zero. These benefits do not excuse the seven grouping regressions.

The initial tag counter omitted revisits for row-end tag construction. Its
corrected clone counts 399 rather than 271 visits for 128 distinct groups, and
129 rather than 128 for a single group; output descriptor consumption remains
separate. Initial records remain under `counter-initial-omitted-tags`. This
instrumentation correction affects no timed binary or measured latency.

Paired 500000-call CPU profiles cover the final-query outlier and 15 groups/64.
The outlier spends 70 ms flat (80 ms cumulative) in the new prepare helper,
including 60 ms on prefix traversal and repeated first-pointer admission tests;
the subsequent legacy loop still rescans that prefix. Untimed outlier visits
rise 257 to 387 and comparisons 129 to 258. That duplicated work is corrected
in `grouping-fused`: the helper completes the first group, marks its prefix
while capturing it, and assigns suffix marks while scanning only the remainder.
Every later nonempty row gets a fresh mark; prefix nil marks are never relevant.
The caller consumes that first group once before the parent's remaining-group
loop. This also removes a separate whole-buffer clear, while retaining bool
marks, fixed scratch, exact pointer grouping and getter order. Validation of the
new immutable source is pending; it is not an accepted candidate yet.


The fused counter confirms the outlier's visits fall 387 to 259 (parent257),
identity comparisons 258 to 130 (parent129), and flag writes 256 to 129.
Across two interleaved groups, flag writes fall 256 to 192; for 128 distinct
postings they fall 256 to 2, with 399 visits and 295 pointer comparisons in
this diagnostic allocation layout. Scalar outputs and getter trace hashes
agree in every diagnostic mode. The shared scratch peak remains unchanged.

The fused screen's original outlier and 15-group flags do not remain resolved.
A separate six-pair 100000-call reproduction of its four new screen flags and
two prior failure controls retains only all-empty/128: 595 to 621.25 ns/request,
+4.41%, p=0.002165. The other five cases have no resolved slower flag. The
paired all-empty profile uses 2000000 calls solely to obtain about 1.2 seconds
of CPU for this sub-microsecond case; this is a calibrated diagnostic profile,
not the default timing count. Preparing groups consumes 190 ms sampled flat
CPU (180 ms on its empty traversal); parent chunk flat CPU is 130 ms. Posting
lookup cumulative CPU is similar (690 versus 670 ms). These data locate the
changed traversal/dispatch cost; they do not assign all elapsed time to the
helper call instruction itself.

The next source, `grouping-first`, scans leading nil postings in the caller and
returns immediately for an empty chunk. It passes the first known nonempty
posting and row to the helper, avoiding another leading-nil scan and repeated
first-pointer admission tests. The matching-prefix loop checks posting identity
before nil admission. First-group reuse, mark assignment and stable hash groups
otherwise retain the fused design. Original scalar/getter-order/concurrent
preflight tests and lint pass; timing and final acceptance remain pending.


## Collision admission and captured-reference return

The `grouping-first` ordinary full matrix has 738 latency metrics. After one
predeclared independent reproduction, retaining all original samples, five
slower metrics remain: Local source64/100 first-range rejection +1.22% and
empty equality intersection +2.56%; Repeated production intersectzero/5 +1.73%,
storezero/5 +1.50%, and tiny/15 p99.9 +141.92%. This source is not accepted.
The paired Local CPU profiles locate time in ranking, planning and interface
lookups. Eight inspected C7 functions retain the same instruction counts and
PC-normalized instructions, except the expected defer-wrapper relocation in
Search. Index dictionaries remain 864 bytes. Physical function placement changes;
its cache/timing effect is a hypothesis, not a proved explanation or a waiver.

A separate adversarial collision control uses 65920 rows, 384 IDs and 32768
unique two-ID postings. Seeding the IDs fixes insertion order; sixteen endpoint
values and maximum ID383 prove native Between preparation. An earlier 32768-ID
fixture exceeded the native maximum ID16383; its route assertion stopped the
comparison before timing. The failed setup and corrected source remain separate.

Both compared binaries receive identical fixture code. Setup selects either
one posting per bucket or distinct postings in one bucket using the same address
hash as the candidate. Actual selected keys depend on allocation, so this is a
structurally matched adversarial control, not a byte-identical production query
bank. Timed code uses public Index.Search; private identity is read only during
setup. Scalar checks verify all IDs, existing prefixes and bool before timing.

Six 10000-call pairs followed by independent six 100000-call pairs reproduce
slower colliding cases: +11.92% empty/128, +6.12% hit/128, +5.36% empty/64 and
+1.21% hit/64. A paired 200000-call profile records 1130 ms flat CPU in hash
arrangement, concentrated on table probing; the parent's entire chunk has
960 ms flat CPU. These sampled totals identify extra table work without
attributing every elapsed nanosecond to that loop.

`grouping-guard-return` adds a conservative four-collision limit to both
sixteen-distinct admission probes. A crowded sample keeps first-group reuse and
the ordinary bool-marked loop. Exact pointer equality remains mandatory for an
admitted hash group. Returning the already captured first posting with a negative
first-group count removes its unconditional caller stack save before preparation.
Assembly confirms that removed store; the overall C7 frame remains 336 bytes
versus the parent's 320, so no frame-size reduction is claimed.

Its primary 68-metric, six-pair 20000-call screen has no slower flag, including
all previous Local and short-production failure controls. A separate unchanged
collision harness passes six 10000-call pairs and six 100000-call confirmations
without slower flags. Colliding/128 mean movements are -0.65% (empty) and +1.55%
(hit), unresolved; spread/128 improves 24.44% (empty) and 15.22% (hit). Search
allocations remain zero. These results do not prove equal latency or clear the
primary gate: its full production/no-match matrix and calibrated confirmation
remain pending on the immutable guarded source.

The new late-collision correctness case deliberately supplies sixteen different
prefix buckets, then 112 postings in one later bucket. Thus it exercises actual
hash collision resolution after admission; the old all-colliding prefix now
correctly chooses the ordinary loop. Full checks and meaningful race validation
must cover this new case before an accepted commit.

The guarded sixteen-group full matrix and calibrated confirmation retain three
slower cases around fifteen groups. An independent six-pair 100000-call repeat
confirms interleaved/64 (+1.25%) and range-miss/64 (+1.74%). Lowering both proofs
to eight (`grouping-crossover`) helps these distributions, but independent
100000-call confirmation finds seven/interleaved/64 +2.12% and eight/contiguous/128
+2.14%. Paired profiles show 250 ms flat hash arrangement for the latter, while
seven groups still use the ordinary loop after an unsuccessful diversity probe.
These observations motivate separate prefix-four and spread-sixteen proofs;
the prefix collision limit becomes two so four colliding identities cannot
bypass the crowding guard. This is a new unaccepted experiment, not evidence
that the crossover or unchanged small-group cases are safe.

The formatted, frozen `grouping-asymmetric-clean` screen covers 135 latency
metrics. Interleaved groups improve 2.47% at seven/64, 8.12% at fifteen/64 and
14.33% at 128/128; the latter's Eq-miss case improves 29.14%. Production
mixed/100 is effectively flat. Six exploratory slower flags remain. The full
814-metric matrix independently flags six metrics, including Repeated mixed/5
(mean +3.54%, p99 +6.69%), fifteen/contiguous/100 (+3.25%) and three short
Typed-miss controls. These are unresolved signals, not an accepted design or
causal attribution; every flagged case is included in calibrated confirmation.

The full lifecycle samples have no resolved resource increase under the same
exploratory rank check. Retained heap moves from 2578756.5 to 2579679.5 bytes
per index (+0.036%, p=0.132), so equal memory is not proved. Both revisions
retain the same Index/pool fields. A fallback/100 first screen reports one
additional B/op at 300 calls; its six longer 2000-call pairs have exact
medians 183280.0 versus 183280.5 B/op (p=0.913). Both round to 183280 in
the abbreviated output; the unrounded movement is unresolved. All observed Search allocation increases now receive
explicit longer confirmation, including fallback cases.

The combined first calibrated confirmation has two remaining slower signals:
TypedMiss Source8/Width15/rowlater (+2.92%) and Source8/Width5/anchor (+1.63%).
The previously flagged production and grouping cases do not retain slower
flags. One independent reproduction will repeat the complete affected count
partition with identical binaries and requests, pooling every original and
repeat sample. No timing-based exclusions are allowed. The explicit resource
gate covers 1433 Search/fallback/retained metrics and finds no confirmed
increase, preferring longer Search evidence wherever available.

The eight collision confirmations have no slower flag. The independent primary
repeat clears rowlater/15 but pooled twelve-sample anchor/5 remains +1.48%
(p=0.0249), blocking acceptance. Its 100000 calls last about 10 ms, below the
intended 200 ms calibration target because of the global iteration cap. An
explicit focused duration experiment keeps the same frozen binaries and
records six pairs at 2 million calls (~203 ms) and 20 million (~2.03 s), plus
paired 20-million-call CPU profiles. These counts apply only to this 100 ns
diagnostic case; they are not a default request-bank size. No original
measurement is removed or silently replaced, and no layout cause is asserted.

The focused 2-million-call six-pair control is noisy (+10.29%, p=0.394);
the 20-million-call control has -0.17%, p=1. The declared 24-pair process
replication initially ran only 12 pairs because the script mistakenly treated
four three-pair ORDER cycles as 24 pairs. The separate correction declaration
adds the missing four cycles for both A/A and A/B, retaining every sample.
The resulting 24-sample A/A control uses identical hardlinked parent binaries
(-2.66%, p=1); the 24-sample A/B control is -2.97%, p=0.858. These do not prove
equality or identify a hardware, hash-seed or layout cause. They do not
reproduce the earlier short-run positive signal at the intended timed duration.

Independent untimed counters prove both public Search and its diagnostic call
enter the short kernel once, call only five anchor getters, preserve prefixes
and return false; the changed grouping helper is never reached. Eight common
C7 functions have equal disassembled instruction counts. After branch/page
relocation normalization, the only differences are two ADD immediates that
exactly match the changed low twelve address bits of their defer targets.
This establishes no additional short-path instruction, not a latency cause.
The changed wide chunk's frame remains 336 bytes versus 320 in the parent;
its Index dictionary remains 864 bytes. No frame-size improvement is claimed.

Final metric selection explicitly prefers the fixed 24 adequately timed process
pairs for this one short-miss case. All other metrics retain their original
six or twelve samples; all earlier short controls and their pooled positive
signal remain archived in `confirm-combined-before-short-precision`. The
reconciliation records this calibration correction rather than silently
dropping a result. The updated 1433-metric resource gate also passes.
Full original-dump tests/examples, vet, lint and meaningful race checks pass.
Changed executable-line coverage is 152/154 (98.7%).

The final correction also repeats both earlier focused CPU profile comparisons
with the immutable accepted source: eight/contiguous/128 at 400000 calls and
seven/interleaved/64 at 600000 calls. Hash arrangement is absent from the
eight-contiguous profile (it previously consumed 250 ms flat CPU); the seven-
interleaved case now arranges groups (110 ms flat), with the separately counted
visit reduction 491 to 138. Sampled ticks are not an attribution of every
elapsed nanosecond. All profiles, including earlier failing layouts, remain
in the experiment archive.
