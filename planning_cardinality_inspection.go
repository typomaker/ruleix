package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func (r *inspectionDetailsRule[T]) probePlanningCardinality(v T, pool *bitmapPool) (*roaring.Bitmap, uint64, bool) {
	return probePlanningRule(r.child, v, pool)
}

func (r *inspectedRuntimeRule[T]) probePlanningCardinality(v T, pool *bitmapPool) (*roaring.Bitmap, uint64, bool) {
	bits, count, known := probePlanningRule(r.child, v, pool)
	if bits != nil {
		pool.inspectorObserver(r.metrics).observeCardinality(count)
		for _, alias := range r.aliases {
			pool.inspectorObserver(alias).observeCardinality(count)
		}
	}
	return bits, count, known
}
