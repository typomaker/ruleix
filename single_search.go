package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// A one-query request cannot reuse a Local equality result. With no wildcard,
// the immutable posting is already the complete ordered result; read it under
// the Search lock without copying it through scratch and a cold query cache.
func appendSingleEquality[C any, ID comparable](root Rule[C], value C, values []ID, dst *[]ID) (bool, bool) {
	source, ok := root.(interface {
		sharedWildcard() *roaring.Bitmap
		concreteMatchSet(C) *equalitySet
	})
	if !ok || !source.sharedWildcard().IsEmpty() {
		return false, false
	}
	set := source.concreteMatchSet(value)
	if set == nil {
		return false, true
	}
	before := len(*dst)
	if set.bits != nil {
		*dst = appendBitmapValues(set.bits, values, *dst)
	} else if set.small != nil {
		for _, id := range set.small {
			*dst = append(*dst, values[id])
		}
	} else {
		*dst = append(*dst, values[set.single])
	}
	return len(*dst) != before, true
}
