# Build heap and buffer reuse audit

## Scope and method

The owner requested an audit of Build heap and reusable buffers. This is a
read-only ownership/profile investigation, not an accepted implementation
change or a resumption of the paused search optimization campaign. Production
source is frozen at aa5a8a65 (identical production files to 5dd2ad0b). Unrelated
staged user work is excluded.

1. Attribute cold and reused-builder allocations on the original production dump.
2. Separate temporary construction work from buffers owned by the published Index.
3. Rank reuse candidates by measured bytes and retained-memory implications.
4. Define experiments and correctness/performance gates before adopting changes.

The input is the same 96,630-row / 1,447-ID private dump used in the
[release comparison](release-fixed-20261208-comparison.md). Apple M1 Max,
Go 1.27.3 darwin/arm64, P1/GOGC100. Diagnostic profiles use MemProfileRate=1,
before/after heap profiles, two GCs before snapshots and Build-stack filtering.
Input/schema loading and profile encoding are excluded from attributed Build
bytes. Cold and clean-rebuild run in separate processes; the old index stays
alive through the rebuild's post-GC profile. Profiling changes runtime overhead:
normal-rate peak measurements remain the reference, not the profiled heap peak.

A separate test-only census reads the built tree without changing production
structs or methods. Exact sources, commands, profiles and the census are archived.

## Measurements

All MB below are decimal (1,000,000 bytes). Build-filtered profile totals match
the target-call MemStats allocation counters to within 64 bytes. Unfiltered
profile differences include profile-encoding allocations and must not be used
as Build totals. The normal-rate lifecycle reference is unchanged:

| Mode | New allocations MB | Additional observed peak heap MB | Additional retained heap MB |
| --- | ---: | ---: | ---: |
| cold | 10.2881 | 10.2886 | 2.7373 |
| warm-rebuild | 4.1713 | 14.4598 | 2.5690 |
| clean-rebuild | 4.1717 | 6.9089 | 2.5691 |

Peak/retained increments are above the loaded input/schema baseline and include
the reusable builder. Warm without GC retains dead first-build allocations;
clean rebuild collects those first but still keeps the old index alive during
construction. A pool can lower new allocations while keeping the same bytes
live in a workspace; measure absolute peaks and post-GC retention as well.

The library already reserves using the last successful Build's node statistics,
with five percent headroom. It remembers sizes, not reusable output buffers.
That accounts for much of the 10.29 -> 4.17 MB allocation reduction on rebuild.

| Allocation origin | Cold allocated MB | Rebuild allocated MB | Fate / ownership |
| --- | ---: | ---: | --- |
| Equality offsets and set-array construction | 8.0281 | 2.0114 | Cold site retains 2.1755 MB. Rebuild's preallocated arrays (1.3123 MB) and maps (0.6991 MB) belong to the returned index. |
| All equality-class compilation | 0.8742 | 0.8742 | Entire allocation is build-local. Main map reserve alone is about 0.8738 MB. |
| Small equality ID slices | 0.7782 | 0.7782 | 0.4823 MB remains live; up to 0.2959 MB is replaced/temporary allocation, not all necessarily reusable at the right time. |
| Roaring array-container growth | 0.3021 | 0.3021 | Mixture of final and replaced containers; ownership must be proven before reuse. |
| External-ID lookup scratch map | 0.0872 | 0.0436 | Not stored in Index; final external-ID values slice is separate and must remain owned by Index. |
| Interner map insertion | 0.0093 | 0.0093 | Map is build-local; its canonical bitmap values are published through Index and cannot be recycled. |
| Small-Between endpoint positions | 0.0061 | 0.0061 | Temporary from/until arrays; published bound keys/values are separate. |

The cold equality construction site's allocated-minus-retained difference is
5.8526 MB. On rebuild its allocation is almost entirely retained output, because
capacity hints already avoid repeated set-array/map growth. These are allocation
sites, not additive inclusive call-stack totals. The table avoids double-counting
child allocation sites. Profiled retained rebuild totals are net additions with
the old index alive, including replacement of the prior builder hint slice;
they are not a second measurement of one isolated index's size.

## Ranked opportunities

### 1. Correct equality-class reservation before adding a pool

`bitmap_intern.go` reserves `occurrences` using the sum of
`equalitySourceCount()`. In `eq.go` that is one plus every equality value.
`visitEqualitySources()` instead skips inline sources with source==0. The
read-only census finds:

| Reserved source count | Visited sources | Distinct pairs | Shared pairs / published classes |
| ---: | ---: | ---: | ---: |
| 25,948 | 21 | 18 | 1 / 1 |

Both cold and rebuild have the same counts. There are 25,911 Customer equality
keys, but most are inline postings, so the upper bound is a poor allocation
hint. The profile attributes roughly 874 KB to this compilation pass and zero
retained bytes afterward. Its pairs slice is only 144 bytes; pooling that slice
is not the useful target.

First compare an exact count of actually visited/nonzero sources against the
existing implementation. Counting can scan the immutable sets or be integrated
into existing build traversal without adding retained Index state. Avoid merely
capping the reserve: dense bitmap schemas could then incur repeated map growth.
No class or Search algorithm needs to change; preserve the sorted class assignment.

The allocation reduction ceiling is approximately 0.87 MB per Build: about 8.5%
of cold allocations and 21% of rebuild allocations. These are profile-derived
opportunities, not measured results of an implemented correction. Peak reduction
must be measured; warm-no-GC can benefit from avoiding the first Build's dead
map as well as the second's. Pooling the current oversized map would retain
hundreds of KB for 18 pairs and is a poor first choice.

### 2. Explore bounded reuse of replaced small posting buffers

The small-ID site allocates 778,176 bytes and retains 482,320 bytes in both
modes. Replaced arrays and arrays discarded on conversion to Roaring give an
upper bound of 295,856 bytes per Build, approximately 7.1% of rebuild allocation
traffic. Actual reuse depends on the sequence of growth/free events.

A candidate can reuse capacity-2/4/8/16/32 uint32 arrays only after copying to a
replacement or completing bitmap conversion. Never return the final `small`
slice while a published index can read it. Current cloning paths copy small
arrays; streaming, physical aliases and every mutation path still need an
explicit ownership audit before returning old buffers.

Keep freelists bounded. Pool bookkeeping can exceed the tiny payload savings;
putting []uint32 into an interface may also allocate a slice header. Prototype
fixed-array pointer buckets or build-local scratch without enlarging published
Index state. Compare actual allocation/peak/retention, not only pool hit counts.
Test duplicate and out-of-order IDs, growth at every boundary, 32->33 conversion,
old-index concurrent readers, streaming/lossy transitions and repeated builds.

### 3. Treat cold equality-array growth as a separate construction experiment

This is the largest cold-only waste (5.85 MB at the equality construction site),
but the final arrays and key maps are the index itself. Clearing/reusing them
for the next Build would corrupt the previous index. Rebuild already avoids
most growth through existing hints.

The Customer set vector has 25,911 entries of 48 bytes each. Cold capacity is
30,720 (230,832 bytes of raw spare slots); rebuild capacity is 27,206 (62,160
spare bytes). A different growth schedule, chunked construction followed by
ownership transfer, or conditional final compaction can be investigated. Each
has copy/slack costs and must preserve the one-pass iterator contract. Final
compaction alone adds another allocation during Build; slices.Clip only changes
a slice header and does not free the backing storage.

The published small-ID vectors contain 89,765 IDs with total capacity 115,452:
102,748 raw capacity bytes are unused. A compact index-owned arena could reduce
retained overhead, but copying into that arena after construction adds transient
heap first. It is not a buffer that can be returned to the next builder while
older indexes remain live. Do not mix this retained-layout experiment into the
small-buffer reuse trial.

### 4. Smaller build-only workspaces

- External-ID lookup map: about 43.6 KB per rebuild. Clear all keys on success,
  error and iterator panic; keep first-insertion ID order and detach output
  values. A retained builder map can simply move bytes from temporary to retained
  heap. Measure cold/warm/clean absolute peaks and bound retained capacity for
  grow-then-shrink workloads and pointer-bearing comparable ID types.
- Interner tables: about 9.3 KB of direct map allocation on this dump. Clear all
  canonical/collision references and reset source numbering before reuse. Reuse
  the table, not the referenced immutable bitmaps. Cloned bitmap storage is a
  separate ownership category and is not included in that 9.3 KB opportunity.
- Small-Between temporary position arrays: about 6.1 KB across the two ranges.
  A shared pair of temporary buffers can save about 3 KB here; keep final keys/
  values independent and clear scratch on every fallback, including too many
  distinct bound pairs. This is lower priority on the current dump.
- `between_compact.go` already shares one uint32 work buffer across compactors
  within a Build. The large-block compactor work path does not allocate on this
  dump, so it is not an explanation for the observed production peak.

## Proposed experiment order and admission checks

Start with reservation correctness, then the bounded small-posting buffer trial;
keep them separate. Consider the larger cold construction change only after
those results. Smaller maps/position buffers need evidence that saved allocation
is worth retained scratch and added branches.

For each candidate, freeze a baseline and private candidate with common public
fixtures. Repeat cold/warm/clean Build timing and memory at normal sampling,
including absolute heap/RSS, cumulative allocations, old-index overlap and
post-GC index-plus-builder retention. Capture matched allocation/live profiles.
Use six interleaved samples under the shared exclusive benchmark lock.

Verify the original production scalar/digest oracle and all 106 public Search
controls (matched requests, early misses, late empty intersections, widths
1/5/15/16/32/64/100), with independent repeats for apparent regressions. Build-only
changes can still affect compiled code placement; prior miss regressions make
this gate necessary. Include dense bitmap source counts, forced fingerprint
collisions, nested All, observed modes, failed builds preserving hints, one-pass
iterators, dataset growth/shrink and concurrent readers of the old index.

An accepted source change needs tests/vet/lint/race, at least 90% changed-line
coverage, measured memory benefit, and no reproduced Search regression. No
implementation or candidate performance claim is accepted by this audit.

## Evidence

[Profile/census sources, raw data and reproduction](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/build-heap-buffer-audit-20261208/README.md).

Execution and admission results are maintained in [Build heap experiments](build-heap-experiments.md).
