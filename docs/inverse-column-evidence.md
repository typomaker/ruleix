# Attached inverse column evidence

Before: be8ddaf4235b157a6e62ef91763fdb51f655eb8e. After:
0842cdcd49597d51245337ab78135edc1ae8d06c. This checkpoint attaches the
numeric columns and selects old Include/Exclude postings through handles.
Ordered mutation still uses native selection, and global Search compilation
remains coarse. The full redesign is active, with no final acceptance claim.

M1 Max, 64 GiB, darwin/arm64, Go1.27.3, GOMAXPROCS=4. Each exact leaf runs
in a separate process, three interleaved pairs in before/after/after/before/
before/after order. Timing runs exclude concurrent compilers, tests, profiles
and other timed jobs. Statistics are medians of process metrics, not pooled
percentiles. Histogram percentiles round upward by at most 3.125%.

## Whole Index memory

The fixture contains 5M constraints, 1,489 logical postings and 40,152,508
concrete memberships. Both revisions have identical posting and membership
counts. Candidate census independently matches attached-column multiplicity
against native postings. Memory is the complete Index heap delta after two
GCs before and after construction, with input alive throughout. These numbers
supersede standalone codec estimates as the actual integrated footprint.

| Layout | Before Index B | After Index B | Added B | Initial fill before/after, s |
| --- | ---: | ---: | ---: | ---: |
| Regular | 304,504,944 | 307,040,944 | 2,536,000 | 8.542 / 10.184 |
| Paired shuffle | 314,360,816 | 354,230,600 | 39,869,784 | 11.377 / 15.650 |

All 28 concrete components are maintained. Regular data has 39,215 page
references and 1,012 unique patterns, versus 51,181 references and 42,352
patterns after PCG(17,29) paired shuffling. The codec payload length equals
capacity: 1,130,624 / 30,093,568 B. Page headers consume 89,056 / 3,726,976 B,
reference headers 24,288 / 1,016,448 B, and hash bucket slice capacity
8,096 / 338,816 B. Actual heap delta also includes maps and allocator rounding.
The memory overhead depends strongly on slot locality; the small regular
figure must not be presented as a general bound.

Initial-fill allocation is 5,741,526,168 / 5,771,812,840 B with
16,722,784 / 16,834,796 allocations on regular input, and
5,755,423,328 / 5,802,276,840 B with 16,834,834 / 17,068,578 allocations
on shuffled input. No second complete canonical index is retained.

Separate shuffled CPU/allocation/live-heap profiles show 1.64 sampled CPU
seconds in native column reconstruction. The profiled initial-fill wall time
is 10.993 / 12.639 seconds, a smaller difference than the timing series.
Total sampled CPU is 16.58 / 16.83 seconds; runtime scanning and scavenging
are substantial in both. These profiles establish added streaming/encoding
work but do not explain all wall-time variation or prove a GC regression.
No initial-fill regression is accepted at this intermediate checkpoint.

## Search and updates

Reader controls use three workers, two seconds per process, plus one wildcard
probe ID. Released mode drops fixture input and keeps normal GC. A bounded
nogc diagnostic keeps input and disables GC only during the reader window.

| Reader control | Before/after p99, ms | Before/after observed max, ms | Before/after calls/s |
| --- | ---: | ---: | ---: |
| Released regular | 6.816 / 6.947 | 7.630 / 8.210 | 533.9 / 538.1 |
| Released shuffled | 9.175 / 9.437 | 11.642 / 13.839 | 386.3 / 385.2 |
| NoGC shuffled | 8.651 / 8.651 | 9.659 / 9.539 | 386.2 / 388.9 |

Reader allocation is unchanged within measurement noise: approximately
4,022,66x B/call regular and 4,253,4xx B/call shuffled. Released live heap is
304,844,968 / 307,375,648 B regular and 314,695,328 / 354,570,896 B shuffled.
The added memory is writer metadata, with no retained raw constraint rows.
The small p99 differences and larger observed maxima require reproduction;
these short controls neither prove a causal slowdown nor equivalence.

For patch16, 20 real changes, isolated Upsert p50 is 60.817ms on both
revisions, with 10,095,556 / 10,291,764 B/op and 15,063 / 15,715 allocs/op.
Contended p99 Search is 25.690 / 26.739ms, observed maximum
49.231 / 59.273ms, and Upsert p50 69.206ms on both. This stage does not
claim faster real changes: the fixture has few distinct posting keys and
common compilation/checksum work remains. Longer interleaved rechecks are
required before attributing the apparent tail differences.

For unchanged patch16, contended Search p99 is 6.029ms on both revisions,
observed maximum 5.982 / 6.068ms, and Upsert p50 0.3195 / 0.1638ms.
No direct writer-lock diagnostic overlay is used in this comparison. Search
maxima have different observed exposures and are not worst-case bounds.

## Longer rechecks

Six further interleaved released-shuffled pairs give median p99 9.306 / 9.568ms,
observed maximum 10.3095 / 10.3925ms, median p50 7.733ms on both, and
384.9 / 384.4 calls/s. One candidate process has a 25.166ms p99 and
33.339ms maximum; individual samples remain archived. GC cycles are 10 / 9
and reader allocation 4,253,474.5 / 4,253,460.5 B/call. The small repeated
p99 difference remains under investigation rather than being dismissed as noise.

Three further pairs of 100 real changes give Search p99 28.836 / 33.030ms,
observed maximum 68.959 / 69.845ms, Upsert p50 67.109 / 69.206ms, and
447.2 / 427.4 Search calls/s. Both have seven GC cycles during the busy
window. This longer series does not remove the apparent contended tail cost.
Focused reader-window CPU and allocation profiles are needed before attributing
it to retained metadata, writer work or another cause. No regression is accepted
or rejected without that investigation and in-scope mitigation.

## Focused reader-window profiles

Three further paired profiles start CPU recording after construction and input
release, with identical benchmark instrumentation, memprofilerate16384 and
three readers for two seconds. Allocation summaries subtract the before-window
profile. The helper also enables block profiling, so their latency values are
diagnostic and must not replace uninstrumented timing results.

GC-focused CPU samples are 10/20/20ms before and 10/0/20ms after. These short
profiles do not establish greater GC CPU from attached metadata. Bitmap unions
and candidate validation dominate Search in both versions. The initial proposed
GC explanation remains a hypothesis, with no causal regression rejection or
acceptance. Raw text summaries and exact binary hashes are in
`experiments/resource-updates/inverse-reader-profiles`.

## Reproduction and status

Raw process metrics and binary hashes are in
[the archive](experiments/resource-updates/inverse-attached.jsonl) and
[metadata](experiments/resource-updates/inverse-attached-metadata.json).
Text profile summaries are in `experiments/resource-updates/inverse-attached-profiles`.
Use `BenchmarkResourceAttachedIndex/5000000/{regular,shuffled}` with
`-benchtime=1x -benchmem`, `RULEIX_RESOURCE_SIZE=5000000`, GOMAXPROCS=4.
Reader controls use `measure-reader-only.py` with `--mode released` or
`--mode nogc`, optionally `--shuffle`. Updates use `compare-prepared.py`
with `--size 5000000 --batch 16 --iterations 20 --samples 3` and the
changed/unchanged, isolated/readers combinations. Profile one exact shuffled
memory leaf separately with `-cpuprofile`, `-memprofile`, and
`-memprofilerate=16384`; profiles are not timing samples.

Source verification: full tests, full race, lint with Go1.26 and 139/139 changed
executable lines covered. The separate optional census validation also passes.
Search acceptance, larger-tail rechecks, initial-fill cost investigation,
keyless equality planning, ordered selectors, dirty compilation and coarse
maintenance measurements remain open. No Search regression is accepted.
