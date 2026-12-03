# Stable equality handle layout certificates

An ordinary exact Upsert can change posting contents without changing dictionary
keys or their positions. Its read-only plan now certifies that every changed
entry existed, survives, retains its logical handle, and resolves to its original
physical offset. The owner must have matching precision and exactly one live
handle per dictionary set. A valid attached inverse cache and policy-free
preparation are required. If a later leaf invalidates that cache, all certificates
are discarded. Certificates are temporary writer-call metadata.

Handle preflight skips certified equality/Not components; their directory needs
no retirement, reservation, movement or free-list compaction. At the measured
certificate checkpoint, insertion and erasure retained complete preflight;
[prepared handle deltas](equality-handle-deltas.md) extend that implementation.
Missing inverse columns, fitting and inconsistent handles retain full preflight. Search still observes an entire batch under
the common RWMutex. This does not move mutation outside that lock or introduce
resource locks. It removes one global dependency for layout-preserving updates;
global compiler dependencies remain unfinished.

Focused tests and complete functional tests pass (13.787s, root statement
coverage 94.2%); lint reports zero issues. Full race passes (175.526s). Combined changed executable-line coverage is
172/177 (97.18%); diff checks and the 500-line limit pass.
Equality bitmap-directory measurements use previous frozen binaries and must
not be attributed to certificates. The certificate measurements below exclude
the later numeric handle-delta implementation.

## Frozen certificate-only measurements

Three interleaved 5M/patch16 changed probes (GOMAXPROCS=4, three readers,
100 writes at 100ms) compare the directory-only candidate recorded in
[its metadata](experiments/resource-updates/equality-bitmap-directory/metadata.json)
with commit 1b836f320bf038c5f7648d202b6c5a7dd079eca8. Hold p50 is
0.4260/0.3686ms and p99 0.5571/0.4997ms. Writer wait p50 is
3.277/3.604ms; total Upsert p50 is 4.850/5.243ms. Shorter hold alone
does not prove a complete Search latency improvement. Probe Search p50 is
5.636ms on both sides, p99 8.913/9.699ms and p999 29.360/29.884ms.
These adverse probe tails remain open signals, not accepted regressions.
Normal public controls (three interleaved pairs, 1,000 writes at 25ms) report
Search p50 5.767/5.636ms, p99 19.399/16.777ms, p999 31.982/31.457ms,
median per-run maximum 49.092/41.674ms and throughput 488.1/496.8 calls/s.
Observed update rates are 39.64/40.03Hz. Isolated Upsert is 0.9267/0.9142ms,
803,356/795,430 B/op and 2,075/1,984 allocations. Primed idle p50 is 5.505ms
on both sides, p99 9.961/9.175ms, p999 11.272/11.796ms, median maximum
15.754/15.236ms and throughput 516.4/515.4 calls/s. Reader allocation is
4,022,617 B/call on both sides. The adverse idle p999/throughput and probe-tail
signals remain under investigation alongside the earlier extreme-event signal. Probe and normal results are kept separate; the probe-tail signal
is not silently inferred away from the normal comparison.

[Raw samples and source identities](experiments/resource-updates/equality-layout-certificates/)
preserve every completed probe. No local builds/tests/profilers run alongside
timed jobs. External VM workloads remain active; host CPU is sampled separately.
The later handle-delta implementation is excluded from these frozen binaries.
