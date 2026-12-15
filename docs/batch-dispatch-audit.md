# Search dispatch audit

This report describes the frozen audit source below. Subsequent runtime changes
and their individual decisions are tracked in [dispatch follow-ups](dispatch-candidates.md).

This audit explains the existing public Search routes, their admission proofs,
performance heuristics and counterexamples. It adds diagnostics, controlled
ablations, documentation and inline rationale. It changes no production
executable statements or dispatch defaults. Findings below identify follow-up
work; a faster isolated alternative is not automatically a safe global policy.

## Evidence and limits

Measured production source: `78c08691d46c7bd71521de9e0650b320d720cafe`.
Common public and synthetic fixtures: `f9ece41d173d5917e156767b6d290bdeadb32e27`.
Each candidate is an archived copy of that production source with exactly the
recorded ablation patch. Baseline is unchanged default Typed. This differs from
[the preceding Local/Typed study](batch-route-verification.md), whose baseline
was Local; do not combine their labels or attribute its 2.35x gain to this audit.

[Controls and reproduction](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-audit/README.md) describe source,
binary, fixture and input fingerprints, scalar oracles, commands and host lock.
The original dump has 96,630 rows / 1,447 IDs; its SHA256 is
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
No production rows are included in evidence. Synthetic cases exercise routing
boundaries and adversarial reuse, not a representative traffic distribution.

All timed controls invoke public `Index.Search`, one context per complete batch,
with reusable preallocated destinations. There is no timed SearchOne, private
strategy bridge or diagnostic counter. Synthetic requests repeat across calls;
“unique” means distinct keys within each request. The production Fresh fixture
uses new deterministic requests per call. Synthetic results are process means,
B/op and allocations; it has no per-call clock or percentile instrumentation.

A 100-call calibration chooses the same iteration count for both sides, targeting
at most about 150 ms per case and capping at 20,000 calls. Six interleaved samples
per variant follow. Calibration is excluded from accepted comparisons. Exact
counts, environment, commands, patches and raw samples accompany each suite.
Small controls locate large routing effects; small percentage differences remain
exploratory. Multiple case comparisons are not multiplicity-adjusted.

The full [paired result table](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-audit/results.md) records all
17 ablations, including neutral controls and allocations. Selected synthetic
counterexamples (100 conditions unless noted; times are ns/request):

| Temporary alternative | Case | Default → alternative | Implication |
| --- | --- | --- | --- |
| No Eq class reuse | Distinct existing keys, one candidate | 5475.5 → 2415.5 | Linear class lookup can be excessive. |
| No Eq class reuse | Repeated keys | 2873 → 3103 | Globally removing reuse loses its benefit. |
| No boundary-class reuse | 100 distinct boundaries | 10450 → 7024.5 | Boundary-class scans also have a diversity cost. |
| Reverse operand order | Empty range, unique stores | 5494 → 2569 | Rejecting range can save Eq class work. |
| Reverse operand order | Nonempty range, same stores | 5449.5 → 7117.5 | Range-first is not universally better. |
| Skip empty exclusion helper | 64 candidates | 16429 → 8645.5 | Output-edge helper overhead deserves a direct fix. |
| Bypass shared Local capability gate | Nine Eq children | 53829 → 12114 | Local mask eligibility is too conservative for this batch. |
| Short floor 2 | Two repeated Eq conditions | 922.95 → 282.4 | Current short floor misses useful cases. |
| No native batch bitmap cache | Repeated broad native keys | 148512 → 346580 | Broad-key reuse is useful. |
| No native batch bitmap cache | Small native keys | 20534.5 → 16118 | Small-query cache probing repeats work. |
| Ordinary Local policy | 64-candidate fixture | 16462 → 9708 | Typed is not fastest everywhere; Local adds 1664 B / 25 allocations here. |

These are counterexamples and evidence for targeted follow-up, not shipped
speedups. No claim is made that every alternative is globally acceptable.

Production countercheck: six interleaved 20,000-call fresh mixed/100 samples
change 15,507.5 → 28,503.5 ns (+83.80%) when Eq class reuse is globally disabled,
with zero warm allocations on both sides. The cost-gate bypass is 15,429 →
15,512 ns (+0.54%, unresolved small difference; current production already
passes that gate). Skipping the empty exclusion helper is 15,641.5 → 15,342 ns
(-1.91%, modest exploratory difference), again zero allocations. Short-2's
production 5/15 controls exercise unchanged admission, not its new widths 2/4.
Production tails and raw samples are retained separately; the fresh production
regression prevents treating the unique-key win as a safe blanket optimization.

## Public route map

```mermaid
flowchart TD
  A[Index.Search: Typed] --> B{Valid nonempty batch?}
  B -->|no| C[panic on length mismatch / false on empty]
  B -->|yes| D[Acquire one owned context; sample observation]
  D --> E{Fewer than 16 conditions?}
  E -->|yes| F{At least 5, bounded short anchor, unobserved All?}
  F -->|yes| G[Short posting groups]
  F -->|no| L[Local per-condition kernel]
  E -->|no| H{All, complete direct matching, unobserved, mask proof?}
  H -->|no| L
  H -->|yes| I[128-row chunks; select exact equality anchor]
  I --> J{Anchor exists and first posting at most 64 IDs?}
  J -->|no| L
  J -->|yes| G
  G --> K{This group at most 64 IDs?}
  K -->|no| L
  K -->|yes| M[Optional exact empty proof; Typed operand masks]
  M --> N[Exclusions; ordered append]
```

A condition reaching Local still has native, cached, candidate-mask, direct-ID
and bitmap kernels. “Fallback” does not mean SearchOne, a new context per row,
or unconditional full bitmap materialization.

## Contracts and admission proofs

| Fork / source | Why it exists and suitable cases | Unsuitable replacement / verification |
| --- | --- | --- |
| Length validation before context acquisition (`search_batch.go`) | Equal outer lengths protect destination correspondence; empty calls return false without scratch work. | Do not partially append before rejecting a mismatch. Contract tests check sentinel preservation and return values. |
| Request-owned context (`batch_context.go`, `index_search.go`) | Reuses work across rows while isolating concurrent calls; close clears query state and releases retained postings. | Global mutable caches would cross query/index lifetimes. Pool reset/concurrency tests cover ownership; pooled structures may survive, query contents may not. |
| Sampled observed pool | Every 64th eligible request visits instrumented execution and preserves inspector semantics. | Mask/native bypasses cannot silently drop counters. Observed fallback and inspector tests cover this independently of timing. The unconditional atomic ordinal increment is an additional-work hypothesis, not a measured removal. |
| Root `All` and `directIDComplete` | All batch candidates must be checkable against every operand. Unsupported leaves require ordinary materialization. | Forcing ID checks through incomplete capabilities is semantically invalid, even if a fixture happens to pass. |
| Exact anchor `emptyKeyOperand` + posting source | A missing exact equality posting proves zero matches; immutable pointer identity proves identical candidate sets. | Wildcards and coarsened/Lossy anchors do not prove a missing key is empty. Other operands can still include wildcards/Lossy with their own correct masks. |
| 64 candidate limit, at chunk AND group | A uint64 has exactly 64 candidate bits. The first query does not bound later postings. | `group-growth` starts at one ID then has 65; 99 later offers correctly use Local. `source-64` uses masks; `source-65` falls back. Removing the second check loses the capacity proof. |
| Short globally bounded anchor | Build bounds every posting of one exact source, avoiding speculative per-call anchor search. | A bound on the first query alone is insufficient. Rebuild ownership, wildcard rejection and mixed-empty tests establish this. |
| Exact empty return | Can skip all mask decoding only after every relevant row has a proof. | A missing first row does not imply the remaining batch is empty. `first-missing`, `all-missing`, short empty-proof and concurrent tests cover both directions. |
| Per-row output exclusions and insertion order | Exclusion checks can differ by condition; IDs are internal insertion slots, never sorted external IDs. | A group-wide exclusion answer or map iteration order changes behavior. Scalar oracle checks sentinel append, bool and exact ordered results; duplicate/wildcard tests cover union deduplication. |

## Cost choices

### Batch eligibility and width

`5` (short floor), `16` (normal floor) and `128` (chunk width) are cost
heuristics. They are distinct from the hard 64-bit candidate capacity.

The short route is useful for bounded sources because it avoids speculative
planning and shares posting/mask work. Disabling it makes measured 5/15-row Eq
and compact-Between controls substantially slower and adds Local allocations.
The `short-2` ablation finds substantial improvements at widths 2 and 4 too.
That demonstrates that five is not a universal optimum; it does not establish a
safe replacement threshold for all observed, empty, wide or mostly unique cases.
The 128-row scratch width bounds stack/pool memory and class scans; this audit
does not retune that width. Requests spanning chunks retain one Local context.

The `narrowMaskPrepared` gate reuses a Local proof with 2–8 children and exact
candidate-mask implementations. This avoids costly ordinary direct matchers,
but conflates Local's uint8 operand plan with batch suitability. Nine Eq children
are complete batch-specialized operands yet fail this gate. Removing only this
cost gate makes the measured nine-child cases much faster and allocation-free.
The ordinary Between and exclusion fixtures also improve in this sample.
The [original batch study](search-batch.md) found a different 32-candidate
ordinary-Between workload dominated by repeated ordered ID walks (87.6% of
sampled execution); that historical profile explains why this guard was added.
These are counterexamples to universal optimality, not proof that all ordinary
ordered or Between roots should enter Typed. A separate batch capability/cost
classification is a follow-up; keep complete-ID, observation and capacity proofs.

### Anchor selection and grouping

The full route minimizes the first query's exact equality posting cardinality,
with schema-order ties and early stop on zero. This reduces candidate work for
that query and avoids costly ordered estimates. It ignores whole-batch key reuse,
other rows' cardinalities and output cost. A stable Build-bounded anchor may be
better when its slightly larger candidates are shared by many more rows. The
`fixed-anchor` control uses the existing short anchor; the sampled differences
are small, and these fixtures do not establish an anchor-policy improvement.

Adjacent equal raw anchor keys share a map lookup in `batchPostings`. Grouping
then uses immutable posting identity; distinct raw values can also share an
operation result. Repeated keys favor this; distinct keys pay comparison and
group-search work without reuse. `no-anchor-reuse` isolates adjacent-key lookup
reuse, not the entire grouping algorithm. Groups are discovered by bounded
linear scans; the request chunk bounds their worst-case work. A different group
index remains a follow-up, not a measured solution here.

### Operand order

`batchTypedMasks` tries equality-like mask sources before compact Between,
skips the anchor and stops once all rows' masks are empty. This avoids boundary
searches after cheap rejection. The first operand to reject most candidates is
not necessarily the operand with the smallest total posting: evaluation cost,
reuse and joint selectivity matter too.

The reverse-order control improves `compact-empty` and
`compact-unique-store-empty`: an empty range prevents expensive Eq class scans.
It worsens `compact-unique-store-hit`, where range work does not reject anything.
This paired empty/hit case prevents recommending “ranges first” globally. A
future policy should compare saved checks with proof cost; no learned or adaptive
policy is installed by this audit. The later [adaptive order study](all-batch-order.md) measures query-dependent ranking and repeated keys.

### Specialized versus generic operand work

Today the production implementer sets of `candidateMaskOperand` and
`batchMaskOperand` are identical: Eq and smallBetween. Build's narrow proof
requires every child to implement the former, and the short anchor is prepared
only after the same proof. Consequently every operand admitted by current public
Typed dispatch also implements specialized batch masks.

The generic `else` within `batchTypedMasks` is therefore **not a second currently
reachable public route**. It supports direct helper/test use and a possible future
capability expansion. Removing it in `specialized-only` has little measured effect;
retaining it is compatibility conservatism, not a demonstrated production speed
requirement. Its removal should be coupled to an explicit capability contract.

Forcing every operand through generic per-row `batchMask` loses the specialized
amortization, especially compact Between. It can beat linear class reuse on
all-distinct Eq keys, but a direct no-reuse specialized loop is faster in that
case. Thus a generic fallback is not the best fix for the identified class scan.
`batchMask` itself applies candidate-mask operations when available, otherwise
checks surviving IDs through complete direct matchers; it never grants missing
capabilities.

### Equality result reuse

`eqRule.applyBatchMasks` computes a wildcard mask once, then memoizes candidate
masks by exact immutable posting pointer. This works for Lossy operation results
as well as exact equality. Repeated postings save membership checks; missing
keys share the nil-posting class. The reverse linear class search favors recent
reuse and requires no map allocation.

With many distinct globally existing postings it performs a growing number of
pointer comparisons. With a one-ID anchor, recomputing membership can be much
cheaper than finding a class. `eq-unique-miss` and the compact unique-store pair
reproduce this; these are not 100 identical missing keys. `no-eq-reuse` speeds
these cases while slowing repeated keys. Removing reuse globally would discard
its demonstrated benefit. A bounded/adaptive cache or a candidate-count-aware
no-reuse route is follow-up work; threshold selection needs both repeated and
unique controls plus fresh production requests.

### Between boundary reuse

The compact dictionary converts comparator values into exact endpoint positions.
Raw adjacent equality skips repeated binary searches; equal position pairs reuse
one candidate mask even if raw values differ. Wildcard masks and candidate bound
pairs are prepared once per operand/group.

`no-boundary-reuse` retains adjacent raw-key reuse but recomputes masks instead
of searching cached boundary classes. It helps 100 distinct boundary pairs;
repeated values, different values with equal boundaries and 64 candidates favor
reuse. The result-class scan has the same high-diversity limitation as Eq, with
a different recomputation cost. No global removal is justified.

### Empty-group preflight

For candidate cardinality above 16 and at most four rows, `batchEveryEmpty` can
prove the entire group empty before decoding its posting and masks. The proof
must cover every row. It helps many tiny empty groups substantially; it adds
checks on tiny groups that survive. The `tiny-groups-empty`/`tiny-groups-hit`
pair quantifies this trade-off. This is a cost heuristic, not a requirement for
correctness; a cheaper proof or eligibility filter remains possible.

### Empty exclusion work

Typed groups call `isExcluded` for every surviving ID even when the exclusion
slice is empty. The helper is logically required only for nonempty exclusions;
the equivalent `len == 0 || !isExcluded(...)` control improves repeated Eq,
compact Between and the 64-candidate fixture, with unchanged zero allocations.
The unique-miss fixture has no survivors and remains neutral. The current call
passes the generic condition value to a non-inlined helper; this can copy a large
condition and perform call/setup work without any exclusion rule to evaluate.
This is a concrete redundant operation, separate from selectivity or masking.
Its safe elimination is a follow-up runtime change, not part of comments-only
production source changes here.

### Native standalone execution

Eq/native result representations dispatch among singleton, sorted IDs and
bitmap without building a new result bitmap. With native wildcard ID lists,
ordered merge preserves insertion order and deduplicates overlaps. Bitmap or
mixed fragments use native union/merge machinery. Disabling wildcard merge is
an equivalent but potentially more allocating path, not a semantic alternative
to including wildcard matches.

For native ordered/CompareBy batches of at least 16, broad key results can be
materialized once and reused during the request. Repeated broad keys favor this;
small/unique keys can pay cache and estimation overhead without amortization.
On a miss, the current helper captures the key and estimates again; if the
selection is at most eight, it returns to `searchNative`, which estimates again.
This duplicate getter/boundary work is statically present; its total contribution
to observed latency requires profiles rather than assigning the whole route
difference to one call.

The eight-candidate direct native route is intended to avoid broad query assembly
and bitmap materialization. Disabling it nevertheless improves the sampled small
CompareBy fixture by roughly 20–27%; its existence does not prove its current
admission threshold or implementation best for that representation. It is a cost crossover, not a cardinality correctness limit.
The `no-small-native` and `no-native-batch` ablations test different decisions;
neither changes the query's logical operator or result set.

## Ordinary execution after fallback

These routes remain necessary even though the production mixed batch favors
Typed. Their detailed earlier measurements remain in the
[count/planning report](cardinality-build-counts.md) and
[cardinality work audit](cardinality-work-audit.md); they are historical evidence,
not fresh results from this experiment.

| Fork / source | Suitable case and reason | Limits and justification |
| --- | --- | --- |
| Build native-root flags (`index_search.go`, `native_root_dispatch.go`) | Immutable classification avoids wrapper/type dispatch for eligible direct All/native roots. | Observed wrappers, exclusions and root shape constrain bypass. Root flag tests verify wrapped/direct parity and storage padding. |
| Whole-query, plan, partial and leaf caches | Exact repeated queries/results/boundaries avoid estimating or materializing again within one context. | Each uses its own exact key/identity proof; changed source invalidates candidate masks. Cold/unique queries pay admission costs. Reset and refresh tests check lifetime and stale-result prevention. |
| Cheap equality/empty ranking before costly cardinality (`all_empty_ranking.go`) | A cheap zero can end search; a small exact bound already permits direct scanning without ordered cardinality probes. | Broad candidates still need costly estimates. Nested All, planning-provider and observed paths retain their contracts. Current cardinalities are query results, not immutable Build counts. |
| Deferred sorting for narrow single native queries | A wide conjunction with a small cheap bound can select a minimum before sorting all siblings; rejected candidates skip later work. | Gated by native/direct/size/observation/counter proofs. Multi-query cached plans and broad/non-native kernels retain normal ranking. Existing positive/reject controls demonstrate distinct costs. |
| Equality-class deduplication | Cold logically repeated operands may share physical work. | A warm leaf cache can make identity-class admission redundant; skip it then. Mutable scratch never changes shared postings. |
| Narrow candidate-mask reuse (`local_candidate_mask.go`) | At most 16 stored candidate IDs; at most 8 prepared operands use packed ordering and cached bounds. | Requires same immutable source on every offer; exclusions/observation use established paths. Counts and uint8 capacities are distinct from batch's 64 slots. |
| Small native ranked vs lazy ranked | Native small candidates avoid materializing remaining broad operands; lazy ordering helps deferred conjunctions with more than two children. | Unsupported query sources return to ordinary preparation. Borrowed native/bitmap postings remain immutable; owned scratch is released. |
| Small ID validation vs broad intersection (`search_materialization.go`, `all_execution.go`) | A few candidates favor direct membership; broad bitmap sets favor bulk intersection. Ready small postings may validate into an exact-result cache. | Unsupported direct leaves must materialize. Estimates can change after materialization/intersection, so later rechecks are intentional, not redundant estimates of immutable data. |
| Validation ordering / range-disjoint pruning | Cheap high-rejection operands or disjoint leading ranges can stop work before later operands. | Rejection-per-cost uses available bounds, not perfect correlation knowledge. Observed counters and range eligibility remain checked. Tests cover late empty, narrowing and ordered exclusions. |
| Direct versus bitmap exclusions | Few candidates favor per-ID exclusion checks; broad execution builds an exclusion bitmap once. | Bitmap execution needs a bitmap even if a raw candidate estimate was small. Exclusions cannot be ignored on cached results. |
| Inline buffers versus pooled dynamic storage | Small conjunctions avoid allocation; larger child/class counts use adequate scratch capacity. | These are capacity/ownership branches. Removing the dynamic route would truncate supported wide schemas. |
| Iterate versus ManyIterator (`search_materialization.go`, `native_result.go`) | Small results avoid iterator setup; large results amortize decoding in 256-ID chunks. | 4096-ID threshold is a retained historical heuristic. This audit's production dump has only 1447 IDs and does not establish the optimum around 4096. |
| Singleton/list/bitmap/mixed output (`native_result.go`) | Native layouts avoid unnecessary conversion; mixed ordered merge deduplicates overlap. | Branches reflect actual representation and ordered-output contracts, not selectable competing search strategies. |

All, Any/Not, ordered blocks and the underlying Roaring containers have internal
representation/short-circuit branches too. They remain semantic or data-layout
implementations behind these search routes, not extra public batch strategies.
This audit does not claim to retune every leaf/container algorithm or every
constant. Source links and tests define the boundary of each performance claim.

## Experimental strategies and removal candidates

Public Search always selects `batchTyped`. Local is both the ordinary fallback
and a useful whole-policy ablation. Common, Full, Staged, Lazy, Subgroups and
Candidates are selected by test bridges, not by runtime conditions in public
Search. Their presence does not mean production adaptively chooses the best of
seven algorithms. They retain reproducible historical comparisons, but their
production dispatch plumbing is a candidate for test-only isolation.

The `typed-only` temporary control strips the legacy common-posting check and
group switch. It is a normal-public-path experiment, not a replacement private
strategy API; running historical strategy tests against it would change their
meaning. A real cleanup must move experimental implementations/bridges together
and preserve those tests. No experiment is declared conclusively rejected solely
from a latency table: unresolved attribution and global eligibility remain open.

## Profiles and attribution

Paired CPU and allocation profiles accompany nine focused controls, plus a
fresh-production Eq-reuse pair. Profile timings are excluded from paired means.
Synthetic profiles have no phase tags; unfiltered CPU reports and search-focused
allocation reports supplement the inherited empty phase-filter reports.

For `eq-unique-miss`, the baseline sampled 1.00 s of CPU: 260 ms at the class-loop
iteration and 240 ms at the posting-pointer comparison. The no-reuse candidate
sampled 410 ms in total and has no class-search loop. This localizes redundant
class discovery independently of the latency result. On production, disabling
reuse instead grows UUID Eq `applyBatchMasks` cumulative samples from 0.21 to
0.63 s and introduces 0.75 s cumulative in `batchEqualityMask`: recomputation
is real extra work. Samples have finite resolution and Darwin `runtime.kevent`
contributes substantially, so these are attribution clues, not CPU-normalized
speedup estimates or exact per-call accounting.

In the repeated-Eq empty-exclusion profile, the baseline output-edge
`isExcluded` call line accounts for 60 ms flat / 90 ms cumulative out of 500 ms
total sampled CPU. The paired short-circuit skips that helper when empty. The
semantic equivalence and survivor/miss control contrast support an unnecessary
call; they do not assign all observed savings to copying the condition struct.
Boundary, empty-group, native, wildcard, short and capability profiles retain
both sides for inspection. No synthetic profile proves an optimal global policy.

Full tests with the original dump and examples, `go vet ./...` and
`golangci-lint run ./...` pass. The [verification evidence](https://github.com/typomaker/ruleix/tree/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-audit/evidence/verification)
includes a token/directive equivalence check for all 84 production Go files.
Comments adjacent to the benchmark were updated after the measured fixture;
its executable body remains the pinned fixture's body. No new retained Index
state or executable production lines are introduced; changed-code production
coverage is therefore not applicable.

## Verification and follow-up

`TestDispatchAuditCasesMatchScalar` independently evaluates every synthetic row,
including 64/65 capacity, first/all missing, group growth, nine children, ordinary
Between, wildcard, exclusions and native ranges. Untimed route facts report
actual fallback offers, groups and mask evaluations separately from potential
first-anchor calculations. Both variants also run the production scalar oracle
before measurement; diagnostic counters never enter timed binaries.

Existing contract, differential, observed fallback, native edge/consumer,
Local reset/concurrency, unsupported-leaf and underestimated-wide tests cover
hard guards that should not be benchmarked by invalid bypasses. Full root and
example tests, production-dump tests, vet and lint verify the final changes.
Production comments are checked separately for executable token equivalence
against the measured source; changed executable production coverage is N/A.

The audit finds both necessary semantic branches and demonstrably imperfect
cost heuristics. Follow-up priorities are skipping empty exclusion calls, bounded Eq/boundary result reuse,
separate batch capability from Local's eight-child proof, short widths 2–4,
and duplicate native miss planning. Each needs repeated/unique/empty/hit controls,
fresh production checks, profiles and a policy preserving supported modes.
No runtime fix or default switch is part of this audit.
