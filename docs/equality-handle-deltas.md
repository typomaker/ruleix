# Equality handle publication deltas

Exact prepared Upsert now reuses the native equality mutation journal and its
packing relocation plan to prepare numeric handle edits before publication.
It checks the owner precision/live count, every touched old handle/offset, every
moved survivor and available handle capacity. A valid inverse cache is required.
Later cache invalidation discards every prepared directory edit, just as it
invalidates layout-preserving certificates.

Publication releases handles for deleted keys, moves only survivors displaced
by native packing, and reserves handles for newly appended keys in journal order.
Retired handles can be reused after the batch fence; the same writer owns inverse
projection repair before another writer starts. Native Search readers never read
these directories. Empty directory pages are released eagerly. Free-range and
page-map compaction runs after Search unlocks under writer serialization.
No duplicate key dictionary, raw constraint copy or complete handle snapshot is
retained. Relocations are temporary numeric pairs; native erasure already needed
the moved keys and resolves them during read-only preparation.

No keys are looked up again during handle publication. Inline dictionaries
record their at-most-three stable-compaction moves; map-backed dictionaries use
the same tail-to-hole moves as the prepared native eraser. Fitting, invalid caches
and slot compaction retain coarse rebinding. Sync remains an explicit coarse
maintenance operation. All error paths retain the previous native rollback.

This extends the earlier stable-layout optimization to insertion, deletion and
packing. It does not complete dirty class/alias/execution/exclusion/Inspector
compilation, remove all global preparation or prove Search latency gates.
Complete functional tests pass (18.076s, root statement coverage 94.2%),
lint reports zero issues, and changed executable-line coverage is 99/100 (99%).
Full race passes (174.635s). Paired focused measurements are complete; the completed
layout-certificate benchmark uses earlier frozen binaries and excludes deltas.

## Focused structural replacement measurements

Parent 1b836f320bf038c5f7648d202b6c5a7dd079eca8 versus that parent plus
[the frozen source patch](experiments/resource-updates/equality-handle-deltas/metadata.json).
Apple M1 Max/64GB, macOS arm64, Go 1.27.3, GOMAXPROCS=4; three interleaved
process pairs, 20 writes per size. The same benchmark runs at both revisions.
Initial fill, input construction, GC and final Search assertions are untimed.
Each write retires ID 0's current unique key and appends its replacement; only
the first write packs another survivor. No concurrent readers run in this test.

| Unique inline keys | Total Upsert before/after | Mean hold before/after | B/op before/after | Allocs before/after |
| --- | ---: | ---: | ---: | ---: |
| 100,000 | 4.681/1.800ms | 2,893.217/11.015us | 102,062/35,927 | 136/100 |
| 1,000,000 | 63.765/21.120ms | 42,375.790/27.934us | 569,135/37,239 | 450/156 |
| 5,000,000 | 345.528/100.261ms | 245,080.337/39.585us | 2,606,775/43,087 | 1,801/400 |

Cells are medians across the three process samples; hold is each process's
cumulative publication time divided by 20, not p99 or Search latency. The
remaining total time includes read-only key resolution and prepared erasure
map traversal outside the Search lock. Moving this work is intentional: Search
pause duration takes priority over total Upsert. These data do not establish
concurrent Search tails, peak/retained memory budget or complete dirty metadata
compilation. Those full-goal gates remain open. No full-index snapshot or second
user-key dictionary is retained by this change.
