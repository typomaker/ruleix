# Independent Search and memory controls

This supplements [the contention report](upsert-contention.md). Baseline is
85e2b96; candidate is that revision plus the archived fingerprint patch.
Apple M1 Max, Go 1.27.3, GOMAXPROCS=1. Three interleaved runs per revision:
lookup/candidate/candidate/lookup/lookup/candidate. No writer runs during Search.
Use `experiments/upsert-contention/controls.py` with the two compiled binaries;
all selectors, durations and memory fixtures are recorded there. Search cases
run for 200ms. Values below are medians, with unchanged allocs/op in all Search
cases. Small timing differences require repeat investigation before attributing
them to code; these three-sample controls do not establish equivalence or an SLA.

| Public Search case | Lookup ns/op | Candidate ns/op | Lookup allocs/op | Candidate allocs/op |
| --- | ---: | ---: | ---: | ---: |
| CompactPublicSearch/one | 802.7 | 823.7 | 8 | 8 |
| CompactPublicSearch/eight | 1236.0 | 1225.0 | 9 | 9 |
| CompactPublicSearch/broad | 248709.0 | 244683.0 | 26 | 26 |
| CompactPublicSearch/shuffled | 230098.0 | 233534.0 | 25 | 25 |
| PublicSearch/equality/1 | 228.5 | 229.6 | 0 | 0 |
| PublicSearch/equality/16 | 6580.0 | 6544.0 | 26 | 26 |
| PublicSearch/equality/100 | 34844.0 | 34547.0 | 80 | 80 |
| PublicSearch/ordered/1 | 4754.0 | 4815.0 | 2 | 2 |
| PublicSearch/ordered/16 | 77229.0 | 77060.0 | 51 | 51 |
| PublicSearch/ordered/100 | 468406.0 | 470221.0 | 236 | 236 |
| PublicSearch/between/1 | 11843.0 | 11785.0 | 4 | 4 |
| PublicSearch/between/16 | 1591568.0 | 1613673.0 | 112 | 112 |
| PublicSearch/between/100 | 4292240.0 | 4345855.0 | 277 | 277 |
| PublicSearch/composite/1 | 12235.0 | 12433.0 | 8 | 8 |
| PublicSearch/composite/16 | 1552875.0 | 1562031.0 | 152 | 152 |
| PublicSearch/composite/100 | 4146376.0 | 4200334.0 | 1491 | 1491 |
| PublicSearch/exclusion/1 | 1162.0 | 1163.0 | 11 | 11 |
| PublicSearch/exclusion/16 | 16762.0 | 16882.0 | 99 | 99 |
| PublicSearch/exclusion/100 | 75514.0 | 74195.0 | 312 | 312 |
| PublicSearch/lossy/1 | 10003.0 | 10099.0 | 8 | 8 |
| PublicSearch/lossy/16 | 1525035.0 | 1523445.0 | 133 | 133 |
| PublicSearch/lossy/100 | 3839231.0 | 3801848.0 | 751 | 751 |

Memory controls, median bytes:

| Control | Lookup | Candidate |
| --- | ---: | ---: |
| Retained / retained-B/index | 255160 | 255160 |
| RefreshPeak / peak-extra-B/refresh | 167264 | 180792 |
| CompactRefreshPeak / peak-extra-B/refresh | 2686256 | 2693224 |

Retained heap uses two GCs and five live 4,096-ID indexes. The identical retained
result is consistent with the temporary cache lifetime; source inspection also
confirms no cache references are published into Index or search wrappers.
Peak probes sample a sixteen-ID patch in 65,536 IDs with ordinary and unique
compact interval schemas. Extra peak increases by 13,528 and 6,968 bytes,
respectively. They measure temporary metadata, not a second index copy, and do
not establish bounds for arbitrary schemas. Timings from peak sampling are not
latency results. Unchanged Search allocation counts and the existing correctness,
Lossy, alias and race tests complement these controls.

## Longer recheck of apparent timing differences

The initial small slowdowns were repeated with six interleaved one-second
samples per revision, using `experiments/upsert-contention/repeat-search.py`.
The same M1 Max/Go 1.27.3/GOMAXPROCS=1 binaries and fixture selectors were used,
with no concurrent compiler, tests or profiler. The script calculates a two-sided
exact permutation rank-sum p-value from all 924 six/six label assignments,
including tied ranks. It is an exploratory check, not an equivalence test.

| Case | Lookup ns/op | Candidate ns/op | Change | Rank-sum p |
| --- | ---: | ---: | ---: | ---: |
| CompactPublicSearch/one | 816.1 | 812.0 | -0.50% | 0.310 |
| CompactPublicSearch/shuffled | 231439.0 | 230027.5 | -0.61% | 0.065 |
| PublicSearch/between/16 | 1622921.0 | 1627227.5 | +0.27% | 0.485 |
| PublicSearch/composite/1 | 12444.0 | 12473.5 | +0.24% | 0.818 |
| PublicSearch/composite/100 | 4194476.0 | 4192107.5 | -0.06% | 0.818 |

The apparent slowdowns did not reproduce at the 0.05 threshold. All these
Search allocation counts remain equal. No Search regression is established by
these controls; this does not prove that every possible query has identical
performance. The source change is limited to update preparation and adds no
fields or work to Search, Local, shared contexts or published index state.
The six-schema/batch and compact controls above provide broader measured
coverage alongside the focused recheck.
