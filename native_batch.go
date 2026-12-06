package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// A ready bitmap is returned with true. False publishes at most eight IDs in
// pool.partial for immediate output, including an explicit count of zero.
// Broad repeated keys reuse bitmaps; small misses share their captured key and
// cardinality with native emission instead of restarting searchNative.
type nativePreparedBatchSource[T any] interface {
	prepareNativeBatch(T, *bitmapPool) (*roaring.Bitmap, bool)
}

func (r *orderedRule[T, V]) prepareNativeBatch(v T, pool *bitmapPool) (*roaring.Bitmap, bool) {
	value := getOptional(r.get, v)
	node := &pool.local[int(r.nodeID)]
	cache, _ := node.ordered.(*valueBitmapCache[V])
	if cache != nil {
		if bits, found := comparedValueCacheLookup(cache, value, r.compare); found {
			return bits, true
		}
	}
	if card := r.nativeValueCardinality(value); card <= allCandidateScanLimit {
		if card == 0 {
			pool.partial.count = 0
		} else {
			r.prepareNativeSmallValue(value, pool)
		}
		return nil, false
	}
	if cache == nil {
		cache = newValueBitmapCache[V](pool, r.nodeID)
		node.ordered = cache
	}
	bits := cache.replace(value, pool)
	r.searchMatches(value, bits, pool)
	return bits, true
}

func (r *compareByRule[T, V]) prepareNativeBatch(v T, pool *bitmapPool) (*roaring.Bitmap, bool) {
	value := getOptional(r.value, v)
	node := &pool.local[int(r.nodeID)]
	cache, _ := node.compareBy.(*valueBitmapCache[V])
	if cache != nil {
		if bits, found := comparedValueCacheLookup(cache, value, r.compare); found {
			return bits, true
		}
	}
	if card := r.nativeValueCardinality(value); card <= allCandidateScanLimit {
		if card == 0 {
			pool.partial.count = 0
		} else {
			r.prepareNativeSmallValue(value, pool)
		}
		return nil, false
	}
	if cache == nil {
		cache = newValueBitmapCache[V](pool, r.nodeID)
		node.compareBy = cache
	}
	bits := cache.replace(value, pool)
	r.searchMatchesValue(value, bits, pool)
	return bits, true
}
