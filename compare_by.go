package ruleix

import (
	"fmt"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
)

// CompareBy evaluates the operator stored in each inserted rule against the
// concrete value supplied to Search. The query-side operator is ignored. A missing
// stored value is a wildcard and its operator is not validated. Build returns
// an error when a non-wildcard rule has no operator or an unsupported operator.
//
// For example, a stored value with OperatorGTE and value 5 matches a query
// whose value is 7:
//
//	ruleix.CompareBy(
//		func(c Constraint) (int, bool) { return c.Orders, true },
//		func(c Constraint) (ruleix.Operator, bool) { return c.Operator, true },
//		cmp.Compare[int],
//	)
func CompareBy[T any, V any](
	value Getter[T, V],
	operator Getter[T, Operator],
	compare Compare[V],
) Rule[T] {
	return &compareByRule[T, V]{value: value, operator: operator, compare: compare}
}

type compareByRule[T any, V any] struct {
	nodeID         nodeID
	nativeCeiling  bool
	nativeSmall    bool
	nativeEnabled  bool
	nativeWildcard []uint32
	value          Getter[T, V]
	operator       Getter[T, Operator]
	compare        Compare[V]
	wildcard       *roaring.Bitmap
	indexes        [5]*orderedIndex[V]
	hints          [5]orderedBuildStatistics
	build          *compareByBuildState
	equalityLookup orderedEqualityLookup[V]
}

type compareByBuildState struct{ quantized [5]bool }
type orderedEqualityLookup[V any] func(*orderedIndex[V], V) *roaring.Bitmap

type compareByOperatorMetadata struct {
	storageDirection   direction
	canonicalDirection direction
	inclusive          bool
}

// EQ keeps the historical lower-bound storage direction used by ordered
// rebuilding, while its canonical operation identifies the query-side
// equality bound as greaterThan. Range operators share both directions.
var compareByOperatorTable = [...]compareByOperatorMetadata{
	OperatorEQ:  {storageDirection: lessThan, canonicalDirection: greaterThan, inclusive: true},
	OperatorLT:  {storageDirection: lessThan, canonicalDirection: lessThan},
	OperatorLTE: {storageDirection: lessThan, canonicalDirection: lessThan, inclusive: true},
	OperatorGT:  {storageDirection: greaterThan, canonicalDirection: greaterThan},
	OperatorGTE: {storageDirection: greaterThan, canonicalDirection: greaterThan, inclusive: true},
}

func exactOrderedEquality[V any](index *orderedIndex[V], value V) *roaring.Bitmap {
	return index.exact(value)
}
func quantizedOrderedEquality[V any](index *orderedIndex[V], value V) *roaring.Bitmap {
	return index.ceiling(value)
}

func (r *compareByRule[T, V]) markBuildQuantized(operator Operator) {
	if r.build == nil {
		r.build = &compareByBuildState{}
	}
	r.build.quantized[operator] = true
}

type compareByLocalQueryKey[V any] struct {
	value    V
	hasValue bool
}

func (r *compareByRule[T, V]) runtimeNodeID() nodeID    { return r.nodeID }
func (*compareByRule[T, V]) inspectionStrategy() string { return "compare-by" }
func (r *compareByRule[T, V]) refreshedStreamingDetails(details inspectionDetails) inspectionDetails {
	return r.quantizedStreamingDetails(details)
}

func compareByDirection(operator Operator) direction {
	return compareByOperatorTable[operator].storageDirection
}

func (*compareByRule[T, V]) rule() {}
func (r *compareByRule[T, V]) canonicalDescriptor() canonicalRuleDescriptor {
	descriptor := canonicalRuleDescriptor{
		representation: canonicalCompareBy,
		schema:         r,
		operationCount: uint8(len(r.indexes)),
	}
	for operator := range descriptor.operations {
		metadata := compareByOperatorTable[operator]
		descriptor.operations[operator] = canonicalOperationID{
			representation: canonicalCompareBy,
			owner:          r, queryBound: r, role: canonicalStoredOperator,
			operator:  Operator(operator),
			direction: metadata.canonicalDirection, inclusive: metadata.inclusive,
			wildcard: canonicalMissingStoredMatches, comparator: canonicalOpaqueComparator,
		}
	}
	return descriptor
}
func (r *compareByRule[T, V]) newState(ids *nodeIDAllocator, hints *buildStatistics) Rule[T] {
	id := ids.allocate()
	return &compareByRule[T, V]{
		nodeID:         id,
		value:          r.value,
		operator:       r.operator,
		compare:        r.compare,
		wildcard:       roaring.New(),
		hints:          hints.node(id).compareBy,
		build:          &compareByBuildState{},
		equalityLookup: exactOrderedEquality[V],
	}
}
func (r *compareByRule[T, V]) validate(v T) error {
	if _, ok := r.value(v); !ok {
		return nil
	}
	operator, ok := r.operator(v)
	if !ok {
		return fmt.Errorf("ruleix: CompareBy operator is nil")
	}
	if operator > OperatorGTE {
		return fmt.Errorf("ruleix: unsupported operator %d", operator)
	}
	return nil
}
func (r *compareByRule[T, V]) insert(v T, id uint32) {
	value, ok := r.value(v)
	if !ok {
		r.wildcard.Add(id)
		return
	}
	operator, _ := r.operator(v)
	index := r.indexes[operator]
	if index == nil {
		created := newOrderedIndexWithHint(r.compare, r.hints[operator])
		index = &created
		r.indexes[operator] = index
	}
	index.insertOrdered(value, id, compareByDirection(operator), r.build != nil && r.build.quantized[operator])
}

func (r *compareByRule[T, V]) equalityBits(value V) *roaring.Bitmap {
	index := r.indexes[OperatorEQ]
	if index == nil {
		return nil
	}
	lookup := r.equalityLookup
	if lookup == nil {
		lookup = exactOrderedEquality[V]
	}
	return lookup(index, value)
}

func (r *compareByRule[T, V]) finalizeBuild() { r.build = nil }
func (r *compareByRule[T, V]) each(v T, visit func(*roaring.Bitmap)) {
	value, ok := r.value(v)
	visit(r.wildcard)
	if !ok {
		return
	}
	if r.indexes[OperatorEQ] != nil {
		if bits := r.equalityBits(value); bits != nil {
			visit(bits)
		}
	}
	for operator := OperatorLT; operator <= OperatorGTE; operator++ {
		if index := r.indexes[operator]; index != nil {
			metadata := compareByOperatorTable[operator]
			index.walk(value, metadata.canonicalDirection == lessThan, metadata.inclusive, visit)
		}
	}
}
func (r *compareByRule[T, V]) appendMatchingBitmaps(v T, dst []*roaring.Bitmap) []*roaring.Bitmap {
	value, ok := r.value(v)
	dst = append(dst, r.wildcard)
	if !ok {
		return dst
	}
	if r.indexes[OperatorEQ] != nil {
		if bits := r.equalityBits(value); bits != nil {
			dst = append(dst, bits)
		}
	}
	for operator := OperatorLT; operator <= OperatorGTE; operator++ {
		if index := r.indexes[operator]; index != nil {
			metadata := compareByOperatorTable[operator]
			index.walk(value, metadata.canonicalDirection == lessThan, metadata.inclusive, func(bits *roaring.Bitmap) {
				dst = append(dst, bits)
			})
		}
	}
	return dst
}
func (r *compareByRule[T, V]) cardinality(v T, _ *bitmapPool) uint64 {
	return r.estimateCardinality(v)
}
func (r *compareByRule[T, V]) estimateCardinality(v T) uint64 {
	n := r.wildcard.GetCardinality()
	value, ok := r.value(v)
	if !ok {
		return n
	}
	if r.indexes[OperatorEQ] != nil {
		if index := r.indexes[OperatorEQ]; index.native != nil {
			n += index.nativeEqualityCardinality(value, r.nativeCeiling)
		} else if bits := r.equalityBits(value); bits != nil {
			n += bits.GetCardinality()
		}
	}
	for operator := OperatorLT; operator <= OperatorGTE; operator++ {
		if index := r.indexes[operator]; index != nil {
			metadata := compareByOperatorTable[operator]
			n += index.estimateCardinality(
				value, metadata.canonicalDirection == lessThan, metadata.inclusive,
			)
		}
	}
	return n
}
func (r *compareByRule[T, V]) estimateCachedCardinality(v T, pool *bitmapPool) (uint64, bool) {
	if pool.local == nil {
		return 0, false
	}
	if native, ok := pool.local[int(r.nodeID)].compareBy.(*nativeLeafCache[V]); ok && native.buffer != nil {
		value := getOptional(r.value, v)
		for position := range native.buffer.entries {
			entry := &native.buffer.entries[position]
			if entry.key.ok == value.ok && (!value.ok || r.compare(entry.key.value, value.value) == 0) {
				return entry.cardinality(r.wildcard), true
			}
		}
		return 0, false
	}
	cache, _ := pool.local[int(r.nodeID)].compareBy.(*valueBitmapCache[V])
	if cache == nil {
		return 0, false
	}
	bits, found := comparedValueCachePeek(cache, getOptional(r.value, v), r.compare)
	if !found {
		return 0, false
	}
	return bits.GetCardinality(), true
}
func (r *compareByRule[T, V]) lookupCachedBitmap(v T, pool *bitmapPool) (*roaring.Bitmap, bool) {
	if pool.local == nil {
		return nil, false
	}
	cache, _ := pool.local[int(r.nodeID)].compareBy.(*valueBitmapCache[V])
	if cache == nil {
		return nil, false
	}
	value := getOptional(r.value, v)
	bits, found := comparedValueCachePeek(cache, value, r.compare)
	if !found {
		return nil, false
	}
	// Reuse the observational lookup; only an actual hit is observable here.
	cache.observers.hit()
	return bits, true
}
func (r *compareByRule[T, V]) localQueryKey(v T) (any, uint64) {
	value, hasValue := r.value(v)
	key := compareByLocalQueryKey[V]{value: value, hasValue: hasValue}
	return key, uint64(16 + unsafe.Sizeof(key))
}
func (r *compareByRule[T, V]) localQueryKeyMatches(v T, key any) bool {
	want, ok := key.(compareByLocalQueryKey[V])
	if !ok {
		return false
	}
	value, hasValue := r.value(v)
	return want.hasValue == hasValue && (!hasValue || r.compare(want.value, value) == 0)
}
func (r *compareByRule[T, V]) isCardinalityZero(v T) bool {
	return r.estimateCardinality(v) == 0
}
func (r *compareByRule[T, V]) search(v T, dst *roaring.Bitmap, pool *bitmapPool) {
	value := getOptional(r.value, v)
	if pool.local == nil {
		if r.nativeEnabled {
			r.searchMatches(v, dst, pool)
		} else {
			r.each(v, dst.Or)
		}
		return
	}
	node := &pool.local[int(r.nodeID)]
	cache, _ := node.compareBy.(*valueBitmapCache[V])
	if cache == nil {
		cache = newValueBitmapCache[V](pool, r.nodeID)
		node.compareBy = cache
	}
	if bits, found := comparedValueCacheLookup(cache, value, r.compare); found {
		dst.Or(bits)
		return
	}
	bits := cache.replace(value, pool)
	if r.nativeEnabled {
		r.searchMatchesValue(value, bits, pool)
	} else {
		r.each(v, bits.Or)
	}
	dst.Or(bits)
}
func (r *compareByRule[T, V]) matchesID(v T, id uint32) bool {
	//nolint:nestif // Keep wildcard, EQ and range membership checks together on the native hot path.
	if r.hasNative() {
		if r.wildcard.Contains(id) {
			return true
		}
		value, ok := r.value(v)
		if !ok {
			return false
		}
		if index := r.indexes[OperatorEQ]; index != nil {
			if index.nativeEqualityContains(value, r.nativeCeiling, id) {
				return true
			}
		}
		for op := OperatorLT; op <= OperatorGTE; op++ {
			if index := r.indexes[op]; index != nil {
				meta := compareByOperatorTable[op]
				if index.matches(value, meta.canonicalDirection == lessThan, meta.inclusive, id) {
					return true
				}
			}
		}
		return false
	}
	found := false
	r.each(v, func(bits *roaring.Bitmap) {
		if !found && bits.Contains(id) {
			found = true
		}
	})
	return found
}
func (r *compareByRule[T, V]) filterCandidates(v T, dst *roaring.Bitmap, pool *bitmapPool) {
	if r.hasNative() {
		var inline [64]*roaring.Bitmap
		postings := inline[:0]
		q := nativeQuery{collect: &postings}
		r.nativeQuery(v, &q, pool)
		filterNativeQuery(&q, dst, pool)
		return
	}

	// CompareBy can contribute postings from five operator indexes. Keep the
	// common aggregate-block shape on the stack so candidate filtering does not
	// add slice-growth allocations to production-shaped Index searches.
	var inline [64]*roaring.Bitmap
	postings := r.appendMatchingBitmaps(v, inline[:0])
	if len(postings) == 0 {
		dst.Clear()
		return
	}
	dst.AndAny(postings...)
}
func (*compareByRule[T, V]) exclude(T, *roaring.Bitmap, *bitmapPool) {}
func (r *compareByRule[T, V]) optimize(total uint64) Rule[T] {
	if r.wildcard.GetCardinality() == total {
		return newMatchAllRule[T](r.wildcard)
	}
	return r
}
func (r *compareByRule[T, V]) collectBuildStatistics(stats []nodeBuildStatistics) {
	for operator, index := range r.indexes {
		if index != nil {
			stats[r.nodeID].compareBy[operator] = index.buildStatistics()
		}
	}
}
func (r *compareByRule[T, V]) prepareSearch() {
	prepareBitmapForSearch(r.wildcard)
	for _, index := range r.indexes {
		if index != nil {
			index.prepareSearch()
			index.prepareRangeSearch()
		}
	}
}
func (r *compareByRule[T, V]) internBitmaps(interner *bitmapInterner) {
	interner.intern(&r.wildcard)
	for _, index := range r.indexes {
		if index != nil {
			index.internBitmaps(interner)
		}
	}
}

func (r *compareByRule[T, V]) searchMatches(v T, dst *roaring.Bitmap, pool *bitmapPool) {
	q := nativeQuery{bits: dst, owned: true}
	r.nativeQuery(v, &q, pool)
	q.owned = false
	q.materialize(dst, pool)
	q.close(pool)
}
