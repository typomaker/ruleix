package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Standalone sources can share one typed key between planning and emission.
// Ranked consumers retain the independent nativeQuerySource contract.
type nativeCapturedQuerySource[T any] interface {
	supportsCapturedNativeQuery() bool
	buildCapturedNativeQuery(T, *bitmapPool) nativeDirectQuery
}

func (r *orderedRule[T, V]) nativeValueCardinality(value optionalValue[V]) uint64 {
	n := immutableBitmapCardinality(r.wildcard, r.wildcardCount)
	if value.ok {
		n += r.index.estimateCardinality(value.value, r.dir == lessThan, r.inclusive)
	}
	return n
}

func (r *compareByRule[T, V]) nativeValueCardinality(value optionalValue[V]) uint64 {
	n := r.wildcard.GetCardinality()
	if !value.ok {
		return n
	}
	if index := r.indexes[OperatorEQ]; index != nil {
		if index.native != nil {
			n += index.nativeEqualityCardinality(value.value, r.nativeCeiling)
		} else if bits := r.equalityBits(value.value); bits != nil {
			n += bits.GetCardinality()
		}
	}
	for operator := OperatorLT; operator <= OperatorGTE; operator++ {
		if index := r.indexes[operator]; index != nil {
			metadata := compareByOperatorTable[operator]
			n += index.estimateCardinality(
				value.value, metadata.canonicalDirection == lessThan, metadata.inclusive,
			)
		}
	}
	return n
}

// Captured builders preserve the uncaptured builders' operator/wildcard logic.
// Their typed value is also the cache key and must not be read from C again.
func (r *orderedRule[T, V]) nativeValueQuery(value optionalValue[V], q *nativeQuery, pool *bitmapPool) {
	q.addBitmap(r.wildcard, pool)
	if value.ok {
		r.index.nativeRange(value.value, r.dir == lessThan, r.inclusive, q, pool)
	}
}

func (r *compareByRule[T, V]) nativeValueQuery(value optionalValue[V], q *nativeQuery, pool *bitmapPool) {
	q.addBitmap(r.wildcard, pool)
	if !value.ok {
		return
	}
	if index := r.indexes[OperatorEQ]; index != nil {
		index.nativeExact(value.value, r.nativeCeiling, q, pool)
	}
	for operator := OperatorLT; operator <= OperatorGTE; operator++ {
		if index := r.indexes[operator]; index != nil {
			metadata := compareByOperatorTable[operator]
			index.nativeRange(
				value.value, metadata.canonicalDirection == lessThan, metadata.inclusive, q, pool,
			)
		}
	}
}

// A standalone ordered source contributes at most one native fragment. Keep
// that result compact across the interface; ranked queries need the full five.
type nativeDirectQuery struct {
	bits                      *roaring.Bitmap
	fragment                  nativeFragment
	owned, small, hasFragment bool
}

func (r *orderedRule[T, V]) supportsCapturedNativeQuery() bool { return true }
func (r *compareByRule[T, V]) supportsCapturedNativeQuery() bool {
	used := 0
	for _, index := range r.indexes {
		if index != nil {
			used++
		}
	}
	return used <= 1
}

func captureNativeQuery(q *nativeQuery, pool *bitmapPool) nativeDirectQuery {
	if q.small {
		pool.storeNativeSmallQuery(q)
		return nativeDirectQuery{small: true}
	}
	if q.count > 1 {
		q.close(pool)
		panic("ruleix: captured native query requires a single operator")
	}
	return nativeDirectQuery{bits: q.bits, fragment: q.fragments[0], owned: q.owned, hasFragment: q.count != 0}
}

func appendCapturedNativeQuery[ID comparable](q nativeDirectQuery, values []ID, dst []ID, pool *bitmapPool) []ID {
	full := nativeQuery{bits: q.bits, owned: q.owned}
	if q.hasFragment {
		full.addFragment(q.fragment)
	}
	dst = appendNativeValues(&full, values, dst)
	full.close(pool)
	return dst
}

func (r *orderedRule[T, V]) buildCapturedNativeQuery(v T, pool *bitmapPool) nativeDirectQuery {
	value := getOptional(r.get, v)
	card := r.nativeValueCardinality(value)
	q := nativeQuery{small: card <= allCandidateScanLimit}
	if card != 0 {
		r.nativeValueQuery(value, &q, pool)
	}
	return captureNativeQuery(&q, pool)
}

func (r *compareByRule[T, V]) buildCapturedNativeQuery(v T, pool *bitmapPool) nativeDirectQuery {
	value := getOptional(r.value, v)
	card := r.nativeValueCardinality(value)
	q := nativeQuery{small: card <= allCandidateScanLimit}
	if card != 0 {
		r.nativeValueQuery(value, &q, pool)
	}
	return captureNativeQuery(&q, pool)
}

func (r *orderedRule[T, V]) prepareNativeSmallValue(value optionalValue[V], pool *bitmapPool) {
	q := nativeQuery{small: true}
	r.nativeValueQuery(value, &q, pool)
	pool.storeNativeSmallQuery(&q)
}

func (r *compareByRule[T, V]) prepareNativeSmallValue(value optionalValue[V], pool *bitmapPool) {
	q := nativeQuery{small: true}
	r.nativeValueQuery(value, &q, pool)
	pool.storeNativeSmallQuery(&q)
}

// Only standalone ordered/CompareBy roots publish this scratch. An immutable
// originating Index cannot also execute All's partial intersection in its context.
// The existing inline array is owned until the next offer; resetLocal clears it.
// The exact/native or conservative bitmap cardinality is an upper bound <=8.
func (pool *bitmapPool) storeNativeSmallQuery(q *nativeQuery) {
	ids := q.smallSlots(pool.partial.ids[:0])
	copy(pool.partial.ids[:], ids)
	pool.partial.count = uint8(len(ids))
	q.close(pool)
}

func appendPreparedNativeBatch[ID comparable](values []ID, dst *[]ID, scratch *localAllIntersection) bool {
	before := len(*dst)
	for _, id := range scratch.ids[:scratch.count] {
		*dst = append(*dst, values[id])
	}
	return len(*dst) != before
}

func (r *compareByRule[T, V]) searchMatchesValue(value optionalValue[V], dst *roaring.Bitmap, pool *bitmapPool) {
	q := nativeQuery{bits: dst, owned: true}
	r.nativeValueQuery(value, &q, pool)
	q.owned = false
	q.materialize(dst, pool)
	q.close(pool)
}
