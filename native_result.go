package ruleix

import (
	"github.com/RoaringBitmap/roaring/v2"
	"slices"
)

type nativeCursor struct {
	fragments [5]nativeFragment
	offsets   [5]int
	heads     [5]uint32
	ready     [5]bool
	count     int
}

func (c *nativeCursor) initialize(q *nativeQuery) {
	c.fragments = q.fragments
	c.count = q.count
	for i := 0; i < c.count; i++ {
		c.heads[i], c.ready[i] = c.fragments[i].next(&c.offsets[i])
	}
}
func (c *nativeCursor) peek() (uint32, bool) {
	found := false
	value := uint32(0)
	for i := 0; i < c.count; i++ {
		if c.ready[i] && (!found || c.heads[i] < value) {
			found = true
			value = c.heads[i]
		}
	}
	return value, found
}
func (c *nativeCursor) advance(value uint32) {
	for i := 0; i < c.count; i++ {
		if c.ready[i] && c.heads[i] == value {
			c.heads[i], c.ready[i] = c.fragments[i].next(&c.offsets[i])
		}
	}
}

// Native leaves are merged into first-insertion slot order at the output edge.
// Whole bitmap chunks stay on the existing ManyIterator path.
// Singleton/list branches avoid merge setup; mixed fragments need deduplication
// and ordered merging, not concatenation (docs/batch-dispatch-audit.md).
//
//nolint:gocognit // Explicit merge branches preserve the allocation-free small path and bitmap chunk fast path.
func appendNativeValues[ID comparable](q *nativeQuery, values []ID, result []ID) []ID {
	if q.count == 0 {
		if q.bits != nil {
			return appendBitmapValues(q.bits, values, result)
		}
		return result
	}
	if q.bits == nil && q.count == 1 {
		f := &q.fragments[0]
		if f.one {
			return append(result, values[f.single])
		}
		for _, id := range f.ids {
			result = append(result, values[id])
		}
		return result
	}
	var c nativeCursor
	c.initialize(q)
	next, has := c.peek()
	if q.bits != nil && q.bits.GetCardinality() < manyIteratorCardinalityThreshold {
		q.bits.Iterate(func(id uint32) bool {
			for has && next < id {
				result = append(result, values[next])
				c.advance(next)
				next, has = c.peek()
			}
			result = append(result, values[id])
			if has && next == id {
				c.advance(next)
				next, has = c.peek()
			}
			return true
		})
	} else if q.bits != nil {
		var iterator roaring.ManyIntIterator
		iterator.Initialize(q.bits)
		var ids [256]uint32
		for n := iterator.NextMany(ids[:]); n != 0; n = iterator.NextMany(ids[:]) {
			chunk := ids[:n]
			if !has || chunk[n-1] < next {
				for _, id := range chunk {
					result = append(result, values[id])
				}
				continue
			}
			for _, id := range chunk {
				for has && next < id {
					result = append(result, values[next])
					c.advance(next)
					next, has = c.peek()
				}
				result = append(result, values[id])
				if has && next == id {
					c.advance(next)
					next, has = c.peek()
				}
			}
		}
	}
	for has {
		result = append(result, values[next])
		c.advance(next)
		next, has = c.peek()
	}
	return result
}

func appendNativeWildcard[ID comparable](c nativeCandidate, values []ID, result []ID) []ID {
	var one [1]uint32
	ids := c.ids
	if c.one {
		one[0] = c.single
		ids = one[:]
	}
	remaining := c.wildcardIDs
	for _, id := range ids {
		if len(remaining) != 0 && remaining[0] < id {
			at, _ := slices.BinarySearch(remaining, id)
			for _, wildcard := range remaining[:at] {
				result = append(result, values[wildcard])
			}
			remaining = remaining[at:]
		}
		result = append(result, values[id])
		if len(remaining) != 0 && remaining[0] == id {
			remaining = remaining[1:]
		}
	}
	for _, id := range remaining {
		result = append(result, values[id])
	}
	return result
}
