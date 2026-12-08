# Ten-million-constraint index memory

Measured on 2026-12-08: at the production dump's proportions, a streamed
10,000,000-row index retains **275.00 MB after cold Build** and **277.77 MB
after clean rebuild**. The highest sampled whole-process RSS is **626.49 MB**.
The owner's budget is **2 GB for the index**, excluding the application input.
These measurements do not establish a memory need for partitions in this
scenario. Partitioning to reduce update work remains a separate question.

All MB below mean 1,000,000 bytes. These are actual builds, not a linear
extrapolation of the original index. No production code was changed.

## Source and generated data

Frozen source: `1bf0f5416464ff6cd0d3ca072953d18d81ac3fd7`, production-identical
to v0.10.14 (`e0b52de7`) and accepted optimization checkpoint `9293b67b`.
Subsequent governance-only commit `3d89c4c9` does not change the measured code.
The original private dump has 96,630 rows and 1,447 external IDs; SHA256:
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.

The stream emits 103 full copies and the first 47,110 rows of a final copy.
Modifier, customer and store UUIDs are bijectively renamed in each copy,
preserving relationships and repeated external IDs within that copy. UUID
order is scrambled to avoid accidentally making UUID order equal insertion
order. Slot/day categories and original time intervals remain unchanged.
No additional fields or synthetic interval values are introduced.

| Generated property | Exact count |
| --- | ---: |
| Constraint rows | 10,000,000 |
| Unique external IDs | 150,006 |
| Unique customers | 2,691,203 |
| Unique stores | 3,016 |
| Slot-day categories / slot-type categories | 3 / 1 |
| Activity interval pairs / slot-time interval pairs | 74 / 37 |

This is **not 10 million distinct external IDs**. Each complete copy retains
the dump's ID frequencies and joint relationships; the partial final copy
introduces a small prefix bias. Global customer/store sharing across copies
is intentionally absent. Finite categories and interval dictionaries do not
grow. Results do not predict a dataset with different cardinalities, more
distinct intervals, populated currently absent fields, or other schemas.

## Observed results

Three fresh processes per scenario, interleaved cold/rebuild. Values are
medians with the minimum–maximum in parentheses. Fixture baseline heap is
about 21.34 MB and includes the original input, rank maps, schema, empty
builder and observer. It is subtracted only in rows explicitly marked
"above fixture". The old index remains alive throughout the measured rebuild;
its memory is included in the rebuild peak, not subtracted as baseline.

| Metric, MB | Cold Build | Clean rebuild |
| --- | ---: | ---: |
| Retained index above fixture, after two GCs | 275.00 (275.00–275.00) | 277.77 (277.77–277.77) |
| Retained index + builder above fixture | 275.00 (275.00–275.00) | 277.77 (277.77–277.77) |
| Observed peak heap above fixture | 582.47 (582.38–582.55) | 564.70 (562.00–565.38) |
| Observed absolute peak HeapAlloc | 603.80 (603.72–603.88) | 586.04 (583.34–586.72) |
| Observed peak HeapInuse | 605.68 (605.58–605.72) | 589.01 (586.34–589.70) |
| Observed peak Go managed memory, Sys − HeapReleased | 613.79 (613.76–614.13) | 599.64 (596.23–600.69) |
| Observed peak Go Sys | 619.88 (615.95–619.95) | 621.77 (600.86–622.13) |
| Observed active whole-process peak RSS | 623.80 (623.67–623.87) | 625.92 (605.96–625.97) |
| Whole-process RSS after final GC, last positive sample | 624.02 (623.89–624.05) | 626.48 (606.86–626.49) |
| Cumulative bytes allocated during target Build | 923.43 (923.43–923.43) | 291.66 (291.66–291.66) |

The builder adds only 3,424 retained bytes in this fixture. Before the target
rebuild, absolute heap is about 296.34 MB including the old index and fixture.
After rebuilding and releasing the old index, absolute index-only heap is
296.34 MB cold / 299.11 MB rebuilt. Post-GC HeapInuse is 303.10 / 316.31 MB;
Go managed memory is 522.25 / 358.50 MB and Go Sys is 619.94 / 622.49 MB
(medians). These runtime/process values include fixture and runtime overhead.

Allocation traffic is not simultaneous live memory. Rebuild uses builder
hints and surviving buffers, so its allocation traffic and peak can be lower
than a cold Build even with the old index held alive. Collected heap need not
immediately lower RSS: these runs do not force OS scavenging. RSS therefore
must not be labeled retained index size.

## Budget assessment

The maximum retained index increment is 277,771,120 bytes: **13.9% of decimal
2 GB**, or **12.9% of 2 GiB**. The maximum observed heap increment, including
construction and old/new coexistence where applicable, is 582,547,000 bytes:
29.1% / 27.1% of those budgets. Even the maximum observed whole-process RSS,
626,491,392 bytes, is only 31.3% / 29.2%, leaving about 1.37 GB / 1.52 GB.

Thus this measured production-proportion scenario fits comfortably without
partitions on memory grounds. These sampled peaks are not a hard upper bound
or a memory-limit enforcement test. This is macOS/ARM64 with default GC
pacing, not a Linux production-container measurement or a concurrent traffic
test. Query-dependent warmed caches, application state, overlapping additional
builds, and changed cardinalities are outside this result.

The generated input is streamed. An array holding all generated constraint
structs and UUIDs would require **at least 1.76 GB of payload alone** here
(160 + 16 bytes per row), before any backing allocations. That number is an
estimate, was not allocated, and is separate from index memory. Streaming
keeps this avoidable input allocation out of the measured Build peak.

## Method and verification

Apple M1 Max; macOS 26.6.2 ARM64; Go 1.27.3 darwin/arm64;
`GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=off`. The shared benchmark lock serialized
the complete series. A foreign Docker build caused an initial pre-measurement
guard abort; all six accepted samples were collected after it ended. No
foreign process was terminated. Initial interruption evidence is retained.

Each target Build consumes exactly one iterator traversal and 10,000,000
emitted rows. The resulting index's ID count is checked against the exact
expanded count. Small-model checks cover 0, 1, 26, 27 and 59 rows and iterator
early termination. All passed. After the memory snapshots, each large build
passes 13 public Search query checks against independent scalar per-ID leaf
unions, including hits, an unseen-customer miss, output insertion order,
preexisting output prefixes and the boolean return. Queries cover the first,
middle and partial-last copies. There are 78 such sample checks across six
runs; this is correctness sampling, not an exhaustive Search latency suite.

Heap is sampled with ReadMemStats on a nominal 5 ms ticker; actual maximum
gaps are 60–79 ms. RSS uses live positive non-zombie `ps` observations on a
nominal 20 ms loop. ReadMemStats, scheduling and `ps` add observer work.
Forced two-GC snapshots separate index-plus-builder from index-only retention.
Build duration is diagnostic only: medians 13.75 s cold / 13.02 s rebuilt,
including streaming and in-process memory observation. This is not a new
uninstrumented Build-speed claim. Cold target Build triggers 8–9 GCs; clean
rebuild triggers one. No production code changed, so no search-regression or
changed-code-coverage claim is inferred from this memory-only experiment.

See the [reproduction and fixture notes](experiments/ten-million-memory/README.md),
[exact environment/source/fixture/binary identities](experiments/ten-million-memory/evidence/prepared.json),
[all raw runs and RSS observations](experiments/ten-million-memory/evidence/results.json)
and [numeric summary](experiments/ten-million-memory/evidence/summary.json).
