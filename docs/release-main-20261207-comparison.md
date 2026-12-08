# Latest stable release versus local main: Search and build memory

This is a fixed reporting comparison, not another optimization experiment.
Production source, the current working branch and unrelated user changes are
not part of the measured inputs and are not modified by the comparison.

## Fixed sources and method
- Release `v0.10.1`: `a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4`. Latest stable remote tag verified.
- Local `main`: `f6e355f4427d22470cfe5f19795c2fda8767be2b`. Remote `origin/main` still points to the release; this report explicitly compares local main.
- Original private dump: 96,630 rows, 1,447 IDs. SHA256 `ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
- Apple M1 Max, Go 1.27.3, P1/GOGC100; same public harness on both binaries.
- 52 Search cases; six interleaved samples per binary, A/B/B/A/A/B twice. Baseline/candidate use identical iteration counts.
- Independent confirmation of eight exploratory short-miss cases uses 500,000 calls/case to time these sub-microsecond paths; this reuses the fixed request bank and does not generate a million-request bank.
- Both binaries pass independent production scalar/digest checks, including range misses, prefixes, order, multiplicity and bool.
- The 156 initial mean/p99/p99.9 tests are exploratory, with no multiple-comparison adjustment. Confirmation is evaluated separately, never pooled back to claim independent reproduction. No universal regression-free claim is made.
## Search results

Times are microseconds per public Search call, not per condition. Values are
medians of process means/tails. Build, generation and output allocation are
outside Search timing. Fresh uses unique complete 100-condition requests;
finite short prefixes use Repeated. These are production-data stress cohorts,
not measured production traffic frequencies. All initial samples are retained.
### Fresh100

| Case | Calls/sample | Release mean | Main mean | Delta | p99 release/main | p99.9 release/main | B/allocs release/main |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Fresh/broad/100 | 5,000 | 18.398 | 16.948 | -7.88% | 26.583/23.479 | 60.688/57.521 | 2/0 → 2/0 |
| Fresh/intersectzero/100 | 20,000 | 4.314 | 4.301 | -0.30% | 4.604/4.666 | 9.499/6.854 | 0/0 → 0/0 |
| Fresh/medium/100 | 5,000 | 15.787 | 14.716 | -6.78% | 20.875/19.021 | 22.666/22.604 | 0/0 → 0/0 |
| Fresh/mixed/100 | 5,000 | 14.609 | 13.659 | -6.50% | 25.688/22.979 | 28.291/25.105 | 1/0 → 1/0 |
| Fresh/slotzero/100 | 100,000 | 1.423 | 1.419 | -0.21% | 1.542/1.541 | 4.312/5.917 | 0/0 → 0/0 |
| Fresh/storezero/100 | 50,000 | 1.546 | 1.548 | +0.16% | 1.687/1.667 | 2.604/4.667 | 0/0 → 0/0 |
| Fresh/tiny/100 | 10,000 | 9.374 | 9.008 | -3.91% | 13.062/11.979 | 16.479/16.125 | 0/0 → 0/0 |
| Fresh/zero/100 | 50,000 | 1.476 | 1.487 | +0.71% | 1.542/1.563 | 4.896/6.250 | 0/0 → 0/0 |

### Repeated hit/mixed cohorts

| Case | Calls/sample | Release mean | Main mean | Delta | p99 release/main | p99.9 release/main | B/allocs release/main |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Repeated/broad/1 | 50,000 | 3.203 | 2.859 | -10.73% | 5.750/5.417 | 28.584/28.396 | 933/16 → 933/16 |
| Repeated/broad/100 | 5,000 | 16.090 | 14.227 | -11.57% | 22.813/19.063 | 24.479/20.187 | 0/0 → 0/0 |
| Repeated/broad/15 | 20,000 | 4.319 | 3.519 | -18.51% | 5.896/5.312 | 9.958/6.167 | 0/0 → 0/0 |
| Repeated/broad/5 | 20,000 | 2.972 | 2.327 | -21.70% | 3.771/2.917 | 4.708/3.938 | 0/0 → 0/0 |
| Repeated/medium/1 | 50,000 | 2.035 | 1.950 | -4.18% | 3.875/3.688 | 27.438/27.354 | 752/9 → 752/9 |
| Repeated/medium/100 | 10,000 | 13.332 | 11.903 | -10.72% | 16.959/15.959 | 20.584/19.416 | 0/0 → 0/0 |
| Repeated/medium/15 | 20,000 | 4.096 | 3.469 | -15.31% | 5.479/5.083 | 9.979/5.938 | 0/0 → 0/0 |
| Repeated/medium/5 | 50,000 | 2.679 | 2.186 | -18.42% | 3.354/2.854 | 7.875/3.333 | 0/0 → 0/0 |
| Repeated/mixed/1 | 50,000 | 2.196 | 2.096 | -4.53% | 4.646/4.375 | 28.000/27.520 | 783/10 → 783/10 |
| Repeated/mixed/100 | 10,000 | 12.377 | 11.220 | -9.34% | 23.146/19.854 | 24.084/21.541 | 0/0 → 0/0 |
| Repeated/mixed/15 | 20,000 | 3.950 | 3.436 | -13.03% | 6.750/6.396 | 10.021/6.938 | 0/0 → 0/0 |
| Repeated/mixed/5 | 20,000 | 2.799 | 2.409 | -13.93% | 4.396/3.917 | 8.104/4.167 | 0/0 → 0/0 |
| Repeated/tiny/1 | 50,000 | 1.729 | 1.724 | -0.29% | 3.396/3.376 | 26.916/26.480 | 736/8 → 736/8 |
| Repeated/tiny/100 | 10,000 | 7.291 | 6.636 | -8.99% | 9.291/8.813 | 12.334/12.979 | 0/0 → 0/0 |
| Repeated/tiny/15 | 50,000 | 2.303 | 1.994 | -13.44% | 3.167/2.708 | 5.333/2.917 | 0/0 → 0/0 |
| Repeated/tiny/5 | 50,000 | 1.740 | 1.440 | -17.25% | 2.209/1.709 | 2.667/2.083 | 0/0 → 0/0 |

### Repeated empty-result cohorts

| Case | Calls/sample | Release mean | Main mean | Delta | p99 release/main | p99.9 release/main | B/allocs release/main |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Repeated/intersectzero/1 | 50,000 | 1.827 | 1.813 | -0.77% | 4.104/4.021 | 27.354/27.270 | 762/9 → 762/9 |
| Repeated/intersectzero/100 | 20,000 | 4.290 | 4.245 | -1.03% | 4.500/4.417 | 9.458/6.021 | 0/0 → 0/0 |
| Repeated/intersectzero/15 | 100,000 | 1.159 | 1.145 | -1.16% | 1.271/1.291 | 1.479/1.375 | 0/0 → 0/0 |
| Repeated/intersectzero/5 | 100,000 | 0.812 | 0.791 | -2.66% | 0.917/0.917 | 1.042/1.000 | 0/0 → 0/0 |
| Repeated/slotzero/1 | 100,000 | 0.424 | 0.438 | +3.34% | 0.500/0.500 | 0.562/0.625 | 0/0 → 0/0 |
| Repeated/slotzero/100 | 100,000 | 1.405 | 1.413 | +0.61% | 1.479/1.459 | 5.083/1.625 | 0/0 → 0/0 |
| Repeated/slotzero/15 | 100,000 | 0.755 | 0.771 | +2.07% | 0.833/0.834 | 0.895/0.938 | 0/0 → 0/0 |
| Repeated/slotzero/5 | 100,000 | 0.480 | 0.494 | +2.79% | 0.542/0.562 | 0.584/0.646 | 0/0 → 0/0 |
| Repeated/storezero/1 | 100,000 | 0.385 | 0.402 | +4.31% | 0.417/0.458 | 0.479/0.542 | 0/0 → 0/0 |
| Repeated/storezero/100 | 50,000 | 1.526 | 1.542 | +1.08% | 1.583/1.625 | 1.875/1.770 | 0/0 → 0/0 |
| Repeated/storezero/15 | 100,000 | 0.857 | 0.855 | -0.26% | 0.917/0.938 | 1.021/1.083 | 0/0 → 0/0 |
| Repeated/storezero/5 | 100,000 | 0.486 | 0.501 | +3.10% | 0.542/0.562 | 0.605/1.855 | 0/0 → 0/0 |
| Repeated/zero/1 | 100,000 | 0.302 | 0.313 | +3.47% | 0.333/0.334 | 0.417/0.563 | 0/0 → 0/0 |
| Repeated/zero/100 | 50,000 | 1.480 | 1.478 | -0.17% | 1.520/1.542 | 1.708/1.646 | 0/0 → 0/0 |
| Repeated/zero/15 | 100,000 | 0.438 | 0.454 | +3.78% | 0.459/0.520 | 0.542/0.605 | 0/0 → 0/0 |
| Repeated/zero/5 | 100,000 | 0.335 | 0.350 | +4.54% | 0.375/0.396 | 0.438/0.479 | 0/0 → 0/0 |

### Production range rejection and mixed controls

| Case | Calls/sample | Release mean | Main mean | Delta | p99 release/main | p99.9 release/main | B/allocs release/main |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Range/activity/Width1 | 50,000 | 1.612 | 1.592 | -1.24% | 3.542/3.396 | 27.167/23.688 | 593/6 → 593/6 |
| Range/activity/Width100 | 10,000 | 10.031 | 9.810 | -2.21% | 17.584/16.916 | 18.625/17.875 | 0/0 → 0/0 |
| Range/activity/Width15 | 20,000 | 3.100 | 2.936 | -5.31% | 4.750/4.354 | 4.958/8.437 | 0/0 → 0/0 |
| Range/activity/Width5 | 50,000 | 2.213 | 1.996 | -9.85% | 3.751/3.333 | 5.479/3.812 | 0/0 → 0/0 |
| Range/mixed/Width1 | 50,000 | 1.796 | 1.674 | -6.82% | 3.562/3.291 | 18.416/12.916 | 593/6 → 593/6 |
| Range/mixed/Width100 | 10,000 | 12.194 | 11.114 | -8.86% | 22.812/19.625 | 23.438/20.270 | 0/0 → 0/0 |
| Range/mixed/Width15 | 20,000 | 3.835 | 3.424 | -10.72% | 6.500/6.125 | 8.604/8.709 | 0/0 → 0/0 |
| Range/mixed/Width5 | 50,000 | 2.667 | 2.292 | -14.06% | 4.229/3.604 | 7.854/7.375 | 0/0 → 0/0 |
| Range/slot/Width1 | 50,000 | 1.825 | 1.744 | -4.44% | 3.750/3.521 | 26.834/26.959 | 593/6 → 593/6 |
| Range/slot/Width100 | 10,000 | 11.069 | 10.610 | -4.15% | 19.688/18.667 | 20.562/19.708 | 0/0 → 0/0 |
| Range/slot/Width15 | 20,000 | 3.489 | 3.274 | -6.15% | 5.375/5.188 | 5.958/8.375 | 0/0 → 0/0 |
| Range/slot/Width5 | 50,000 | 2.506 | 2.187 | -12.75% | 4.062/3.479 | 7.750/6.125 | 0/0 → 0/0 |

## Independent no-match confirmation

Only the new independent six-sample series is used in the confirmation columns.
The initial series remains above. Positive means lower latency in the release.
These are exploratory tests; non-significance does not prove equivalence.

| Case | Release mean us | Main mean us | Delta | Rank p | Mean direction reproduced with p<.05 | p99.9 release/main us |
| --- | ---: | ---: | ---: | ---: | --- | ---: |
| Repeated/slotzero/1 | 0.431 | 0.439 | +1.88% | 0.0844 | unresolved | 0.584/0.583 |
| Repeated/slotzero/5 | 0.480 | 0.494 | +3.05% | 0.0411 | yes | 0.584/0.625 |
| Repeated/storezero/1 | 0.393 | 0.403 | +2.76% | 0.0281 | yes | 0.542/0.562 |
| Repeated/storezero/100 | 1.532 | 1.549 | +1.11% | 0.2186 | unresolved | 3.083/1.917 |
| Repeated/storezero/5 | 0.484 | 0.494 | +2.07% | 0.0649 | unresolved | 0.605/0.625 |
| Repeated/zero/1 | 0.305 | 0.313 | +2.72% | 0.0087 | yes | 0.417/0.417 |
| Repeated/zero/15 | 0.436 | 0.447 | +2.35% | 0.0281 | yes | 0.542/0.583 |
| Repeated/zero/5 | 0.340 | 0.348 | +2.58% | 0.0087 | yes | 0.458/0.459 |
## Build and rebuild memory

MB means 1,000,000 bytes. Go heap figures below subtract the already loaded
input, schema, builder and observer baseline (about 18.05 MB). Retained deltas
include one new index and the live reusable builder. Rebuild keeps the old
index alive throughout construction, then releases it before two full GCs.
Cold builds one index. Warm rebuild performs no forced GC between the first
and second builds. Clean rebuild performs two GCs before constructing the new
index. Source rows/IDs stay alive throughout and are excluded from the deltas.

The Go observer targets 1 ms; P1 scheduling yields larger actual gaps, recorded
in raw results. The end-of-build sample is included in every peak. No automatic
GC occurs during the measured build stages in these samples. RSS is sampled
externally every approximately 5 ms, with a 40 ms post-GC observation window.
RSS covers the entire process, including input, code and reserved resident
pages. It is not incremental index memory, and peaks are observed samples.

| Scenario | Peak additional Go heap release/main MB | Live additional heap after GC release/main MB | Allocated during stage release/main MB |
| --- | ---: | ---: | ---: |
| cold | 10.2884/10.2886 | 2.7370/2.7370 | 10.2879/10.2881 |
| warm-rebuild | 14.4594/14.4598 | 2.5693/2.5692 | 4.1711/4.1713 |
| clean-rebuild | 6.9087/6.9090 | 2.5689/2.5692 | 4.1715/4.1717 |

The warm peak includes temporaries from the first build which have not yet been
collected. The clean-rebuild peak includes the still-live old index but removes
those dead temporaries before the second build. Allocated bytes are cumulative
traffic through the allocator, not a simultaneous memory peak. Cold versus
repeated retained deltas differ similarly on both versions; no cause-specific
optimization or cross-version memory reduction is inferred from this report.

| Scenario | Peak whole-process RSS release/main MB | Whole-process RSS after GC release/main MB | Peak RSS ranges release/main MB |
| --- | ---: | ---: | ---: |
| cold | 59.46/61.87 | 59.74/62.23 | 56.75–70.81 / 56.64–70.81 |
| warm-rebuild | 64.35/61.15 | 64.47/61.30 | 56.43–71.27 / 57.10–70.76 |
| clean-rebuild | 61.96/59.34 | 62.00/59.38 | 57.16–71.11 / 57.00–71.19 |

Zero RSS exit-race observations (19) are retained in the raw logs but are not live-process samples. Post-GC RSS uses the last positive retained-stage sample. No timing or Go-heap samples are excluded. RSS movement changes direction between scenarios; do not interpret these process medians as a precise index-memory change.

## Evidence

See [reproduction and raw data](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/release-main-20261207/README.md). Exact source/fixture/binary identities, all measurements, independent confirmation and sampling metadata are preserved. The private dump and executable binaries are excluded.

## Additional degradation audit

The follow-up extends coverage from 52 to 106 distinct cases. The additional
54 use separate shared test images with identical production hashes to the
original comparison; measurements from different images are not pooled.
Five existing patterns (identical, rotate, unrelated, partial, alternating)
are checked at widths 5/15/100. All thirteen production cohorts are also
checked at widths 16/32/64. Each case has six interleaved samples per binary,
150 ms calibration target and a 100,000-call cap. Input, source revisions,
Go version and runtime settings are unchanged. Independent scalar and result
digests pass on both revisions, including the added requests.

The largest added mean slowdown is zero/32, 684.5 to 697.1 ns (+1.84%,
exploratory rank p=0.00866). It has no separate confirmation and does not
exceed the previously observed short-miss mean slowdowns. Seven of the
54 added means are positive; the other 47 are lower. The largest added
p99 increase is +3.39%; the largest added p99.9 increase is also +3.39%.
No B/op or allocs/op increase occurs in any of the 106 measured cases.
These observations do not establish equivalence for unmeasured workloads.

### Independent repeats of large initial tails

The initial summary emphasized mean regressions and did not adequately expose
large tail outliers. All initial samples remain available. Five selected
cases were independently repeated at 100,000 calls/case with six interleaved
samples per binary. The earlier storezero/5 confirmation uses 500,000 calls.
The table reports median process p99.9 values in nanoseconds. Selection and
rank tests are exploratory, without multiplicity adjustment; lack of
significance does not establish absence of regression.

| Case | Initial p99.9 delta | Repeat release/main ns | Repeat delta | Repeat rank p |
| --- | ---: | ---: | ---: | ---: |
| Repeated/storezero/5 | +206.78% | 604.5/625 | +3.39% | 0.6883 |
| Fresh/slotzero/100 | +37.21% | 2042/2292 | +12.24% | 0.1970 |
| Fresh/storezero/100 | +79.19% | 2083/2208.5 | +6.02% | 0.2835 |
| Fresh/zero/100 | +27.66% | 1896/2000 | +5.49% | 0.1580 |
| Range/activity/Width15 | +70.15% | 4854.5/4416.5 | -9.02% | 0.0022 |
| Range/slot/Width15 | +40.57% | 5583.5/5167 | -7.46% | 0.0022 |

The +206.8% storezero/5 spike did not reproduce at that scale. The fresh
slotzero/100 repeat still has +12.24% p99.9 (2042 to 2292 ns), with rank
p=0.197; it is an unresolved tail risk, not proof of equality or a confirmed
12% regression. Other short-miss repeats also retain unresolved positive
p99.9 differences (zero/15 +7.56%, slotzero/5 +7.02%). No causal attribution
to a specific optimization, timer, GC or operating-system scheduling is made.
The independently repeated short-miss mean slowdowns of 2.35–3.05% remain
reported above; the added coverage does not cancel them.

### Full added matrix

Values are nanoseconds per Search call, medians across six processes. All
B/op and allocs/op are zero on both sides. Short finite prefixes reuse the
fixed bank; these are synthetic request distributions over the real dump,
not measured production traffic. The bank contains 64 deterministic buyer
requests per cohort; wider live traffic and different data distributions
remain outside this comparison. Previous build-memory results are unchanged.

| Case | Calls/sample | Mean release/main ns | Mean delta | p99 release/main ns | p99.9 release/main ns |
| --- | ---: | ---: | ---: | ---: | ---: |
| Boundary/alternating/Width16 | 20000 | 3120.5/2908.5 | -6.79% | 5354/5166.5 | 5458/5270.5 |
| Boundary/alternating/Width32 | 20000 | 4529.5/4214.5 | -6.95% | 8895.5/8229 | 9250/8479.5 |
| Boundary/alternating/Width64 | 10000 | 7569/7167 | -5.31% | 14479/13020.5 | 14729.5/13167 |
| Boundary/broad/Width16 | 20000 | 4214.5/3940 | -6.51% | 5792/5937.5 | 6083/6167 |
| Boundary/broad/Width32 | 20000 | 6519.5/6084.5 | -6.67% | 9895.5/9083.5 | 10437.5/9562.5 |
| Boundary/broad/Width64 | 10000 | 11481.5/10284.5 | -10.43% | 16875/14104.5 | 17541/14833.5 |
| Boundary/identical/Width16 | 20000 | 4306/3899 | -9.45% | 5458/5062.5 | 5688/5270.5 |
| Boundary/identical/Width32 | 20000 | 6710/6036.5 | -10.04% | 7833.5/7229 | 7979/7520.5 |
| Boundary/identical/Width64 | 10000 | 11432.5/10167.5 | -11.06% | 13208.5/11500 | 13479/11750 |
| Boundary/intersectzero/Width16 | 100000 | 1279/1263 | -1.25% | 1416/1375 | 1479.5/1479 |
| Boundary/intersectzero/Width32 | 50000 | 1824/1810 | -0.77% | 1958.5/1958 | 2063/2083 |
| Boundary/intersectzero/Width64 | 20000 | 2936/2951 | +0.51% | 3104/3062.5 | 3250.5/3208 |
| Boundary/medium/Width16 | 20000 | 4176/3699.5 | -11.41% | 5583.5/5291.5 | 5875/5437.5 |
| Boundary/medium/Width32 | 20000 | 5650/5153 | -8.80% | 8187.5/6770.5 | 8562.5/7166.5 |
| Boundary/medium/Width64 | 10000 | 9450/8452 | -10.56% | 11833.5/10374.5 | 12438/10958 |
| Boundary/mixed/Width16 | 20000 | 4022/3632 | -9.70% | 6875/6729 | 7041.5/7000 |
| Boundary/mixed/Width32 | 20000 | 5498/5040.5 | -8.32% | 11021/9979.5 | 11229/10187.5 |
| Boundary/mixed/Width64 | 10000 | 8983.5/8168 | -9.08% | 18020.5/15291.5 | 18229.5/15562.5 |
| Boundary/partial/Width16 | 20000 | 7270.5/6797 | -6.51% | 11875/11104 | 12354/11562.5 |
| Boundary/partial/Width32 | 10000 | 11211/10538 | -6.00% | 17770.5/16479 | 18145.5/16896 |
| Boundary/partial/Width64 | 5000 | 18258.5/17339 | -5.04% | 26771/25166.5 | 27354.5/25813 |
| Boundary/rotate/Width16 | 20000 | 5104.5/4893 | -4.14% | 10854.5/10208.5 | 11062.5/10500.5 |
| Boundary/rotate/Width32 | 20000 | 7218/6878.5 | -4.70% | 14791.5/13729 | 15125/14083.5 |
| Boundary/rotate/Width64 | 10000 | 10396/9740 | -6.31% | 19750/18041.5 | 19958/18167 |
| Boundary/slotzero/Width16 | 100000 | 557.85/555.5 | -0.42% | 625/604.5 | 709/708 |
| Boundary/slotzero/Width32 | 100000 | 729.1/719.4 | -1.33% | 792/791.5 | 875/834 |
| Boundary/slotzero/Width64 | 100000 | 1042.5/1047.5 | +0.48% | 1125/1125 | 1187.5/1187.5 |
| Boundary/storezero/Width16 | 100000 | 560.95/564.75 | +0.68% | 604.5/625 | 687.5/667 |
| Boundary/storezero/Width32 | 100000 | 751.3/755.7 | +0.59% | 812.5/812.5 | 896/875 |
| Boundary/storezero/Width64 | 100000 | 1125.5/1123 | -0.22% | 1167/1146 | 1270.5/1229.5 |
| Boundary/tiny/Width16 | 50000 | 2402.5/2123.5 | -11.61% | 3208.5/2833.5 | 3313/2937.5 |
| Boundary/tiny/Width32 | 20000 | 3132.5/2850.5 | -9.00% | 3875/3458.5 | 4021/3542 |
| Boundary/tiny/Width64 | 20000 | 5020/4640 | -7.57% | 6792/5917 | 7166.5/6062.5 |
| Boundary/unrelated/Width16 | 10000 | 10516.5/9741 | -7.37% | 14459/13500 | 14896/13937.5 |
| Boundary/unrelated/Width32 | 5000 | 20458.5/18920 | -7.52% | 25958/23854.5 | 26896/24666.5 |
| Boundary/unrelated/Width64 | 2000 | 39992/36993.5 | -7.50% | 49416.5/45520.5 | 50854/47854 |
| Boundary/zero/Width16 | 100000 | 504.5/510.35 | +1.16% | 542/542 | 604.5/625 |
| Boundary/zero/Width32 | 100000 | 684.5/697.1 | +1.84% | 729/750 | 792/792 |
| Boundary/zero/Width64 | 100000 | 1053.5/1065 | +1.09% | 1125/1125 | 1167/1167 |
| Repeated/alternating/100 | 10000 | 10608.5/10211 | -3.75% | 19146/17729.5 | 19458/18270.5 |
| Repeated/alternating/15 | 20000 | 2966.5/2687.5 | -9.41% | 5021/4771.5 | 5167/4917 |
| Repeated/alternating/5 | 50000 | 1828/1677.5 | -8.23% | 3166.5/2917 | 3334/3062.5 |
| Repeated/identical/100 | 5000 | 16813/14862.5 | -11.60% | 19479/16458 | 20000/16770.5 |
| Repeated/identical/15 | 20000 | 4075/3657 | -10.26% | 5229/4791.5 | 5416.5/4917 |
| Repeated/identical/5 | 50000 | 2450.5/2176.5 | -11.18% | 3625.5/3291.5 | 3771/3520.5 |
| Repeated/partial/100 | 5000 | 24775.5/23619 | -4.67% | 34896/33104.5 | 35667/33979 |
| Repeated/partial/15 | 20000 | 6904.5/6404 | -7.25% | 10583/9833.5 | 11000/10229.5 |
| Repeated/partial/5 | 20000 | 3727/3416 | -8.34% | 5917/5292 | 6375/5625 |
| Repeated/rotate/100 | 10000 | 13803.5/12852.5 | -6.89% | 25000/22375 | 25250.5/22792 |
| Repeated/rotate/15 | 20000 | 4858.5/4590 | -5.53% | 10187.5/9583 | 10458.5/9792 |
| Repeated/rotate/5 | 20000 | 2929.5/2691.5 | -8.12% | 5229.5/5083.5 | 5583.5/5208.5 |
| Repeated/unrelated/100 | 2000 | 58625.5/55298 | -5.68% | 67396.5/63250 | 71270.5/66396 |
| Repeated/unrelated/15 | 10000 | 9894.5/9144 | -7.59% | 14125/13229.5 | 14541.5/13646 |
| Repeated/unrelated/5 | 20000 | 4076.5/3729.5 | -8.51% | 7395.5/6645.5 | 7875/6958 |

See [audit scripts and raw evidence](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/release-main-audit-20261207/README.md). No production source changes or optimization experiments were made.

The [early-miss localization follow-up](production-miss-localization.md) independently reproduces zero/1 slowing across f6e355f4 versus its immediate parent. Exact placement-level attribution remains unresolved; a frame-splitting prototype does not remove it and is not adopted.

The [2026-12-08 correction](production-miss-cause.md) skips redundant resets of uninitialized node caches. It is measured separately against frozen main, its parent and the current accepted checkpoint; the release/main numbers above remain unchanged historical inputs.
