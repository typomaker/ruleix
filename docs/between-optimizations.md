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
