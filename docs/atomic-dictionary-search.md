# Dictionary and unique-key Search investigation

The public atomic candidate remains under investigation. Its production-tail
improvement does not excuse a regression on a one-result equality query. Raw
sources, source hashes, commands, normal samples and matched CPU/allocation
profiles are under [atomic-publication](experiments/atomic-publication/).
All controls use Go 1.27.3, Darwin/arm64, M1 Max, 64 GB. Timed and profiled jobs
run serially without concurrent builds, tests or analyzers.

## Component controls

`BenchmarkPersistentOffsetsLookup` uses 5M uint64 or 16-byte UUID keys, hot and
7919-stride queries. Three interleaved process pairs, 1s per leaf, GOMAXPROCS=4,
GOGC=100, default GOMEMLIMIT. Each binary also measures native Go-map leaves.
Every lookup loop allocates zero bytes.

Pointer receivers for Get/group/find and direct access to the frozen adapter
remove copying the 56-byte dictionary header through the lookup chain. ARM64
Get assembly reduces its frame from 112 to 64 bytes and removes the receiver
field stores/reloads. This is demonstrated additional work removed, not an
explanation of the entire cold-query difference.

| Paged lookup, ns | 88990cd | Pointer trial |
| --- | ---: | ---: |
| uint64 hot | 16.00 | 15.92 |
| uint64 stride | 137.0 | 136.2 |
| UUID hot | 13.05 | 11.89 |
| UUID stride | 141.9 | 149.2 |

The native controls stay similar. Pointer receivers alone do not satisfy the
performance gate: UUID stride worsens. Matched ABBA CPU and allocation profiles
for uint64 hot, UUID hot and UUID stride accompany the normal controls.
Focused reports retain only `benchmarkOffsetsLookupWindow` stacks, excluding
construction. Find, group access and generic hashing remain visible costs; these
profiles do not establish a hardware-cache explanation for the adverse signal.

The next 16-slot trial caches pointers to existing full group allocations and
stores four keys with their four offsets in each quartet. Four-key grouping
preserves the original structural byte count for every comparable key size,
including odd-sized keys. No second key dictionary is created.

| Paged lookup, ns | Pointer control | Cached quartets, 16 slots |
| --- | ---: | ---: |
| uint64 hot | 15.85 | 11.81 |
| uint64 stride | 140.5 | 129.3 |
| UUID hot | 11.89 | 9.188 |
| UUID stride | 145.0 | 162.9 |

Matched ABBA CPU/allocation profiles are archived. Hot lookup improves, while
UUID stride worsens again; the experiment remains under correction. No claim
about cache misses is established by these samples. Allocator rounding and
actual retained/peak table memory still require measurement.

## Eight-slot trial

The working table uses one control word, eight slots and a seven-entry load
threshold. Two such groups have exactly the structural bytes of one prior
16-slot group. Group page allocations become smaller; page-directory metadata
and Go allocator rounding must be included in the eventual memory comparison.
The key/offset quartets and immutable group-page pointer directory remain.

Before freezing a large table, a rare short existing page can grow through its
private editor to cover the page's empty final group. This preserves copy on
write and makes the full-allocation directory independent of incidental growth
capacity. Small tables and sparse holes retain radix lookup. A deterministic
1000-key test forces a 200-group allocation, freezes it to 256 groups, and checks
every original key/value and the unchanged key count. Other tests cover sparse
fallback, captured old views and structural group sizes.

## Public one-result Search

The new `BenchmarkPublicUniqueSearch` validates each returned ID through the
public API. Identical benchmark source is overlaid on archived flat 0997375,
atomic 88990cd, and the dirty eight-slot trial. Construction/input release and
two forced collections precede timing; outputs and contexts are warmed. Three
balanced process orders, 1M keys, hot/stride, uint64/UUID, 1s per leaf,
GOMAXPROCS=1, GOGC=100, default GOMEMLIMIT. All paths allocate zero bytes.

| Public Search, ns | Flat | Atomic 88990cd | Eight-slot trial |
| --- | ---: | ---: | ---: |
| uint64 hot | 60.63 | 67.83 | 60.83 |
| uint64 stride | 337.8 | 380.3 | 339.1 |
| UUID hot | 72.14 | 80.12 | 75.95 |
| UUID stride | 363.2 | 448.2 | 395.8 |

The uint64 difference is small, but UUID still regresses. Matched flat/trial
ABBA CPU and allocation profiles cover UUID hot and stride. Focused reports
retain `searchBatch` stacks. They show context acquisition/reset/recycling as
well as lookup and paged access. Samples attributed to Pool.Put versus caller
frames must not be interpreted as a proven hardware mechanism.

## Avoiding an unused request context

One unobserved equality query with no wildcard/exclusions can append a singleton
or small posting without a request cache. Resolve its posting once; a bitmap
posting still borrows the reusable context iterator. Inspector sampling and
instrumented strategy controls retain the context path. Tests check existing
destination contents, missing/single/small/bitmap results, one getter invocation,
and a getter-triggered Upsert that must preserve the already selected version.

A second balanced public series compares flat, eight-slot and direct-query
trials with the same 1M settings. Its matched baseline is reported separately;
do not mix medians from different series.

| Public Search, ns | Flat | Eight-slot | Direct-query trial |
| --- | ---: | ---: | ---: |
| uint64 hot | 60.30 | 61.01 | 29.58 |
| uint64 stride | 331.1 | 336.2 | 253.9 |
| UUID hot | 73.29 | 75.98 | 38.89 |
| UUID stride | 334.8 | 397.7 | 359.2 |

Hot query cost roughly halves, but UUID stride is still slower than its matched
baseline. Matched ABBA CPU/allocation profiles cover the direct-query UUID paths.
This is not acceptance of the remaining regression.

The next working mitigation selects the direct capability while capturing the
read view, avoiding per-query eligibility checks and unsupported-root argument
copies. Large equality record vectors also receive a read-only page directory
through a local frozen adapter; native record access keeps its existing editor
path. Full pages share storage, and a short final metadata page may have a
bounded copy. The threshold is 4096 records. These records contain internal
posting/slot metadata, not a second user-key dictionary. Results follow below.

Public 5M unique-key controls, all public modes, detailed retained/peak memory,
long-history reclamation and the broader production update matrix remain
required before completing the immutable publication trial.

## Record-directory and capability results at 1M

Three balanced flat/direct-query/record-query orders, the same four public leaves,
1s per leaf, GOMAXPROCS=1. The record-query trial is frozen by
`recordunique-sources.json`; the direct-query control retains per-query eligibility
checks and the ordinary radix record access.

| Public Search, ns | Flat | Direct-query control | Record-query trial |
| --- | ---: | ---: | ---: |
| uint64 hot | 60.65 | 29.59 | 21.43 |
| uint64 stride | 335.5 | 247.3 | 155.1 |
| UUID hot | 72.27 | 38.69 | 29.95 |
| UUID stride | 364.0 | 355.4 | 332.1 |

All four paths are faster than their matched flat baseline and allocate zero
bytes. Matched flat/trial ABBA CPU/allocation profiles for UUID hot and stride
are archived. This corrects the observed 1M public regression, but does not
establish the 5M result or other public modes. Those controls remain required.

## Public unique-key controls at 5M

Repeat the same four public leaves with 5M keys and identical binaries, timing,
GC settings and balanced orders. Each query validates its one expected ID.

| Public Search, ns | Flat | Direct-query control | Record-query trial |
| --- | ---: | ---: | ---: |
| uint64 hot | 60.94 | 30.82 | 21.17 |
| uint64 stride | 395.6 | 344.6 | 197.3 |
| UUID hot | 72.89 | 40.04 | 29.97 |
| UUID stride | 420.1 | 484.7 | 397.6 |

All four paths are faster than the matched flat baseline, with zero allocations.
The UUID stride gain is about 5.4%; it is smaller than the hot-query gains and
must not be described as a twofold improvement. Other public modes and memory
and update controls remain separate acceptance work.

## Other public paths

The same frozen recordunique binary is compared with flat0997375 and
checkpoint88990cd in three balanced 500ms rounds, GOMAXPROCS=1, GOGC=100,
default GOMEMLIMIT. All 18 public mode/batch-size leaves are measured.
Relative to flat, equality/1 improves 35.38%, ordered/1 87.29%, between/1
32.31%, exclusion/1 4.44%. The remaining 16/100 leaves also improve for
those four families. Composite and Lossy have small adverse signals.
Raw results: [public-modes-record](experiments/atomic-publication/public-modes-record/).

Five balanced 1s process pairs reproduce selected small differences:

| Public leaf, ns | Flat median | Trial median | Difference |
| --- | ---: | ---: | ---: |
| composite/100 | 4,078,964 | 4,109,219 | +0.74% |
| composite/16 | 1,498,844 | 1,510,541 | +0.78% |
| lossy/100 | 3,714,394 | 3,732,986 | +0.50% |
| lossy/16 | 1,479,444 | 1,487,768 | +0.56% |

Raw paired ratios give positive 95% t intervals for composite/100 and both
Lossy leaves; composite/16 crosses zero. These observations must not all be
dismissed as noise. They remain open pending matched CPU/allocation profiles
and reasonable correction. [Long controls](experiments/atomic-publication/public-modes-record-long/).
Production released-input latency is a separate open gate described in
[released-input controls](atomic-released-input-controls.md).

Matched ABBA 5s CPU/allocation profiles for composite/100 and lossy/16 are in
[record-mode-profiles](experiments/atomic-publication/record-mode-profiles/).
Roaring union2by2 dominates both revisions. Allocation counts remain identical:
1,491/composite100 and 133/lossy16. These samples do not conclusively localize
the small timing difference. A bounded correction trial lowers the read-only
equality record-directory threshold from 4096 to 32 entries: small keyed tables
then avoid radix traversal on candidate validation. Only a short internal
metadata page may copy; native writer storage remains unchanged. This is a
mitigation hypothesis pending comparison, not acceptance or rejection of the
current difference. Boundary tests cover 31/32/64/255/256/257 entries and old-view
preservation after edits.

Three grouped 500ms component repetitions isolate result materialization over
identical immutable UUID pages and array containers. Pooled/Iterate medians are
28.75/21.39ns at four IDs, 44.04/61.07ns at 16, 105.4/223.7ns at 64,
359.1/854.1ns at 256. Both allocate zero below4096. Pooled4096 allocates zero;
the other path uses two allocations. The small-result difference cannot explain
the entire Composite/Lossy signal from these numbers. No materialization-path
change is made on the strength of this grouped diagnostic.
[Source identity and raw component results](experiments/atomic-publication/materialization-components/).

The 32-record trial does not conclusively correct the small public differences:
three balanced 500ms rounds give composite/100 flat4.096ms, record4.101ms,
small-record4.110ms; lossy/16 flat1.482ms, record1.487ms, small-record1.490ms.
No rejection or causal assertion follows; the bounded correction remains under
comparison with the subsequent inline-header representation.
[All 18 leaves](experiments/atomic-publication/public-modes-smallrecord/).

Archived objdump transcripts normalize trailing whitespace only; instruction
addresses, opcodes and operands remain unchanged.
