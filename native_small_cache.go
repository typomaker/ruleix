package ruleix

// Build proves a bounded EQ source has no wildcard. Its hot cache path returns
// the contiguous posting view without reconstructing the larger candidate.
func (r *compareByRule[T, V]) cachedSmallPosting(v T, pool *bitmapPool) (nativePosting, bool) {
	if !r.nativeSmall || pool.local == nil {
		return nativePosting{}, false
	}
	cache, ok := pool.local[int(r.nodeID)].compareBy.(*nativeLeafCache[V])
	if !ok || cache.buffer == nil {
		candidate, eligible := r.cachedNativeCandidate(v, pool, false)
		return candidate.posting(), eligible
	}
	value := getOptional(r.value, v)
	buffer := cache.buffer
	for position := range buffer.entries {
		entry := &buffer.entries[position]
		if entry.key.ok == value.ok && (!value.ok || r.compare(entry.key.value, value.value) == 0) {
			return entry.nativePosting, true
		}
	}
	candidate, _ := r.nativeCandidateForValue(value)
	posting := candidate.posting()
	buffer.remember(value, posting)
	return posting, true
}
