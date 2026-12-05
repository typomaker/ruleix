package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func (i *orderedIndex[V]) nativeExact(value V, ceiling bool, q *nativeQuery, pool *bitmapPool) {
	if len(i.blocks) == 0 {
		return
	}
	bi := i.blockFor(value)
	b := &i.blocks[bi]
	pos := i.searchBlock(b, value)
	if pos == len(b.items) || !ceiling && i.compare(b.items[pos].value, value) != 0 {
		return
	}
	if native := i.nativeBlock(bi); native != nil {
		q.addFragment(native.leaf(pos))
	} else {
		q.addBitmap(b.items[pos].bits, pool)
	}
}
func (i *orderedIndex[V]) nativeRange(value V, ascending, inclusive bool, q *nativeQuery, pool *bitmapPool) {
	if len(i.blocks) == 0 {
		return
	}
	bi := i.blockFor(value)
	b := &i.blocks[bi]
	lo, hi := 0, len(b.items)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		cmp := i.compare(b.items[mid].value, value)
		before := cmp < 0 || (ascending && !inclusive || !ascending && inclusive) && cmp == 0
		if before {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	first, last := 0, lo
	if ascending {
		first, last = lo, len(b.items)
	}
	if first == 0 && last == len(b.items) {
		q.addBitmap(b.bits, pool)
	} else if first < last {
		if native := i.nativeBlock(bi); native != nil {
			q.addFragment(native.fragment(first, last))
		} else {
			for pos := first; pos < last; pos++ {
				q.addBitmap(b.items[pos].bits, pool)
			}
		}
	}
	if ascending {
		i.walkBlockRange(bi+1, len(i.blocks), func(bits *roaring.Bitmap) { q.addBitmap(bits, pool) })
	} else {
		i.walkBlockRange(0, bi, func(bits *roaring.Bitmap) { q.addBitmap(bits, pool) })
	}
}
func (r *orderedRule[T, V]) nativeQuery(v T, q *nativeQuery, pool *bitmapPool) {
	q.addBitmap(r.wildcard, pool)
	if value, ok := r.get(v); ok {
		r.index.nativeRange(value, r.dir == lessThan, r.inclusive, q, pool)
	}
}
func (r *compareByRule[T, V]) nativeQuery(v T, q *nativeQuery, pool *bitmapPool) {
	q.addBitmap(r.wildcard, pool)
	value, ok := r.value(v)
	if !ok {
		return
	}
	if index := r.indexes[OperatorEQ]; index != nil {
		index.nativeExact(value, r.nativeCeiling, q, pool)
	}
	for op := OperatorLT; op <= OperatorGTE; op++ {
		if index := r.indexes[op]; index != nil {
			meta := compareByOperatorTable[op]
			index.nativeRange(value, meta.canonicalDirection == lessThan, meta.inclusive, q, pool)
		}
	}
}
func (r *compareByRule[T, V]) hasNative() bool { return r.nativeEnabled }

func (i *orderedIndex[V]) nativeEqualityContains(value V, ceiling bool, id uint32) bool {
	if len(i.blocks) == 0 {
		return false
	}
	bi := i.blockFor(value)
	b := &i.blocks[bi]
	pos := i.searchBlock(b, value)
	if pos == len(b.items) || !ceiling && i.compare(b.items[pos].value, value) != 0 {
		return false
	}
	if native := i.nativeBlock(bi); native != nil {
		return native.leaf(pos).contains(id)
	}
	return b.items[pos].bits.Contains(id)
}
func (i *orderedIndex[V]) nativeEqualityCardinality(value V, ceiling bool) uint64 {
	if len(i.blocks) == 0 {
		return 0
	}
	bi := i.blockFor(value)
	b := &i.blocks[bi]
	pos := i.searchBlock(b, value)
	if pos == len(b.items) || !ceiling && i.compare(b.items[pos].value, value) != 0 {
		return 0
	}
	return i.nativeCardinality(bi, pos)
}

func (r *orderedRule[T, V]) buildNativeQuery(v T, pool *bitmapPool) nativeQuery {
	var q nativeQuery
	r.nativeQuery(v, &q, pool)
	return q
}
func (r *compareByRule[T, V]) buildNativeQuery(v T, pool *bitmapPool) nativeQuery {
	var q nativeQuery
	r.nativeQuery(v, &q, pool)
	return q
}

func (r *orderedRule[T, V]) buildNativeSmallQuery(v T, pool *bitmapPool) nativeQuery {
	q := nativeQuery{small: true}
	r.nativeQuery(v, &q, pool)
	return q
}
func (r *compareByRule[T, V]) buildNativeSmallQuery(v T, pool *bitmapPool) nativeQuery {
	q := nativeQuery{small: true}
	r.nativeQuery(v, &q, pool)
	return q
}
