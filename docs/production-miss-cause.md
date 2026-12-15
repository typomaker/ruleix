# Investigating the f6e355f4 early-miss cause

## Scope and acceptance

The owner requested an exact cause and a correction preserving production-data
speedups. This continues [localization](production-miss-localization.md), not the
paused broad optimization campaign. Work remains in the current checkout at the
owner's request, with unrelated staged changes protected. Compare frozen parent
fb79e4e9 with f6e355f4; later accepted working-tree optimizations are separate.

1. Check the same miss distribution with per-call timing and uninterrupted block
   timing, alongside the original public benchmark, on identical test images.
   Preserve the 256-condition ring, absent keys, width one, loaded original dump,
   pre-timing GC, six interleaved samples and 500,000 calls/sample.
2. Collect diagnostic profiles of uninterrupted Search, avoiding the repeated
   timer-stop/memory-stat operations that dominated earlier profiles. Profile
   repetitions reuse a finite bank and are not distinct generated requests.
3. If the effect persists, isolate the final adaptive changes with declared
   counterfactuals. Separate code/data placement effects from actual additional
   executed operations; do not infer a cause from binary addresses alone.
4. Attempt a cause-driven correction and verify against frozen main and parent:
   public Search correctness, no-match means/tails, production mixed/tiny/broad
   and batch boundaries, allocation traffic. Recheck build/retained memory if
   the correction changes allocation or retained state. Accepted source changes
   require relevant tests, vet/lint, race checks and >=90% changed-line coverage.
5. Preserve every sample, source/fixture identity, command and unresolved risk.
   Commit accepted changes separately; do not adopt a correction that loses
   production gains or accept Search regressions as a tradeoff.

The prior frame-splitting experiment is not repeated. The original private
96,630-row / 1,447-ID snapshot is required; executable/source snapshots remain
in the task-specific temporary directory. Heavy runs hold the shared exclusive
nonblocking benchmark lock and never overlap. No universal equality claim is
inferred from a non-significant result.

## Findings

The regression is sensitive to the placement of the existing request-cleanup
code, rather than additional range filtering on the rejecting query. This is
supported by two declared source-relocation controls, not just address inspection.
The added batchSharedBoundMask occupies 368 bytes of non-generic machine code.
Its insertion shifts bitmapPool.resetLocal and localNodeCache.reset by exactly
368 bytes. The parent starts are 0x10019eb50 / 0x1001a1e40; f6e355f4 starts are
0x10019ecc0 / 0x1001a1fb0 in the common diagnostic images.

Moving only the shared helper to a later file restores both cleanup addresses
and improves original zero/1 from 312.5 to 304.3 ns (-2.62%). A second control
moves only localNodeCache.reset, preserving its body and retaining the adaptive
algorithm: original zero/1 improves 310.0 -> 305.1 ns (-1.58%), uninterrupted
zero/1 244.1 -> 236.65 ns (-3.05%). The relocation trials are diagnostic and
are not shipped as an address-dependent fix. They demonstrate placement
sensitivity at this code region. They do not identify a particular instruction
cache miss or branch-predictor event, nor prove that no other shifted symbol
contributes. Xcode CPU-counter recording is unavailable with the installed
Command Line Tools. Hardware-event attribution remains unmeasured.

### Why the earlier profiles were insufficient

The original short benchmark stops/restarts its timer every 256 requests.
Profiles of that harness were dominated by runtime/memory-stat operations.
The uninterrupted control performs the same direct public Search over a fixed
256-condition ring, without clocks in each iteration or repeated timer stops.
It retains the original absent-key distribution and checks the empty results.
In the fresh parent/main control, uninterrupted means are 241.7 -> 245.8 ns
for zero (+1.70%) and 324.6 -> 331.1 ns for storezero (+2.00%). Thus clocks
are not a complete explanation of the observed regression.

The uninterrupted five-million-call profiles expose a substantial existing
cleanup cost. Every context close visits every node cache; each reset builds
an 80-byte array of five interface values and iterates/type-tests it even when
all five are nil. Those caches are never initialized on early equality misses
and many Typed-only requests. Assembly preserves this copy/test work in the
original versions. The adaptive commit changes where it executes, while the
logical work predates that commit.

### Accepted correction

localNodeCache.reset now returns immediately when all five cache fields are
nil. It avoids the temporary interface array and its five-element reset loop
for an uninitialized node. A populated or typed-nil field follows the original
reset implementation; existing cache objects, borrowed references, observers,
context epochs and pooling rules retain their lifecycle. No field, retained
array, cache flag, getter call or cardinality computation is added. The matched
fix keeps both cleanup function start addresses at their f6e355f4 positions.
Disassembly shows the all-nil return before the temporary array zero/copy
operations; the correction does not restore the parent addresses.

The first matched f6e355f4/fix samples show original zero/1 311.7 -> 196.3 ns
(-37.02%) and storezero/1 399.2 -> 294.8 ns (-26.15%). Uninterrupted zero is
243.6 -> 131.9 ns (-45.85%). Paired CPU/allocation profiles are retained;
localNodeCache.reset flat samples fall substantially after the empty path
avoids the copy/test loop. These percentages do not assign individual cycles.
The correction removes redundant work instead of depending on file order.

## Final acceptance measurements

All cases use the original private production dump, SHA256
ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472,
96,630 rows and 1,447 IDs. Apple M1 Max, Go 1.27.3 darwin/arm64, P1/GOGC100.
The public harness is pinned at f6e355f4. Each comparison has six interleaved
process samples per side (A/B/B/A/A/B twice), shared source fixtures and scalar/
result digests. Source and binary hashes identify every patched image; an origin
revision is not a claim that a private prototype is unmodified.

The full main screen covers 52 cases; the actual current accepted checkpoint
4defde49 receives 106 cases including patterns and widths 16/32/64. Each uses
150 ms calibration with a 100,000-call cap and identical counts on both sides.
The focused sub-microsecond miss controls use 500,000 calls/sample. A fresh
independent parent/fix comparison uses 20,000 calls for the three production
Fresh/100 cohorts. These reuse compact banks or generate only the declared
fresh requests, never a prebuilt million-request bank. Profiles alone use
five million repeated calls and are excluded from acceptance samples.

Full matrix mean/p99/p99.9 screens have no statistically resolved slower case,
and no B/op or allocs/op increase. Tests are exploratory without multiplicity
adjustment: this is measured coverage, not an equivalence proof for arbitrary
production traffic. Build code and retained representations are unchanged;
Build memory is not remeasured. Root production source exactly matches the
verified patched 4defde49 snapshot before source checks.

| Comparison | Case | Baseline ns | Fixed ns | Mean delta |
| --- | --- | ---: | ---: | ---: |
| main/fix, full screen | Fresh/mixed/100 | 13628.5 | 13642 | +0.10% |
| main/fix, full screen | Repeated/storezero/1 | 400.85 | 290.6 | -27.50% |
| main/fix, full screen | Repeated/zero/1 | 308.25 | 194.05 | -37.05% |
| main/fix, full screen | Fresh/broad/100 | 16784 | 16909.5 | +0.75% |
| current checkpoint/fix | Fresh/mixed/100 | 13547 | 13324 | -1.65% |
| current checkpoint/fix | Repeated/storezero/1 | 399.2 | 294.35 | -26.27% |
| current checkpoint/fix | Repeated/zero/1 | 306.75 | 195.35 | -36.32% |
| current checkpoint/fix | Fresh/broad/100 | 16888 | 16525.5 | -2.15% |
| parent/fix independent | Repeated/storezero/1 | 397.85 | 295.25 | -25.79% |
| parent/fix independent | Repeated/zero/1 | 303.15 | 196.15 | -35.30% |
| parent/fix independent | Fresh/broad/100 | 17648 | 16638.5 | -5.72% |
| parent/fix independent | Fresh/medium/100 | 15311.5 | 14310.5 | -6.54% |
| parent/fix independent | Fresh/mixed/100 | 14295.5 | 13515 | -5.46% |

### Independent checks of positive initial means

Both main/fix initial mean deltas above 1% receive a separate 50,000-call, six-sample interleaved comparison. No initial sample is pooled into confirmation.

| Case | Baseline ns | Fixed ns | Repeat mean delta | Rank p |
| --- | ---: | ---: | ---: | ---: |
| Fresh/medium/100 | 14432 | 14287 | -1.00% | 0.0260 |
| BenchmarkRedundantProductionMiss/mixed/Width100 | 11079 | 10992 | -0.79% | 0.2403 |

### Independent repeats of selected tail outliers

All initial p99.9 increases above 10% were independently repeated. The two largest per matrix use 100,000 calls/case; the remaining cases use 50,000. Each repeat has six new interleaved samples per binary. Original samples are preserved; they are not pooled with confirmation. Positive differences with unresolved rank tests are not equivalence proofs.

| Source | Case | Initial p99.9 delta | Repeat baseline/fix ns | Repeat delta | Rank p |
| --- | --- | ---: | ---: | ---: | ---: |
| nil-cache | Repeated/storezero/100 | +130.13% | 1708.5/1625 | -4.89% | 0.2251 |
| nil-cache | Repeated/broad/5 | +114.21% | 3208.5/3167 | -1.29% | 0.7294 |
| nil-working | BenchmarkAuditProductionBoundary/identical/Width16 | +68.49% | 4708/4771 | +1.34% | 0.3701 |
| nil-working | BenchmarkRedundantProductionMiss/slot/Width5 | +44.69% | 3729/3687.5 | -1.11% | 0.4632 |
| nil-cache | Repeated/medium/5 | +32.02% | 3146/2979.5 | -5.29% | 0.1017 |
| nil-cache | Repeated/tiny/15 | +65.90% | 2812.5/2667 | -5.17% | 0.0043 |
| nil-working | Fresh/medium/100 | +14.23% | 20437.5/20166.5 | -1.33% | 0.8528 |
| nil-working | BenchmarkAuditProductionBoundary/alternating/Width16 | +40.91% | 4958.5/4875 | -1.68% | 0.2359 |
| nil-working | BenchmarkAuditProductionBoundary/broad/Width16 | +41.94% | 5812.5/5771 | -0.71% | 0.9697 |
| nil-working | BenchmarkAuditProductionBoundary/mixed/Width16 | +12.84% | 6729.5/6625 | -1.55% | 0.1407 |
| nil-working | BenchmarkAuditProductionBoundary/partial/Width16 | +25.61% | 11333.5/11229 | -0.92% | 0.1255 |
| nil-working | BenchmarkAuditProductionBoundary/rotate/Width32 | +10.23% | 13875/13896 | +0.15% | 1.0000 |
| nil-working | BenchmarkAuditProductionBoundary/tiny/Width64 | +21.51% | 5916.5/6041.5 | +2.11% | 0.5584 |
| nil-working | Fresh/intersectzero/100 | +12.53% | 4063/3812.5 | -6.17% | 0.0584 |
| nil-working | Repeated/unrelated/5 | +10.44% | 6270.5/6104 | -2.66% | 0.3203 |
| nil-working | BenchmarkRedundantProductionMiss/slot/Width15 | +22.03% | 5083.5/5000 | -1.64% | 0.4177 |

## Source checks and delivery

The added tests cover all five populated slot positions and the all-nil path,
including one reset call and preservation of reusable cache objects. Full tests
with the original dump and examples, vet, lint, focused concurrent-context race
checks and changed executable-line coverage pass (2/2 changed executable lines,
100%; root-package aggregate 93.8%). The initial PATH linter is v1 and fails
before analysis on the v2 configuration; the existing compatible v2.14.0
binary completes successfully. Both logs are retained. Exact commands
are archived; no source files besides the guard and its tests are changed.

[Scripts, raw measurements, profiles, assembly and source patches](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/production-miss-cause-20261208/README.md).

The [stable-release versus corrected-source comparison](release-fixed-20261208-comparison.md) freezes v0.10.1 against 5dd2ad0b and independently measures Search, uninstrumented first/repeated Build latency, observed peak heap/RSS and retained memory.

## Inline the empty-node check (2026-12-15)

The [release audit](performance-history.md#release-audit-against-v01014-2026-12-15) found a short-miss regression on Go 1.27.3. The previous all-nil guard avoided the interface array but still entered a non-inlined method once per node. The dump schema has 25 nodes. At 8252ccec the pool checks all five interface fields in place before calling the existing reset loop. A typed nil interface remains populated. Object reuse, epochs, plans, observer flushing and scratch ownership are unchanged. No state was added to the pool or index.

Use three binaries in the following order in tables. A is v0.10.14 (e0b52de7), B is main before the change (d181d102), C is 8252ccec. Same original dump, hardware and Go settings as the release audit. Compile identical fixtures for all three including the scale, direct and context probes. Run each operation serially under the shared benchmark lock. Six process samples per version, medians. Direct controls use CABBAC, ACB BCA, BAC CAB. The public matrix uses ABC CBA, BCA ACB, CAB BAC.

### Focused controls

Use the uninterrupted public loop and 25-node context procedure from the release audit. Run 500,000 iterations per case with -test.benchmem. All rows below measured zero bytes and allocations per operation. Values are ns/op.

| Case | Tag | Before | Fix |
| --- | ---: | ---: | ---: |
| Reset only | 52.20 | 64.31 | 32.38 |
| Open and close | 64.64 | 75.49 | 43.09 |
| Lookup within open context | 43.42 | 42.16 | 42.57 |
| Absent customer / 1 | 136.00 | 146.25 | 113.65 |
| Absent store / 1 | 226.75 | 237.75 | 205.00 |
| Absent slot type / 1 | 265.85 | 276.70 | 241.35 |
| Absent customer / 5 | 171.40 | 180.95 | 146.10 |
| Absent customer / 16 | 347.50 | 356.85 | 333.90 |

The reset and all nine combinations of the three absent fields with 1, 5 or 16 conditions were faster in every paired comparison against both references. On the width-one customer miss, three-second CPU profiles filtered to phase=search attributed 1.46, 1.45 and 1.12 sampled seconds to resetLocal, respectively. Profile runs executed 26.56, 24.94 and 32.21 million measured iterations. Allocation profiles include setup. Go tool objdump on the arm64 fix shows the empty checks in resetLocal before the conditional call to localNodeCache.reset. This removes calls for empty nodes without depending on symbol addresses.

### Layout and compiler controls

For each layout repeat six interleaved triples at 500,000 calls per sample. With -trimpath, the nine direct miss medians improved by 2.56–15.92% on Go 1.24.0 and 3.56–17.51% on Go 1.27.3 against the tag. All nine also improved against the parent on both toolchains. Additional Go 1.27.3 linker controls use the same dump and width-one absent customer. These are sensitivity tests, not required compiler flags.

| Build | Tag ns | Before ns | Fix ns |
| --- | ---: | ---: | ---: |
| Go 1.24.0 -trimpath | 133.15 | 133.75 | 111.95 |
| Go 1.27.3 -trimpath | 136.75 | 147.00 | 112.80 |
| -ldflags=-funcalign=64 | 148.40 | 148.25 | 116.60 |
| -ldflags=-randlayout=3 | 135.90 | 136.60 | 113.80 |
| -ldflags=-randlayout=4 | 140.25 | 145.25 | 114.30 |

### Public matrix and allocation controls

Follow the [release audit](performance-history.md#release-audit-against-v01014-2026-12-15) with the same 136 cases at 10,000 calls each. All three builds passed the scan oracle and produced byte-identical result and workload digests. Times below are ns/request. Each cell gives tag / before / fix. All listed rows reported 0 B/op and 0 allocs/op.

| Case | Mean | p99 | p99.9 |
| --- | ---: | ---: | ---: |
| Repeated absent customer / 1 | 191.25 / 200.45 / 173.10 | 208 / 209 / 167 | 250 / 250 / 229.5 |
| Repeated absent customer / 5 | 232.15 / 242.55 / 212.40 | 250 / 250 / 209 | 333 / 334 / 292 |
| Absent customer / 16 | 402.85 / 411.35 / 378.30 | 417 / 417 / 396 | 500 / 521 / 459 |
| Fresh mixed / 100 | 13,406 / 13,280.5 / 13,247 | 22,750.5 / 22,458 / 22,395.5 | 29,291.5 / 25,417 / 26,146 |
| Rebuilt mixed / 100 | 11,081.5 / 10,949.5 / 10,852 | 19,625 / 19,229.5 / 19,270.5 | 19,937.5 / 19,958 / 19,896 |

No nonempty case showed a median mean increase above 2% against either reference. No median bytes or allocations per request increased. Repeat all 52 cases with a mean, p99 or p99.9 increase above 2% against either reference at 60,000 calls. The 2% threshold selects repeats. It does not establish a regression or prove equivalence. After a second Build on the same builder, the scan checks and both ordered-result digests also matched the tag.

At 60,000 calls only empty requests exceeded that threshold for the mean. Time the same empty Search path without per-call clocks at 30 million iterations. Medians were 2.055 / 2.048 / 2.067 ns, zero allocations. Among nonempty cases only Fresh mixed/100 and Repeated broad/100 exceeded the threshold against the tag at p99.9 (+7.69% and +5.81%). Neither did at p99.

Repeat the eight nonempty tail signals against either reference at 100,000 calls. None exceeded 2% against the tag for mean, p99 or p99.9. Fresh mixed/100 p99.9 was 27,437 / 26,021 / 25,854 ns and Repeated broad/100 was 21,833.5 / 20,000 / 21,125 ns. Against the parent, four repeated cases still exceeded 2% at p99.9. Approximate paired 95% t intervals for the mean of six process differences included zero in each case. Medium/5 was +70 ± 284 ns, medium/100 −70 ± 1,989, broad/100 +284 ± 1,604 and partial/15 +431 ± 734. These tail estimates remain imprecise. Neither repeat increased median B/op or allocs/op.

### Build and memory

Same lifecycle fixtures and commands as the release audit. Six interleaved triples, with timing and memory in separate processes. Heap measurements subtract live input. Peak includes any live old index and retention includes the builder. Median GC cycles during each timed stage were zero.

| Dump mode | Time ms | Allocated B | Allocations | Peak MB | Retained MB |
| --- | ---: | ---: | ---: | ---: | ---: |
| Cold | 149.08 / 148.88 / 149.14 | 9,146,904 / 6,353,312 / 6,353,312 | 25,742 / 25,740 / 25,740 | 9.147 / 6.353 / 6.353 | 2.725 / 1.859 / 1.859 |
| Warm rebuild | 146.35 / 101.56 / 101.53 | 3,030,144 / 2,413,272 / 2,413,272 | 25,573 / 25,420 / 25,420 | 12.177 / 8.767 / 8.767 | 2.557 / 1.862 / 1.862 |
| Clean rebuild | 147.64 / 101.74 / 101.57 | 3,030,528 / 2,413,648 / 2,413,648 | 25,579.5 / 25,426 / 25,426 | 5.755 / 4.272 / 4.272 | 2.557 / 1.862 / 1.862 |

Use TestScaleTenMillionMemory as in the release audit. Three fresh triples per mode (ABC, CAB, BCA), 10M rows and 150,006 IDs. All 234 scalar checks passed. Decimal MB above the fixture. The retained index excludes the builder, which added 3,424 bytes in every run.

| 10M mode | Allocated MB | Allocations | Sampled peak MB | Retained index MB | GC cycles |
| --- | ---: | ---: | ---: | ---: | ---: |
| Cold | 923.425 / 754.304 / 754.304 | 2,228,909 / 2,228,908 / 2,228,909 | 521.18 / 399.18 / 410.31 | 274.996 / 214.333 / 214.336 | 8 / 9 / 9 |
| Clean rebuild | 291.657 / 219.868 / 219.868 | 2,220,034 / 1,165,189 / 1,165,189 | 564.11 / 434.21 / 432.58 | 277.765 / 205.201 / 205.201 | 1 / 0 / 1 |

The cold peak median rose 2.8% from the parent, with overlapping ranges (398.53–402.19 and 398.51–413.47 MB). The tag ranged from 443.03 to 582.32 MB. Sampling HeapAlloc at 5 ms plus endpoints can miss peaks. These three samples support savings against the tag but cannot resolve a small peak difference against the parent. Cold allocation bytes were identical at the median for parent and fix. The only production change runs in request cleanup.

### Private context lifetime

Compile each revision with the same legacy_search_test.go and production_legacy_context_probe_test.go. Run `-test.run=^$ -test.bench='^BenchmarkLegacyProductionDump(FreshLocal100|LocalRetainedProbe)$' -test.benchmem` using the public matrix order. Both diagnostics hold fresh contexts open and close them after timing. At 1,000 iterations the retained probe measured 32,010 / 33,620 / 33,447.5 ns and 3,826.5 / 3,829 / 3,830 B/op. Retention was 3,427 bytes per context on all three builds.

At 10,000 iterations the initial timing and byte differences did not reproduce. The retained probe measured 33,430 / 33,352.5 / 33,213.5 ns with 3,835 B/op, 26 allocations and 3,427 retained bytes throughout. FreshLocal100 measured 32,971.5 / 33,157.5 / 33,027.5 ns with 3,838 / 3,838 / 3,837 B/op and 26 allocations. Separate 30,000-iteration CPU and allocation profiles include dump loading and teardown. They cannot isolate the cause of the short-run variation.

With GOGC=off at 10,000 iterations, the retained probe measured 31,802 / 31,500.5 / 31,596.5 ns, 3,839 B/op, 26 allocations and 3,427 retained bytes. The explicit collections around the heap sample still run.

### Verification

The fix passed go test ./... with the dump on Go 1.24.0 and 1.27.3, go vet ./..., go test -race -timeout=20m ./..., golangci-lint v2.12.2 with Go 1.24.0 export data and a Go 1.24.0 linux/amd64 cross-build. The Go 1.27.3 coverage profile covered all three changed executable lines against d181d102. Tests exercise every cache field, typed nil detection and repeated resets across a sparse 70-node pool. Measurements are local to macOS arm64. No Linux runtime or live traffic was measured.
