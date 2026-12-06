package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// A planning probe captures the query once, then either borrows a ready bitmap
// or estimates the same query. It must not admit or replace cache entries.
type planningCardinalityProvider[T any] interface {
	probePlanningCardinality(T, *bitmapPool) (*roaring.Bitmap, uint64, bool)
}

func probePlanningRule[T any](rule Rule[T], value T, pool *bitmapPool) (*roaring.Bitmap, uint64, bool) {
	if provider, ok := rule.(planningCardinalityProvider[T]); ok {
		return provider.probePlanningCardinality(value, pool)
	}
	if provider, ok := rule.(cachedBitmapProvider[T]); ok && pool.local != nil {
		if bits, found := provider.lookupCachedBitmap(value, pool); found {
			return bits, bits.GetCardinality(), true
		}
	}
	estimate, known := estimateCardinalityForPlan(rule, value, pool)
	return nil, estimate, known
}

func (r *orderedRule[T, V]) probePlanningCardinality(v T, pool *bitmapPool) (*roaring.Bitmap, uint64, bool) {
	value := getOptional(r.get, v)
	if pool.local != nil {
		cache, _ := pool.local[int(r.nodeID)].ordered.(*valueBitmapCache[V])
		if cache != nil {
			if bits, found := comparedValueCachePeek(cache, value, r.compare); found {
				cache.observers.hit()
				return bits, bits.GetCardinality(), true
			}
		}
	}
	return nil, estimateCapturedOrdered(r, value), true
}

// Planning probes and Between execution reuse a bound already held by the
// caller; the ordinary standalone ordered estimator retains its own getter.
func estimateCapturedOrdered[T, V any](r *orderedRule[T, V], value optionalValue[V]) uint64 {
	count := immutableBitmapCardinality(r.wildcard, r.wildcardCount)
	if value.ok {
		count += r.index.estimateCardinality(value.value, r.dir == lessThan, r.inclusive)
	}
	return count
}

func (r *betweenRule[T, V]) probePlanningCardinality(v T, pool *bitmapPool) (*roaring.Bitmap, uint64, bool) {
	from, until := getOptional(r.from.get, v), getOptional(r.until.get, v)
	if bits, found := r.lookupCachedBitmapFor(pool, from, until); found {
		return bits, bits.GetCardinality(), true
	}
	return nil, min(r.estimateCapturedSide(r.from, from), r.estimateCapturedSide(r.until, until)), true
}

func (r *betweenRule[T, V]) estimateCapturedSide(rule *orderedRule[T, V], value optionalValue[V]) uint64 {
	if r.compact == nil {
		return estimateCapturedOrdered(rule, value)
	}
	plan := betweenSideRange(betweenSearchSide[T, V]{rule: rule, value: value})
	count := immutableBitmapCardinality(rule.wildcard, rule.wildcardCount) +
		rule.index.blockPrefix[plan.last] - rule.index.blockPrefix[plan.first]
	for pos := plan.low; pos < plan.high; pos++ {
		bits := rule.index.blocks[plan.boundary].items[pos].bits
		if bits == nil {
			count++
		} else {
			count += bits.GetCardinality()
		}
	}
	return count
}

func (r *eqRule[T, V, K]) probePlanningCardinality(v T, pool *bitmapPool) (*roaring.Bitmap, uint64, bool) {
	value := getOptional(r.get, v)
	if bits, found := lookupEqualityCachedBitmap(pool, r.nodeID, value); found {
		return bits, bits.GetCardinality(), true
	}
	count := immutableBitmapCardinality(r.wildcard, r.wildcardCount)
	if value.ok {
		if set := r.values.get(r.equalityKey(value.value)); set != nil {
			count += set.cardinality()
		}
	}
	return nil, count, true
}

func (r *compareByRule[T, V]) probePlanningCardinality(v T, pool *bitmapPool) (*roaring.Bitmap, uint64, bool) {
	value := getOptional(r.value, v)
	//nolint:nestif // Keep mutually exclusive bitmap and native count-only facts in one observational probe.
	if pool.local != nil {
		node := &pool.local[int(r.nodeID)]
		if cache, ok := node.compareBy.(*valueBitmapCache[V]); ok && cache != nil {
			if bits, found := comparedValueCachePeek(cache, value, r.compare); found {
				cache.observers.hit()
				return bits, bits.GetCardinality(), true
			}
		} else if native, ok := node.compareBy.(*nativeLeafCache[V]); ok && native.buffer != nil {
			for pos := range native.buffer.entries {
				entry := &native.buffer.entries[pos]
				if entry.key.ok == value.ok && (!value.ok || r.compare(entry.key.value, value.value) == 0) {
					return nil, entry.cardinality(r.wildcard), true
				}
			}
		}
	}
	count := r.wildcard.GetCardinality()
	if !value.ok {
		return nil, count, true
	}
	if index := r.indexes[OperatorEQ]; index != nil {
		if index.native != nil {
			count += index.nativeEqualityCardinality(value.value, r.nativeCeiling)
		} else if bits := r.equalityBits(value.value); bits != nil {
			count += bits.GetCardinality()
		}
	}
	for operator := OperatorLT; operator <= OperatorGTE; operator++ {
		if index := r.indexes[operator]; index != nil {
			metadata := compareByOperatorTable[operator]
			count += index.estimateCardinality(value.value, metadata.canonicalDirection == lessThan, metadata.inclusive)
		}
	}
	return nil, count, true
}
