# Production early-miss regression localization

## Approved scope and plan

The owner requested localization of the release/main early-miss slowdown and
investigation of a correction. This is separate from the paused production
optimization campaign. Work stays in the existing checkout at the owner's
request; unrelated staged changes must remain intact.

Baseline is v0.10.1 (a859f9d1), target is local main f6e355f4. The current
working source also contains later accepted checkpoints; do not silently
substitute it for the target. Preserve public Search semantics and the accepted
hit-path gains. Do not accept a Search regression as a tradeoff.

1. Reuse the frozen public harness and private 96,630-row production snapshot.
   Compare intermediate production revisions using five previously reproduced
   miss cases: zero/1, zero/5, zero/15, storezero/1 and slotzero/5.
   Use 500,000 calls per sample and six interleaved samples per binary.
2. Narrow the history using measured checkpoints, checking for nonmonotonic
   effects rather than assuming ordinary Git bisection applies. Confirm a
   suspected boundary against its immediate parent with identical fixtures.
3. Compare CPU profiles and generated code for the implicated path. Separate
   executed extra work from layout/inlining hypotheses. Profiles are diagnostic,
   not acceptance timing. Do not attribute a cause from timing alone.
4. If attribution supports a focused fix, measure it against both the target
   and release. Keep mixed/tiny/broad hit controls and relevant batch widths;
   check no-match mean and tails, scalar/result digests, allocation behavior,
   build and retained memory when the change affects them. Run appropriate
   correctness, race, lint/vet and changed-line coverage checks for source edits.
5. Archive exact revisions, commands, common inputs, every sample and unresolved
   risks here. Commit an accepted correction separately from localization
   evidence. If attribution remains unresolved, report that explicitly rather
   than continuing an unbounded variant loop or claiming equivalence.

Completion requires an evidenced boundary/cause or a precise unresolved finding,
plus the outcome of reasonable focused correction attempts when a cause is found.
A correction must remove the reproduced slowdown without losing accepted gains;
otherwise it remains experimental. Private data and executables stay outside Git.

## Measured outcome

Only the reproducible part of the regression is localized. Comparing the final
commit f6e355f4427d22470cfe5f19795c2fda8767be2b with its immediate parent
fb79e4e9 reproduces zero/1 slowing from 304.0 to 312.1 ns (+2.66%, rank
p=0.00216); a separate six-sample repeat gives 307.1 to 312.65 ns (+1.81%,
p=0.01515). Do not pool these series to manufacture independent confirmation.
Storezero/1 moves +1.41% and +1.94%, with p=0.06061/0.06494: the direction
agrees but its boundary is not established to the same confidence.

The original release/main binary pair also receives a fresh independent repeat:
zero/1 +2.26%, storezero/1 +1.97%, zero/5 +1.11%, zero/15 +1.38% and slotzero/5
-1.16%. Thus the earlier five-case slowdown must not be presented as one stable
uniform effect. Short-batch attribution remains unresolved. Checkpoint results
are directional screens, not equivalence proofs or a monotonic bisect oracle.

All measurements use Apple M1 Max, Go 1.27.3 darwin/arm64, GOMAXPROCS=1,
GOGC=100 and the identical public f6e355f4 test harness. Extra lifecycle/range
fixtures match the original comparison byte-for-byte, including on intermediate
revisions. Dump SHA256:
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
Miss samples use 500,000 calls; the six focused hit controls use 5,000 calls.
A/B/B/A/A/B twice gives six samples per version. Tests are exploratory with no
multiple-comparison adjustment; the selected zero/1 follow-up is separate.
Source compilation and measurements hold the shared nonblocking exclusive lock.

### Cause: established facts and remaining hypothesis

The implicated final commit changes five adaptive Between implementation files.
For zero/1, Search takes the ordinary single-condition path, ranks an absent
CustomerUUID equality and returns before materialization or Between masks.
The added adaptive row processing does not execute in this request. The
storezero/1 path similarly rejects during equality ranking. No new loop over
candidate IDs or additional cardinality operation is established on these paths.

Matched disassembly shows the same 1,172 instructions and 1,136-byte frame for
the production-shape searchAllMatches function on the parent and final commit.
The inspected Search dispatch, Local loop, ranking and equality functions also
retain their instruction counts. Several instruction texts differ only in
address construction for static objects; CALL relocation encodings and code/data
addresses also change. The raw assembly and a per-symbol textual comparison are
preserved. This establishes changed image placement and references, not an
extra executed filter or proof of a cache/predictor cause. Some compared code
starts retain identical offsets modulo 64, so simple cache-line alignment is
not a sufficient explanation.

Five-million-call diagnostic profiles are collected for both versions, with
CPU, allocation and search-label views. They reuse the finite request bank;
they do not generate five million distinct requests. The search-filtered
profiles contain only tens of milliseconds in benchmark code and are dominated
by runtime.kevent samples. They cannot resolve a 5–8 ns per-call cause. Profile
percentages are not used to attribute the regression, and profile timings are
not mixed into acceptance samples. CPU front-end/data-layout sensitivity is a
hypothesis. No exact instruction, cache miss or compiler defect is proven.

### Focused correction trial

A private prototype extracts post-ranking materialization/output into
finishRankedAllMatches. It retains the ranked operands without replaying getters
or cardinality estimates. The initial function frame falls from 1,136 to 656
bytes; the successful-result helper has an 848-byte frame. This tests whether
avoiding the larger frame on an empty ranking removes the slowdown.

It does not meet the correction criterion: zero/1 is 309.05 -> 312.90 ns
(+1.25%, exploratory), storezero/1 401.65 -> 404.25 ns (+0.65%). Short misses
range from -0.74% to +0.25%. Mixed Fresh/100 is -0.49%, but broad/1 +1.45%
and mixed/1 +1.16% provide no basis to claim a universally safe improvement.
Before setting this prototype aside, paired CPU/allocation profiles and assembly
were captured. It remains an unaccepted experiment, not evidence that splitting
is inherently slower. No production code is changed or rolled back by this task.

All measured scalar/result digests agree. No added timed B/op or allocs/op is
observed in the prototype controls. These are private probe checks, not a full
release validation of an accepted source patch. No retained Index/context fields
change; build memory is not remeasured and no build-memory claim is made for
the prototype. The previous release/main memory comparison remains separate.

### Benefit and acceptance status

The final adaptive commit was motivated by less repeated range work for sparse
surviving rows. Its prior longer incremental production mixed comparison was
-3.99%, p99 -7.65%; see [the original evidence](adaptive-between.md#final-acceptance-and-cumulative-comparison).
The complete release/main comparison shows mixed Fresh/100 mean -6.50% and
p99 -10.54%. Those benefits do not establish that the early-miss slowdown is an
inherent cost, and do not authorize accepting a Search regression.

The immediate-parent boundary for zero/1 is reproducible. Exact microarchitectural
attribution and a safe correction remain unresolved. Do not mark the source
regression fixed, remove the adaptive optimization blindly, or claim that all
five prior mean flags share one cause. Further work needs a focused hypothesis
and stronger execution-level evidence; this bounded investigation does not
resume the paused optimization campaign or an unbounded layout-variant search.

## Comparable measurements

Values are medians across six processes, ns per public Search. Positive deltas
mean slower candidate. Full p99/p99.9, allocations, raw samples, independent
verification and commands are in the linked archive.

| Pair | Case | Baseline ns | Candidate ns | Mean delta | Exploratory rank p |
| --- | --- | ---: | ---: | ---: | ---: |
| release -> 70d89aa1 | Repeated/slotzero/5 | 480.6 | 479.85 | -0.16% | 0.8182 |
| release -> 70d89aa1 | Repeated/storezero/1 | 392.9 | 396.35 | +0.88% | 0.1429 |
| release -> 70d89aa1 | Repeated/zero/1 | 304.55 | 307.45 | +0.95% | 0.1797 |
| release -> 70d89aa1 | Repeated/zero/15 | 437.6 | 440.05 | +0.56% | 0.4199 |
| release -> 70d89aa1 | Repeated/zero/5 | 339.1 | 341.9 | +0.83% | 0.3680 |
| release -> 198aecdf | Repeated/slotzero/5 | 483 | 481.9 | -0.23% | 0.7879 |
| release -> 198aecdf | Repeated/storezero/1 | 390.2 | 397.05 | +1.76% | 0.1797 |
| release -> 198aecdf | Repeated/zero/1 | 310.5 | 306 | -1.45% | 0.0931 |
| release -> 198aecdf | Repeated/zero/15 | 446.1 | 436.1 | -2.24% | 0.1212 |
| release -> 198aecdf | Repeated/zero/5 | 347.8 | 340.2 | -2.19% | 0.0087 |
| release -> d9aabc82 | Repeated/slotzero/5 | 478 | 481.25 | +0.68% | 0.0411 |
| release -> d9aabc82 | Repeated/storezero/1 | 390.95 | 396.45 | +1.41% | 0.0087 |
| release -> d9aabc82 | Repeated/zero/1 | 306.5 | 307.15 | +0.21% | 0.5887 |
| release -> d9aabc82 | Repeated/zero/15 | 437.2 | 434 | -0.73% | 0.3095 |
| release -> d9aabc82 | Repeated/zero/5 | 340.9 | 338.5 | -0.70% | 0.2359 |
| release -> f6e355f4 repeat | Repeated/slotzero/5 | 497.45 | 491.7 | -1.16% | 0.8182 |
| release -> f6e355f4 repeat | Repeated/storezero/1 | 394.25 | 402 | +1.97% | 0.0043 |
| release -> f6e355f4 repeat | Repeated/zero/1 | 305.65 | 312.55 | +2.26% | 0.0152 |
| release -> f6e355f4 repeat | Repeated/zero/15 | 442.55 | 448.65 | +1.38% | 0.3939 |
| release -> f6e355f4 repeat | Repeated/zero/5 | 343.45 | 347.25 | +1.11% | 0.1212 |
| fb79e4e9 -> f6e355f4 | Repeated/storezero/1 | 394.8 | 400.35 | +1.41% | 0.0606 |
| fb79e4e9 -> f6e355f4 | Repeated/zero/1 | 304 | 312.1 | +2.66% | 0.0022 |
| same parent pair, independent repeat | Repeated/storezero/1 | 396.65 | 404.35 | +1.94% | 0.0649 |
| same parent pair, independent repeat | Repeated/zero/1 | 307.1 | 312.65 | +1.81% | 0.0152 |
| f6e355f4 -> split prototype, misses | Repeated/slotzero/5 | 492.6 | 493.85 | +0.25% | 0.6991 |
| f6e355f4 -> split prototype, misses | Repeated/storezero/1 | 401.65 | 404.25 | +0.65% | 0.4567 |
| f6e355f4 -> split prototype, misses | Repeated/zero/1 | 309.05 | 312.9 | +1.25% | 0.0152 |
| f6e355f4 -> split prototype, misses | Repeated/zero/15 | 445.35 | 442.05 | -0.74% | 0.8182 |
| f6e355f4 -> split prototype, misses | Repeated/zero/5 | 346.05 | 346 | -0.01% | 0.8182 |
| f6e355f4 -> split prototype, hits | Fresh/mixed/100 | 13585.5 | 13519.5 | -0.49% | 0.3095 |
| f6e355f4 -> split prototype, hits | Repeated/broad/1 | 2525.5 | 2562 | +1.45% | 0.0714 |
| f6e355f4 -> split prototype, hits | Repeated/broad/15 | 3556 | 3517.5 | -1.08% | 0.3095 |
| f6e355f4 -> split prototype, hits | Repeated/mixed/1 | 1937 | 1959.5 | +1.16% | 0.2359 |
| f6e355f4 -> split prototype, hits | Repeated/mixed/5 | 2319 | 2319 | +0.00% | 0.7316 |
| f6e355f4 -> split prototype, hits | Repeated/tiny/5 | 1428.5 | 1431.5 | +0.21% | 0.6753 |

[Reproduction scripts, identities and raw evidence](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/production-miss-localization-20261207/README.md).

The [2026-12-08 continuation](production-miss-cause.md) demonstrates cleanup placement sensitivity with two declared relocation controls and accepts an all-nil cache reset guard. The original measurements above remain historical; the continuation preserves adaptive production gains and independently checks the former mean/tail flags. Exact hardware-event attribution remains unmeasured.
