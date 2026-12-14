package ruleix

import (
	"github.com/RoaringBitmap/roaring/v2"
	"slices"
)

type nativeCandidate struct {
	bits, wildcard *roaring.Bitmap
	ids            []uint32
	wildcardIDs    []uint32
	single         uint32
	one            bool
}

func (c nativeCandidate) contains(id uint32) bool {
	if c.wildcard != nil && c.wildcard.Contains(id) {
		return true
	}
	if c.bits != nil {
		return c.bits.Contains(id)
	}
	if c.one {
		return id == c.single
	}
	_, ok := slices.BinarySearch(c.ids, id)
	return ok
}

type nativeCandidateSource[T any] interface {
	nativeCandidate(T) (nativeCandidate, bool)
}

func (r *compareByRule[T, V]) nativeCandidate(v T) (nativeCandidate, bool) {
	for op := OperatorLT; op <= OperatorGTE; op++ {
		if r.indexes[op] != nil {
			return nativeCandidate{}, false
		}
	}
	result := nativeCandidate{wildcard: r.wildcard, wildcardIDs: r.nativeWildcard}
	value, ok := r.value(v)
	index := r.indexes[OperatorEQ]
	if !ok || index == nil || len(index.blocks) == 0 {
		return result, true
	}
	bi := index.blockFor(value)
	b := &index.blocks[bi]
	pos := index.searchBlock(b, value)
	if pos == len(b.items) || !r.nativeCeiling && index.compare(b.items[pos].value, value) != 0 {
		return result, true
	}
	if native := index.nativeBlock(bi); native != nil {
		f := native.leaf(pos)
		result.ids, result.single, result.one = f.ids, f.single, f.one
	} else {
		result.bits = b.items[pos].bits
	}
	return result, true
}
func resolveNativeCandidate[T any](r Rule[T], v T, pool *bitmapPool) (nativeCandidate, bool) {
	r = unwrapExecutionRule(r)
	if cached, ok := r.(cachedNativeSource[T]); ok {
		return cached.cachedNativeCandidate(v, pool, false)
	}
	if source, ok := r.(nativeCandidateSource[T]); ok {
		return source.nativeCandidate(v)
	}
	if resolver, ok := r.(candidatePostingResolver[T]); ok {
		set, wildcard := resolver.resolveCandidatePosting(v)
		result := nativeCandidate{wildcard: wildcard}
		if set != nil {
			result.bits, result.ids = set.bits, set.smallIDs()
			result.single, result.one = set.single, set.bits == nil && set.data == nil
		}
		return result, true
	}
	return nativeCandidate{}, false
}

func (r *compareByRule[T, V]) nativeEqualityOnly() bool {
	for op := OperatorLT; op <= OperatorGTE; op++ {
		if r.indexes[op] != nil {
			return false
		}
	}
	return true
}

func (c nativeCandidate) cardinality() uint64 {
	n := uint64(0)
	if c.wildcard != nil {
		n += c.wildcard.GetCardinality()
	}
	if c.bits != nil {
		return n + c.bits.GetCardinality()
	}
	if c.one {
		return n + 1
	}
	return n + uint64(len(c.ids))
}
