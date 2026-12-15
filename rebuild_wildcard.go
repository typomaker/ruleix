package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Roaring has no public per-container reserve. For previously empty equality
// fields, track the actual contiguous wildcard prefix and emit one AddRange.
// The builder enables this only when no streaming policy can read the bitmap.
type wildcardPrefix struct {
	next    *wildcardPrefix
	bitmap  *roaring.Bitmap
	end     uint64
	enabled bool
}

func (p *wildcardPrefix) finish() {
	if p.enabled {
		p.bitmap.AddRange(0, p.end)
		p.enabled = false
	}
}

type prefixBuildRule[T any, V, K comparable] struct {
	*equalityBuildRule[T, V, K]
	prefix wildcardPrefix
}

func (r *prefixBuildRule[T, V, K]) insert(v T, id uint32) {
	value, ok := r.get(v)
	p := &r.prefix
	if p.enabled {
		if !ok && uint64(id) <= p.end {
			p.end = max(p.end, uint64(id)+1)
			return
		}
		// A changed distribution may lead to sparse random inserts. Replay the
		// prefix once with ordinary Add to retain the usual container choices.
		p.enabled = false
		for i := range p.end {
			p.bitmap.Add(uint32(i))
		}
	}
	if !ok {
		r.wildcard.Add(id)
		return
	}
	r.values.addWithBuffers(r.equalityKey(value), id, r.buffers)
}
