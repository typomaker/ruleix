# Geographic queries

Use a point getter for both stored centers and query locations. Only stored
rows need a radius. For a struct with Location and RadiusMeters fields:

```go
rule := ruleix.WithinRadiusBy(
	func(c Constraint) (ruleix.GeoPoint, bool) { return c.Location, c.HasLocation },
	func(c Constraint) (float64, bool) { return c.RadiusMeters, c.HasRadius },
)
```

Supply degrees, for example `ruleix.GeoPoint{Lat: 55.75, Lon: 37.62}`.
Latitude must be within ±90° and longitude within ±180°. Build rejects
invalid centers and missing, negative or nonfinite radii for present centers.
An absent center is a wildcard and skips the radius getter.

Query points on the boundary count. Zero meters matches the same location.
Missing or invalid query points match only stored wildcards. With repeated
IDs, any complete circle may match. The spherical model ignores altitude.
See [distance, poles and date line](../geo-radius.md).

Keep geographic filters outside [Lossy](lossy.md). You can combine an
exact circle with a separately bounded equality filter in the same All.
