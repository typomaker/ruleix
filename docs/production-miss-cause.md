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
