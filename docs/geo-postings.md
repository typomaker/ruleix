# Shared radius postings

[WithinRadiusBy](geo-radius.md) keeps both getters and the same spherical
boundary. A modifier may have many centers, and each circle can belong to
many modifiers. A cell key alone never proves a match.

The [current shared search policy](shared-geo-search.md) supersedes the
admission, width and grouping choices below on the equal-output fixture.

## Build and Search

The private feature bits used below are A = 1 (Exact), B = 2 (batch
reuse), C = 4 (interning). The public Build uses 8 (adaptive). There is
no public tuning flag, mutable policy, or request history.

* **A** projects unit vectors onto the two axes selected by the
  [grid planner](geo-grid.md). Use four times the RMS chord radius with
  a floor of 2⁻²⁵, doubling until each outward-rounded box covers at most
  64 cells and the average is at most four. Each uint64 cell key indexes
  the existing equality dictionary. Its singleton, small array or Roaring
  posting contains physical shape offsets. Refine every candidate with
  the original inclusive 3D chord predicate before expanding its owners.
  Large caps use [bounded geographic plans](geo-cover.md). This differs
  from the [tagged experiment](geo-exact.md) which posts logical IDs and
  refines after All. Here a hit never forces a scan of unrelated homes of
  the same modifier.
* **B** resolves each distinct valid point once within a chunk of up to
  128 conditions. Exact coordinate equality is sufficient. Distinct
  points in the same cell still get separate refinements. A bit vector
  unions the results and restores insertion order. If Build proves that
  an exact column of 2–256 keys covers every ID once, reverse enumeration
  into linked buckets preserves that order for each posting. Filter the
  bucket with the existing wide operands in 64-ID words. Otherwise run
  Typed masks on blocks of 64 matching IDs. Every other predicate still
  uses its own condition. No coordinates or match results survive Search.
* **C** interns the center vector and signed squared chord. Its sign
  distinguishes zero from a full sphere. Two compact adjacency arrays
  map each shape to its owners and each ID to its shapes. Preserve physical offsets
  when sharing shapes. The number of logical links remains the
  cardinality bound. Shared geometry has no conventional ID chain, so it
  cannot use a projected chain head or the uniform-circle shortcut.

The adaptive gate considers a standalone geographic rule or direct All
children with 64–16,384 IDs, at least two links per ID on average and at
most 8,388,607 links. Skip observed, memory-limited, excluded and special
cell plans. Sample 16 centers against up to 1,024 links. Keep the ordinary path when
the average hit rate reaches 1/32. This guards against expensive expansion
of overlapping postings. If 16 of 32 sampled circles contain the first center, retain
the ordinary plan. Sampling spans both endpoints to avoid repeatedly
selecting the same offset in periodic records. Stop as soon as unique
shapes exceed one eighth of links. This limits the storage and build
work spent on weak sharing. If the Exact directory needs more than one
key per six original links, keep the compact tree with B and C. These
are cost heuristics. Neither sampling nor the number of links proves
membership.

In All the shared route also requires the existing complete mask proof,
a wildcard-free geographic operand and a chunk of at least eight rows
with first anchor cardinality at least two. The anchor hint only changes
execution. Other rows can have entirely different keys. Standalone
batches can reuse points after the ordinary short-request cutoff.
The largest per-call link vector has 16,384 two-byte entries. It is
stack-local. Ordinary Search and fallback paths can still validate one
ID through the reverse edges. No schema field or operand order is fixed.

## Reproduction

The following House measurements use expanded coverage at d9a25a09.
Use that revision of the fixture for these historical results. The
[current House comparison](performance/house-measurements.md#house-radius)
preserves existing customer eligibility and reports a different plan.

Baseline 81682976 and the production changes in the commit introducing
this document. Measured production diff SHA-256
`3b23ecd6295a284a94fcc9a222b9af80200f862ee0ea55d9a1c06ce7111a25fd`
using `git diff --cached -- '*.go' ':!*test.go'` before commit. Apple M1 Max, darwin/arm64, Go 1.27.3, GOMAXPROCS=1,
GOGC=100. Runs were serialized. The
public House commands and data generation at d9a25a09
apply unchanged, including the UUID control. The local dump contains no
real addresses. The requests use synthetic 30 m homes, four cities and
eight districts per city. The same 10,000 Fresh requests per cohort
contain 100 offers each. Each home inherits the union of offers for
its residents. The UUID mean and the House means cover different
amounts of output. Only comparisons within a layout isolate execution.

Use an isolated test build of the package with the public fixtures,
geo, Wide and prepared benchmark helpers. To force a combination replace
the private defaultGeoFeatures constant with the bit sum in that copy.
The sweep used a process-local selector at startup. The baseline and
final binary used unmodified defaults. The initial forced sweep used a
pooled point scratch and the initial regular-stride overlap sample.
The final version moved the links to the stack, spread the sample,
estimated fan-out at multiple centers and limited the automatic directory. Forced modes are diagnostic
controls. In particular a non-reusing spatial plan in All probes once
per offer and still needs residual filtering.

```sh
export GOMAXPROCS=1 GOGC=100
go test -run '^TestGeoPosting|^TestHouseRadius' -count=1 .
go test -run '^$' -bench '^BenchmarkGeoPosting(Matrix|Scale)$' -benchtime=1x -v .
go test -run '^$' -bench '^BenchmarkGeoSearch$' -benchtime=300ms -count=3 -benchmem .
go test -run '^$' -bench '^Benchmark(GeoDispatch|Wide)Matrix$' -benchtime=1x -v .
export RULEIX_WIDE_HOLDOUT=1 RULEIX_GEO_HOLDOUT=1
go test -run '^$' -bench '^Benchmark(GeoDispatch|Wide)Matrix$' -benchtime=1x -v .
```

For the two large matrices the measurement copy keeps public Search and
its ordered reference checks, times only the public mode (Wide 4, Geo 2)
and wraps each fixture Build in sampleBuild. That helper disables GC for
one Build and measures live heap after GC with the input retained.
Its peak is the heap delta before GC, not process RSS. Public House cost
uses 12 warm Builds, 12 retained samples and one cold peak probe.
All size units below are decimal. Tails from a single run can vary.

## House and UUID

Mixed Search in µs per request. Build in ms per index. Allocated,
peak and live heap in kB per index. Objects count Build allocations.

| Plan | Residents | Mean | p50 | p95 | p99 | p99.9 | Build | Allocated | Objects | Peak | Live |
|---|---|---|---|---|---|---|---|---|---|---|---|
| Original | UUID | 13.30 | 12.42 | 21.58 | 33.75 | 58.67 | 120.53 | 2743.8 | 25457 | 6364.2 | 1856.6 |
| Original | 10 | 428.66 | 417.79 | 567.17 | 714.58 | 2334.54 | 46.74 | 10362.8 | 3669 | 10621.0 | 1855.4 |
| Original | 30 | 312.54 | 308.25 | 383.38 | 435.42 | 1696.67 | 33.59 | 7487.4 | 3666 | 7745.6 | 1339.3 |
| Original | 50 | 319.09 | 308.46 | 397.62 | 651.46 | 1710.42 | 29.90 | 7413.7 | 3665 | 7671.9 | 1265.6 |
| Original | 100 | 273.73 | 267.58 | 329.50 | 501.83 | 1420.62 | 25.85 | 6234.0 | 3664 | 6492.3 | 1167.3 |
| Original | 200 | 241.42 | 234.12 | 293.04 | 392.54 | 1216.54 | 22.02 | 4612.0 | 3662 | 4870.2 | 1069.0 |
| A | 50 | 205.98 | 198.29 | 361.75 | 438.42 | 972.17 | 24.68 | 6495.3 | 13087 | 6753.5 | 1201.0 |
| B | 50 | 23.61 | 25.25 | 35.83 | 38.29 | 41.33 | 28.55 | 7420.3 | 3681 | 7678.5 | 1268.8 |
| C | 50 | 154.42 | 144.88 | 281.46 | 311.75 | 451.75 | 23.96 | 5558.2 | 3675 | 5816.4 | 281.4 |
| AB | 50 | 25.28 | 27.12 | 38.17 | 41.38 | 52.54 | 24.48 | 6501.7 | 13102 | 6759.9 | 1204.0 |
| AC | 50 | 150.83 | 141.50 | 276.12 | 308.00 | 450.42 | 23.11 | 5637.5 | 4094 | 5895.7 | 321.1 |
| BC | 50 | 24.85 | 25.96 | 37.04 | 40.33 | 83.83 | 24.74 | 5564.6 | 3690 | 5822.8 | 284.3 |
| ABC | 50 | 25.01 | 26.38 | 37.67 | 41.88 | 90.62 | 23.95 | 5643.9 | 4110 | 5902.1 | 324.0 |
| Adaptive | UUID | 12.35 | 12.25 | 16.50 | 18.75 | 25.92 | 114.32 | 2743.8 | 25457 | 6364.2 | 1856.6 |
| Adaptive | 10 | 18.07 | 17.67 | 28.42 | 32.08 | 39.96 | 33.47 | 8200.9 | 6807 | 8459.1 | 622.5 |
| Adaptive | 30 | 21.43 | 22.25 | 32.62 | 36.12 | 43.04 | 26.75 | 5875.8 | 4566 | 6134.0 | 386.7 |
| Adaptive | 50 | 25.85 | 27.42 | 38.46 | 41.54 | 51.50 | 24.19 | 5671.2 | 4110 | 5929.3 | 310.3 |
| Adaptive | 100 | 31.21 | 33.79 | 44.21 | 48.38 | 71.83 | 20.97 | 4403.3 | 3804 | 4661.5 | 256.4 |
| Adaptive | 200 | 37.30 | 39.21 | 54.54 | 60.83 | 84.96 | 18.67 | 3447.7 | 3742 | 3705.9 | 223.7 |

Mixed mean in µs, by residents per home.

| Plan | 10 | 30 | 50 | 100 | 200 |
|---|---|---|---|---|---|
| Original | 428.66 | 312.54 | 319.09 | 273.73 | 241.42 |
| A | 79.41 | 149.27 | 205.98 | 303.07 | 491.67 |
| B | 16.41 | 20.64 | 23.61 | 29.39 | 37.07 |
| C | 68.62 | 104.89 | 154.42 | 245.76 | 403.83 |
| AB | 17.68 | 21.68 | 25.28 | 30.57 | 38.29 |
| AC | 65.84 | 106.13 | 150.83 | 243.39 | 386.79 |
| BC | 17.90 | 20.55 | 24.85 | 29.17 | 36.18 |
| ABC | 18.72 | 22.13 | 25.01 | 30.34 | 38.25 |
| Adaptive | 18.07 | 21.43 | 25.85 | 31.21 | 37.30 |

Build ms / allocated kB / peak kB / live kB, in that order.

| Plan | 10 | 30 | 50 | 100 | 200 |
|---|---|---|---|---|---|
| Original | 46.74 / 10362.8 / 10621.0 / 1855.4 | 33.59 / 7487.4 / 7745.6 / 1339.3 | 29.90 / 7413.7 / 7671.9 / 1265.6 | 25.85 / 6234.0 / 6492.3 / 1167.3 | 22.02 / 4612.0 / 4870.2 / 1069.0 |
| A | 36.60 / 8833.7 / 9091.9 / 1829.5 | 26.65 / 6729.8 / 6987.9 / 1338.9 | 24.68 / 6495.3 / 6753.5 / 1201.0 | 21.55 / 5175.2 / 5433.4 / 1045.2 | 18.90 / 3429.4 / 3687.6 / 888.8 |
| B | 43.87 / 10369.5 / 10627.7 / 1858.6 | 32.09 / 7494.1 / 7752.2 / 1342.5 | 28.55 / 7420.3 / 7678.5 / 1268.8 | 24.76 / 6240.7 / 6498.9 / 1170.5 | 20.88 / 4618.7 / 4876.8 / 1072.2 |
| C | 35.89 / 7734.2 / 7992.4 / 485.0 | 26.01 / 5679.9 / 5938.1 / 334.9 | 23.96 / 5558.2 / 5816.4 / 281.4 | 20.95 / 4341.9 / 4600.1 / 242.6 | 18.33 / 3404.8 / 3663.0 / 210.8 |
| AB | 36.51 / 8840.2 / 9098.4 / 1832.4 | 26.88 / 6736.2 / 6994.4 / 1341.6 | 24.48 / 6501.7 / 6759.9 / 1204.0 | 21.01 / 5181.6 / 5439.8 / 1048.1 | 18.48 / 3435.8 / 3694.0 / 891.5 |
| AC | 33.54 / 8063.5 / 8321.6 / 627.9 | 24.95 / 5820.2 / 6078.4 / 400.2 | 23.11 / 5637.5 / 5895.7 / 321.1 | 19.85 / 4383.3 / 4641.5 / 264.5 | 17.72 / 3434.8 / 3693.1 / 226.7 |
| BC | 34.36 / 7740.6 / 7998.8 / 487.9 | 26.22 / 5686.4 / 5944.5 / 337.8 | 24.74 / 5564.6 / 5822.8 / 284.3 | 21.04 / 4348.3 / 4606.5 / 245.5 | 18.30 / 3411.2 / 3669.4 / 213.7 |
| ABC | 35.26 / 8069.9 / 8328.0 / 630.7 | 26.38 / 5826.6 / 6084.8 / 403.1 | 23.95 / 5643.9 / 5902.1 / 324.0 | 21.62 / 4389.7 / 4647.9 / 267.4 | 18.45 / 3441.2 / 3699.4 / 229.4 |
| Adaptive | 33.47 / 8200.9 / 8459.1 / 622.5 | 26.75 / 5875.8 / 6134.0 / 386.7 | 24.19 / 5671.2 / 5929.3 / 310.3 | 20.97 / 4403.3 / 4661.5 / 256.4 | 18.67 / 3447.7 / 3705.9 / 223.7 |

Fresh cohort means in µs, ordered as original → adaptive.

| Cohort | UUID | 10 | 30 | 50 | 100 | 200 |
|---|---|---|---|---|---|---|
| mixed | 13.30 → 12.35 | 428.66 → 18.07 | 312.54 → 21.43 | 319.09 → 25.85 | 273.73 → 31.21 | 241.42 → 37.30 |
| tiny | 9.18 → 8.98 | 440.43 → 11.68 | 324.62 → 13.64 | 346.20 → 14.71 | 275.80 → 19.14 | 247.52 → 23.41 |
| medium | 12.98 → 12.78 | 422.72 → 19.92 | 327.67 → 24.38 | 325.40 → 28.97 | 266.49 → 35.78 | 227.33 → 42.82 |
| broad | 15.49 → 14.10 | 378.03 → 21.60 | 310.02 → 27.58 | 301.20 → 31.63 | 254.52 → 34.67 | 219.10 → 43.65 |
| zero | 1.70 → 1.41 | 148.72 → 7.46 | 139.00 → 7.68 | 132.34 → 7.42 | 130.10 → 7.56 | 118.72 → 7.32 |
| storezero | 1.53 → 1.45 | 1.37 → 1.34 | 1.86 → 1.34 | 1.75 → 1.30 | 2.13 → 1.29 | 1.30 → 1.31 |
| slotzero | 1.88 → 1.29 | 1.25 → 1.19 | 1.52 → 1.23 | 1.20 → 1.25 | 1.79 → 1.22 | 1.24 → 1.18 |
| intersectzero | 3.20 → 2.81 | 56.80 → 7.49 | 49.76 → 10.69 | 44.10 → 12.19 | 46.88 → 17.27 | 40.90 → 19.61 |

All forced variants at 50 residents, mean / p99 in µs.

| Cohort | A | B | C | AB | AC | BC | ABC |
|---|---|---|---|---|---|---|---|
| mixed | 205.98 / 438.42 | 23.61 / 38.29 | 154.42 / 311.75 | 25.28 / 41.38 | 150.83 / 308.00 | 24.85 / 40.33 | 25.01 / 41.88 |
| tiny | 88.21 / 177.75 | 13.29 / 26.92 | 61.02 / 139.54 | 13.77 / 27.50 | 60.01 / 136.88 | 14.05 / 33.83 | 13.89 / 28.33 |
| medium | 230.22 / 375.79 | 27.22 / 38.92 | 179.75 / 305.58 | 28.26 / 40.12 | 179.62 / 312.75 | 28.21 / 40.54 | 29.25 / 71.62 |
| broad | 303.52 / 417.75 | 30.27 / 38.21 | 231.41 / 312.50 | 31.53 / 39.29 | 234.24 / 364.67 | 32.62 / 79.54 | 33.01 / 81.67 |
| zero | 4.73 / 4.92 | 5.88 / 6.17 | 4.09 / 4.33 | 5.97 / 6.38 | 4.74 / 5.00 | 6.08 / 6.54 | 6.19 / 7.08 |
| storezero | 1.32 / 1.42 | 1.29 / 1.33 | 1.32 / 1.42 | 1.30 / 1.33 | 1.34 / 1.33 | 1.46 / 3.29 | 1.36 / 1.46 |
| slotzero | 1.46 / 2.71 | 1.18 / 1.21 | 1.22 / 1.29 | 1.20 / 1.29 | 1.20 / 1.29 | 1.22 / 1.29 | 1.31 / 2.67 |
| intersectzero | 173.31 / 380.33 | 11.17 / 30.29 | 123.24 / 286.17 | 11.91 / 31.50 | 125.95 / 294.54 | 11.24 / 31.17 | 11.61 / 32.29 |

## Standalone control

Median ns/op from three GeoSearch runs at each size.

| Plan | 1K | 10K | 100K | 1M |
|---|---|---|---|---|
| Original | 201.9 | 582.8 | 3970.0 | 66324.0 |
| A | 278.1 | 1880.0 | 19150.0 | 213847.0 |
| B | 245.2 | 884.1 | 7563.0 | 152167.0 |
| C | 200.6 | 572.2 | 3844.0 | 66324.0 |
| AB | 280.4 | 1785.0 | 18068.0 | 207576.0 |
| AC | 265.3 | 1815.0 | 18012.0 | 193074.0 |
| BC | 243.0 | 852.5 | 7177.0 | 159327.0 |
| ABC | 277.0 | 1836.0 | 18488.0 | 201673.0 |
| Adaptive | 200.2 | 569.0 | 3838.0 | 61769.0 |

## Diagnostic counters

Per mixed request of 100 offers at 50 residents. Instrumentation is outside timing.

| Mode | Chords | ID-checks | Probes | Candidates | Hit-shapes | Owners | Reuses | Unique-IDs |
|---|---|---|---|---|---|---|---|---|
| Original | 24562.506 | 1847.07 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 |
| A | 8759.93 | 0.0 | 100.0 | 8759.93 | 5594.78 | 5594.78 | 0.0 | 5594.78 |
| B | 64.838 | 0.0 | 1.0 | 64.838 | 55.948 | 55.948 | 99.0 | 55.948 |
| C | 824.35 | 0.0 | 100.0 | 824.35 | 100.0 | 5594.78 | 0.0 | 5594.78 |
| AB | 87.599 | 0.0 | 1.0 | 87.599 | 55.948 | 55.948 | 99.0 | 55.948 |
| AC | 188.25 | 0.0 | 100.0 | 188.25 | 100.0 | 5594.78 | 0.0 | 5594.78 |
| BC | 8.243 | 0.0 | 1.0 | 8.243 | 1.0 | 55.948 | 99.0 | 55.948 |
| ABC | 1.883 | 0.0 | 1.0 | 1.883 | 1.0 | 55.948 | 99.0 | 55.948 |
| Adaptive | 1.883 | 0.0 | 1.0 | 1.883 | 1.0 | 55.948 | 99.0 | 55.948 |

Adaptive, by occupancy. Candidates count physical shapes before refinement. Owners count visited links before duplicate suppression.

| Residents | Chords | ID-checks | Probes | Candidates | Hit-shapes | Owners | Reuses | Unique-IDs |
|---|---|---|---|---|---|---|---|---|
| 10 | 2.206 | 0.0 | 1.0 | 2.206 | 1.0 | 17.658 | 99.0 | 17.658 |
| 30 | 2.017 | 0.0 | 1.0 | 2.017 | 1.0 | 36.926 | 99.0 | 36.926 |
| 50 | 1.883 | 0.0 | 1.0 | 1.883 | 1.0 | 55.948 | 99.0 | 55.948 |
| 100 | 1.329 | 0.0 | 1.0 | 1.329 | 1.0 | 93.218 | 99.0 | 93.218 |
| 200 | 1.234 | 0.0 | 1.0 | 1.234 | 1.0 | 156.869 | 99.0 | 156.869 |

## Geometry and point reuse

512 IDs × eight links, variable 10–110 m radii, 100 offers, 256 rotating samples per cell. Median µs for 1 / 4 / 100 distinct points.

| Shapes | Spacing° | Original | B | BC | ABC | Adaptive |
|---|---|---|---|---|---|---|
| 128 | 0.003 | 25.75 / 87.38 / 174.38 | 13.42 / 15.12 / 54.42 | 13.33 / 14.71 / 43.88 | 13.21 / 14.46 / 41.83 | 13.67 / 14.92 / 42.17 |
| 512 | 0.003 | 26.79 / 88.62 / 179.88 | 8.75 / 9.88 / 36.71 | 8.62 / 9.75 / 32.38 | 8.50 / 9.38 / 26.58 | 8.50 / 9.42 / 26.54 |
| 4096 | 0.003 | 26.62 / 87.33 / 178.96 | 4.92 / 5.79 / 26.96 | 4.96 / 5.83 / 26.83 | 4.79 / 5.38 / 19.50 | 26.50 / 86.79 / 172.96 |
| 128 | 0.0003 | 26.00 / 91.25 / 187.29 | 90.88 / 108.67 / 572.62 | 92.42 / 102.00 / 312.00 | 92.62 / 101.96 / 328.42 | 27.12 / 94.38 / 193.12 |
| 128 | 1e-05 | 25.25 / 38.71 / 117.50 | 21.71 / 35.04 / 115.54 | 22.62 / 39.50 / 119.42 | 22.25 / 38.29 / 119.33 | 20.83 / 33.29 / 115.17 |

## Standalone Build and rotating queries

One cold Build per cell. 1,024 preallocated scalar requests per cell. Tail values at this sample size are exploratory. Search time in ns.

| N | Plan | Build-ms | Alloc-kB | Objects | Peak-kB | Live-kB | p50 | p95 | p99 | p99.9 | B/op | allocs/op |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1000 | Original | 0.28 | 283.8 | 72 | 283.8 | 103.5 | 333 | 458 | 500 | 2000 | 35 | 2.17 |
| 1000 | A | 0.68 | 304.8 | 620 | 304.8 | 105.8 | 917 | 1208 | 1375 | 9375 | 35 | 2.17 |
| 1000 | B | 1.51 | 304.8 | 76 | 304.8 | 105.4 | 875 | 1334 | 1667 | 9834 | 35 | 2.17 |
| 1000 | AB | 0.61 | 304.8 | 620 | 304.8 | 105.8 | 917 | 1208 | 1375 | 6792 | 35 | 2.17 |
| 1000 | C | 0.99 | 638.2 | 105 | 638.2 | 103.3 | 708 | 958 | 1042 | 1833 | 35 | 2.17 |
| 1000 | AC | 0.90 | 659.2 | 654 | 659.2 | 105.8 | 917 | 1167 | 1250 | 2000 | 35 | 2.17 |
| 1000 | BC | 1.79 | 659.2 | 110 | 659.2 | 105.4 | 959 | 1333 | 1500 | 1750 | 35 | 2.17 |
| 1000 | ABC | 0.90 | 659.2 | 654 | 659.2 | 105.8 | 916 | 1167 | 1292 | 1875 | 35 | 2.17 |
| 1000 | Adaptive | 0.59 | 283.6 | 70 | 283.6 | 103.3 | 708 | 958 | 1083 | 3292 | 35 | 2.17 |
| 10000 | Original | 5.24 | 3237.9 | 143 | 3237.9 | 829.7 | 2750 | 3333 | 3625 | 3875 | 135 | 4.85 |
| 10000 | A | 3.84 | 3288.1 | 2605 | 3288.1 | 782.1 | 5584 | 6458 | 14334 | 39708 | 135 | 4.85 |
| 10000 | B | 15.96 | 3685.8 | 154 | 3685.8 | 893.9 | 3708 | 4875 | 5625 | 6417 | 135 | 4.85 |
| 10000 | AB | 2.51 | 3288.1 | 2605 | 3288.1 | 782.1 | 2083 | 6209 | 12583 | 21333 | 135 | 4.85 |
| 10000 | C | 3.69 | 6968.8 | 244 | 6968.8 | 829.7 | 2792 | 4083 | 6042 | 19375 | 135 | 4.85 |
| 10000 | AC | 8.49 | 7018.7 | 2705 | 7018.7 | 782.1 | 2291 | 6458 | 13625 | 25167 | 135 | 4.85 |
| 10000 | BC | 17.43 | 7416.4 | 254 | 7416.4 | 893.9 | 3792 | 4917 | 5791 | 6625 | 135 | 4.85 |
| 10000 | ABC | 8.59 | 7018.7 | 2705 | 7018.7 | 782.1 | 5583 | 6209 | 6459 | 6875 | 135 | 4.85 |
| 10000 | Adaptive | 5.15 | 3237.9 | 143 | 3237.9 | 829.7 | 1417 | 1917 | 5250 | 6125 | 135 | 4.85 |
| 100000 | Original | 23.03 | 41375.3 | 615 | 41375.3 | 7702.8 | 12625 | 27750 | 34959 | 73583 | 1395 | 14.56 |
| 100000 | A | 20.82 | 36772.7 | 4812 | 36772.7 | 7641.5 | 30625 | 105125 | 127500 | 168333 | 1395 | 14.56 |
| 100000 | B | 153.25 | 41746.7 | 632 | 41746.7 | 8512.4 | 18500 | 38000 | 45000 | 48625 | 1395 | 14.56 |
| 100000 | AB | 20.25 | 36772.7 | 4812 | 36772.7 | 7641.5 | 32250 | 112834 | 139708 | 214292 | 1395 | 14.56 |
| 100000 | C | 42.89 | 80488.3 | 1177 | 80488.3 | 7702.8 | 11792 | 13250 | 14250 | 18667 | 1395 | 14.56 |
| 100000 | AC | 33.48 | 75885.5 | 5373 | 75885.5 | 7641.5 | 30750 | 51584 | 159125 | 295250 | 1395 | 14.56 |
| 100000 | BC | 182.41 | 80859.4 | 1193 | 80859.4 | 8512.4 | 18458 | 41333 | 51042 | 667584 | 1395 | 14.56 |
| 100000 | ABC | 34.01 | 75885.5 | 5373 | 75885.5 | 7641.5 | 29916 | 35041 | 39375 | 73250 | 1395 | 14.56 |
| 100000 | Adaptive | 25.99 | 41375.3 | 615 | 41375.3 | 7702.8 | 12000 | 29667 | 39500 | 206166 | 1395 | 14.56 |
| 1000000 | Original | 369.29 | 438712.0 | 8315 | 438712.0 | 79399.8 | 134792 | 152750 | 341000 | 510834 | 13909 | 121.9 |
| 1000000 | A | 289.78 | 391020.7 | 32158 | 391020.7 | 72985.9 | 729458 | 784916 | 1807375 | 3113417 | 13909 | 121.9 |
| 1000000 | B | 2093.43 | 484686.0 | 8328 | 484686.0 | 89031.6 | 209209 | 221417 | 235250 | 263500 | 13909 | 121.9 |
| 1000000 | AB | 265.59 | 390983.8 | 32154 | 390983.8 | 72985.9 | 698250 | 774083 | 821708 | 1682125 | 13909 | 121.9 |
| 1000000 | C | 587.70 | 898424.9 | 16559 | 898424.9 | 79399.8 | 131583 | 153500 | 381792 | 416125 | 13909 | 121.9 |
| 1000000 | AC | 501.77 | 850708.8 | 40405 | 850708.8 | 72985.9 | 721083 | 777750 | 1100417 | 2038292 | 13909 | 121.9 |
| 1000000 | BC | 2344.86 | 944030.0 | 16571 | 944030.0 | 89031.6 | 203250 | 217208 | 237541 | 261583 | 13909 | 121.9 |
| 1000000 | ABC | 496.77 | 850745.7 | 40409 | 850745.7 | 72985.9 | 621334 | 751542 | 771375 | 858125 | 13909 | 121.9 |
| 1000000 | Adaptive | 295.02 | 438749.0 | 8319 | 438749.0 | 79399.8 | 132250 | 158042 | 540833 | 1128084 | 13909 | 121.9 |

## Wide and Geo Dispatch

Paired median / p95 of Search time ratios to original across cells (not latency percentiles). Build columns are medians across fixtures for seed 11. Heap allocation with GC disabled also estimates the peak.

| Suite | Mode | Seed-11 | Holdout-7919 | Build-ms | Alloc-kB | Objects | Live-kB |
|---|---|---|---|---|---|---|---|
| Geo | Original | 1.0 / 1.0 | 1.0 / 1.0 | 169.41 | 47949.9 | 24262 | 9745.5 |
| Wide | Original | 1.0 / 1.0 | 1.0 / 1.0 | 3.01 | 2199.5 | 2232 | 289.3 |
| Geo | A | 0.957 / 1.101 | 0.968 / 1.098 | 26.48 | 39852.6 | 24336 | 7919.4 |
| Wide | A | 1.018 / 2.681 | 0.993 / 1.603 | 2.19 | 2199.5 | 2242 | 289.3 |
| Geo | B | 1.012 / 1.973 | 0.958 / 1.048 | 168.58 | 47950.2 | 24263 | 9745.8 |
| Wide | B | 1.001 / 1.255 | 0.982 / 1.119 | 2.96 | 2199.5 | 2233 | 289.3 |
| Geo | C | 0.959 / 1.082 | 0.962 / 1.073 | 175.27 | 87079.4 | 24824 | 9745.5 |
| Wide | C | 1.029 / 6.077 | 1.024 / 7.827 | 2.16 | 2199.5 | 2230 | 247.2 |
| Geo | AB | 0.962 / 1.127 | 0.948 / 1.035 | 26.39 | 39852.6 | 24336 | 7919.4 |
| Wide | AB | 1.003 / 1.602 | 1.0 / 1.498 | 2.16 | 2199.5 | 2242 | 289.3 |
| Geo | AC | 0.979 / 1.126 | 0.973 / 1.147 | 41.28 | 78981.7 | 24900 | 7919.5 |
| Wide | AC | 1.016 / 6.309 | 1.036 / 7.86 | 2.11 | 2199.5 | 2230 | 247.2 |
| Geo | BC | 0.96 / 1.033 | 0.972 / 1.139 | 174.54 | 87079.3 | 24824 | 9745.8 |
| Wide | BC | 1.024 / 4.82 | 1.026 / 4.874 | 2.09 | 2199.5 | 2230 | 247.2 |
| Geo | ABC | 0.958 / 1.028 | 0.952 / 1.024 | 39.16 | 78981.7 | 24897 | 7919.4 |
| Wide | ABC | 1.022 / 4.81 | 1.023 / 4.833 | 2.06 | 2199.5 | 2230 | 247.2 |
| Geo | Adaptive | 0.951 / 1.071 | 0.961 / 1.081 | 165.25 | 47950.0 | 24262 | 9745.5 |
| Wide | Adaptive | 0.976 / 1.108 | 0.984 / 1.127 | 2.81 | 2199.5 | 2232 | 289.3 |

## Interpretation and checks

* At 50 residents the mixed bank hit fraction rises from 0.08219 with
  UUIDs to 0.2867 with homes. Output rises from 0.09750 to 0.8773 IDs
  per offer. The transformation intentionally expands coverage. The
  geographic variants preserve the same bank metrics. The physical
  counts go from 25,980 / 19,602 / 17,931 / 15,873 / 13,854 links to
  2,592 / 864 / 519 / 260 / 130 circles. The five Exact directories
  contain 2,506 / 1,028 / 733 / 443 / 230 keys.
* At 50 residents A reduces distance checks but repeats the lookup
  and owner expansion 100 times. B on the existing tree removes 99 of
  those lookups. C reduces the live shape storage. BC versus ABC shows
  why reducing the number of distance checks need not produce
  a similar time difference. Both plans still expand about 56 owners
  and apply condition-specific filters. Exact reduces 8.24 checks to
  1.88 here. With 512 shapes and 100 distinct points it cuts median
  latency from 32.38 to 26.58 µs. That workload favors retaining Exact
  when the directory fits. The automatic gate deliberately leaves the
  unshared 4,096-shape case on the ordinary path. The forced fast result
  there suggests a separate opportunity if it can fit the memory budget.
* The first reuse prototype used Typed masks over the complete geographic
  result. At 50 residents it took about 33 µs. A proof of disjoint
  equality postings lets Search filter just the relevant bucket. An
  early scratch pool also reported up to 4 B/request in individual
  House cohorts after GC despite rounded zero allocations. Link storage
  moved to the stack to avoid that pool refill.
* The single-center overlap heuristic missed a cluster edge at spacing
  0.0003°. In the initial sweep automatic selection took 87.1 versus
  26.5 µs for one point. Reproduction used the same 128-shape fixture,
  12,000 rotating one-point batches, modes 0/7/8/8/7/0, CPU and memory
  profiles. Original took 26.83/26.79 µs, forced ABC 92.95/89.23,
  revised automatic 27.08/27.31. In forced ABC filterPointBucket
  accounted for 87.9% inclusive CPU and Roaring Contains for 68.1%.
  The broader result requires repeated residual membership decisions.
  The multi-center gate restores the ordinary Wide plan, including
  prepared projections. On the fixed matrix, adaptive and original
  Build allocated the same 1,431,712 bytes and retained 292,792 bytes
  in this case. No tuning depends on the number of stores or residents.
* Wide and Geo Dispatch have one stored location per ID. The default
  bypasses shared planning before allocating a directory. Forcing a
  global lookup on broad postings can visit thousands of unrelated
  owners for a small exact group. Interning can also displace the
  uniform group shortcut. On Wide the forced ABC p95 cell ratios were
  4.81 and 4.83. These controls are unsuitable as unconditional defaults.
* The counters above use a separate instrumented build, resetting
  immediately after warm-up and before timing. Count contains calls,
  direct chain checks (including projected heads), collect calls, shape
  candidates, accepted shapes, owner additions, rows reusing a result
  and the popcount of each result. A zero in a column for a bypassed
  stage indicates no invocation. Counted IDs are before residual checks.
* CPU and heap profiles used the mixed 50-resident selector at 10,000x
  and Build at 20x with -cpuprofile, -memprofile and -memprofilerate=16384.
  Use go tool pprof with -tagfocus=phase=search for Search and compare
  alloc_space and inuse_space separately. The baseline spent 54.7%
  inclusive in projectedCircle and 13.6% in geoTree.matches. Build
  profiling attributes 0.11 s to BVH construction in the baseline and
  0.03 s to planning in forced ABC. Heap profiles include dump loading.
  The Build-only measurements above isolate allocation and retention.
* Forcing B alone selects Packed BVH for the spatial input to reuse.
  At 1M unique circles the scalar GeoSearch benchmark cannot reuse
  points. The existing adaptive grid is faster. A forced Exact posting
  on this distribution also has to refine every entry without the
  ordinary grid's subcell filter. The default retains the original grid.
  The observed Search allocations for standalone GeoSearch include
  bitmap materialization. Zero Search allocations apply to the public
  UUID and House batches with warmed preallocated output.
* Scan parity covers mixed and non-adjacent points across chunks,
  contiguous and overlapping ID groups, invalid and missing queries,
  spherical boundaries, wildcard and exclusion fallbacks, distinct
  radii at one center, large skew and concurrent use. The House oracle
  checks the same dump separately. The staged measurement binaries
  contain no counter instrumentation except for the diagnostic runs.

## Interleaved confirmation

Repeat the UUID cohorts, 50-resident mixed, storezero and slotzero,
50-resident Build and Retained and the fixed GeoSearch sizes in
original / adaptive / adaptive / original order, one process at a time,
using the same parameters and one 300 ms GeoSearch sample per size in
each pass. The table gives medians of the initial result and both repeats.
Peak is still a single sample. Search on all 48 original and adaptive
public workloads reported 0 B/op and 0 allocs/op.

| 100-offer mixed | Mean µs | p99 µs | Build ms | Allocated kB | Build objects | Live kB |
|---|---|---|---|---|---|---|
| Original House 50 | 298.77 | 475.13 | 29.90 | 7,414 | 3,666 | 1,266 |
| Adaptive House 50 | 24.93 | 40.25 | 23.95 | 5,672 | 4,110 | 310 |
| Original UUID | 11.80 | 18.04 | | | | |
| Adaptive UUID | 11.96 | 18.17 | | | | |

Median storezero was 1.341 → 1.344 µs and slotzero 1.208 → 1.228 µs.
The ranges overlap for these short controls and UUID. No consistent
change of execution or allocation was observed. Across both Wide seeds
no zero-allocation cell gained allocations. Some already allocating
cells varied in bytes. Geo Dispatch allocation counts matched throughout.

At 50 residents the adaptive index is about 12× faster than the original
House index and takes 2.08× the UUID time. Build allocates 444 more
objects despite a 23.5% drop in total allocated bytes. The forced ABC
Build heap profile attributes 9.30 MB cumulatively to compaction and
2.03 MB to the directory across the profiled process. The original
BVH build and repeated ID chains are absent. A longer 100,000-request
adaptive CPU profile attributes 73.2% inclusive of search-labeled
samples to partitionRows, including 56.8% in filterPointBucket.

For the 1M scalar control, separate 1.2 s CPU and heap profiles measured
65.63 µs original, 200.67 µs A, 151.51 µs B and 63.84 µs adaptive, all
124 allocs/op. Restricting the CPU profile to spatial search, forced A
spent 72% inclusive in expandCircle, forced B 94% in scanCircles.
Original and adaptive both used geoGrid.search.
