package ruleix

import (
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

// Narrow All needs only the posting, not a complete wildcard-capable candidate.
type nativePosting struct {
	bits   *roaring.Bitmap
	ids    []uint32
	single uint32
	one    bool
}

func (c *nativeCandidate) posting() nativePosting {
	return nativePosting{bits: c.bits, ids: c.ids, single: c.single, one: c.one}
}
func (p *nativePosting) contains(id uint32) bool {
	if p.bits != nil {
		return p.bits.Contains(id)
	}
	if p.one {
		return id == p.single
	}
	_, ok := slices.BinarySearch(p.ids, id)
	return ok
}

type nativeSmallPostingSource[T any] interface {
	cachedSmallPosting(T, *bitmapPool) (nativePosting, bool)
}

func resolveNativePosting[T any](r Rule[T], value T, pool *bitmapPool) (nativePosting, *roaring.Bitmap, bool) {
	r = unwrapExecutionRule(r)
	if source, ok := r.(nativeSmallPostingSource[T]); ok {
		if posting, eligible := source.cachedSmallPosting(value, pool); eligible {
			return posting, nil, true
		}
	}
	candidate, ok := resolveNativeCandidate(r, value, pool)
	if !ok {
		return nativePosting{}, nil, false
	}
	return candidate.posting(), candidate.wildcard, true
}
