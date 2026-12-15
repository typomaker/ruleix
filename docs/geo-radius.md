# WithinRadiusBy

Each stored point defines a closed spherical cap. Latitude must be in
[-90, 90] and longitude in [-180, 180] degrees. Build rejects invalid centers
and missing, negative or nonfinite radii. Without a center the ID is a
wildcard and Build skips the radius getter. Search reads only the point.
Missing and invalid query points match only stored wildcards. Repeated IDs
match if any of their circles matches. The usual first-seen ID order and
exclusion semantics apply.

The model is a sphere of radius 6,371,008.8 meters. It ignores altitude
and ellipsoidal corrections. Zero radius means the same point, including
equivalent longitudes at a pole and ±180 degrees at the date line. A radius
of at least half the circumference covers the globe.

Build converts centers to unit vectors and angles to squared chord lengths.
For angles above π/2 it stores the negative squared chord of the complementary
cap. Search compares distance from the antipode in that case, preserving
precision near π. Negative zero represents the entire globe.

## Traversal and composition

Up to 12 circles use a linear scan. Larger inputs split at the median along
the widest center axis until each leaf fits that limit. The bounding boxes
enclose the circles, with outward rounding for floating-point error.
Caps larger than a hemisphere use a conservative full-sphere bound.
Nodes occupy a single preorder slice. A miss jumps to the first node beyond
the subtree. Overlapping or very large circles can require a full scan.
Storage is linear in circles and dense internal IDs.

All uses its existing cost model to switch to direct ID checks after a
selective operand. One-based links into the same circle slice preserve all
centers for each ID without copying coordinates. Large candidate sets can
instead intersect the bitmap produced by tree traversal. Planning uses a
conservative upper bound, counting only wildcards for points outside the
root box. Published data is immutable and shared across concurrent queries.

## Local search measurements

Apple M1 Max, darwin/arm64, Go 1.27.3, base 9fb6796e plus the new production
files (SHA-256 of the Git diff for geo.go and geo_bvh.go
`9a33f61bacbf3de77c9c30d98de6777f2424854221b5e49af1523517330f1f1f`).
The base has no equivalent geographic operator. Run
`GOMAXPROCS=1 GOGC=100 go test -run '^$' -bench '^BenchmarkGeoSearch$' -benchmem -benchtime=300ms -count=3 .`.
Each sample repeats a single public Search query at the first stored center,
reusing the destination. PCG seeds 123 and 456 generate uniform coordinates
in [-5°, 5°) on each axis and radii in [0, 50 km). Build is outside timing.

| Circles | Median ns/op | Median B/op | Allocations/op |
| ---: | ---: | ---: | ---: |
| 1,000 | 261.1 | 32 | 2 |
| 10,000 | 862.6 | 144 | 5 |
| 100,000 | 7,156 | 1,568 | 15 |
| 1,000,000 | 157,205 | 14,876 | 124 |

These numbers describe one repeated point. They do not measure fresh-query
latency, retained memory or worst-case overlap.
