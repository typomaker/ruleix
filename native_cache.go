package ruleix

import (
	"github.com/RoaringBitmap/roaring/v2"
	"sync"
)

// Native leaf caches use existing node storage. Reset drops all borrowed index
// references and query values before the context is recycled.
type nativeCacheEntry[V any] struct {
	key optionalValue[V]
	nativePosting
}

// Wildcard sources belong to the rule and are not duplicated in each cache entry.
func (e *nativeCacheEntry[V]) candidate(wildcard *roaring.Bitmap, ids []uint32) nativeCandidate {
	return nativeCandidate{bits: e.bits, ids: e.ids, single: e.single, one: e.one, wildcard: wildcard, wildcardIDs: ids}
}

// Ranking reads posting fields directly without copying the key or a candidate.
func (e *nativeCacheEntry[V]) cardinality(wildcard *roaring.Bitmap) uint64 {
	n := uint64(0)
	if wildcard != nil {
		n = wildcard.GetCardinality()
	}
	if e.bits != nil {
		return n + e.bits.GetCardinality()
	}
	if e.one {
		return n + 1
	}
	return n + uint64(len(e.ids))
}

type nativeLeafBuffer[V any] struct {
	entries []nativeCacheEntry[V]
	next    int
	bitmaps *valueBitmapCache[V]
}
type nativeLeafCache[V any] struct {
	storage sync.Pool
	buffer  *nativeLeafBuffer[V]
}

func (c *nativeLeafCache[V]) reset(pool *bitmapPool) {
	if c.buffer == nil {
		return
	}
	if c.buffer.bitmaps != nil {
		c.buffer.bitmaps.reset(pool)
	}
	clear(c.buffer.entries)
	c.buffer.entries = c.buffer.entries[:0]
	c.buffer.next = 0
	c.storage.Put(c.buffer)
	c.buffer = nil
}
func (r *compareByRule[T, V]) cachedNativeCandidate(v T, pool *bitmapPool, force bool) (nativeCandidate, bool) {
	if pool.local == nil || !force && !r.nativeSmall {
		return r.nativeCandidate(v)
	}
	value := getOptional(r.value, v)
	node := &pool.local[int(r.nodeID)]
	cache, ok := node.compareBy.(*nativeLeafCache[V])
	if !ok {
		cache = &nativeLeafCache[V]{}
		node.compareBy = cache
	}
	if cache.buffer == nil {
		if available := cache.storage.Get(); available != nil {
			cache.buffer = available.(*nativeLeafBuffer[V])
		} else {
			cache.buffer = &nativeLeafBuffer[V]{}
		}
	}
	buffer := cache.buffer
	if buffer.bitmaps != nil {
		if bits, found := comparedValueCacheLookup(buffer.bitmaps, value, r.compare); found {
			return nativeCandidate{bits: bits}, true
		}
	}
	for position := range buffer.entries {
		entry := &buffer.entries[position]
		if entry.key.ok == value.ok && (!value.ok || r.compare(entry.key.value, value.value) == 0) {
			return entry.candidate(r.wildcard, r.nativeWildcard), true
		}
	}
	result, eligible := r.nativeCandidateForValue(value)
	if !eligible {
		return result, false
	}
	if result.bits != nil && result.wildcard != nil && !result.wildcard.IsEmpty() {
		if buffer.bitmaps == nil {
			buffer.bitmaps = newValueBitmapCache[V](pool)
		}
		bits := buffer.bitmaps.replace(value, pool)
		bits.Or(result.wildcard)
		bits.Or(result.bits)
		return nativeCandidate{bits: bits}, true
	}
	buffer.remember(value, result.posting())
	return result, true
}

func (b *nativeLeafBuffer[V]) remember(value optionalValue[V], posting nativePosting) {
	entry := nativeCacheEntry[V]{key: value, nativePosting: posting}
	if len(b.entries) < 8 {
		b.entries = append(b.entries, entry)
	} else {
		b.entries[b.next] = entry
		b.next = (b.next + 1) % 8
	}
}

type cachedNativeSource[T any] interface {
	cachedNativeCandidate(T, *bitmapPool, bool) (nativeCandidate, bool)
}

func prepareNativeRules[T any](r Rule[T]) bool {
	r = unwrapExecutionRule(r)
	if all, ok := r.(*allRule[T]); ok {
		bounded := false
		for _, child := range all.children {
			bounded = prepareNativeRules(child) || bounded
		}
		return bounded
	}
	if prepare, ok := r.(interface{ prepareNative() bool }); ok {
		return prepare.prepareNative()
	}
	return false
}
func (r *compareByRule[T, V]) prepareNative() bool {
	for _, index := range r.indexes {
		r.nativeEnabled = r.nativeEnabled || index != nil && index.native != nil
	}
	if r.nativeEqualityOnly() && r.hasNative() && r.wildcard.GetCardinality() > 0 && r.wildcard.GetCardinality() <= 256 {
		r.nativeWildcard = r.wildcard.ToArray()
	}
	if !r.wildcard.IsEmpty() || r.indexes[OperatorEQ] == nil {
		return false
	}
	for op := OperatorLT; op <= OperatorGTE; op++ {
		if r.indexes[op] != nil {
			return false
		}
	}
	index := r.indexes[OperatorEQ]
	for bi, b := range index.blocks {
		for pos := range b.items {
			if index.nativeCardinality(bi, pos) > allCandidateScanLimit {
				return false
			}
		}
	}
	r.nativeSmall = true
	return true
}
