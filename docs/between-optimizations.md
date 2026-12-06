# Between work reduction

## Scope and contracts

This audit follows [ordered All capture](all-ordered-capture.md). Three
candidates are evaluated independently: reuse ordinary query bounds, prepare
bounded candidate validation lazily, and compare tiny Typed candidate groups
against their own endpoints. Each completed candidate has its own commit.
Filter order and cache admission policy remain unchanged.

Stored intervals cover query intervals. Missing stored bounds are wildcards;
missing query bounds match only wildcards on that side. Duplicate stored IDs
combine each side independently. Inspector observations and exclusions must
retain their public behavior. Query state must remain local to each search.

The original production dump contains 96,630 rows and 1,447 IDs. Its SHA256 is
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
Raw rows are never archived with experiment evidence.

## Measurement method

Public `Index.Search` is the timed entry point. Production fixtures and the
synthetic scalar oracle are byte-identical between immutable binaries. Each
comparison records source hashes, common harness identity, input identity,
calibrated iteration counts and six interleaved samples. Generation, builds
and independent scalar validation are outside timing. Go workloads run
sequentially under the shared benchmark lock on Apple M1 Max, Go 1.27.3,
GOMAXPROCS=1 and GOGC=100. Iterations are calibrated to the case rather than
running a million requests by default.

Synthetic cases include large query values, ordinary and small dictionaries,
source-only and remaining-operand shapes, repeated/distinct values, missing
bounds, duplicate IDs and batches of 1, 16 and 100. Existing production,
Inspector and exclusion tests provide additional behavioral controls.

## Candidate 1: captured ordinary bounds

The ordinary cache lookup already reads both bounds. Previously a cache miss
read them again for side construction and again for cardinality ranking.
The executor now carries those typed optional values into ranking and emission.
Uncached execution captures once too. Cache hits, admission, reset and overflow
ordering retain their established behavior.

This change does not remove per-ID reads in the remaining-side scan; that is
candidate 2. Typed batches already read each bound once per reached row, so
this candidate does not predict an improvement for production Typed batches.

Parent: `d9aabc82a5d87dde500e40d8723c053511faf425`. The common production
harness is pinned at `104e74c604e855b02b955d379a9b59d09899a3ca`;
`prepared.json` records every actual fixture hash, both complete production
source identities and the lossless candidate patch. The synthetic fixture is
archived verbatim separately from whitespace-normalized text evidence.

Six paired samples: standalone N64 repeated single queries improved from
2,736.5 to 2,687.5 ns/request (1.8%). Production repeated mixed single
queries improved from 2,096 to 2,013.5 ns/request (3.9%). The other synthetic
controls ranged from -1.7% to +1.9%; no statistically resolved slowdown was
observed. Distinct N512 batches of 100 were effectively unchanged (-0.2%).
Fresh production mixed/broad batches measured -2.7%/-0.5%, respectively;
these Typed routes do not execute the modified ordinary kernel, so those
movements are controls, not evidence that captured ordinary bounds accelerate
Typed execution. Allocation counts and bytes were unchanged in every case.

The untimed getter contract checks cold public Search and a pool without Local
state: bitmap execution reads each bound once rather than three/two times,
respectively. Existing cache-hit observation checks still require exactly one
hit and no admission or miss. The per-ID scan is deliberately unchanged here.

Final formatting-only source identity was rebuilt and the full 11-case short
control set repeated (six pairs, 1,000 requests/case), plus 20,000-request
single-query confirmations. Standalone N64 confirmed 2,779 -> 2,719 ns (-2.2%).
The initial production single-query improvement did not reproduce (2,037 ->
2,042 ns, +0.25%); production is therefore treated as neutral. All final
latency slowdowns were statistically unresolved, and allocations stayed equal.
The initial failed lint output is retained; the final source fixes line lengths
and documents the intentional test cross-product.

Candidate 1 verification: original-dump and example tests, vet, lint and targeted
race tests passed. Changed executable-line coverage is 7/7 (100%). Paired CPU
and allocation profiles are retained with the final standalone control.
Evidence: [initial comparison](experiments/between-work/captured/pair/prepared.json),
[final source identity](experiments/between-work/captured-final/pair/prepared.json),
[final samples](experiments/between-work/captured-final/pair/final-controls/run-summary.json),
[single-query confirmation](experiments/between-work/captured-final/pair/final-single/run-summary.json),
and [coverage](experiments/between-work/captured-final/diff-coverage.txt).

## Candidate 2: lazy bounded validation

The standalone small-candidate scan now reuses the captured other side rather
than reading its getter for every ID. It prepares the numeric ordered range
only if a non-wildcard candidate reaches it. Compact stored endpoints are
compared directly against the captured typed value.

Between implements the existing optional bounded All operand capability. Build
records its exact child ordinal using the existing byte of All padding; this
adds no retained query state or per-index field. The established source-only
admission guard still excludes a Between source with no ordered tail. Inspector
wrappers retain their observational lane. No changes are made inside the legacy
inlined bitmap materializer.

For several remaining IDs, an ordinary Between filters the lower side, then
only survivors reach the upper side. Each ordered boundary is prepared once.
Compact Between uses its per-ID endpoint positions, with one lazy getter per
reached side. Small packed Between retains per-ID lower/upper short-circuiting
while sharing captured bounds. Wildcard-only candidates do not read getters;
complete lower rejection does not read the upper getter. One active ID retains
the established direct validator, which already performs one necessary read.

This path benefits repeated preparation across multiple IDs. It need not improve
compact validation where endpoint lookup was already constant-time, or a single
ID with no repeated preparation. Typed batches use their existing separate
operand methods; this candidate does not change their boundary-class caches.

Parent: `501c02486e8058c2f481ae0cf479fb782bc8757d`. The final immutable
source identity is `prepared-count-first/pair/prepared.json` in the evidence
archive. Native admission remains bounded at 8 IDs; the existing bitmap
collector permits at most 16. The change does not broaden these limits.

Six paired final confirmations (100,000 calls/case):

| Public All case | Baseline ns | Candidate ns | Change |
| --- | ---: | ---: | ---: |
| Ordinary, 2 candidate IDs | 1056.5 | 960.05 | -9.1% |
| Ordinary, 8 candidate IDs | 2469.5 | 1824.5 | -26.1% |
| 16-ID control | 5825.5 | 5851 | +0.4%, unresolved |
| Compact, 2 IDs | 851.55 | 861.2 | +1.1%, unresolved |
| Between-source control | 3608.5 | 3623 | +0.4%, unresolved |

A dedicated six-pair singleton confirmation used 500,000 calls/case to resolve
a roughly 2% preliminary signal: 835.9 -> 835.8 ns (-0.01%). Allocation counts
remain unchanged. The compact 8-ID batch of 100 improved about 10% initially;
standalone small scans improved about 6% beyond candidate 1. These benefits are
specific to the measured shapes, not a claim that every 8-ID query accelerates.

The prototype admitted Between to the All capture capability, then checked
observer/tail eligibility before rejecting a singleton. This introduced real
unnecessary checks even though the timing signal was initially unresolved.
Paired CPU and allocation profiles were collected; short CPU samples alone
could not attribute a 2% difference. Source/disassembly inspection identified
the late cardinality guard. Moving it before the observation/tail checks and
then before capability inspection removes those checks for singletons; the
long confirmation restored equal latency. The original bitmap materializer
remains unchanged. The now-unreferenced getter-per-ID `matchesSide` helper
was removed; compact direct-ID behavior remains in the required validators.

Short 1,000-call controls also flagged compact 2-ID and 16-ID cases in separate
iterations. The predetermined longer 100,000-call confirmations did not
reproduce those slowdowns. Initial production mixed +4.3% likewise was not a
resolved regression; its separate longer confirmation was +2.0%, unresolved,
while broad was -0.15% and single mixed -2.0%. All raw positive and negative
samples, profiles and failed lint output remain archived rather than omitted.
No Typed batch kernel is changed by candidate 2.

Candidate 2 verification: original-dump and example tests, vet and lint passed;
changed executable coverage is 77/78 (98.7%). The public concurrent test checks
ordinary and packed schemas at widths 1/16/100 against an independent known
result under the race detector. No index fields or retained query state were
added, and all measured allocation counts stayed equal.
Evidence: [prototype](experiments/between-work/prepared/pair/prepared.json),
[final source](experiments/between-work/prepared-count-first/pair/prepared.json),
[long singleton control](experiments/between-work/prepared-count-first/pair/singleton-precision/run-summary.json),
[group confirmations](experiments/between-work/prepared-count-first/pair/final-single/run-summary.json),
and [coverage](experiments/between-work/prepared-count-first/diff-coverage.txt).
