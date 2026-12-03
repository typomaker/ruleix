# Ordered aggregate set differences

The bitmap-readiness checkpoint cbe3a52 still spends about 411.57MB of sampled
allocation below aggregateOrderedItems in the timed 100-write production loop
(5M constraints, patch16). Most of that path rebuilds Between aggregates by
unioning all surviving value postings during detached Upsert preparation.

Removing an ID prunes every occurrence of it from a block. Consequently its
new aggregate is exactly oldAggregate minus removedIDs, including IDs present
under several values. A multi-value block now obtains this set difference from
a source-safe private posting snapshot, rather than unioning surviving postings.
A single-value block still shares its one remaining posting. Empty blocks,
compact singleton blocks, quantized boundary selection, additions, splitting
and coalescing retain their existing handling and physical layout.

This change reduces detached preparation work; it does not move more work
under the Search lock or resolve the remaining global metadata compilation.
No cached user constraints, per-ID slices or complete index version are added.
The existing mutation undo restores the old block and payload identities.

A deterministic membership-model differential test covers 80 mutations,
multiple keys per ID, additions of IDs absent from the removal set, removal of
boundary keys, coalescing, repeated publication and rollback. It checks every
posting and block aggregate and confirms that all previous payloads retain
their members. Existing full-family tests exercise Lossy/packed maintenance,
Search contexts and concurrent mutation. The matching benchmark harness also primes the reader-only control with 32
patch16 replacements when RULEIX_RESOURCE_PRIME_UPDATES=1. It then measures
Search without a writer, separately with input retained and released, including
per-call allocation and live heap. This distinguishes published layout effects
from publication blocking and background writer work. Historical unprimed
controls remain the default.

An initial three-pair isolated comparison with matching benchmark sources gives
Upsert p50 12.845 / 3.342ms, p99 14.156 / 3.932ms and 6,286,666 / 820,739
B/op (3,614 / 2,243 allocations). These are M1 Max 64 GiB, darwin/arm64,
Go1.27.3, GOMAXPROCS=4, 5M constraints, patch16 changed, 100 writes per
process. Baseline is cbe3a52; candidate is its mutable_ordered.go delta.
Frozen binary hashes and exact diff are recorded with the paired samples.
The completed matching-harness three-pair contention control uses 1,000 writes
per process at 25ms arrival spacing and three concurrent readers. Search p50
is 5.767 / 5.636ms, p99 28.836 / 25.690ms, p999 65.012 / 55.575ms and
observed maximum 114.580 / 78.784ms. Throughput is 432.7 / 466.2 calls/s;
both achieve 40 writes/s. Upsert p50 is 18.350 / 7.078ms and p99
31.982 / 22.020ms. These are medians across the paired process samples;
individual extremes remain noisy rather than latency bounds.

Matched allocation profiles identify about 427.50MB under aggregateOrderedItems
before and no matching samples after. The replacement performs a detached set
difference, so this is preparation savings rather than a measured change in
writer hold. Full functional tests pass (root 14.727s), lint reports zero issues
and changed executable-line coverage is 6/6 (100%). Full race passes (root 160.339s), including the final deterministic removal
shapes. Post-update reader-only controls use three interleaved pairs per mode,
32 patch16 replacements before each two-second reader window, followed by two
GCs. With input retained, p50 is 5.505 / 5.636ms, p99 11.010 / 11.272ms,
p999 11.796 / 14.156ms and throughput 514.3 / 508.4 calls/s. With input
released, p50 is 5.636 / 5.505ms, p99 8.126 / 7.471ms, p999
13.107 / 8.651ms and throughput 525.7 / 533.9 calls/s.

Reader allocation is about 4,022,623 / 4,022,628 B/call with input retained,
and 4,022,665 / 4,022,657 B/call when released. Live heap in the latter mode
is 307,399,400 / 307,392,168 bytes. There is no material allocation or heap
increase in these controls. The small kept-input median/throughput and tail
differences remain under investigation; the released control does not replace
that gate. Two interleaved pairs of focused kept-input reader CPU/allocation profiles
are archived separately. Both remain dominated by Roaring unions, allocation
and candidate validation. Profile throughput varies in both directions across
pairs; those profiles do not establish a conclusive additional-work cause.
A separate disposable test-only diagnostic compares one SearchOne kernel query:
both perform one materialization, two intersections and one mask test, returning
5,451 IDs. Both compiled roots have ten children, two equality classes, the
same wildcard groups and child estimates. Native per-leaf array/bitmap/run
container totals also match. These controls do not establish changed alias
work as a cause; kernel counters and per-leaf totals do not prove public Search
latency equivalence. The diagnostic overlay is absent from production and
normal benchmark binaries. Its script and exact outputs are archived separately.
Whole-task Search
acceptance, dirty compilation and ordered inverse consumers remain open.

Paired samples, binary hashes, exact production diff and text profile summaries
are archived as experiments/resource-updates/ordered-aggregate-*. Normal update
comparisons use compare-prepared.py --size 5000000 --batch 16 --operation
changed --iterations 100 (isolated) or 1000 (readers) --samples 3. Primed
Search uses measure-reader-only.py --size 5000000 --samples 3 --mode default
--mode released with RULEIX_RESOURCE_PRIME_UPDATES=1. Public samples and
profile runs are separate. No concurrent heavy jobs run during timed comparisons.
