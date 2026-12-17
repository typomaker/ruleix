# Equality and rebuild memory decisions

Related design and context: [optimization-decisions](../optimization-decisions.md).

## Equality memory optimization (accepted)

Start from main at 14c31d2f. Target 20–30% less retained heap if supported by evidence. Preserve the API, Exact and Lossy results, Build performance and every Search path including Local and Batch. Track peak heap, allocation traffic and GC separately from index-only retention. Run comparisons serially against the previous accepted state, profile and address regressions before deciding. Require correctness checks and at least 90% changed-line coverage.

| Stage | Experiment or check | Status |
| --- | --- | --- |
| 0 | Measure original dump Build, Search and streamed 10M baseline | Measured |
| 1 | Count posting sizes, distinct contents and duplicate payload | Measured |
| 2 | Reduce equalitySet descriptor size | Accepted |
| 3 | Pack short ID arrays into shared storage | Measured alternative |
| 4 | Share identical short postings safely after insertion | Accepted |
| 5 | Choose layout per field from measured distributions | Accepted |
| 6 | Evaluate unique.Handle for repeated comparable keys | Modeled and measured |
| 7 | Verify cumulative changes on 10M rows and all public search routes | Checked |

Select experiments using measured distributions. Keep comparable checkpoints in [performance history](../performance-history.md). Record each decision here.

At 14c31d2f, group the [original dump](../production-public-benchmark.md) by customer UUID, assign first-seen modifier ordinals and compare sorted sets of distinct ordinals exactly. Of 25,911 keys, 7,215 have one ID, 18,696 have 2–20 and none have more. There are 6,275 distinct sets including 5,688 distinct multi-ID lists. Short lists contain 357,660 bytes of uint32 payload, of which 240,048 bytes repeat. Rounding each capacity to a power of two models 102,228 more spare bytes. Of 29 store keys, 16 have short lists and none repeat. Three day keys and one type key all use bitmap postings. For the [10M stream](../ten-million-index-memory.md), the 47,110-row tail contributes 87,112 repeated customer bytes and 28,320 modeled spare bytes. With 103 full copies this gives 24,812,056 repeated bytes and 10,557,804 modeled spare bytes before allocator rounding. These are payload estimates, not measurements of recoverable heap.

### Comparable key control

On the [checkpoint host](../performance-history.md#equality-memory-checkpoints-2026-12-15) at 49377d83, compare a standalone map keyed by two uint64 words (i, 31i) with one keyed by unique.Make of those same words. Both use uint32 offsets, preallocate 25,911 entries per map and keep the input alive. Median incremental HeapAlloc after two GCs in three fresh processes per case, including live interning state, was 0.836 vs 5.677 MB for one map and 6.953 vs 9.799 MB for eight maps sharing all keys. For cyclic hits over three and 25,911 keys, five 300ms samples of direct lookup vs Make plus lookup gave 9.58 vs 24.96 and 13.92 vs 54.73 ns/op, all zero allocations. This isolated key model does not measure Ruleix Search. The original schema has disjoint UUID roles and four inline category keys. No production Handle conversion is proposed. A Handle of a pointer would compare identity, and slices are not comparable.

### Short posting experiments

At the [checkpoint settings](../performance-history.md#equality-memory-checkpoints-2026-12-15),
compare 49377d83 (compact), f1499d99 (disjoint spare tails) and e0af9614
(bounded exact sharing). Rotate the order over three processes per variant.
Original dump Build/Retained probes at 8x and ProductionBatch/Fresh at 5000x,
medians below. These screening runs used the full test binary for compact
and focused fixtures for the other two. They guide layout selection only.

| Variant | Retained B/index | Build ms | Build B/op | Allocations | Mixed / broad ns |
| --- | ---: | ---: | ---: | ---: | ---: |
| Compact | 2,125,956 | 149.68 | 3,112,764 | 25,595 | 13,332 / 16,514 |
| Pack tails | 2,071,480 | 150.57 | 3,112,756 | 25,594 | 13,484 / 16,771 |
| Share lists | 1,869,122 | 150.68 | 3,112,741 | 25,594 | 13,425 / 16,643 |

Tail packing needs disjoint slack of the right size. Sharing recovers about
4.7 times as many bytes on this input without requiring spare capacity.
Keep packing as an alternative for low-repetition fields. Candidate 20d3f42e
samples a prefix to avoid initializing 16 KiB of scratch for sparse or
uniformly unique fields. The sample is a heuristic. Full ID comparison
protects correctness on collisions and skew. No search-time sampling occurs.

At 14c31d2f vs 49377d83 four 120ms Eq/LowCardinality/Miss runs suggested
35.85 → 38.86 ns. Ten alternating 500ms pairs gave 34.31 → 34.53 ns
with no allocations. Paired 3s CPU profiles show map lookup and pool work
on this miss, which never reads a short list. The initial gap did not
reproduce. BuildProbe CPU and allocation profiles (16x) attribute 19.06 →
14.41 MiB of sampled allocation to UUID equality index reservation. Mixed
Fresh CPU profiles used 60,000 requests per variant.

### Search and allocation controls

Under the same host settings, a preliminary mismatched test linkage (full
baseline plus scale tests vs adaptive without scale tests) gave 2,195.5 vs
2,386 ns for ProductionBatch/Repeated/broad/5 in six alternating 25,000x
pairs. Do not attribute this to sharing. With the scale tests linked on both
sides, four 10,000x rounds alternating forward and reverse order measured
2,209.5 / 2,203.5 / 2,206.5 / 2,034 ns for 14c31d2f, 49377d83, 20d3f42e
and 5002d9ed. The corresponding broad/15 medians were 3,341 / 3,312 /
3,341 / 3,145.5 ns. A focused fixture independently measured broad/5 at
2,185 / 2,242 / 2,189.5 / 2,016 ns. Empty wildcard masks stay zero, so
5002d9ed skips the redundant Contains loop. Matched CPU and allocation
profiles at 1,000,000x recorded 2,139 → 1,982 ns, zero allocations. CPU
sampling was dominated by runtime.kevent and cannot explain the earlier
linkage sensitivity. Six matched 25,000x pairs confirmed 2,172 → 2,012 ns
against the baseline. Single-row results varied and require separate checks.

BuildEqualityCardinality/IDsPerValue at 1,000x with CPU and allocation
profiles reproduced extra bytes for 16 and 32 IDs. At 313 descriptors Go
grew capacity to 575 instead of 341, and at 625 to 1,023 instead of 682.
Cumulative array payload rose by 5,344 bytes in both cases. At the second
key 5db63d04 reserves space for the remaining inline keys together.
Baseline / 5002d9ed / 5db63d04 allocated 1,197,301 / 1,202,695 / 1,191,784
B/op at 16 IDs and 1,157,679 / 1,163,071 / 1,157,663 at 32 IDs. Flat sampled
allocation at equalityIndex.addWithBuffers was 150.56 / 157.79 / 136.29 MiB.
These growth boundaries are runtime-specific.

### Final checks against 14c31d2f

Accept 5db63d04 with the [measured limits](../performance-history.md#equality-memory-checkpoints-2026-12-15). Use the same full fixtures including the scale tests. Four alternating pairs covered 112 cases including Build. ProductionBatch 2,000x Fresh/mixed/100 was 13,362 → 13,282 ns. Run Eq, AllSkewedEquality, LocalEqualityReuse, LocalExcludeReuse, AllWithExclusions, LocalAllCardinalityReuse, ProductionShape{,Lossy,EqualityOnly}Search and BuildEqualityCardinality at 200ms. Six alternating 1,000x pairs for 16/32 IDs showed +0.46/+0.47% Build time, with 1,197,287 → 1,191,768 and 1,157,680 → 1,157,664 B/op.

Six alternating 30,000x Repeated pairs across eleven modes at 0/1/5/15 rows measured broad/5 at 2,173.5 → 2,026.5 ns. Repeat alternating, identical, mixed, rotate and unrelated at 120,000x for 0/1 rows. All ten median differences were within 2%. LegacyProductionDumpFreshLocal100 at 10,000x was 31,925.5 → 31,690.5 ns. LocalExcludeReuse/HotWithInterlopers/Local at 600ms was 3,465 → 3,450 ns. Eq/HighCardinality/Miss initially measured 30.39 → 33.07 ns. Thirty independent alternating 300ms pairs gave 31.04 → 31.145 ns, zero allocations, paired mean difference +0.48 ns (approximate 95% t interval −0.25 to +1.22 ns). Three-second CPU profiles showed map lookup and pool work. No reproducible regression established. These samples cannot exclude smaller effects.

Full tests including the dump, race, vet, diff check and 90/90 changed executable lines passed. Use golangci-lint v2.14.0 for Go 1.27.3 export data. The pinned v2.12.2 could not decode it. No public API or lossy precision policy changed.

## Rebuild allocation optimization (accepted)

Start at 736f5693. Target 215–225 MB or less per clean 10M rebuild and at most 2 MB more retained Builder memory. The [checkpoint and method](../performance-history.md#rebuild-allocation-checkpoints-2026-12-15) cover all five cumulative candidates. Each row is one fresh process with a live old index. Decimal MB, sampled peak above the fixture. GC timing affects peaks.

| Revision | Change | Allocated MB | Allocations | Retained index MB | Peak MB |
| --- | --- | ---: | ---: | ---: | ---: |
| 736f5693 | Baseline | 246.396 | 2,220,034 | 205.785 | 457.856 |
| 95d0d6c9 | Per-field history | 246.397 | 2,220,034 | 205.784 | 455.478 |
| 7abf4962 | Overflow bins | 243.140 | 1,981,581 | 205.737 | 454.638 |
| 0defbea3 | Early sharing | 226.085 | 1,166,454 | 205.201 | 435.806 |
| 341a6381 | External IDs | 221.564 | 1,165,955 | 205.201 | 433.668 |
| cb7d27ea | Wildcard ranges | 219.872 | 1,165,190 | 205.201 | 434.221 |
| 18e8dcd0 | Headroom and packed history | 219.871 | 1,165,190 | 205.201 | 434.220 |
| e69db7da | Compact scratch and iterator progress | 219.868 | 1,165,189 | 205.201 | 430.882 |

1. Keep two successful equality counts in the original 64-bit slot. At 65,536 keys or more, reserve the last positive delta plus 1%, bounded to 5–25%. A single observation, stable counts or a reversal use 5%. An unexpected reversal can leave unused capacity. On 9 → 10 → 11 dump copies the history step alone reduced 39.205 to 28.810 MB.
2. Keep the 32-entry bins. When a large field is expected and a bin overflows, allocate space for up to 2,048 extra pointers per affected size. No pool crosses a Build boundary.
3. At each 8,192 new keys, inspect one disjoint window two windows behind insertion. Four exact repeats in the first 128 admit a 4,096-slot table. Compare full sorted IDs, recycle only the redundant buffer and mark both postings shared. A late distinct ID copies or promotes, a duplicate leaves ownership intact. The lag predicts reuse without retaining per-key history. Final interning stays enabled. Sampled allocation in buffer acquisition fell from 4.26 to 2.86 MiB versus the preceding step.
4. For ID capacity hints from 65,536 through 2²⁹, hash to a temporary power-of-two ordinal table. Check actual keys in the output vector. After 16 probes, use the normal map. Slots never move or disappear, so a key in overflow cannot be hidden by a later insertion. The 150,006-ID stream uses 262,144 slots.
5. Roaring v2.26.0 exposes no per-container reserve. For previously empty equality fields after at least 1,024 IDs, track the observed contiguous wildcard prefix. Emit AddRange at completion or replay ordinary Add once on divergence. Streaming memory policies disable deferral. Sampled array-container growth fell from 1.20 to 0.34 MiB on the ten-copy probe. No guessed ID enters the bitmap.

### Stable headroom correction

After two identical builds, 95d0d6c9 tried 2% spare. On ten identical copies this saved 0.245 MB. For a single integer Include field, build keys and IDs 0–99,999 twice, copy the builder before each timed rebuild and insert 0–102,999. Run 25x in baseline, history, final, final, history, baseline order. Allocated MB/op were 8.942, 12.931 and 7.626 respectively. CPU and allocation profiles at 50x showed flat allocation at equalityIndex.addWithBuffers of 164.63, 363.36 and 164.76 MiB. Crossing the reserved slice length copied the descriptor vector. Restoring 5% headroom eliminated the extra growth. The ID table accounts for additional savings in the combined version.

### Cold build and search controls

Four alternating pairs against 736f5693 exposed about 40 extra bytes per small Build at 18e8dcd0. Profile BuildEqualityCardinality/IDsPerValue/8 at 10x with CPU and memory profiling, MemProfileRate=1. Across 11 calls including calibration, node allocation rose from 264 to 352 bytes and the iterator closure from 1,056 to 1,232. The equality workspace grew by another 16 bytes per call. Move prefix tracking and overflow into the optional slab, store typed pointers for all capacities, retain direct map access for small inputs and group entry count and error in one closure capture. At e69db7da the node and closure measurements returned to baseline, and slab allocation dropped from 44 to 16.5 KiB. Profiles include instrumentation and cannot establish latency.

For the external ID step, profile both 0defbea3 and 341a6381 with the 10M clean-rebuild probe, CPU and alloc_space at MemProfileRate=65,536. Profiles include the initial Build. Sampling attributed 0.40 s cumulative to resolveID in the candidate. The unprofiled rebuild-only difference was 4.52 MB. This step does not apply to the ten-copy stream, which has too few IDs.

Use the full test binary with -test.run=^$ and -test.benchmem. Four alternating pairs covered 112 cases including the [original dump probes](../performance-history.md#rebuild-allocation-checkpoints-2026-12-15), ProductionBatch at 2,000x, both LegacyProductionDump diagnostics at 500x, and Eq, LocalEqualityReuse, AllSkewedEquality, BuildEqualityCardinality, ProductionShape{,Lossy,EqualityOnly}Search, LocalExcludeReuse, AllWithExclusions and LocalAllCardinalityReuse at 200ms. Across 1–100 IDs per value, Build times differed by less than 1%. At eight IDs, 1,262,780 → 1,260,221 B/op with 12,444 allocs/op on both.

Repeat six interleaved pairs. Repeated mixed, medium and intersectzero at 5/15 rows (30,000x) moved by −2.76% to −1.43%. LocalExcludeReuse/HotWithInterlopers/Local at 600ms moved from 3,467.5 to 3,448 ns. Fresh mixed, zero, storezero, slotzero and intersectzero at 10,000x reported 0 B and 0 allocs/op across both revisions, with mixed/100 at 13,305 → 13,236 ns. Repeat all 13 Repeated modes at 0/1 rows (120,000x). No one-row median slowed by more than 2%. Empty calls varied by label, including rotate +3.01% and identical −6.35%. All return before reading any index data. Averaging the 13 identical empty paths per process gave 61.51 → 61.25 ns, paired mean change −0.25 ns (approximate 95% t interval −0.87 to +0.36). No reproducible Search regression established. Small effects remain possible.

Full tests with the private dump, race, vet, golangci-lint v2.14.0, diff check and 154/155 changed executable lines passed. The uncovered line reports the external ID limit. No public API or Lossy precision policy changed.
