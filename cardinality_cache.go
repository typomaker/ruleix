package ruleix

// bitmapCardinalityCache proves that a failed bitmap lookup also proves the
// cardinality cache missed. CompareBy deliberately does not implement this:
// its native leaf cache can provide a count without a bitmap.
type bitmapCardinalityCache interface{ cardinalityCacheIsBitmap() }

func (*orderedRule[T, V]) cardinalityCacheIsBitmap() {}
func (*betweenRule[T, V]) cardinalityCacheIsBitmap() {}

func cardinalityCacheUsesBitmap[T any](rule Rule[T]) bool {
	_, same := unwrapExecutionRule(rule).(bitmapCardinalityCache)
	return same
}
