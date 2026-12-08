# Current Typed versus ordinary fallback

## Answer and scope

Typed is already the public default: Index.Search passes batchTyped. This
experiment temporarily replaces that constant with batchLocal in one archived
build. It does not change the shipped default, Build, schema, dependencies,
context lifetime or input data. Both variants call the same public Index.Search
and acquire/close one context for the complete request.

The current mixed 100-condition workload confirms that the default policy is
faster than forcing ordinary per-condition execution. This verifies the whole
Typed dispatcher, not the isolated batchTypedMasks function or every individual
branch within it. It does not prove that Typed is optimal among all possible
algorithms or data distributions.

Both variants use production revision `70d89aa`; public fixture revision is
`da37b20`. Baseline means Local; candidate means Typed in all raw files.
Only the public strategy constant differs; see the
[recorded patch](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/batch-route/evidence/route.patch) and
[source identities](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/batch-route/evidence/prepared.json).
No SearchOne or strategy bridge/counters are called by the timed harness.

## Primary result

The user reduced the original million-call target. Each route therefore has
six interleaved samples of 20,000 fresh requests, 100 conditions/request.
Each process replays the same deterministic stream, with 20,000 unique complete
requests, stable buyer/activity parameters and 1–3 varying store/slot fields
between adjacent offers. Individual values may repeat. The original snapshot
has 96,630 rows and 1,447 distinct modifier IDs.

Medians of process means/tails (not pooled percentiles):

| Metric | Ordinary Local | Default Typed |
| --- | ---: | ---: |
| Mean, microseconds/request | 36.671 | 15.6155 |
| p99, microseconds/request | 58.854 | 27.334 |
| p99.9, microseconds/request | 88.2915 | 38.479 |
| Bytes/request | 771 | 0 |
| Allocations/request | 9 | 0 |

Typed reduces the median mean by 57.42% (2.35x faster).
The 20,000-call primary and separate matrix series agree on the large advantage;
no increase to one million was needed. p99.9 has only about 20 upper-tail
observations/process and is exploratory, not a production SLA guarantee.

## Other production cohorts

All rows use 20,000 calls/process and six samples/route. Fresh requests are
unique inside each process; repeated controls are a separate workload.
Values are median process means in microseconds per 100-condition request.

| Cohort | Local | Typed | Mean change |
| --- | ---: | ---: | ---: |
| Fresh/broad | 45.982 | 19.225 | -58.19% |
| Fresh/intersectzero | 19.179 | 4.639 | -75.81% |
| Fresh/medium | 39.521 | 16.615 | -57.96% |
| Fresh/mixed | 36.3435 | 15.6495 | -56.94% |
| Fresh/slotzero | 4.5595 | 1.5415 | -66.19% |
| Fresh/storezero | 5.7985 | 1.6815 | -71.00% |
| Fresh/tiny | 22.4875 | 9.9115 | -55.92% |
| Fresh/zero | 5.997 | 1.602 | -73.29% |
| Repeated/broad | 47.6215 | 16.371 | -65.62% |
| Repeated/intersectzero | 18.978 | 4.471 | -76.44% |
| Repeated/medium | 32.3175 | 13.96 | -56.80% |
| Repeated/mixed | 32.303 | 13.0145 | -59.71% |
| Repeated/slotzero | 4.4745 | 1.4765 | -67.00% |
| Repeated/storezero | 5.7105 | 1.609 | -71.82% |
| Repeated/tiny | 19.153 | 7.4735 | -60.98% |
| Repeated/zero | 5.857 | 1.5695 | -73.20% |

The unrelated 100-condition control additionally measures 164.621 -> 62.8795
microseconds (-61.80%). On 5/15-condition mixed/intersection/unrelated/missing
controls, default dispatch improves 33.95–72.79%. Those short cases may use
searchShortBatch and are not an isolated comparison of the large mask kernel.
Zero/one-condition controls mostly share the ordinary core; the observed
-1.09% to +1.66% one-condition differences are not statistically resolved.
No reviewed mean/tail metric is classified slower, but the exploratory tests
have no multiplicity correction and do not establish universal equivalence.

## Why Typed is a dispatcher

Public Search selects a policy, not one mandatory function. It can:

- use a Build-proved short source for eligible 5–15-condition calls;
- use ordinary execution for small/unsupported or observed contexts;
- choose an exact anchor and group matching immutable posting identities;
- fall back when a source/group exceeds the 64-ID mask capacity;
- return early when absence or another exact proof establishes emptiness;
- apply batchTypedMasks to eligible groups.

Inside batchTypedMasks, cheap sources are checked before other operands.
A batchMaskOperand uses specialized applyBatchMasks; another eligible operand
uses the general batchMask loop. All-zero masks stop later work. Other enum
strategies such as Full/Lazy/Candidates are experimental controls, not additional
policies selected dynamically by the public Typed default.

The ordinary fallback is already optimized: it reuses request-local caches and
candidate masks. The measured win is against this current kernel, not a naive
fresh search/context for every condition. Typed additionally amortizes grouping,
posting masks and compiled Between-boundary masks across the complete request.

## Untimed dispatch evidence

A separate opt-in test checks 16 requests/cohort against the scalar oracle,
preserves destination sentinels/order, and compares both strategies. It uses
the test-only bridge outside all timed binaries. Counter totals:

| Cohort | Local fallback offers | Typed fallback offers | Typed groups | Typed mask evaluations |
| --- | ---: | ---: | ---: | ---: |
| mixed | 1600 | 0 | 16 | 489 |
| tiny | 1600 | 0 | 16 | 424 |
| medium | 1600 | 0 | 16 | 549 |
| broad | 1600 | 0 | 16 | 556 |
| unrelated | 1600 | 0 | 1024 | 2842 |

These are work categories, not equivalent CPU units. Zero Local mask counters
mean that fallback work is not instrumented by these batch counters, not that
Local performs no checks. The JSON sums per-call counters, including scratch-B;
that scratch sum is not a peak or retained-memory measurement. The sample does
not claim to trace every timed request's internal path.

## Profiles, correctness and limits

The immutable binaries match an independent scalar oracle and identical
workload/result digests before each suite. Correctness includes result order,
duplicate removal, append prefixes and the boolean return. Both sources are
identical except the recorded strategy constant.

CPU/allocation profiles use 100,000 calls to capture sufficient samples and are
excluded from latency tables. Local stacks include per-offer candidate-mask
matching; Typed stacks include batch masks. Search-focused allocation tops
exclude unrelated loading/generation stacks, but still include cold/warm-up
Search calls. Whole-process profiles and Darwin runtime.kevent percentages are
not exact measurements of timed Search business work.

Environment: Go 1.27.3, Apple M1 Max/Darwin arm64, GOMAXPROCS=1, GOGC=100.
All builds/tests/benchmarks run sequentially under the shared measurement rules.
Only one host and snapshot are covered; generated cohorts are not measured live
traffic frequencies. Old Local/Typed results used older source and repeated
banks, so their absolute timings are not mixed with this fresh comparison.

Full original-dump tests, the opt-in diagnostic, vet and lint pass. No production
statements were changed, so production diff coverage is not applicable.
[Reproduction](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/batch-route/README.md) records exact commands and
adaptive iteration policy; [evidence](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/batch-route/evidence/archive.json)
contains raw samples, source/binary/input identities, checks and profiles.
The original dump, binaries and source trees stay outside the archive.

This verification establishes the current aggregate route comparison. A branch
inventory and case-by-case justification of individual routing decisions is a
separate, expanded audit; the aggregate 2.35x result does not replace it.
