# Immutable-publication maintenance controls

Maintenance is measured separately from ordinary Upsert. These controls are
run with matched flat0997375 and the immutable candidate; final results are
recorded in [the validation report](atomic-publication-validation.md). They do not reuse steady-update p99 as a bound for global maintenance.

## Sync and slot compaction

`BenchmarkResourceSyncMaintenance` requires one exact leaf and
`-benchtime=1x`. Use Go1.27.3, Darwin/arm64, M1 Max64GB, GOMAXPROCS=4,
GOGC=100, default GOMEMLIMIT, RULEIX_RESOURCE_SIZE=5000000.
Each leaf constructs a fresh production-shaped index and one wildcard probe.

The three cases retire no IDs, a prefix of at most256 IDs, or60% of the original
IDs. The last case must compact slots: the post-Sync slot count is verified
against the live ID count. The probe and every independently observed matching
ID must be outside the retirement prefix. Search results therefore remain
exactly the same ordered external IDs while their internal slots may change.
Three concurrent public Search callers validate that invariant throughout Sync.
Isolated cases have no concurrent readers.

Preparation marks the live suffix directly through a test-only helper under
writer exclusion. This is equivalent to unchanged Upsert of every surviving
slot for the initial generation. It deliberately excludes validation and a
large pending-ID map from the separately timed Sync operation. Setup, forced
collections, census and final result checks are outside the Sync timer.
This is not an end-to-end benchmark of feeding the whole next generation.

Record Sync duration, live IDs, slots and concurrent Search distributions.
A single sweep has a limited overlap window; raw counts and maxima accompany
percentiles. It does not certify a production tail ceiling.

## Lossy precision changes

`BenchmarkLossyPrecisionMaintenance` uses the public composite Lossy schema,
64KiB policy,4,096 IDs and one sixteen-ID update. Each changed ID receives512
constraints with new equality keys and interval bounds. A test-only owner
precision census must show a changed component after Upsert; otherwise the
benchmark fails rather than silently reporting an ordinary update.

Concurrent Search checks a separately computed exact-match subset over the
unchanged IDs. Lossy candidates may include additional IDs, but must be sorted,
unique, in range and contain all exact matches. Validation is outside the
recorded Search duration. The same check runs after publication.

Only the update and reader window are timed. Fixture creation, source precision
snapshots and constraint-list construction are outside that window. Use one
exact isolated/readers leaf with `-benchtime=1x`, GOMAXPROCS=4 and GOGC=100,
and balanced process orders for baseline/candidate comparison.

## Publication history memory

`BenchmarkResourceProductionHistoryMemory` is a memory diagnostic, not a
latency benchmark. It builds the production fixture plus an unaffected wildcard
probe, saves256 source rows for changes and releases the remaining input. After
two collections it records heap allocation, then publishes128 alternating
activity replacements while three readers validate the unchanged ordered probe
results. After readers stop and two more collections, it records retained heap
change. A concurrent heap sampler records observed extra peak; sampling is not
a peak bound. The current Index and patch remain alive through the final sample.
Use1x, GOMAXPROCS=4/GOGC=100, RULEIX_RESOURCE_SIZE=5000000 and paired processes.
The existing129-weak-view reclamation test separately proves historical roots
are collectible; this control measures the whole production-shaped heap.


`RULEIX_MAINTENANCE_MEMORY=1` enables separate memory controls around Sync and
precision maintenance. The helper collects twice before readers start, samples
heap during the operation, waits for readers/sampler to stop, then collects twice
and reports before/after, retained change and observed extra peak. The Index and
fixture remain live through sampling. Use exact compaction isolated/readers and
precision isolated/readers leaves with1x and balanced processes. These sampled
runs perturb scheduling/GC and must not supply ordinary Search latency claims.
Normal maintenance controls leave this helper disabled.
