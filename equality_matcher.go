package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func addEqualityMatches[K comparable](
	wildcard *roaring.Bitmap,
	values *equalityIndex[K],
	key optionalValue[K],
	dst *roaring.Bitmap,
) {
	dst.Or(wildcard)
	if key.ok {
		if set := values.get(key.value); set != nil {
			set.addTo(dst)
		}
	}
}

// intersectEqualitySet keeps immutable bitmap postings on the direct And
// path. Only compact array/singleton postings need a temporary bitmap because
// Roaring cannot intersect a bitmap with those native representations.
func intersectEqualitySet(set *equalitySet, dst *roaring.Bitmap, pool *bitmapPool) {
	if set == nil {
		dst.Clear()
		return
	}
	if set.bits != nil {
		if intersectionMode(set.capacity) != intersectionFull {
			dst.And(set.bits)
		}
		return
	}
	concrete := pool.get()
	set.addTo(concrete)
	dst.And(concrete)
	pool.put(concrete)
}
