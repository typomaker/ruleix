package ruleix

import "unsafe"

// Packed storage is a lower bound: Go map buckets, allocator rounding and
// bitmap container capacity remain covered by the whole-Index heap sample.
func sourceRegistryCensus(stats map[string]uint64, registry *bitmapSourceRegistry) {
	if registry == nil {
		return
	}
	stats["source-registry-header-B"] = uint64(unsafe.Sizeof(*registry))
	stats["source-canonicals"] = uint64(len(registry.canonical))
	stats["source-collision-buckets"] = uint64(len(registry.collisions))
	entryBytes := uint64(unsafe.Sizeof(bitmapFingerprint{})) + uint64(unsafe.Sizeof(internedBitmap{}))
	packed := uint64(len(registry.canonical)) * entryBytes
	for _, bucket := range registry.collisions {
		stats["source-collisions"] += uint64(len(bucket))
		stats["source-collision-capacity"] += uint64(cap(bucket))
		packed += uint64(unsafe.Sizeof(bitmapFingerprint{})) + uint64(unsafe.Sizeof(bucket))
		packed += uint64(cap(bucket)) * uint64(unsafe.Sizeof(internedBitmap{}))
	}
	stats["source-record-lower-B"] = packed
	stats["source-next-ID"] = uint64(registry.nextID)
	if registry.free != nil {
		stats["source-free-IDs"] = registry.free.GetCardinality()
		stats["source-free-encoded-B"] = registry.free.GetSizeInBytes()
	}
}
