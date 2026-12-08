# Current production performance versus v0.10.1

On this original production snapshot, current main has small improvements for
100-condition requests, larger gains in some short nonempty cohorts, and no
established general Build or retained-index-memory improvement. This comparison
changes documentation and measurement tooling only; production source is frozen.

## Revisions and method

- Release: `v0.10.1`, `a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4`.
- Current source: `3613a97386a00eb90d02dda94936d3329c5d91db`.
- Common public harness: the same `3613a97` fixture bytes on both binaries.
- Original dump: 96,630 rows, 1,447 distinct modifier IDs, 25,911 customers.
- Dump SHA256: `ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
- Apple M1 Max, Go 1.27.3, darwin/arm64, GOMAXPROCS=1, GOGC=100.
- Both revisions keep their own module files; these resolve to identical
  dependencies, including Roaring v2.26.0. No dependency substitution is made.

Six samples per binary use A/B/B/A/A/B twice, serialized under the shared lock.
Values below are medians of process means, not medians of individual requests.
Negative deltas mean lower time. Exploratory rank tests use p<0.05 without
multiplicity correction; unresolved movements do not establish equivalence.
Search counts target 150 ms/case with a 100,000-call primary ceiling. Lifecycle
counts and focused confirmations are explicit; no million-call run is needed.

Build, input generation and destination allocation are outside Search timing.
The shared harness normalizes GC after warmup/sample allocation and before the
timer. Search GC, destination reset and latency timestamps remain measured.
Fresh requests are unique within each run; Repeated uses the fixed bank and
finite short prefixes. Both use identical inputs on both versions. These are
stress distributions over production data, not live traffic frequencies.

The full scalar check covers 128 Fresh requests per cohort plus every Repeated
bank request at widths 0/1/5/15/100. Result order, duplicates, sentinel prefixes
and the bool return are checked independently; workload/result digests match.

## Search

Times and p99 are microseconds per public Search call. Allocation columns are
bytes/request and allocations/request, identical on both versions in every
measured Search case. Go rounds allocations/op; tiny amortized setup bytes can
coexist with a displayed zero allocations/op. `faster` is an exploratory label.
Rows marked `*` use separate 100,000-call confirmations; all originals remain
in the archived primary matrix.
### Fresh, 100 conditions

| Cohort / conditions | Calls/sample | Release us | Main us | Delta | p99 release/main us | B/allocs, both | Verdict |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| mixed/100 | 10,000 | 14.581 | 14.424 | -1.08% | 25.562/25.333 | 0/0 | not resolved |
| tiny/100 | 10,000 | 9.332 | 9.181 | -1.61% | 12.834/12.688 | 0/0 | faster |
| medium/100 | 5,000 | 15.685 | 15.544 | -0.90% | 21.000/20.666 | 0/0 | faster |
| broad/100 | 5,000 | 18.142 | 18.086 | -0.31% | 26.208/26.125 | 2/0 | not resolved |
| zero/100 | 50,000 | 1.484 | 1.474 | -0.64% | 1.562/1.562 | 0/0 | not resolved |
| storezero/100 | 50,000 | 1.546 | 1.544 | -0.13% | 1.667/1.667 | 0/0 | not resolved |
| slotzero/100 | 100,000 | 1.423 | 1.413 | -0.67% | 1.583/1.542 | 0/0 | faster |
| intersectzero/100 | 20,000 | 4.231 | 4.239 | +0.20% | 4.542/4.584 | 0/0 | not resolved |

### Repeated nonempty/mixed cohorts

| Cohort / conditions | Calls/sample | Release us | Main us | Delta | p99 release/main us | B/allocs, both | Verdict |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| mixed/1 | 50,000 | 2.184 | 2.123 | -2.82% | 4.708/4.458 | 783/10 | faster |
| mixed/5 | 50,000 | 2.679 | 2.644 | -1.32% | 4.167/4.250 | 0/0 | not resolved |
| mixed/15 | 20,000 | 3.905 | 3.830 | -1.92% | 6.584/6.521 | 0/0 | faster |
| mixed/100 | 10,000 | 12.332 | 12.193 | -1.13% | 22.959/22.895 | 0/0 | faster |
| tiny/1* | 100,000 | 1.748 | 1.758 | +0.54% | 3.521/3.479 | 736/8 | not resolved |
| tiny/5 | 50,000 | 1.712 | 1.581 | -7.65% | 2.167/2.125 | 0/0 | faster |
| tiny/15 | 50,000 | 2.303 | 2.178 | -5.43% | 3.167/2.875 | 0/0 | faster |
| tiny/100 | 20,000 | 7.101 | 6.843 | -3.62% | 8.896/8.708 | 0/0 | faster |
| medium/1 | 50,000 | 2.069 | 2.007 | -3.00% | 4.042/3.979 | 752/9 | not resolved |
| medium/5 | 50,000 | 2.553 | 2.547 | -0.24% | 3.167/3.188 | 0/0 | not resolved |
| medium/15 | 20,000 | 3.943 | 3.967 | +0.61% | 5.312/5.250 | 0/0 | not resolved |
| medium/100 | 10,000 | 13.141 | 13.086 | -0.42% | 16.500/16.355 | 0/0 | not resolved |
| broad/1 | 50,000 | 3.209 | 2.869 | -10.61% | 5.917/5.375 | 933/16 | faster |
| broad/5 | 20,000 | 2.721 | 2.696 | -0.96% | 3.437/3.292 | 0/0 | not resolved |
| broad/15* | 100,000 | 4.104 | 4.128 | +0.57% | 5.812/5.875 | 0/0 | not resolved |
| broad/100 | 5,000 | 15.645 | 15.454 | -1.22% | 21.875/21.688 | 0/0 | not resolved |

### Repeated empty-result controls

| Cohort / conditions | Calls/sample | Release us | Main us | Delta | p99 release/main us | B/allocs, both | Verdict |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| zero/1 | 100,000 | 0.303 | 0.301 | -0.74% | 0.333/0.312 | 0/0 | not resolved |
| zero/5 | 100,000 | 0.337 | 0.336 | -0.46% | 0.375/0.375 | 0/0 | not resolved |
| zero/15 | 100,000 | 0.438 | 0.434 | -0.90% | 0.479/0.459 | 0/0 | not resolved |
| storezero/1 | 100,000 | 0.386 | 0.389 | +0.92% | 0.438/0.417 | 0/0 | not resolved |
| storezero/5 | 100,000 | 0.487 | 0.485 | -0.49% | 0.542/0.542 | 0/0 | not resolved |
| storezero/15 | 100,000 | 0.850 | 0.849 | -0.09% | 0.938/0.917 | 0/0 | not resolved |
| slotzero/1* | 100,000 | 0.425 | 0.428 | +0.71% | 0.500/0.479 | 0/0 | not resolved |
| slotzero/5 | 100,000 | 0.485 | 0.486 | +0.04% | 0.542/0.542 | 0/0 | not resolved |
| slotzero/15 | 100,000 | 0.778 | 0.770 | -1.03% | 0.875/0.855 | 0/0 | not resolved |
| intersectzero/1* | 100,000 | 1.853 | 1.800 | -2.91% | 4.146/3.896 | 762/9 | faster |
| intersectzero/5 | 100,000 | 0.811 | 0.819 | +1.01% | 0.938/0.938 | 0/0 | not resolved |
| intersectzero/15 | 100,000 | 1.163 | 1.173 | +0.86% | 1.292/1.292 | 0/0 | not resolved |

## Build and retained memory

Parsing the dump is excluded. The same builder is reused within each process.
`1x` captures its cold first Build; `3x` is the primary calibrated series;
`12x` checks sustained builds with temporary-buffer reuse. Pool/GC effects make
allocation bytes depend on count, so cold and repeated allocation totals must
not be conflated. Build values are milliseconds/index, allocation bytes are MB
(1 MB = 1,000,000 bytes), and all rows have six samples per version.

| Build series | Release ms | Main ms | Delta | Allocated MB release/main | Allocs release/main | Verdict |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| Cold, 1x | 152.915 | 152.764 | -0.10% | 10.287856/10.288024 | 46521/46523 | not resolved |
| Primary, 3x | 150.363 | 148.285 | -1.38% | 6.210034/6.210221 | 46409/46411 | faster |
| Repeated, 12x | 147.143 | 147.676 | +0.36% | 4.686341/4.684684 | 46367/46369 | not resolved |

The primary 3x Build improvement does not generalize to cold or sustained
builds: both focused timing comparisons are unresolved. Build uses two more
allocations per index out of approximately 46,000; this is a measured small
increase, not a claim that every metric is exactly unchanged.

Retained heap is measured after two GCs before and after building 12 indexes.
All indexes, source rows and IDs stay live through the final sample. The
increment excludes the source dump, index-holder slice and dead Build
temporaries. It is incremental Go heap/index after Build, not process RSS or
heap after warming Search caches.

| Retained series | Release bytes/index | Main bytes/index | Delta | Rank p |
| --- | ---: | ---: | ---: | ---: |
| retained | 2,578,722.5 | 2,579,657.0 | +0.0362% | 0.093 |
| confirm-retained | 2,578,761.0 | 2,578,781.0 | +0.0008% | 0.461 |

Both measurements are approximately 2.58 MB/index. The first median difference
of about 935 bytes is unresolved and drops to 20 bytes in the separate repeat;
there is no established retained-memory reduction or material growth.

The memory probe also times Build while retaining all 12 indexes. Its means
were 147.792 -> 149.137 ms (+0.91%, p=0.015), then 147.786 -> 149.218 ms
(+0.97%, p=0.310). This distinct live-heap scenario and its positive samples
remain recorded; they do not justify a universal faster-Build claim.

## Follow-ups, profiles and limits

The primary broad/15 mean was +5.04%, unresolved; its 100,000-call repeat was
+0.57%, unresolved. Primary slotzero/1 +2.44% and tiny/1 +1.40% became +0.71%
and +0.54%, unresolved. The sole primary resolved Search slowdown was the
intersectzero/1 p99.9 (+1.40%, p=0.041); its longer repeat was +0.62%, p=0.258.
No confirmed Search slowdown remains after these controls. Tail metrics,
especially p99.9, are exploratory and do not establish a production SLA.

Paired CPU and allocation profiles exist for 8 ordinary builds and 12 retained
builds. Unfiltered profiles also include loading/setup and must not be read as
pure Build timings. Build-focused views show insertion, Roaring binary searches
and equality-index/class construction as major components on both versions.
Sampled allocation profiles cannot resolve two extra small allocations exactly;
benchmark allocation counters are authoritative. No production optimization is
accepted/rejected or implementation modified by this reporting task.

## Evidence and reproduction

The runner is [run.py](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/release-v0101-compare/run.py); exact immutable
source/common-fixture hashes and compiler commands are in
[prepared.json](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/release-v0101-compare/evidence/prepared.json).
[comparison.json](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/release-v0101-compare/evidence/comparison.json)
contains all selected numeric results and links them to primary/focused suites.
The [evidence index](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/release-v0101-compare/README.md) records commands,
verification, negative samples and the required private dump hash. Raw production
rows and executable binaries are excluded from the archived evidence.
