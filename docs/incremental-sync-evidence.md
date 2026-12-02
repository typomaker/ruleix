# Mutable lifecycle validation and evidence

## Revisions and environment

Measured on 2026-12-03, Apple M1 Max, Darwin 25.6.0 arm64, Go 1.27.3,
GOMAXPROCS=1. Baseline `2a9339958dbe119c5aebc2f9c53b9dc89009eaa8`
uses iterator Build. Final candidate source
`f8213f710a2738e1decc20ed8f86194bd720fff4` uses empty Build, Upsert,
and Sync. Later edits update evidence and benchmark comments only. Both binaries
include the same common probes; the [reproduction harness](experiments/incremental-sync/README.md)
supplies the baseline adapter and commands. Final local logs/profiles are in
`/tmp/ruleix-sync-accepted-evidence`; these tables are the maintained record.

## Public Search

4096 IDs, six schema families, batches of 1/16/100. Compact cases use 32,768
unique intervals and equality candidate sets of 1/8/8192, including shuffled
bounds. Medians of three runs per revision at 200ms per ordinary case and
300ms per compact case, interleaved B/C/C/B/B/C. No project compiler or race
suite ran concurrently with this final series. Operating-system drift and
random dictionary layouts remain sources of timing spread.

The common ordered-result SHA-256 digests match for all six families, including
row lengths and every ID. The common Lossy workload selects exact precision;
actual approximation is checked by differential tests and the production control.

| Schema / batch | Baseline ns/op | Candidate ns/op | Change | Allocations B / C |
| --- | ---: | ---: | ---: | ---: |
| equality/1 | 476.6 | 234.8 | -50.73% | 2 / 0 |
| equality/16 | 6616.0 | 6539.0 | -1.16% | 26 / 26 |
| equality/100 | 36444.0 | 35556.0 | -2.44% | 80 / 80 |
| ordered/1 | 11212.0 | 4841.0 | -56.82% | 2 / 2 |
| ordered/16 | 182757.0 | 78345.0 | -57.13% | 51 / 51 |
| ordered/100 | 1119637.0 | 472258.0 | -57.82% | 236 / 236 |
| between/1 | 18752.0 | 12069.0 | -35.64% | 4 / 4 |
| between/16 | 1710700.0 | 1630682.0 | -4.68% | 111 / 111 |
| between/100 | 4646056.0 | 4401490.0 | -5.26% | 277 / 277 |
| composite/1 | 12441.0 | 13081.0 | +5.14% | 8 / 8 |
| composite/16 | 1608144.0 | 1585517.0 | -1.41% | 152 / 152 |
| composite/100 | 4277815.0 | 4238462.0 | -0.92% | 1491 / 1491 |
| exclusion/1 | 1227.0 | 1198.0 | -2.36% | 11 / 11 |
| exclusion/16 | 17391.0 | 17245.0 | -0.84% | 99 / 99 |
| exclusion/100 | 77716.0 | 76934.0 | -1.01% | 312 / 312 |
| lossy/1 | 10231.0 | 10285.0 | +0.53% | 8 / 8 |
| lossy/16 | 1565578.0 | 1542827.0 | -1.45% | 133 / 133 |
| lossy/100 | 3899782.0 | 3890336.0 | -0.24% | 751 / 751 |
| compact/one | 887.0 | 867.6 | -2.19% | 8 / 8 |
| compact/eight | 1356.0 | 1352.0 | -0.29% | 9 / 9 |
| compact/broad | 266019.0 | 260530.0 | -2.06% | 26 / 26 |
| compact/shuffled | 246641.0 | 240165.0 | -2.63% | 25 / 25 |

Single-query equality drops two scratch/cache allocations. Other allocation
counts are unchanged; small amortized B/op differences vary across repeats.
Wide materialization checks destination capacity once per decoded chunk.
One cold equality query with no wildcard reads its complete posting directly;
observed requests and wildcard cases retain the ordinary execution path.
Single-query All dispatch avoids extra fallback layers. These changes compensate
for synchronization overhead while preserving result and inspector semantics.

Longer equality controls use three runs per revision at 1s with default GC and
500ms with automatic GC off, interleaved with the preceding candidate too.
Single composite/exclusion/Lossy controls use six 1s runs per revision in
B/C/C/B order repeated three times. The short composite/1 positive median does
not reproduce in that longer control. Parentheses show the observed range;
small differences within repeat spread are not presented as established gains
or losses. The broad performance improvements and allocation changes reproduce.

| Case | Baseline median ns/op (range) | Candidate median ns/op (range) |
| --- | ---: | ---: |
| equality/16 | 6774.0 (6752.0–7742.0) | 6645.0 (6619.0–6719.0) |
| equality/100 | 35998.0 (35263.0–36663.0) | 35942.0 (35316.0–36563.0) |
| equality/16 (automatic GC off) | 5793.0 (5787.0–5913.0) | 5765.0 (5691.0–5808.0) |
| equality/100 (automatic GC off) | 31310.0 (30940.0–31380.0) | 31166.0 (31083.0–31269.0) |
| composite/1 | 12944.5 (12829.0–13082.0) | 12643.0 (12505.0–12848.0) |
| exclusion/1 | 1239.5 (1229.0–1252.0) | 1226.5 (1224.0–1255.0) |
| lossy/1 | 10532.5 (10430.0–13632.0) | 10464.0 (10283.0–10531.0) |

## Retained and refresh memory

| Probe | Baseline bytes | Candidate bytes |
| --- | ---: | ---: |
| Retained composite | 116432 | 107336 |
| Ordinary refresh | 4438352 | 167264 |
| Unique compact bounds refresh | 54008648 | 2686864 |
| RefreshPeak (automatic GC off) | 4438576 | 167264 |
| CompactRefreshPeak (automatic GC off) | 56564400 | 2686256 |

Retained composite heap is measured over five live indexes after two GCs.
Refresh probes replace sixteen IDs in a 65,536-ID index. The ordinary probe
changes equality keys; the compact probe changes equality and both bounds.
The baseline keeps its previous index alive during full replacement. Candidate
updates that same index under its writer lock, without an old reader snapshot.

The sampler reads HeapAlloc every 250us and on return. It can miss brief peaks
and does not measure RSS. The automatic-GC-off control still explicitly collects
before the update, then measures every allocated update byte without collection;
its on-return reading bounds peaks missed by sampling. These workloads are
representative measurements, not universal memory bounds.

Complete initial population costs 1.350 / 3.493ms,
605928 / 1850292 allocated bytes and 8628 / 27938 allocations,
baseline / candidate. The new population includes empty Build, batch planning,
Upsert preparation, and Sync. Empty Build itself contains no population work.
Peak-probe ns/op and B/op also include setup and sampling and are not patch
latencies. A separate 4096-ID, sixteen-ID replacement probe measured roughly
79us equality, 322us composite, and 236us Lossy (1s; no Sync in the timed loop).
Those costs include current global metadata scans; updates do not yet promise
runtime proportional only to batch size.

## Investigations and corrections

The first checkpoint `58f6db62e21f995e8f7c3e065f90f4a2e519d2fc` retained
149553.5 bytes versus 116432 in the composite control (+28.4%). Paired allocation
profiles localized 32768 bytes to the persistent ID lookup arrays. Resolution
now uses a temporary batch map and live-slot scan; generation marks use bitmaps,
and per-ID counts exist only for Inspect. The final control repeats that workload.

At `d9748f77d123776fe246595f23934e3198fb9a38`, a small patch restored all
compact singleton postings. Paired profiles localized 36864.3KiB of cumulative
allocations to restoreMutableBounds. Native mutation now filters packed removals,
hydrates insertion blocks only, coalesces small blocks, and rebuilds tight arenas.
A shared-singleton fallback avoids arenas when one ID owns many repeated bounds.
The same final bound-changing probe was rerun on d9748f7 and the native candidate,
interleaved B/C/C/B/B/C: extra peak fell from 41181040 to 2686864 bytes.
Paired CPU and allocation profiles were repeated; total profiled allocation,
including original population, fell from about 164.6MiB to 74.4MiB. Those profiles
are in `/tmp/ruleix-sync-final-evidence`; rate-1 heap profiling dominates their
CPU time, so unprofiled measurements establish the memory result.

A large apparent intermediate Lossy Search speedup came from lost MemoryLimit
optimization eligibility. That gate was restored; those speedup numbers are
excluded. Unchanged lossy ordered replacements now preserve their boundary grid,
and empty concrete domains restart exact precision. Regression tests cover
policy eligibility, last-exclusion removal, native packed fitting/rollback,
local hydration, precision restart, and sharing after compaction.

Long ordered controls initially exposed a small positive latency delta. Paired
CPU profiles localized most runtime to appendBitmapValues and ID decoding;
allocation profiles showed the same request allocation counts. Chunk writes
replace per-ID append checks, and repeated controls reduce ordered Search from
about 11.2 to 4.8us for one query and 1.13 to 0.48ms for 100. Single-query equality
controls exposed avoidable cold scratch/cache copying, now removed. Paired final
CPU/allocation profiles for equality use 3s per revision and confirm the zero
allocation path. Intermediate runs overlapped by compilation are superseded by
the final isolated series and are not used for conclusions.

The actual-approximation production control retains the same 320895-byte budget,
1122 Index candidates and 358 Local candidates, with 24 and zero allocations.
Interleaved 300ms controls showed timing ranges 34.9–36.2 / 35.7–36.0us for Index
and 466–512 / 461–465ns for Local, baseline / candidate. These are kernel controls;
public Search locking and compact layouts are measured above.

A separate small-result pre-extension experiment at f9b48c0 regressed long
controls without reducing allocations. Assembly shows a captured offset reloaded
after each output store. Its removal at f8213f7 restores the original small
Iterate/append path. With identical workloads, previous/fixed medians were
6855/6645ns for sixteen queries and 36508/35942ns for 100. GC-disabled repeats
were 5933/5765ns and 31744/31166ns. Baseline/fixed medians were 6774/6645ns and
35998/35942ns with normal GC, and 5793/5765ns and 31310/31166ns without GC.
Paired CPU/allocation profiles were repeated for f9b48c0 and f8213f7; callback
assembly and earlier profiles remain in `/tmp/ruleix-sync-ready-evidence`.
The counter optimization is removed; the wide chunk writer remains.

## Verification

- `go test ./... -coverprofile=/tmp/ruleix-sync.cover`: passes; package coverage 93.5%.
- `go test -race ./...`: passes, including all examples; root package 157.536s.
- Focused race checks cover single equality posting forms, public concurrent
  Search/Upsert/Sync, wide destinations, and ordered-result digests.
- `GOTOOLCHAIN=go1.26.0 go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run`: zero issues.
- Changed executable-line coverage: 1164 / 1214, 95.88%, against the original
  HEAD with the harness `diff-coverage.py` and the coverprofile above.
- `git diff --check` passes; changed text files remain within 500 lines.

Exact model tests cover every operator, randomized replacement/deletion cycles,
multiple constraints, order, duplicate IDs, wildcards, aliases, and compaction.
An independent immutable uncompressed oracle checks packed mutations. Lossy
checks include exact-match inclusion and absence of deleted IDs. Hard-limit
rollback preserves Search, Inspect and generations. Complete-source rollback
and lock-free readers are outside the approved contract.
