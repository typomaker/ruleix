package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Standalone broad batches emit cached results directly. Estimate only a miss,
// and keep bounded selections on the native path without materializing a bitmap.
// Repeated broad keys amortize materialization; unique/small keys can lose to
// direct native execution. A miss currently captures the key and estimates again;
// a small result then falls back and may repeat the estimate (dispatch audit).
type nativeBatchBitmapSource[T any] interface {
	nativeBatchBitmap(T, *bitmapPool) (*roaring.Bitmap, bool)
}

func (r *orderedRule[T, V]) nativeBatchBitmap(v T, pool *bitmapPool) (*roaring.Bitmap, bool) {
	value := getOptional(r.get, v)
	node := &pool.local[int(r.nodeID)]
	cache, _ := node.ordered.(*valueBitmapCache[V])
	if cache != nil {
		if bits, found := comparedValueCacheLookup(cache, value, r.compare); found {
			return bits, true
		}
	}
	if r.estimateCardinality(v) <= allCandidateScanLimit {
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

func (r *compareByRule[T, V]) nativeBatchBitmap(v T, pool *bitmapPool) (*roaring.Bitmap, bool) {
	value := getOptional(r.value, v)
	node := &pool.local[int(r.nodeID)]
	cache, _ := node.compareBy.(*valueBitmapCache[V])
	if cache != nil {
		if bits, found := comparedValueCacheLookup(cache, value, r.compare); found {
			return bits, true
		}
	}
	if r.estimateCardinality(v) <= allCandidateScanLimit {
		return nil, false
	}
	if cache == nil {
		cache = newValueBitmapCache[V](pool, r.nodeID)
		node.compareBy = cache
	}
	bits := cache.replace(value, pool)
	r.searchMatches(v, bits, pool)
	return bits, true
}
