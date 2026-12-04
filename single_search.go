package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func (ix *Index[C, ID]) searchSingle(value C, dst *[]ID, local *localContext[C, ID], work *batchWork) bool {
	if work != nil {
		work.fallbackOffers++
	}
	if !local.observed {
		if root, ok := ix.root.(*allRule[C]); ok {
			before := len(*dst)
			searchAllMatches(root, ix.borrowValues(), local.pool, ix.exclusions, value, dst, nil)
			return len(*dst) != before
		}
		if matched, supported := appendSingleEquality(ix.root, value, ix.borrowValues(), dst, local.pool); supported {
			return matched
		}
	}
	return ix.search(value, dst, local.pool)
}

// A one-query request cannot reuse a Local equality result. With no wildcard,
// the immutable posting is already the complete ordered result; read it under
// the pinned read view without copying it through scratch and a cold query cache.
func appendSingleEquality[C any, ID comparable](
	root Rule[C], value C, values *searchValues[ID], dst *[]ID, pool *bitmapPool,
) (bool, bool) {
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
		*dst = appendPoolBitmapValues(set.bits, values, *dst, pool)
	} else if set.small != nil {
		for _, id := range set.small {
			*dst = append(*dst, values.get(id))
		}
	} else {
		*dst = append(*dst, values.get(set.single))
	}
	return len(*dst) != before, true
}
