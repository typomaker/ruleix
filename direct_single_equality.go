package ruleix

import "github.com/RoaringBitmap/roaring/v2"

type directEqualitySource[T any] interface {
	concreteMatchSet(T) *equalitySet
}

// Select the capability once, before publication. Other root shapes and any
// configured inspection keep their established context path.
func (ix *Index[C, ID]) bindDirectEquality() {
	ix.directEquality = nil
	if ix.rootMetrics != nil || ix.localInspectors != nil || len(ix.exclusions) != 0 {
		return
	}
	source, ok := ix.root.(interface {
		directEqualitySource[C]
		sharedWildcard() *roaring.Bitmap
	})
	if ok && source.sharedWildcard().IsEmpty() {
		ix.directEquality = source
	}
}

// An unobserved one-query equality result needs no request cache. Resolve its
// posting once; only bitmap decoding borrows the reusable context storage.
func (ix *Index[C, ID]) searchDirectEquality(value C, dst *[]ID) bool {
	set := ix.directEquality.concreteMatchSet(value)
	if set == nil {
		return false
	}
	if set.bits != nil {
		return ix.searchDirectEqualityBitmap(set.bits, dst)
	}
	before := len(*dst)
	if set.small != nil {
		for _, id := range set.small {
			*dst = append(*dst, ix.readValues.get(id))
		}
	} else {
		*dst = append(*dst, ix.readValues.get(set.single))
	}
	return len(*dst) != before
}

func (ix *Index[C, ID]) searchDirectEqualityBitmap(bits *roaring.Bitmap, dst *[]ID) bool {
	context := ix.batchContext()
	defer context.close()
	before := len(*dst)
	*dst = appendPoolBitmapValues(bits, ix.borrowValues(), *dst, context.pool)
	return len(*dst) != before
}
