# Production search path experiment plan

Status: active; candidates 1 and 4 are committed (`173fb637`, `c0f3c9db`); candidate 3 is accepted; candidate 2 follows.
Recorded: 2026-12-07.

## Outcome and scope

Evaluate all five candidates below independently, starting with 1 and 4.
Remove redundant production Search work without confirmed correctness, latency,
allocation or retained-memory regressions. Commit each accepted candidate
separately, including tests, documentation and evidence. Document unsuccessful
variants and their causes too. Do not treat synthetic gains as production gains.

Execution was approved on 2026-12-07. Original main: `f6e355f4427d22470cfe5f19795c2fda8767be2b`.

## Order and progress

- [x] Candidate 1: repeated equality posting lookups; accepted `eq-final`.
- [x] Candidate 4: repeated Between boundary-class result searches; accepted `between-final`.
- [x] Candidate 3: repeated batch grouping scans; accepted `grouping-asymmetric-clean`.
- [ ] Candidate 2: Between preparation for eliminated source IDs.
- [ ] Candidate 5: final tiny-dispatch alive scan.
- [ ] Cumulative comparison against the original frozen main.
- [ ] Merge accepted, verified commits into main.

Record each candidate's baseline, variants, evidence, decision and commit here
as work proceeds. A rejected candidate requires a documented conclusion, not an
accepted production change.

## Shared method and constraints

- Freeze current main as the cumulative baseline before implementation.
  Compare each candidate with its immediate parent, including earlier accepted
  candidates. Freeze exact source, fixture and binary identities before timing.
- Use the original production dump: 96,630 rows and 1,447 distinct IDs;
  SHA256 `ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
  Do not commit the private dump.
- Use identical request generation and the same public Search harness on both
  revisions. Exclude generation and Build from Search timing. Do not time
  SearchOne wrappers, private strategy bridges or diagnostic counters.
- Count relevant operations separately, outside timed code, to establish that
  the proposed redundant work actually decreases.
- Run six interleaved pairs on the same machine and Go environment. Calibrate
  request counts to useful duration; do not default to one million iterations.
- Serialize benchmarks and other Go-heavy work under the shared
  `/private/tmp/ruleix-benchmark.lock`.
- Use a dedicated branch in the primary checkout without creating a worktree,
  following the user's override. Preserve unrelated staged/local changes.
- Keep repository prose in English and every touched/new text file at most
  500 lines. Update canonical architecture, optimization and performance docs
  as appropriate with each candidate's commit.

## Candidate 1: repeated Eq posting lookup

Hypothesis: applyBatchMasks repeats equalityKey and dictionary lookup even for
adjacent equal values among processed live rows. Its result-mask cache operates
only after lookup. The anchor's batchPostings already reuses adjacent values.

Experiment: reuse the previous posting for equal typed input values. Count
getters, equality-key work and dictionary lookups independently. Avoid replaying
getters or retaining query keys beyond the call.

Controls: all equal, all distinct, alternating values, different values sharing
one posting, missing inputs, wildcards, Lossy equality and zero incoming masks.
Include large and expensive keys. Establish whether extra comparisons lose on
unique values before accepting the change.

## Candidate 4: repeated Between class search

Hypothesis: the legacy wide Between kernel establishes raw-query equality but
still searches the class-key array for the already known result.

Experiment: keep the previous result or class index and reuse it when the raw
query repeats. Preserve class reuse for different raw values with equal
compiled boundaries. Count class-key comparisons and comparator calls.

Controls: return to an earlier class after creating other classes; repeated and
unique raw values; distinct values in one boundary class; unique classes;
missing endpoints and expensive comparators. Keep all existing kernels valid.

## Candidate 3: batch grouping scans

Hypothesis: finding each new posting group repeatedly scans the remaining chunk;
128 distinct nonempty postings cause 8,256 visited positions.

Experiment: count visited positions first. Compare bounded-scratch grouping
alternatives, choosing the representation from measurements. Preserve row order
within each group and the public output contract. Do not assume a map is cheaper.

Controls: one, two, several and 128 distinct postings, interleaved repeats, nil
postings, groups above 64 IDs and Local fallback. Check allocations, ordering,
small chunks and the all-repeated best case of the existing implementation.

## Candidate 2: Between metadata for eliminated IDs

Hypothesis: row and legacy kernels prepare bound pairs and wildcard membership
for all original source IDs, including slots absent from every surviving mask.

Experiment: compare selective or lazy preparation of demanded slots. Include the
cost of discovering those slots. Preserve original bit positions and complete
cached masks wherever results can be reused across different incoming masks.
Do not repeat the rejected partial-cache design without addressing its cause.

Controls: sparse rows with a wide union, disjoint masks with repeated queries,
all IDs live, wildcards, unknown IDs and bit 63. Keep the already optimized tiny
union path efficient. Count prepared slots, endpoint comparisons and getters.

## Candidate 5: final tiny alive scan

Hypothesis: batchTypedTinyMasks scans masks after the final operand even though
there is no subsequent operand to skip. The adaptive dispatcher already avoids
this scan.

Experiment: skip only the final alive scan. Count scans and inspect whether
remaining-operand bookkeeping adds more dispatch overhead than it removes.

Controls: empty/nonempty final results, early empty groups, Eq-only and mixed
schemas, varying operand counts and anchor positions. Test both tiny source
sizes and all public behavior, including the bool result.

## Production and correctness matrix for every candidate

- Fresh and Repeated requests at widths 1, 5, 15 and 100.
- Mixed, tiny, medium, broad and all existing dedicated miss cohorts.
- No-match latency is a separate acceptance gate for every candidate, not an
  aggregate mixed-workload check. Cover absent anchor postings; rejection by
  non-anchor equality; missing endpoints; first-range and later-range rejection;
  empty intersections despite individually nonempty operands; and exclusions
  removing the final matches. Exercise early and late rejection in tiny, wide,
  adaptive and Local fallback paths where supported, at widths 1/5/15/100.
  Include entirely empty batches of results and mixed hit/miss batches. Verify
  no appended IDs, preserved destination prefixes and the correct bool return.
  Compare mean/tails and allocations against the parent; also include these
  cases in the final cumulative comparison. Reproduce and correct confirmed
  no-match regressions even when hit or mixed workloads improve.
- Primary acceptance workload: Fresh mixed/100 on the original dump.
- Search mean, p99, p99.9, bytes and allocations; treat noisy tail movements as
  unresolved until appropriate confirmations, not as proved equivalence.
- Cold and repeated Build latency/allocations, and retained index heap after GC.
  Distinguish total allocated bytes from peak memory and process RSS.
- Independent scalar oracle for IDs, order, duplicates, existing destination
  prefixes and bool. Check missing values, wildcards, exclusions, fallback,
  Inspector and concurrent immutable-index searches as relevant to the change.

## Acceptance and regression procedure

Establish reduced operation counts and measurable benefit in the target case.
Claim production acceleration only when production measurements support it.
Do not accept confirmed search correctness, latency, allocation or retained-memory
regressions. A substantial unresolved risk keeps a candidate unfinished.

For suspected slowdowns, reproduce against both frozen versions using longer
interleaved runs. Collect comparable CPU and allocation/memory profiles where
relevant, identify added work or layout changes, attempt reasonable corrections,
and repeat the same comparison. Follow project-governance.md before rejecting a
performance design; unexplained differences are hypotheses, not causal findings.

Before each accepted candidate commit, pass original-dump tests and examples,
vet, lint, meaningful race checks, changed executable-line coverage of at least
90%, and git diff --check. Preserve unrelated user changes outside commits.
Archive exact commands, environment, source/input identities, raw measurements,
profiles, corrections and decisions. Explain retained branches and tradeoffs in
inline comments and maintained English documentation.

## Completion

After all five candidates have documented outcomes, compare the accepted series
against the original frozen main using the same production and negative-control
matrix. Verify accumulated correctness, latency, allocations, Build and retained
heap results. Merge accepted commits into main only after all required checks
and acceptance criteria pass. Report measured gains and unresolved limitations.
