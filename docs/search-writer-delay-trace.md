# Search delay during concurrent Upsert

CPU profiles alone do not account for wall time spent parked or runnable.
Two paired execution traces now divide public Search into RLock acquisition
and execution, and the writer into preparation, RWMutex acquisition,
publication and maintenance. These regions exist only in disposable diagnostic
builds, together with CPU/allocation profiling. Production Search is unchanged.

## Diagnostic fixture

M1 Max 64 GiB, darwin/arm64, Go1.27.3, GOMAXPROCS=4, 5M constraints,
patch16 changed, three reader goroutines, 1,000 writes at 25ms arrival spacing.
The no-writer control also lasts 25 seconds. Both prime 32 alternating patch16
replacements and perform two GCs before the observed window. Input stays live;
allocation sampling is 16,384 bytes. Tracing/profiling perturbs scheduling and
these figures are not uninstrumented acceptance measurements.

The candidate is c3c9ecb plus ordered inverse selection and exact handle-plan
reuse. Exact source patch, new production sources and frozen binary hashes are
preserved with the evidence. No other agent benchmark/compiler ran concurrently.
External CPU load was not sampled during the first traces; subsequent follow-up
observed a Docker VM varying around 400-700% CPU while unrelated tests/lint ran.
Do not assume the machine was otherwise idle or attribute every extreme to a
library instruction. No unrelated process was stopped.

## Observed attribution

| Metric | First writer run | Second writer run |
| --- | ---: | ---: |
| Search p99 | 26.872ms | 24.532ms |
| RLock phase p99 | 19.817ms | 17.623ms |
| Execution phase p99 | 12.576ms | 8.947ms |
| Publication p50 | 1.415ms | 1.400ms |
| Publication p99 | 2.493ms | 1.731ms |

Percentiles from different distributions must not be added. In the slowest 1%
of whole Search calls, mean total time is 42.143 / 40.091ms. Their RLock phase
averages 33.518 / 32.621ms, or 79.5 / 81.4% of total. Within that phase,
8.382 / 6.950ms is in Go Waiting and 25.133 / 25.667ms in Runnable.
The execution phase averages 8.623 / 7.469ms. GC-assist overlap within execution
is 0.042 / 0.068ms and STW overlap is 0.016 / 0.017ms.

A reader being runnable does not mean it immediately resumes from RLock.
Writer acquisition also blocks new readers while prior readers drain. Thus
reader acquisition delay is not equivalent to writer hold duration. The
scheduler-delay profile attributes 82.4% of sampled scheduler delay in the first
writer trace to wakeups originating at RWMutex.Unlock. This localizes the
observed extra tail to reader blocking/wakeup/scheduling around publication;
application map iteration does not explain that off-CPU phase.

The largest first-run Search is 174.150ms: 166.308ms acquiring RLock and
7.841ms executing. Of acquisition, 52.445ms is Waiting and 113.857ms Runnable.
No GC assist or STW overlaps its execution. This is an observed diagnostic
extreme, not a latency bound. Running-state wall time is not measured CPU time,
and assist/STW intervals overlap other labels; do not sum overlapping categories.
Background GC and external workloads can still indirectly compete for CPU.

No-writer Search p99 is 14.761 / 9.174ms; its RLock phase is sub-microsecond.
The variation is another reason to preserve paired results and source profiles
instead of claiming that a single CPU sample proves every tail cause.

## Reader handoff experiment

A separate prototype calls runtime.Gosched immediately after write unlock,
before writer-only cache maintenance. It changes no reader instruction, public
API, batch consistency, retained user data or fine-grained resource lock. The
purpose is to let already awakened readers run before the writer continues.

Two interleaved diagnostic pairs reduce mean Runnable time in the slowest 1%
RLock phase from 23.254 / 26.954ms to 12.501 / 13.448ms. The yield itself has
p50 16.9 / 20.3 microseconds. Corresponding Search p999 is 62.854 / 75.966ms
before versus 39.041 / 33.089ms after. Variable external VM load is recorded
through this follow-up, so these ranges are conditional evidence, not a clean
hardware-independent speedup claim.

An initial three-pair uninstrumented comparison at the same achieved 40 writes/s
measures Search p99 25.690 / 21.496ms, p999 69.206 / 29.884ms and throughput
437.9 / 457.5 calls/s. One candidate process has a degraded idle control during
external load. The complete series remains preserved, and a second monitored
comparison is now complete. It measures p99 29.360 / 18.350ms, p999
55.575 / 34.603ms and throughput 455.3 / 460.1 calls/s. Achieved writer
rates are 40.03 / 39.78 per second. Its external CPU sample median is 198.2%
and maximum 943.7%; VM median/max are 155.4 / 775.5%. The second series is
not a clean idle-machine experiment either. Its observed maximum is
86.462 / 88.801ms and p50 5.767 / 5.898ms; those differences remain open
rather than being hidden by the tail improvement.

The writer-only yield is included in the working candidate because both paired
trace comparisons reduce reader runnable delay and both public series reduce
the measured p99/p999. It is not a fairness guarantee or a substitute for the
remaining Search latency/allocation/retained-context gates. Input errors,
rollback, whole-batch consistency and generation behavior retain their contracts.
The complete mutable-index redesign, including dirty runtime compilation,
remains active; no Search regression is intentionally accepted.

## Reproduction and validation

The search-delay experiment directory archives phase summaries, slowest call
samples, CPU/allocation/blocking/scheduler profiles, binary/source hashes,
normal paired samples and external CPU observations. Full raw traces remain
at the recorded local paths with SHA-256 digests. The analyzer checks that each
Search phase is covered exactly by its goroutine state intervals before using
those intervals for attribution. Profiler-owned sleeping goroutines must not be
mistaken for query blocking in the aggregate synchronization profile.

Use prepare.py --revision REV --output DIR --without-yield to build the
instrumented baseline, and omit --without-yield for the candidate. Keep
GOMAXPROCS=4, RULEIX_RESOURCE_SIZE=5000000 and
RULEIX_RESOURCE_PRIME_UPDATES=1. RULEIX_SEARCH_DELAY_TRACE selects a profile
directory. Run the exact contention leaf 5000000/16/changed/readers with
-benchtime=1000x; the no-writer control is SearchOnly/5000000/default with
-benchtime=1x. Analyze trace.out with analyze.py, go tool trace -pprof=sync
and -pprof=sched. These commands produce diagnostic data, never normal
acceptance timings. The ordinary comparison uses uninstrumented before/after
binaries and compare-prepared.py --size 5000000 --batch 16 --operation changed
--load readers --iterations 1000 --samples 3.

Final functional/race/lint and changed-line coverage are recorded with the
ordered selection implementation checkpoint; broader performance verification
and quiet-environment reproduction remain required by the complete goal.
