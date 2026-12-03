# Search during unique-key replacement

The structural handle-delta isolated benchmark demonstrates shorter publication,
but does not measure concurrent Search. This next control uses public Search
against 1M and 5M unique-key indexes, with three readers querying one stable ID.
Every returned result is checked. Existing bounded contention histograms retain
all samples without unbounded per-reader latency arrays.

Each write replaces ID 0's complete constraint set with a new unique key. Writes
are paced at 500ms (2Hz), allowing the parent to sustain the same intended rate
as the candidate. A 500ms idle sample precedes updates. Reported Search latency
includes execution, mutex waiting and scheduling; it is not writer hold time.
Each reader owns its histogram and aggregation happens only after joining.

Compare 1b836f320bf038c5f7648d202b6c5a7dd079eca8 with
3ce0ad1ff67b2b7658e707e584153fa516967aea, using identical benchmark source
in both normal binaries. Completed run: GOMAXPROCS=4, 20 writes per size,
three interleaved process pairs. No local builds/tests/profilers overlap timing.
All samples validate Search results. Apple M1 Max/64GB, macOS arm64,
Go 1.27.3. External VM workloads remained active; sampled host CPU ranges,
source/binary identity, raw samples and medians are in
[the evidence directory](experiments/resource-updates/equality-replacement-search/).
The later fingerprint-overlay implementation is excluded.

| Unique keys | Busy Search calls/s before/after | Median run maximum before/after | Busy p99 before/after | Busy p999 before/after |
| --- | ---: | ---: | ---: | ---: |
| 1M | 10,396,889/11,224,383 | 42.940/2.793ms | 0.543/0.591us | 0.639/0.639us |
| 5M | 6,088,132/11,564,377 | 247.595/3.590ms | 0.543/0.543us | 0.671/0.639us |

Both revisions sustain 2.000 updates/s. Busy and idle Search p50 is 0.167us
on both sides at both sizes. Each histogram retains every sample with at most
3.125% quantization error. Summary maxima are medians of per-run maxima, not
pooled worst cases. At this query throughput the few blocked calls do not enter
p999; the maximum and available Search throughput reveal publication pauses.

Idle calls/s at 1M is 11,036,173/10,763,126 (adverse); at 5M it is
10,664,010/11,400,142. Idle p99 is 0.543us on both sides at both sizes;
p999 is 0.671us at 1M and 0.639us at 5M, also equal across revisions.
The adverse busy 1M p99 and idle throughput remain open signals requiring
reproduction/profiling before acceptance. The major maximum/throughput gains
do not silently waive those gates or prove all Search paths. Full dirty compiler, all-family Search controls,
maintenance and memory gates remain open.

## Reproduction and profiles

Six additional interleaved pairs at 1M preserve equal 2Hz and Search correctness.
Busy p99 samples are before 0.543/0.543/0.503/0.503/0.543/0.503us and after
0.543us in all six runs: median 0.523/0.543us. Busy p999 remains 0.639us equal;
median run maximum is 43.1095/3.823ms and throughput 10.826/11.601M/s.
Idle throughput is 11.953/12.576M/s: its earlier adverse direction does not
reproduce. The small busy p99 shift remains an open signal.

Two ABBA diagnostic pairs collect CPU, allocation and built-in runtime traces
from the same frozen normal binaries. No production timing fields or user regions
are added. Traces include benchmark calibration; the analyzer selects the last
three idle and three busy reader goroutines from their creation stacks and
requires complete, contiguous state coverage through termination. It recognizes
parked Search RWMutex waits from transition stacks and separately measures the
subsequent runnable-to-running delay. These are parked intervals, not complete
Search call quantiles.

Before traces have 60 busy-reader mutex parks each, p50 41.860/41.592ms,
with cumulative 2,518.814/2,499.948ms. After traces have 59/52 parks,
p50 0.033920/0.042368ms, cumulative 2.153/2.654ms; maximum parks are
0.143424/0.173504ms. Runnable-after-mutex maxima are 0.131200/0.147648ms
after, versus 0.096128/0.086848ms before. Reduced publication therefore removes
the large parked waits; the tiny running-call p99 shift cannot be equated to them.

CPU profiles show shared RWMutex reader-counter atomics as the largest Search
cost (22.5%/27.1% of all sampled CPU in the first before/after pair). Timer calls
in the benchmark also take substantial CPU. Local pool acquisition/reset/return
remains measurable even for this one-result path, which consumes no bitmap
scratch. This identifies an avoidable cost to investigate; it does not conclusively
attribute the 20ns histogram shift. Allocation profiles are dominated by initial
fixture construction, so their unfiltered totals must not be called Search
allocation. Ordinary per-update allocation measurements remain separate.

[Reproduction samples](experiments/resource-updates/equality-replacement-search/reproduction/)
and [profile summaries, state data and analyzer](experiments/resource-updates/equality-replacement-search/profiles/)
are retained. The manifest hashes raw CPU/alloc/trace files in the local directory;
binary/source hashes remain in the parent metadata. No Search regression is
accepted or experiment rejected on this incomplete causal attribution.
