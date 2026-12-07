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

See [reproduction and raw data](experiments/release-main-20261207/README.md). Exact source/fixture/binary identities, all measurements, independent confirmation and sampling metadata are preserved. The private dump and executable binaries are excluded.
