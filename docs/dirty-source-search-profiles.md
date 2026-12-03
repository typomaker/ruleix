# Dirty source Search delay profiles

Four ABBA diagnostic runs compare registry V1 08c5e80 against dirty binding
V2 a091151. They exclude the later equality class certificate candidate.
Darwin/arm64 Apple M1 Max, Go 1.27.3, GOMAXPROCS=4; 5M production-shaped
constraints, patch16 changed, three readers, 1,000 writes at 25ms. Both source
revisions use `experiments/resource-updates/search-delay/prepare.py` with
`--writer-cpu-labels`. The helper primes 32 updates before profiling; diagnostic
tracing, labels and CPU sampling perturb timing. These measurements do not
replace the ordinary-binary controls or establish broad acceptance.

Instrumented source/binary manifests are in
`/tmp/ruleix-dirty-equality/profile-before/` and `profile-after/`; smoke traces
from real ordered-update and public Search integration tests verify required
Search, publication, interning, class and execution-metadata regions. Runs,
CPU/allocation profiles, traces and parsed phases are under that directory's
`profiles/{0-before,1-after,2-after,3-before}`. The runner is
`/tmp/profile-ruleix-dirty-equality.py`. All timed runs finish before analysis;
no local builds, tests or analyzers overlap them. External VM load stays active.

| Diagnostic run | Search p99 ms | Publication p50 ms | Class stage p50 ms | Slowest 1% mean total ms | Mean RLock interval ms | RLock Runnable ms | RLock parked ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 0 before | 19.590 | 0.350 | 0.070 | 27.860 | 18.921 | 15.542 | 3.375 |
| 1 after | 22.228 | 0.355 | 0.072 | 28.215 | 19.869 | 15.412 | 4.455 |
| 2 after | 26.394 | 0.362 | 0.073 | 32.880 | 21.953 | 15.809 | 6.138 |
| 3 before | 22.979 | 0.356 | 0.071 | 28.502 | 20.310 | 17.587 | 2.719 |

The RLock interval accounts for 66.8–71.3% of the slowest 1% calls' wall time.
It includes both parked synchronization and runnable-to-running delay: it is
not a measurement of writer hold. New readers can block while a writer waits
for existing readers, before publication begins. In this slow subset, measured
publication overlap averages only about half a millisecond; wake-up scheduling
and ongoing readers matter far more than that isolated overlap.

Runnable means the Go scheduler considers the goroutine eligible for execution.
Running is also a wall-time state, not measured physical CPU time. GC assist and
STW intervals are overlapping labels and must not be added as independent causes.
The analyzer requires complete state coverage inside each Search/lock region.
These observations localize the large delay but do not conclusively attribute
the candidate's entire p99 difference to one implementation change or OS cause.

Allocation deltas subtract the pre-window profile, excluding fixture construction.
The first after run attributes about 98.7% of sampled allocation to Search and
about 1.3% to Upsert. Roaring array unions, array-to-bitmap conversion and container
clones dominate. CPU profiles also show unions and validation plus substantial
runtime allocation/scanning/synchronization activity. Sparse writer CPU samples
must not be treated as precise microsecond stage attribution; trace publication
and class intervals provide the direct wall-time measurements.

Class compilation alone consumes about 70–73 us per publication in these traces.
Its dependency certificate is therefore a justified reduction in actual common
publication work, but cannot by itself explain or remove 15–18 ms of post-wake
runnable delay. The candidate must still pass independent Search gates. Further
work must address both publication dependencies and reader execution/scheduling
cost without retaining a full Index copy or weakening whole-batch consistency.
