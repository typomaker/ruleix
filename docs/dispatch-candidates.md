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
for ordinary latency acceptance. One focused short-tail confirmation uses
100,000 calls/sample to increase p99.9 observations from 20 to 100; it is not
a million-call matrix. Profiles are separate. Synthetic inputs repeat across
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
[evidence](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/empty-exclusions/pair/prepared.json).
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
[raw samples, profiles and verification](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/empty-exclusions/archive.json).

## 2. Test-only strategies

Accepted with the existing two core policies and their parameter flow retained.
Common, Full, Staged, Lazy, Subgroups and Candidates now live in
`batch_analysis_experiment_test.go` and `batch_dispatch_experiment_test.go`.
Their enum constants exist only in tests. Production retains Typed and the
ordinary Local reference/fallback, preserving the public whole-policy ablation
and established core call shape. Test Typed/Local dispatch delegates to the
actual production kernel; other strategies replay historical orchestration.
The generic `batchMask` helper remains temporarily in production for candidate 3.

Parent is `ad99dca76ea8c1c6b1174d2f66c8a880db559285`; common harness remains
`a99515ac7aca69d4b52b85f60bf63489d8c0a23e`. The accepted source is the
[guard snapshot](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/test-only-strategies-guard/pair/prepared.json),
whose hashes must match the completion commit's production files. Normal timed
binaries contain none of the six experimental implementations or test bridges.

| Control | Parent ns | Candidate ns | Change |
| --- | ---: | ---: | ---: |
| Eq repeated / 100 | 2308.5 | 2301.5 | -0.30% |
| Compact Between repeated / 100 | 4104.5 | 4092 | -0.30% |
| Tiny empty groups / 100 | 9195 | 9109.5 | -0.93% |
| Tiny surviving groups / 100 | 48776.5 | 48205 | -1.17% |
| Fresh production mixed / 100 | 15854 | 15420.5 | -2.73% |
| Repeated production unrelated / 100 | 59901 | 60125.5 | +0.37% |

Counts are recorded per suite (2,000–20,000/sample). Allocations are unchanged;
no significantly slower mean was found in the accepted screen. These small
mean differences do not establish a general acceleration. An initial mixed/5
p99.9 flag (+21.33%) was not statistically reproduced in either focused repeat.
The 100,000-call confirmation gives mean 2775 → 2763.5 ns, p99 4416.5 → 4458,
p99.9 7813 → 8417 ns: the tail median remains higher, with substantial sample
variation, so tail neutrality or improvement is not claimed. Raw six-sample
vectors and significance reports remain available; absence of significance is
not a universal latency guarantee.

### Correction attempts and profiles

An aggressive first removal of core policy parameters regressed tiny empty
groups 7.20%; a focused repeat confirmed 9124 → 9682 ns (+6.12%). Both sides'
CPU/memory profiles were collected before further changes. Moving the same
empty proof before the group kernel reduced but did not remove the difference
(+3.44%); that attempt's last matrix group was not executed after a Python
helper name collided with a standard module. The helper was renamed and its
incomplete matrix is not presented as an acceptance result.

Restoring the two core policies/argument flow and then the original private
names narrowed the remaining group effect. The final version retains a Typed
versus Local selector at kernel application, making unknown/non-Typed groups
fall back safely rather than silently applying Typed capabilities. The focused
boundary test covers Local/unknown mode, output append, bool and fallback work.
Disassembly shows the initial branchless group frame changed 368 → 352 bytes;
the accepted selector restores 368 bytes, and the measured group regression is
removed. Exact hardware attribution of the small layout-sensitive differences
remains unproven; a changed frame alone is not used to reject an algorithm.

Paired CPU/memory profiles are retained for all attempts, with raw line listings
and assembly for the initial and accepted group kernels. The six historical
algorithms are isolated without changing result order, proof/capacity thresholds,
observation, caches or retained Index fields. Full original-dump/example tests,
vet and lint pass; the only added executable production line (Local group
fallback) has 1/1 changed-line coverage (100%). Deleted/moved unchanged code is
not falsely reported as new executable code.

[Initial](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/test-only-strategies/archive.json),
[preflight](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/test-only-strategies-preflight/archive.json),
[core](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/test-only-strategies-core/archive.json),
[name-preserving](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/test-only-strategies-stable/archive.json)
and [accepted](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/test-only-strategies-guard/archive.json)
evidence distinguish superseded corrections from the completed candidate.

## 3. Typed generic operand fallback

Accepted using existing capability interfaces. `prepareNarrowMaskOperands`
now proves both Local mask operations and specialized batch operations before
publishing the shared narrow/short eligibility flag. The public short and full
routes require that proof. `batchTypedMasks` keeps an explicit invariant failure
for an invalid internal caller, and has no per-row generic algorithm. The
remaining `batchMask` helper moves entirely into historical test code;
production `batch_analysis.go` is removed. No Index/context field is added.

Parent is `198aecdf3c2673d07043434f915f512d581eb7fa`; common harness remains
`a99515ac7aca69d4b52b85f60bf63489d8c0a23e`. The
[accepted snapshot](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/generic-typed-checked/pair/prepared.json)
records all 83 production file hashes. The Local-only future-operand test proves
that an operand cannot acquire batch eligibility merely by supporting Local
masks; a separate helper-boundary test verifies explicit invariant failure.
Current Eq/compact-Between admissions retain their existing results and modes.

| Control / 100 conditions | Parent ns | Candidate ns | Change |
| --- | ---: | ---: | ---: |
| Eq repeated | 2308 | 2280.5 | -1.19% |
| Compact Between repeated | 4084 | 4051.5 | -0.80% |
| Different values, shared boundaries | 6040.5 | 6020 | -0.34% |
| Distinct boundary pairs | 10170 | 10229.5 | +0.59% |
| Native small range | 20898 | 20441.5 | -2.18% |
| Fresh production mixed | 16006.5 | 15836.5 | -1.06% |

Six adaptive interleaved samples per route retain allocation counts and layout.
No significant slower mean/tail was found in the accepted screen. Small
percentage changes do not establish a general speedup; removal of an unused
algorithm and an explicit admission contract are the durable benefits.

The first intersection-interface/direct-assertion variant exposed a native
control regression: 20890.5 → 22133.5 ns (+5.95%), then 20473.5 → 21845.5
(+6.70%) in a focused repeat. Paired CPU/memory profiles were collected before
correction. The native index kernels retain the same 528 disassembled
instructions across that pair, apart from code/data relocations; no additional
native algorithm was identified. Exact attribution of this nonlocal response
remains unresolved, so that variant is unaccepted and is not declared
conclusively rejected from binary layout alone.

The completed implementation avoids a new intersection interface, checks the
two existing capabilities at Build and preserves conditional query validation
with a precise error. Its paired native profiles and complete control matrix
retain both sides. Full original-dump/example tests, vet and lint pass;
changed executable coverage is 6/6 (100%).
[Initial evidence](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/generic-typed/archive.json)
and [accepted evidence](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/generic-typed-checked/archive.json)
keep the correction and its limits reviewable.

## 4. Native miss preparation

Accepted after correcting the initial large-result interface. Parent is
`19ba54fe7929d178a91c5930bc9d6178d95f0a9e`; the common original production/
dispatch harness remains `a99515ac7aca69d4b52b85f60bf63489d8c0a23e`.
The [prepared pair](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/native-captured-compact/pair/prepared.json)
identifies the exact production snapshot and an identical supplemental public
native fixture on both sides. Synthetic rows number 1,024 (2,048 for mixed
operators); batches have 1/16/100 conditions, with small/large condition structs,
missing/zero/small/broad/distinct/wildcard keys and nonnative/All counterexamples.
The fixture records its data/oracle and has no timed getter counters. Native
synthetic inputs repeat between requests; they are not fresh production input.

### Why the remaining paths exist

- **Prepared native batch:** a cache hit returns the original bitmap/bool
  payload. On a miss, ordered/CompareBy capture the typed optional key once and
  estimate once. An upper bound of zero publishes an empty result immediately;
  a bound of at most eight enumerates sorted/deduplicated IDs into the existing
  context-owned `pool.partial.ids`. False now means ready small IDs, not restart
  `searchNative`. The standalone root cannot also execute All's partial kernel
  in the same immutable originating Index/context. Scratch expires at the next
  condition and is cleared by the existing reset. Broad misses still populate
  the existing bitmap cache, useful for repeated broad keys and often costly
  for distinct broad keys; this candidate does not change that policy.
- **Captured standalone query:** a Build-cached capability bit uses existing
  Index padding. Ordered and single-operator CompareBy can return one compact
  fragment/bitmap descriptor; small results use the same eight-ID scratch.
  The typed value is shared by planning and emission. This removes a second
  getter without forcing broad results into a bitmap. Multi-operator CompareBy
  is not admitted to this one-fragment contract; a defensive helper check
  rejects accidental multiple-fragment use. No retained field/array is added.
- **Original query builder:** retained for ranked/multi-fragment consumers and
  providers without the optional captured capability. A query-only provider
  test exercises the actual compatibility route. Direct Eq postings and All
  keep their existing specialized kernels. These are separate useful contracts,
  not duplicate implementations that can safely be collapsed.
- **CompareBy native cache miss under All:** the already captured optional key
  feeds materialization directly. Nonnative CompareBy retains its existing
  bitmap/operator traversal. Cardinality depends on each query value, so this
  work cannot all be permanently cached at Build; immutable posting counts and
  capability facts can, and already are.

### Measured outcome and corrected prototype

| Public Search case | Parent ns | Candidate ns | Change |
| --- | ---: | ---: | ---: |
| Ordered small / 100, small C | 17981.5 | 12055 | -32.96% |
| CompareBy small / 100, small C | 19386.5 | 12540 | -35.32% |
| Ordered small / 100, large C | 26756 | 14344.5 | -46.39% |
| CompareBy small / 100, large C | 27766 | 15234.5 | -45.13% |
| Ordered present zero / 100 | 14830.5 | 4114 | -72.26% |
| CompareBy missing / 100 | 6378 | 1276 | -79.99% |
| Ordered small / 1, small C | 167.8 | 167.9 | +0.06% |
| CompareBy small / 1, small C | 168.45 | 167.65 | -0.47% |
| Ordered broad / 100, small C | 124577.5 | 125194 | +0.49% |
| CompareBy distinct broad / 100, small C | 337759 | 337998 | +0.07% |
| Fresh production mixed / 100 | 15461 | 14749.5 | -4.60% |

Six adaptive interleaved samples use 200–20,000 calls/sample for the targeted
native screen; exact per-case counts are in the iteration plans. The final
43-route supplement covers production mean/tails, Eq/Between/source boundaries,
exclusions, wildcard, nonnative bitmap/mixed operators, All/AllCompare, widths
1/16/100 and large conditions. No significant slower mean/tail was found.
The production difference is unresolved (p=0.394); it is not evidence of a
production speedup. Broad/unique batches do not show a material gain. All
optimized small native cases remain at zero bytes and allocations per Search.
Allocation counts are unchanged in controls; the allocating mixed-operator
control rounds between 22,059 and 22,060 B/op on both sides (median +0.5 byte),
without an added allocation or changed nonnative algorithm. Structural layout
checks preserve Index size, with no new context fields or retained query arrays.

Getter-count tests prove one read/query across widths 1/2/5/15/16/100 and all
CompareBy operators, versus up to four reads in the former small-batch fallback.
A zero-bound comparator-work test proves emission does not repeat the boundary
search. Scalar order/append/bool, wildcard/aliases, scratch transitions and
concurrent contexts are covered independently of timing.

The first captured standalone builder returned the entire `nativeQuery` through
an interface. Six paired samples reproduced +6–11% on single small results.
Before correction, paired CPU/memory profiles and assembly were retained.
The compact result removes large wrapper zero/copy loops: the small-condition
ordered wrapper frame changes 928 → 224 bytes. After correction the same single
cases are neutral or faster, while batch gains remain. Short single-query CPU
profiles contain only 70–80 ms of samples, so their percentages do not attribute
individual cycles. Payload/copy work and the corrected measured response are
established; exact cycle attribution is not claimed. A separate 50,000-call
batch profile compares the accepted kernels. Synthetic profiles include setup/
warmup and have no search-phase tags; explicit unfiltered/native memory views
are retained, while benchmem establishes timed allocations. The first prototype remains
unaccepted evidence, not an unexplained conclusively rejected algorithm.

Full original-dump/example tests, vet and lint (zero issues) pass; changed
executable coverage is 108/108 (100%). The focused eight-worker concurrent test
passes under `-race` with GOMAXPROCS=4. Initial test-matrix complexity lint was
corrected by extracting the getter case helper and explaining the unchanged
benchmark matrix. Only result/lint explanation comments differ between the
measured common benchmark and the committed file; the exact common source and
comment-only proof are archived. Production matches the measured snapshot byte
for byte; no runtime edit followed measurements. [Initial evidence](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/native-captured/archive.json)
and [accepted evidence](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/dispatch-candidates/evidence/native-captured-compact/archive.json)
preserve source patches, common fixture bytes, profiles, assembly and samples.
