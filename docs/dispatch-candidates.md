# Dispatch follow-up candidates

The owner authorized four separate candidates after the
[dispatch audit](batch-dispatch-audit.md), with one completed-candidate commit
before starting the next. This report records each decision, its evidence and
remaining limits. The existing Eq/Between result reuse is not globally disabled.

## Protocol

Use the previous completed commit as baseline. Candidate production comes from
an immutable pre-commit snapshot, with every file SHA256 recorded. After testing,
the final commit must contain exactly that production source. A common pinned
public/synthetic harness drives public Index.Search with one context per batch;
no timed SearchOne/private strategy bridge is used. The synthetic fixture's
untimed private routing diagnostic is removed on both sides so that it does not
force historical strategy code into the timed binary. Public benchmark and
independent scalar bodies are unchanged; both fixture identities are recorded.

Sequential host-locked runs use Go 1.27.3 darwin/arm64, GOMAXPROCS=1, GOGC=100,
six interleaved samples per route and adaptive necessary counts capped at 20,000
for latency acceptance. Profiles are separate. Synthetic inputs repeat across
requests; unique means distinct within a request. Fresh production requests are
new deterministic inputs, from the original 96,630-row / 1,447-ID dump, SHA256
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
Raw production rows are not archived. Small tail differences remain exploratory.

Every candidate gets scalar/public/edge tests, full tests with the original dump
and examples, vet/lint, changed-executable-line coverage, source identity checks
and canonical documentation. Investigate reproduced regressions with paired
profiles and reasonable corrections; do not silently accept a search regression.
Unrelated staged work remains outside all task commits.

## 1. Empty exclusions

Skip `isExcluded` when the published exclusion slice is empty. Otherwise keep
exactly the existing per-condition, per-ID helper. This preserves order, append
semantics and exclusion observation while removing an empty helper call and
unnecessary condition transfer. It adds no retained state or Build work.

Accepted. Parent/common harness `a99515ac7aca69d4b52b85f60bf63489d8c0a23e`;
the immutable candidate snapshot is identified in
[evidence](experiments/dispatch-candidates/evidence/empty-exclusions/pair/prepared.json).
The final production files must match that snapshot byte for byte.

| Public Search control | Calls/sample | Parent ns | Candidate ns | Change |
| --- | ---: | ---: | ---: | ---: |
| Eq repeated / 100 | 20000 | 2855.5 | 2306 | -19.24% |
| Compact Between repeated / 100 | 20000 | 5113 | 4096 | -19.89% |
| 64 candidates / 100 | 5000 | 16513.5 | 8710 | -47.26% |
| Fresh production mixed / 100 | 5000 | 15388 | 15367 | -0.14% |
| Repeated production mixed / 5 | 20000 | 2802.5 | 2736.5 | -2.36% |
| Repeated production mixed / 15 | 20000 | 4072.5 | 3962 | -2.71% |

All listed controls retain zero warm B/op and allocations. Other controls cover
unique misses, exclusions, wildcard/native fallback, small native ranges,
one-condition and unrelated production requests. No significant slower mean or
tail control was detected; small differences and production p99.9 at these
counts remain exploratory. This run establishes a targeted mask improvement,
not a production mixed speedup. It reproduces the prior isolated ablation's
large mask effects, while its earlier small production improvement does not
reproduce as a meaningful effect here.

Paired CPU/memory profiles for source-64 retain both sides. The previous audit's
line profiles localized the empty helper call; the equivalent short-circuit
removes it without new data structures. Build/retained Index layout is unchanged.
Full original-dump/example tests, vet and lint pass; changed executable coverage
is 1/1 (100%). Raw coverage is archived losslessly compressed, alongside the
[raw samples, profiles and verification](experiments/dispatch-candidates/evidence/empty-exclusions/archive.json).

## 2. Test-only strategies

Pending: isolate Common/Full/Staged/Lazy/Subgroups/Candidates and their test
orchestration from production while retaining historical strategy tests.

## 3. Typed generic operand fallback

Pending: replace the unreachable compatibility branch only after explicitly
proving that every admitted operand implements specialized batch masks.

## 4. Native miss preparation

Pending: reuse captured keys/cardinalities across native cache-miss and small
fallback execution without disabling broad-query reuse.
