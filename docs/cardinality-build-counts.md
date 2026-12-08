# Cardinality planning and immutable counts

## Outcome

Baseline production is `360933d`; candidate production is `8f5b64d`.
The shared harness is `da37b20`. Source hashes, commands and input identity are in
[the evidence](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/cardinality-counts/evidence/provenance.json).
The primary production search remains neutral: medians of six million-call
process means are 15.230 -> 15.2295 microseconds (-0.0033%). Median process p99
is 26.7295 -> 26.750 microseconds (+0.077%); p99.9 is 36.396 -> 36.187
microseconds (-0.57%). None is resolved statistically. Both variants use zero
B/op and allocations/op. Each process receives one million distinct deterministic
100-condition requests; A/B processes replay identical inputs. Longer mean/tail,
Build and retained-memory controls are recorded below.

The changes remove redundant query/cache work and precompute only immutable
facts that fit existing storage. Equality bitmap counts reuse the singleton
word, which is unused by bitmap representation. Equality/ordered wildcard
counts occupy existing node-ID alignment padding. Native ordered planning
reuses already retained prefix counts. No per-posting cardinality map or new
boundary-prefix array is retained by Index.

The original snapshot has 1,447 distinct external IDs, mapped to dense internal
slots. Its postings fit one Roaring container; it does not exercise the focused
512-container case. Counting one container saves fractions of a nanosecond,
while existing narrow-source selection already avoids many expensive estimates.
This bounds the relevance of the large focused count speedup to this snapshot;
it is not evidence that the full public search became hundreds of times faster.

The public CPU profiles and dispatch source show that the principal 100-offer
workload mainly uses batchTypedMasks and small-Between/equality masks. This
path avoids ordinary per-offer All replanning. Together with the one-container
posting sizes, this explains why planning gains do not imply a comparable gain
for this production workload. The Darwin profiles include substantial
runtime.kevent samples; their overall percentages are not treated as a precise
breakdown of Search business work.

## What can be precomputed

| Fact | Treatment |
| --- | --- |
| Equality singleton or compact list size | Already one / slice length; no duplicate metadata |
| Equality bitmap posting size | Captured from the existing interning fingerprint |
| Equality/ordered wildcard size | Captured during final search preparation |
| Native ordered leaf size | Already stored in native descriptors |
| Native ordered boundary range | Existing prefix difference replaces a leaf-count loop |
| Bitmap ordered boundary range | Exact leaf sum; representation checked once per boundary |
| Between result | Query-dependent endpoint bound; not a single Build-time count |
| All result | Query-dependent intersection; child sizes do not determine overlap |
| Local result or temporary intersection | Depends on query/replacement/filtering; never frozen at Build |

Counts are recorded after relevant Build transformations. The compact encoding
reserves zero for unprepared/overflow values; the largest counts keep exact
Roaring counting. Rebuilt/cloned state retains the ordinary fallback until
publication metadata is valid. Public Index postings remain immutable.
Layout tests cover scalar, string and UUID-sized equality types, ordered rules
and ranked buffers. Cached fields and mode flags do not grow these layouts.

Ordinary nested conjunctions are flattened during Build. An inspected hierarchy
still needs per-query bounds; it cannot use one precomputed All cardinality.
Global posting size does not establish overlap with the current source IDs.

## Removed repeated work

A rejected Local order can leave working slots in another child order. Clear
those slots only after reuse fails, not for every fresh child. Refresh retains
already acquired immutable postings and counts, while preserving required Local
bitmap acquisition, empty proofs and cache observation.

An observational planning probe now captures each getter once and returns a
borrowed cached bitmap or an estimate for that captured query. Ordered/Between
no longer retrieve the same boundary for bitmap lookup, cached cardinality and
raw estimation. CompareBy preserves native count-only cache facts. Probes do
not create/admit/replace cache entries; inspection aliases observe a ready
bitmap once with the already measured count. Native posting-cache misses also
pass their captured key directly to resolution, removing a second getter and
query-struct copy. The uncached resolver keeps its existing path. Getter tests
cover hits, misses, eviction, wildcard and unpacked/native representations.

Full ranking still checks cheap emptiness first and avoids expensive counts
once a sufficiently small source is available. For a fresh, unobserved, native
single-condition group with at least eight operands and an already cheap narrow
bound, an unsorted group can defer tail ordering. It first filters the whole
small ID group by the next smallest operand. If survivors remain, it sorts the
rest once and uses the ordinary rejection order. Already sorted groups need no
mode marker; an already-leading source is not copied back to itself. Broad,
small, observed and reusable-plan cases retain their established paths.

Native root dispatch facts are immutable as well. A mode byte in existing
Index padding records whether unwrapping is needed and whether the root can
supply a batch bitmap. This removes repeated root-type checks on conjunction
batches without retaining another interface or changing execution capabilities.

Owned/deferred markers share the original ranked ownership byte. Separate bools
kept Sizeof unchanged but changed aggregate argument and swap lowering on arm64.
The ordinary and alternate native kernels are dispatched directly by the caller,
avoiding an unnecessary second kernel frame and argument forwarding. The
ordinary kernel keeps its result local to the successful return branch.
A Build-time direct native-All flag bypasses repeated mode, observation and
root-type dispatch while preserving exclusions and the ordinary All kernel.

## Focused evidence

All release comparisons use one M1 Max, Go 1.27.3/Darwin arm64,
GOMAXPROCS=1, GOGC=100, test CPU=1. The count/refresh cases are private operation
diagnostics and are not public request latency. The ordering fixture uses public
Index.Search and checks positive and rejecting results.

The final ordering fixture (`360933d` to `8f5b64d`, six interleaved million-call
samples) is 1,838 -> 1,826.5 ns for the positive case (-0.63%) and 1,101 ->
995.45 ns for rejection (-9.59%). It remains allocation-free. The final six native batch
controls improve 0.30–1.95%, and one-slot EQ controls improve 2.36–2.51%. Raw samples and exploratory statistics are kept;
these observations are not a universal equivalence guarantee.

The captured-query parent control (`2d414be` to `da37b20`, six 500,000-call
samples) measures Between cache-miss planning 406.1 -> 396.05 ns (-2.47%).
Getter counter tests separately establish one read per endpoint, including
cache misses, wrapped rules and native count-only fallback.

Build (512 builds/process, six samples/variant) is 817.5525 -> 817.2475
microseconds (-0.04%), 607,616.5 -> 607,617.5 B/op and 3,976 allocations on
both sides. Retaining 128 indexes/process across two GCs gives 104,505 ->
104,509.5 B/index; overlapping run ranges are 104,474–104,513 and
104,489–104,521. This does not resolve retained growth; layout tests separately
prove the new metadata uses existing space.

Private native contexts cover 1/2/3/4/7/8/100 distinct keys. Open-context sizes
are identical (592–976 B/context); all closed sizes are 456 B/context.
Allocation counts match. Distinct=100 has a 1 B/op sample difference while
both retained sizes match; this is not presented as exact byte equivalence.

The final baseline-to-`8f5b64d` count review (six interleaved 500,000-call
samples) is allocation-free in all eight cases:

| Private operation | Baseline ns | Candidate ns | Change |
| --- | ---: | ---: | ---: |
| Equality bitmap, 512 containers | 529.5 | 2.2685 | -99.57% |
| Equality bitmap, one container | 2.895 | 2.2655 | -21.74% |
| Equality wildcard | 546.9 | 3.6265 | -99.34% |
| Ordered wildcard | 548.35 | 3.624 | -99.34% |
| Ordered bitmap boundary | 1455.5 | 1343.5 | -7.69% |
| Ordered native boundary | 104.5 | 26.535 | -74.61% |
| Between planning cache miss | 612.85 | 398.4 | -34.99% |
| Refresh | 116.45 | 92.165 | -20.85% |


The last native-key parent comparison (`ab61d22` to `8f5b64d`, six interleaved
100,000-call samples) measures 33,830 -> 33,324 ns (-1.50%) per 100-condition
AllEQ request with distinct values. This isolates repeated key retrieval from
the broader final production comparison.

## Corrections that mattered

Minimum-only ordering (`cd16758`) improves the positive ordering fixture but
slows rejection by 33.66%. Paired profiles show additional Contains work after
losing useful rejection order. Fully lazy ordering and one-time tail sorting
restore early rejection but add positive/tiny-group overhead. Subsequent paired
profiles and assembly localize record copies, sorting state and kernel frames;
the final correction preserves rejection order and avoids those extra paths.

The ranked-record experiment is a useful limitation of layout tests: keeping
32 bytes does not ensure the compiler performs the same number of moves.
Separate ownership/deferred bools add argument byte moves and change temporary /
write-barrier copy lowering. Sharing one byte restores the original primitive
record shape. Sorted/self-copy work and duplicated eligibility checks are then
removed before accepting the ordering change.

A short immutable-count review flags mixed/5 p99.9 at +11.9%. The million-call
repeat does not confirm it: mean -0.39%, p99 +0.46%, p99.9 +1.78%, six samples
per variant. Final acceptance also reviews mean and tails. A short empty-request
signal is likewise not reproduced in the final million-call empty controls.
Focused fresh/repeated intersection-empty reviews and the store-empty review
also do not reproduce the initial short matrix signals.

Final acceptance found sub-percent native dispatch signals after the count
changes. Immutable root flags remove repeated unwrapping/type assertions;
direct native-All dispatch avoids ordinary mode/observation checks. Keeping the
ordinary result local gives a -0.37% parent median (not resolved statistically),
so it is not presented as the sole cause of the earlier slowdown. Native cache
misses then remove a directly counted duplicate getter. Final six-case native
batch medians are all lower, with unchanged 336 B / four allocations per call.
Individual timing differences alone do not prove a complete compiler-layout
explanation; paired profiles, checkpoint identities and measured corrections
remain available rather than turning that hypothesis into a rejection.

The final 156-case native screen has no allocation-count increases. Longer
single/wider controls reproduce improvements, and ShuffledRange/8-slot repeats
resolve the +4.09% short signal to -0.04%/+0.02% (neither resolved). The fresh
empty-result review repeats one million calls: mean +0.19%, p99/p99.9 lower,
none resolved. Longer unrelated/5 and five mean/tail reviews likewise do not
confirm the short matrix signals. Some tail estimates remain noisy; raw samples
and exploratory tests are preserved rather than claiming universal equivalence.

An empty-batch million-call control initially flags +0.135 ns (+0.21%). Six
10-million-call repeats give +0.075 ns (p=0.699) versus the baseline; the parent
review is also unresolved. Entry/empty-return machine words match exactly.
Per-call time.Now/time.Since overhead is material in these ~65 ns controls.
The paired profiles and assembly excerpts preserve this limitation.

Large-range byte screens differ by 24/25 B/op on 4.64/2.37 MB allocation paths.
At 500 calls the gaps shrink to 5.5/2 B/op; allocation counts match. Rate-one
profiles sample every allocation: major bitmap payload sites are identical;
the candidate allocates 7.54 KiB less overall, mainly sync.Pool chain/pinning
variation. These profiles include setup and are not latency samples. They do
not identify an added search payload or new retained array.

## Bitmap prefix alternative

The test-only bitmap prefix model shares routing, comparisons and whole-block
arithmetic between lanes and checks its scalar result. A new 65-entry prefix
makes lookup 1,345.5 -> 22.925 ns in this bounded model, but adds 576 retained
bytes and one allocation per boundary block. Memory-rate-one profiles attribute
that backing allocation to modelBitmapPrefix; the baseline has none.
This fresh-array design is not enabled under the retained-memory constraint.
The correction uses existing native prefixes and hoists bitmap representation
checks without retaining a new array. The model timing is not a production
Index.Search performance claim or rejection of every possible prefix layout.

## Verification and reproduction

The original production snapshot is 96,630 rows / 1,447 distinct modifier IDs,
SHA256 ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472.
The local copy is ignored and mode 0600; no original rows are committed.
The public harness supplies new deterministic batches and an independent scalar
oracle; see [the protocol](https://github.com/typomaker/ruleix/blob/e0b52de7cbf1c1bd9ca3e0a067f6fabc6009cbfe/docs/experiments/cardinality-counts/README.md).

Full tests with the original dump and examples pass, as do vet and compatible
v2.14 lint. Changed executable-line coverage is 269/284 (94.7%). Final artifacts
include bounded raw output, source identities, all latency units, profiles,
assembly excerpts and compressed coverage. Binaries/full source archives remain
in the private task directory. Unrelated staged user changes are excluded.
