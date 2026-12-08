# Stable release versus current corrected source

## Scope and fixed method

The owner requested Search latency with/without matches, first Build and rebuild
latency, sampled peak memory and memory retained afterward. This is reporting
only; it does not resume the paused optimization campaign or change source.

- Latest stable remote tag verified on 2026-12-08: v0.10.1, a859f9d1.
- Current corrected source and common public harness: 5dd2ad0b.
- Git snapshots exclude unrelated staged/local changes; source/fixture/binary
  hashes are retained. The current branch need not be main.
- Original private production dump: 96,630 rows, 1,447 IDs. SHA256:
  ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472.
- Apple M1 Max, Go 1.27.3 darwin/arm64, GOMAXPROCS=1, GOGC=100.
- Six interleaved process samples per binary, A/B/B/A/A/B twice, serialized by
  the shared exclusive nonblocking benchmark lock. No heavy runs overlap.
- Search uses public Index.Search with one request context per call. The same
  106 cohorts/patterns/boundaries include hits, early misses and empty final
  intersections. Mean/p99/p99.9 and allocation results stay separate.
- Search calibration targets 150 ms/case with a 100,000-call cap and identical
  counts on both binaries. Fresh/100 generates distinct requests; finite short
  prefixes reuse a deterministic bank. These are stress distributions over
  production data, not measured production request frequencies.
- Build timing runs without memory observers or RSS samplers. Every sample is
  a fresh process with one target Build, separate from input/schema loading.
- Cold builds once. Warm rebuild reuses the builder with the old index alive
  and no intervening forced GC; clean rebuild first runs two GCs. The old index
  stays alive until the target Build finishes in both rebuild modes.
- Memory uses separate processes with nominal 1 ms heap and 5 ms RSS sampling.
  After construction, release the old index and collect twice; keep one current
  index, the reusable builder and input alive. Report observed peaks, absolute
  process figures and input-baseline-subtracted deltas distinctly.

## Search results

Times are microseconds per public Search call, not per condition. Mean is the
median process ns/op from the common harness; it includes destination resets
and per-call timing bookkeeping. Per-request p99/p99.9 use the same clocks on
both versions. Input generation, Build and output allocation are outside timing.
Tiny/medium/broad names describe anchor posting counts, not guaranteed final
matches. Repeated identical is a pure-hit control (zero empty offers in scalar
verification); its width-one prefix equals Repeated mixed/1. Fresh mixed is a
mixture: in the 128-request verification prefix, 1,044/12,800 conditions match.
This census is not a measurement of live traffic or the full timing run.

| Case | Release mean us | Corrected mean us | Mean delta | p99 release/current us | p99.9 release/current us | B/allocs release -> current |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Boundary/alternating/Width16 | 3.211 | 2.788 | -13.16% | 5.417/4.771 | 5.604/4.917 | 0/0 -> 0/0 |
| Boundary/alternating/Width32 | 4.517 | 4.191 | -7.23% | 8.979/8.312 | 9.167/8.562 | 0/0 -> 0/0 |
| Boundary/alternating/Width64 | 7.724 | 7.356 | -4.76% | 14.562/13.209 | 16.438/18.000 | 0/0 -> 0/0 |
| Boundary/broad/Width16 | 4.226 | 3.584 | -15.17% | 5.812/5.333 | 6.521/5.604 | 0/0 -> 0/0 |
| Boundary/broad/Width32 | 6.707 | 5.732 | -14.54% | 10.125/8.438 | 10.438/8.917 | 0/0 -> 0/0 |
| Boundary/broad/Width64 | 11.393 | 10.286 | -9.71% | 17.334/14.501 | 24.750/19.000 | 0/0 -> 0/0 |
| Boundary/identical/Width16 | 4.279 | 3.538 | -17.32% | 5.375/4.563 | 5.500/4.688 | 0/0 -> 0/0 |
| Boundary/identical/Width32 | 6.881 | 5.465 | -20.58% | 8.188/6.646 | 12.646/10.021 | 0/0 -> 0/0 |
| Boundary/identical/Width64 | 11.706 | 9.083 | -22.41% | 13.584/10.521 | 22.146/16.146 | 0/0 -> 0/0 |
| Boundary/intersectzero/Width16 | 1.284 | 0.993 | -22.70% | 1.375/1.105 | 1.459/1.230 | 0/0 -> 0/0 |
| Boundary/intersectzero/Width32 | 1.845 | 1.321 | -28.35% | 1.958/1.417 | 2.062/1.500 | 0/0 -> 0/0 |
| Boundary/intersectzero/Width64 | 2.971 | 2.034 | -31.57% | 3.125/2.125 | 3.271/2.229 | 0/0 -> 0/0 |
| Boundary/medium/Width16 | 4.131 | 3.596 | -12.95% | 5.542/5.083 | 5.813/5.292 | 0/0 -> 0/0 |
| Boundary/medium/Width32 | 5.715 | 5.107 | -10.65% | 8.375/6.812 | 8.791/7.125 | 0/0 -> 0/0 |
| Boundary/medium/Width64 | 9.618 | 8.492 | -11.70% | 12.354/10.584 | 19.291/16.209 | 0/0 -> 0/0 |
| Boundary/mixed/Width16 | 4.054 | 3.498 | -13.71% | 6.875/6.458 | 7.021/6.583 | 0/0 -> 0/0 |
| Boundary/mixed/Width32 | 5.572 | 4.946 | -11.24% | 10.979/9.688 | 11.146/10.084 | 0/0 -> 0/0 |
| Boundary/mixed/Width64 | 9.159 | 8.144 | -11.09% | 18.187/15.209 | 20.667/17.084 | 0/0 -> 0/0 |
| Boundary/partial/Width16 | 7.417 | 6.731 | -9.24% | 11.958/11.021 | 15.708/12.563 | 0/0 -> 0/0 |
| Boundary/partial/Width32 | 11.395 | 10.725 | -5.88% | 18.105/16.730 | 26.729/19.271 | 0/0 -> 0/0 |
| Boundary/partial/Width64 | 18.822 | 17.378 | -7.67% | 28.479/25.355 | 41.729/35.250 | 0/0 -> 0/0 |
| Boundary/rotate/Width16 | 5.114 | 4.809 | -5.96% | 10.834/10.104 | 11.062/10.438 | 0/0 -> 0/0 |
| Boundary/rotate/Width32 | 7.421 | 6.924 | -6.70% | 15.041/13.896 | 16.688/14.916 | 0/0 -> 0/0 |
| Boundary/rotate/Width64 | 10.646 | 9.784 | -8.10% | 20.041/18.104 | 21.562/19.312 | 0/0 -> 0/0 |
| Boundary/slotzero/Width16 | 0.562 | 0.469 | -16.44% | 0.605/0.500 | 0.709/0.584 | 0/0 -> 0/0 |
| Boundary/slotzero/Width32 | 0.728 | 0.631 | -13.34% | 0.750/0.708 | 0.875/0.750 | 0/0 -> 0/0 |
| Boundary/slotzero/Width64 | 1.056 | 0.945 | -10.48% | 1.125/1.000 | 1.167/1.062 | 0/0 -> 0/0 |
| Boundary/storezero/Width16 | 0.569 | 0.483 | -15.07% | 0.625/0.500 | 0.709/0.605 | 0/0 -> 0/0 |
| Boundary/storezero/Width32 | 0.755 | 0.664 | -12.11% | 0.792/0.709 | 0.875/0.791 | 0/0 -> 0/0 |
| Boundary/storezero/Width64 | 1.127 | 1.032 | -8.34% | 1.167/1.084 | 1.250/1.166 | 0/0 -> 0/0 |
| Boundary/tiny/Width16 | 2.450 | 2.006 | -18.13% | 3.250/2.625 | 3.626/2.751 | 0/0 -> 0/0 |
| Boundary/tiny/Width32 | 3.163 | 2.755 | -12.90% | 3.917/3.354 | 4.062/3.479 | 0/0 -> 0/0 |
| Boundary/tiny/Width64 | 5.024 | 4.546 | -9.50% | 6.812/5.688 | 7.021/5.875 | 0/0 -> 0/0 |
| Boundary/unrelated/Width16 | 10.601 | 9.617 | -9.29% | 14.729/13.334 | 21.750/17.667 | 0/0 -> 0/0 |
| Boundary/unrelated/Width32 | 20.850 | 18.756 | -10.04% | 28.854/25.750 | 40.020/38.875 | 0/0 -> 0/0 |
| Boundary/unrelated/Width64 | 39.600 | 35.178 | -11.17% | 48.980/43.062 | 56.042/50.875 | 0/0 -> 0/0 |
| Boundary/zero/Width16 | 0.521 | 0.425 | -18.30% | 0.542/0.459 | 0.625/0.542 | 0/0 -> 0/0 |
| Boundary/zero/Width32 | 0.705 | 0.609 | -13.61% | 0.750/0.625 | 0.812/0.709 | 0/0 -> 0/0 |
| Boundary/zero/Width64 | 1.075 | 0.974 | -9.41% | 1.125/1.020 | 1.167/1.083 | 0/0 -> 0/0 |
| Fresh/broad/100 | 18.329 | 17.088 | -6.77% | 27.145/24.792 | 73.708/62.855 | 2/0 -> 2/0 |
| Fresh/intersectzero/100 | 4.225 | 2.816 | -33.35% | 4.438/2.958 | 5.542/3.688 | 0/0 -> 0/0 |
| Fresh/medium/100 | 15.902 | 14.594 | -8.23% | 22.083/19.354 | 32.166/30.646 | 0/0 -> 0/0 |
| Fresh/mixed/100 | 14.678 | 13.750 | -6.33% | 26.000/23.688 | 32.646/33.375 | 0/0 -> 0/0 |
| Fresh/slotzero/100 | 1.442 | 1.315 | -8.81% | 1.562/1.375 | 2.604/2.021 | 0/0 -> 0/0 |
| Fresh/storezero/100 | 1.562 | 1.446 | -7.40% | 1.688/1.542 | 2.375/2.000 | 0/0 -> 0/0 |
| Fresh/tiny/100 | 9.531 | 9.005 | -5.52% | 13.312/11.751 | 21.812/19.396 | 0/0 -> 0/0 |
| Fresh/zero/100 | 1.488 | 1.393 | -6.45% | 1.542/1.479 | 2.021/2.125 | 0/0 -> 0/0 |
| Repeated/alternating/100 | 10.992 | 10.097 | -8.14% | 19.645/17.730 | 22.042/19.480 | 0/0 -> 0/0 |
| Repeated/alternating/15 | 2.962 | 2.605 | -12.07% | 4.958/4.688 | 5.271/4.854 | 0/0 -> 0/0 |
| Repeated/alternating/5 | 1.819 | 1.546 | -15.04% | 3.167/2.626 | 3.396/2.771 | 0/0 -> 0/0 |
| Repeated/broad/1 | 3.137 | 2.628 | -16.21% | 5.563/4.854 | 29.479/22.041 | 933/16 -> 933/16 |
| Repeated/broad/100 | 15.677 | 14.199 | -9.43% | 22.666/19.541 | 32.917/28.375 | 0/0 -> 0/0 |
| Repeated/broad/15 | 4.064 | 3.353 | -17.49% | 5.500/4.979 | 5.875/5.250 | 0/0 -> 0/0 |
| Repeated/broad/5 | 2.705 | 2.232 | -17.52% | 3.334/2.750 | 3.625/3.104 | 0/0 -> 0/0 |
| Repeated/identical/100 | 16.931 | 13.390 | -20.91% | 21.562/16.459 | 33.292/26.291 | 0/0 -> 0/0 |
| Repeated/identical/15 | 4.041 | 3.264 | -19.23% | 5.083/4.291 | 5.250/4.417 | 0/0 -> 0/0 |
| Repeated/identical/5 | 2.433 | 2.069 | -14.94% | 3.500/3.062 | 3.833/3.375 | 0/0 -> 0/0 |
| Repeated/intersectzero/1 | 1.840 | 1.706 | -7.26% | 4.083/3.792 | 27.042/27.291 | 762/9 -> 762/9 |
| Repeated/intersectzero/100 | 4.272 | 2.840 | -33.53% | 4.417/2.917 | 4.875/3.084 | 0/0 -> 0/0 |
| Repeated/intersectzero/15 | 1.168 | 0.881 | -24.53% | 1.270/1.000 | 1.334/1.042 | 0/0 -> 0/0 |
| Repeated/intersectzero/5 | 0.801 | 0.704 | -12.14% | 0.917/0.833 | 1.000/0.916 | 0/0 -> 0/0 |
| Repeated/medium/1 | 2.066 | 1.903 | -7.89% | 4.062/3.792 | 27.459/27.146 | 752/9 -> 752/9 |
| Repeated/medium/100 | 13.383 | 11.836 | -11.56% | 18.021/15.229 | 27.666/27.479 | 0/0 -> 0/0 |
| Repeated/medium/15 | 4.048 | 3.273 | -19.12% | 5.396/4.708 | 5.729/5.000 | 0/0 -> 0/0 |
| Repeated/medium/5 | 2.526 | 2.128 | -15.74% | 3.083/2.771 | 3.501/3.167 | 0/0 -> 0/0 |
| Repeated/mixed/1 | 2.228 | 2.033 | -8.75% | 4.708/4.812 | 28.687/28.041 | 783/10 -> 783/10 |
| Repeated/mixed/100 | 12.470 | 11.287 | -9.48% | 23.229/20.125 | 27.479/22.105 | 0/0 -> 0/0 |
| Repeated/mixed/15 | 3.862 | 3.241 | -16.08% | 6.625/6.062 | 6.729/6.250 | 0/0 -> 0/0 |
| Repeated/mixed/5 | 2.738 | 2.197 | -19.76% | 4.271/3.500 | 4.458/3.667 | 0/0 -> 0/0 |
| Repeated/partial/100 | 25.293 | 23.672 | -6.41% | 36.354/33.583 | 47.542/46.083 | 0/0 -> 0/0 |
| Repeated/partial/15 | 6.845 | 6.253 | -8.65% | 10.458/9.479 | 11.041/10.062 | 0/0 -> 0/0 |
| Repeated/partial/5 | 3.720 | 3.297 | -11.37% | 5.812/4.937 | 5.979/5.271 | 0/0 -> 0/0 |
| Repeated/rotate/100 | 14.271 | 12.999 | -8.91% | 25.666/22.625 | 30.104/27.791 | 0/0 -> 0/0 |
| Repeated/rotate/15 | 4.865 | 4.593 | -5.59% | 10.104/9.521 | 10.416/9.833 | 0/0 -> 0/0 |
| Repeated/rotate/5 | 2.917 | 2.602 | -10.81% | 5.250/4.916 | 5.354/5.104 | 0/0 -> 0/0 |
| Repeated/slotzero/1 | 0.427 | 0.342 | -19.95% | 0.500/0.416 | 0.542/0.459 | 0/0 -> 0/0 |
| Repeated/slotzero/100 | 1.421 | 1.313 | -7.63% | 1.459/1.375 | 1.542/1.417 | 0/0 -> 0/0 |
| Repeated/slotzero/15 | 0.767 | 0.673 | -12.19% | 0.812/0.709 | 0.896/0.792 | 0/0 -> 0/0 |
| Repeated/slotzero/5 | 0.485 | 0.398 | -17.92% | 0.541/0.417 | 0.605/0.542 | 0/0 -> 0/0 |
| Repeated/storezero/1 | 0.388 | 0.303 | -21.89% | 0.417/0.333 | 0.479/0.375 | 0/0 -> 0/0 |
| Repeated/storezero/100 | 1.550 | 1.448 | -6.55% | 1.584/1.500 | 1.667/1.583 | 0/0 -> 0/0 |
| Repeated/storezero/15 | 0.855 | 0.768 | -10.19% | 0.917/0.833 | 1.000/0.917 | 0/0 -> 0/0 |
| Repeated/storezero/5 | 0.488 | 0.406 | -16.92% | 0.500/0.458 | 0.605/0.542 | 0/0 -> 0/0 |
| Repeated/tiny/1 | 1.779 | 1.673 | -5.93% | 3.521/3.521 | 27.145/27.104 | 736/8 -> 736/8 |
| Repeated/tiny/100 | 7.186 | 6.545 | -8.91% | 9.166/8.084 | 13.333/13.084 | 0/0 -> 0/0 |
| Repeated/tiny/15 | 2.314 | 1.866 | -19.38% | 3.125/2.521 | 3.250/2.729 | 0/0 -> 0/0 |
| Repeated/tiny/5 | 1.742 | 1.376 | -21.01% | 2.209/1.667 | 2.438/1.833 | 0/0 -> 0/0 |
| Repeated/unrelated/100 | 58.309 | 51.782 | -11.19% | 67.376/59.750 | 72.812/70.355 | 0/0 -> 0/0 |
| Repeated/unrelated/15 | 9.896 | 8.972 | -9.35% | 14.208/12.812 | 18.688/17.354 | 0/0 -> 0/0 |
| Repeated/unrelated/5 | 3.990 | 3.507 | -12.08% | 7.062/6.083 | 7.417/6.417 | 0/0 -> 0/0 |
| Repeated/zero/1 | 0.302 | 0.204 | -32.34% | 0.333/0.209 | 0.396/0.271 | 0/0 -> 0/0 |
| Repeated/zero/100 | 1.496 | 1.389 | -7.12% | 1.542/1.417 | 1.708/1.542 | 0/0 -> 0/0 |
| Repeated/zero/15 | 0.440 | 0.349 | -20.61% | 0.459/0.375 | 0.542/0.459 | 0/0 -> 0/0 |
| Repeated/zero/5 | 0.339 | 0.246 | -27.58% | 0.375/0.250 | 0.459/0.334 | 0/0 -> 0/0 |
| Range/activity/Width1 | 1.626 | 1.504 | -7.53% | 3.542/3.333 | 27.688/26.938 | 593/6 -> 593/6 |
| Range/activity/Width100 | 10.006 | 9.680 | -3.26% | 17.438/17.084 | 21.334/18.416 | 0/0 -> 0/0 |
| Range/activity/Width15 | 2.987 | 2.724 | -8.79% | 4.479/4.125 | 4.604/4.375 | 0/0 -> 0/0 |
| Range/activity/Width5 | 2.094 | 1.884 | -10.01% | 3.334/3.124 | 3.521/3.438 | 0/0 -> 0/0 |
| Range/mixed/Width1 | 1.853 | 1.665 | -10.17% | 3.771/3.479 | 25.521/10.896 | 593/6 -> 593/6 |
| Range/mixed/Width100 | 12.098 | 11.125 | -8.05% | 22.583/19.813 | 26.062/22.229 | 0/0 -> 0/0 |
| Range/mixed/Width15 | 3.729 | 3.292 | -11.74% | 6.312/5.958 | 6.521/6.146 | 0/0 -> 0/0 |
| Range/mixed/Width5 | 2.594 | 2.239 | -13.67% | 3.978/3.604 | 4.083/3.729 | 0/0 -> 0/0 |
| Range/slot/Width1 | 1.829 | 1.619 | -11.51% | 3.646/3.354 | 19.146/26.938 | 593/6 -> 593/6 |
| Range/slot/Width100 | 11.040 | 10.608 | -3.91% | 19.625/19.041 | 25.959/22.459 | 0/0 -> 0/0 |
| Range/slot/Width15 | 3.381 | 3.104 | -8.18% | 5.187/4.958 | 5.271/5.125 | 0/0 -> 0/0 |
| Range/slot/Width5 | 2.467 | 2.109 | -14.51% | 3.792/3.501 | 4.125/3.604 | 0/0 -> 0/0 |

All 106 median process means are lower in this run (improvements from 3.26%
to 33.53%). No timed B/op or allocs/op increase is observed. No initial
or independent-confirmation latency metric is flagged slower by the exploratory
rank test. The largest initial p99.9 increase, SlotTime rejection/1 +40.70%,
is -0.31% in the new independent series; it does not reproduce at that scale.
Smaller unresolved positive tails remain in the full matrix; this is not a
universal regression-free guarantee.

## Independent checks of apparent slowdowns

All initial means above +1%, p99.9 above +10% and exploratory slower latency
flags receive a separate interleaved comparison. Fresh cases use 50,000 calls;
Repeated/range cases use 100,000. Initial samples remain above and are never
pooled with confirmation. Rank tests are exploratory, without multiplicity
adjustment; non-significance does not establish equivalence.

| Case | Unit | Initial delta | Independent baseline/current | Independent delta | Rank p |
| --- | --- | ---: | ---: | ---: | ---: |
| Range/slot/Width1 | ns/op | -11.51% | 1772.5/1597.5 | -9.87% | 0.0022 |
| Range/slot/Width1 | p99-ns/request | -8.00% | 3520.5/3291.5 | -6.50% | 0.0087 |
| Range/slot/Width1 | p99.9-ns/request | +40.70% | 26750/26667 | -0.31% | 0.8506 |

## Build and rebuild speed

One uninstrumented target Build per fresh process; input decoding and schema/
builder construction are excluded. Rebuild uses the same reusable builder and
same rows/IDs, with the old index kept alive through construction. These are
full Build operations, not incremental updates. No heap/RSS observer runs in
these timing processes. Median and min-max cover six samples per version.

| Scenario | Release ms | Current ms | Delta | Release/current min-max ms | Rank p |
| --- | ---: | ---: | ---: | ---: | ---: |
| cold | 152.542 | 152.439 | -0.07% | 150.03–156.58 / 151.72–163.69 | 0.5887 |
| warm-rebuild | 153.656 | 150.423 | -2.10% | 147.37–158.98 / 148.50–157.79 | 0.8182 |
| clean-rebuild | 149.877 | 153.200 | +2.22% | 148.53–161.28 / 149.31–159.66 | 0.5887 |

Build deltas change direction between scenarios; none is statistically resolved
in these six-sample comparisons. This is not a proof of identical performance.
All timed Build stages report zero GC cycles.

## Build and rebuild memory

MB means 1,000,000 bytes. Input baseline is about 18.05 MB and includes loaded
rows/IDs, schema, builder and observer. Incremental heap is above that baseline;
it is not whole-process memory. Retained increments include one current index
and the reusable builder. The old index reference is released after construction,
then two GCs run. Shared input and builder-held state remain alive.

Warm-rebuild includes uncollected first-build temporaries; clean-rebuild runs
two GCs before the target build. Both keep the old index alive until the new
one finishes. No GC occurs during these observed build stages; the end-of-build
heap sample is included in each peak. Nominal heap sampling is 1 ms; actual
maximum scheduling gaps are recorded. Peaks are observed samples, not a general
guarantee against unsampled short spikes on other workloads.

| Scenario | Peak additional heap release/current MB | Retained additional heap release/current MB | Stage allocated release/current MB |
| --- | ---: | ---: | ---: |
| cold | 10.2884/10.2886 | 2.7373/2.7373 | 10.2879/10.2881 |
| warm-rebuild | 14.4594/14.4598 | 2.5692/2.5690 | 4.1711/4.1713 |
| clean-rebuild | 6.9087/6.9089 | 2.5690/2.5691 | 4.1715/4.1717 |

| Scenario | Absolute peak Go heap release/current MB | Heap at return before GC release/current MB | Absolute post-GC heap release/current MB |
| --- | ---: | ---: | ---: |
| cold | 28.3349/28.3352 | 28.3346/28.3349 | 20.7837/20.7838 |
| warm-rebuild | 32.5059/32.5064 | 32.5056/32.5061 | 20.6157/20.6155 |
| clean-rebuild | 24.9553/24.9554 | 24.9548/24.9551 | 20.6155/20.6155 |

RSS covers the entire process, including input, code and resident runtime pages.
It is sampled externally at nominal 5 ms, with a 40 ms post-GC window. Go GC
does not make RSS equal to live Go heap. Process medians vary in both directions
and ranges overlap; do not infer a precise index-memory change from RSS alone.

| Scenario | Peak RSS release/current MB | RSS after GC release/current MB | Peak RSS ranges release/current MB |
| --- | ---: | ---: | ---: |
| cold | 64.41/60.05 | 64.67/60.30 | 59.20–70.21 / 56.72–70.60 |
| warm-rebuild | 62.07/67.70 | 62.19/67.85 | 57.05–76.46 / 57.52–70.89 |
| clean-rebuild | 58.29/60.01 | 58.31/60.03 | 56.89–64.32 / 57.13–70.89 |

Raw RSS exit observations of zero (14) are preserved; derived post-GC RSS uses the last positive retained-stage observation. No latency or Go-heap sample is excluded.

## Evidence

[Reproduction scripts, source identities and every sample](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/release-fixed-20261208/README.md). Production source, the private dump and unrelated user changes are not committed by this reporting task.

The [Build heap ownership audit](build-heap-buffer-audit.md) attributes the corrected source allocation sites and ranks reservation fixes and buffer reuse candidates; it does not change the measured production code.
