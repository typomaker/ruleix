# Build heap experiments

The owner approved execution of the [profiled plan](build-heap-buffer-audit.md).
The goal service refused a new goal because the older production-path campaign
is unfinished and paused. That campaign stays paused; it is not falsely marked
complete or resumed. This document tracks the authorized new work.

## Fixed scope and acceptance

1. Correct equality-class reservation by counting exactly the sources visited.
2. Evaluate bounded reuse of replaced small uint32 posting buffers, with an
   ownership proof before returning any array and no index-owned buffer reuse.

The larger cold-construction experiment and smaller scratch maps are deferred.
Each accepted candidate gets its own commit; unaccepted variants stay evidence.
Use the current accepted parent as the next baseline. Keep the existing checkout
and branch per the owner's no-worktree preference; preserve unrelated staged work.

Original private dump: 96,630 rows / 1,447 IDs, SHA256
ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472.
Freeze source/fixture/binary identities. Serialize heavy work under the shared
exclusive nonblocking benchmark lock. Six interleaved samples per binary;
calibrated Search iterations with a 100,000 cap, no million-request bank.

For each candidate measure normal-rate cold, warm-without-GC and clean rebuild:
Build latency, new allocation traffic, absolute/incremental peak heap and RSS,
post-GC retention, with the old index alive until the new one finishes. Keep
matched allocation/live profiles separate from normal-rate acceptance timing.

Verify scalar IDs/order/duplicates/prefixes/bool and all 106 public Search cases,
including hit/early-miss/late-empty results and widths1/5/15/16/32/64/100.
Independently reproduce suspicious means/tails, retain every sample, and collect
causal profiles before corrective variants. Do not iterate merely until flags
vanish. No reproduced Search regression or extra retained Index state is accepted.

Tests cover dense bitmap sources, collision/shared-source/nested All and
observation, failed builds preserving hints, one-pass iterators, changing dataset
size, concurrent old-index readers, small-ID growth/duplicates/out-of-order and
32->33 conversion, and Lossy/streaming aliases as applicable. Accepted source
needs full dump/examples tests, vet, compatible v2 lint, targeted race, >=90%
changed executable coverage and diff checks. English source/canonical docs and
complete evidence remain <=500 lines per text file.

## Status

- Candidate 1: accept the fused interning count after all gates below.
- Candidate 2: bounded Build-local prototype prepared; actual measurements pending.

## Candidate 1: equality-class scratch reservation

Baseline efb93196d6fe0821179d0a27a93c1406b7998738. The initial second-scan
source is frozen in `candidate1/pair/prepared.json`; the current fused variant
is frozen in `candidate1-fused-valid/pair/prepared.json`. Count the same nonzero
physical sources that `visitEqualitySources` visits, plus its wildcard. Shared physical sources can
still overestimate distinct pairs safely. Dense bitmap postings still reserve
one slot per visited source; inline postings no longer inflate the reserve.
The initial extra source scan is Build-only. Its broad/5 mean increases recur
in independent measurements (including+1.19%, exploratory p=.039). Moving helpers
back to eq.go changes none of 2129 shared Ruleix function text/address records,
falsifying the relocation explanation. CPU profiles are dominated by benchmark
start/stop bookkeeping and do not resolve a1% Search difference; its mechanism
remains unproven. All samples stay evidence; neither initial form is accepted.

The current correction eliminates the second scan by counting during the existing
final interning traversal. `equalityIndex.hint` is capacity during insertion, then
visited-source count after interning: no caller inserts after this phase, and
rebuild hints were collected separately before it. This reuses existing storage
without new Index fields. Reset the count on each interning pass; dense sources
still reserve fully. Search never reads hint. Declaration order stays unchanged.

Initial second-scan normal-rate measurements: Go 1.27.3 darwin/arm64, M1 Max, P1/GOGC100; six
interleaved processes per variant/mode, original private dump. MB below are
1,000,000 bytes. Peak is sampled observed HeapAlloc, not an exact maximum;
allocations come from TotalAlloc. Old index stays alive through rebuild and is
released before the final two GC cycles. Input baseline is about 18.047 MB.

| Mode | Allocated MB before/after | Peak above input MB before/after | Retained above input MB before/after | Build ms before/after |
| --- | --- | --- | --- | --- |
| Cold | 10.2881 / 9.4153 | 10.2886 / 9.4158 | 2.7369 / 2.7370 | 150.078 / 148.885 |
| Rebuild without GC | 4.1713 / 3.2985 | 14.4599 / 12.7143 | 2.5694 / 2.5692 | 146.245 / 145.860 |
| Rebuild after GC | 4.1717 / 3.2989 | 6.9089 / 6.0362 | 2.5691 / 2.5692 | 147.686 / 146.885 |

Absolute observed peaks are 28.3351->27.4623,32.5063->30.7608 and
24.9557->24.0828 MB; post-GC totals about 20.783/20.616 MB stay unchanged.
Timing point estimates are not a claimed significant speedup. Separate
MemProfileRate1 before/after profiles attribute equality-class allocation to
874160->1368 bytes; no extra surviving Index state is introduced. Normal-rate
allocation drops about872768 bytes per Build (8.48% cold,20.92% rebuild).
Without intervening GC, both builds' avoided scratch contributes to peak savings.

Search/correctness confirmations and full checks are still in progress.

## Candidate 2 preflight: actual row-order reuse and ownership

A diagnostic counter simulation on the frozen candidate1 snapshot records actual
logical allocation/release events, without changing allocation behavior. It is
not a heap/timing acceptance run. Cold and rebuild traces are identical:

| Entries per capacity bin | Reused backing-array payload per Build | Remaining payload at Build end |
| --- | --- | --- |
| 32 | 283168 B | 1024 B |
| 256 | 292488 B | 6816 B |
| Unbounded | 294064 B | 22264 B |

Capacities2/4/8/16/32 need no fallback on this dump. The bounded32 model captures
96.3% of unbounded modeled reuse. This is potential payload reuse, excluding
pool metadata, wrappers, allocator rounding and CPU cost. Net heap savings and
Build speed still require real measurements. Larger pools buy little here.

The prototype keeps the five32-entry bins inside one Build workspace, shared by
mutable equality wrappers. No global pool, locks or Index fields are added.
Standalone state construction remains unpooled; only the full Build owner enables
reuse. Normal optimize returns the underlying equality rule or MatchAll, so the
wrapper and unused pool buffers disappear before publication.

Only `equalitySet.add` growth and32-to-bitmap conversion return replaced arrays.
Growth copies before release; conversion inserts every ID before release. Final
arrays remain owned by their postings. Singletons own no array. Duplicate IDs do
not release or replace storage. `clone` deep-copies small arrays; Lossy generation
construction uses those copies, and generation switches can safely fall back to
unpooled insertion. addBitmap/addToSet conversion is deliberately unpooled.
Arbitrary cloned capacities fall back to allocation rather than entering a wrong
bin. Counters/trace and this ownership argument precede production measurement.

## Candidate 1 final admission

Accept the fused existing-traversal counter, with no second posting scan. No
Search speedup is claimed. All106 scalar/boundary digests match; the 32 selected
independent confirmations show no resolved slower metric. A separately declared
12-process-per-variant broad/5 series (100000 calls each, no sample pooling)
reports mean-0.88% (p=.600), p99+0.73% (p=.853), p99.9-1.15% (p=.966).
This finite experiment cannot exclude arbitrarily small differences. It avoids
claiming the initial layout mechanism was identified or that a p-value proves
identical performance. The second-scan samples and falsified relocation trial
remain available, including positive means, rather than being discarded.

Final normal-rate medians (same environment/input/modes as above):

| Mode | Allocated MB before/after | Peak above input MB before/after | Retained above input MB before/after | Build ms before/after |
| --- | --- | --- | --- | --- |
| cold | 10.2881 / 9.4153 | 10.2886 / 9.4158 | 2.7369 / 2.7371 | 147.952 / 148.458 |
| warm-rebuild | 4.1713 / 3.2985 | 14.4599 / 12.7143 | 2.5690 / 2.5693 | 146.455 / 149.465 |
| clean-rebuild | 4.1717 / 3.2989 | 6.9090 / 6.0362 | 2.5688 / 2.5691 | 147.414 / 150.784 |

Independent Build confirmation: warm146.263->147.689 ms (p=.818), clean
145.548->145.189 ms (p=.310). Initial timing p-values are .240/.394/.132;
no resolved Build slowdown or speedup. Memory after GC stays within hundreds of
bytes; observed RSS is noisy whole-process data and remains in raw evidence.
The matched rate1 profiles again attribute avoided allocation to class scratch.

Full dump/examples tests, vet, v2 lint and targeted race pass. Changed executable
coverage is 6/6 (100%). Repeated interning, mixed/inline/shared/dense sources and
construction-hint ownership have explicit tests; existing changing-size/failed
build tests preserve the builder-statistics contract. Source hashes are frozen
before measurements and checked again before commit. All 59 unrelated staged
user deltas are preserved through a separate commit index.

[Scripts, frozen patches, every raw series, profiles and checks](experiments/build-heap-buffers-20261208/README.md).
