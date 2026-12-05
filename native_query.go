package ruleix

import (
	"github.com/RoaringBitmap/roaring/v2"
	"slices"
)

type nativeFragment struct {
	ids    []uint32
	block  *orderedNativeBlock
	single uint32
	lo, hi int
	one    bool
}

func (f nativeFragment) contains(id uint32) bool {
	if f.one {
		return id == f.single
	}
	_, ok := slices.BinarySearch(f.ids, id)
	return ok
}
func (f nativeFragment) next(pos *int) (uint32, bool) {
	if f.one {
		if *pos != 0 {
			return 0, false
		}
		*pos = 1
		return f.single, true
	}
	if *pos < len(f.ids) {
		id := f.ids[*pos]
		*pos++
		return id, true
	}
	return 0, false
}

type nativeQuery struct {
	bits        *roaring.Bitmap
	fragments   [5]nativeFragment
	count       int
	owned       bool
	collect     *[]*roaring.Bitmap
	small       bool
	sources     [8]*roaring.Bitmap
	sourceCount int
}

func (q *nativeQuery) addBitmap(bits *roaring.Bitmap, pool *bitmapPool) {
	if bits == nil || bits.IsEmpty() {
		return
	}
	if q.collect != nil {
		*q.collect = append(*q.collect, bits)
		return
	}
	if q.small {
		q.sources[q.sourceCount] = bits
		q.sourceCount++
		return
	}
	if q.bits == nil {
		q.bits = bits
		return
	}
	if q.bits == bits {
		return
	}
	if !q.owned {
		previous := q.bits
		q.bits = pool.get()
		q.bits.Or(previous)
		q.owned = true
	}
	q.bits.Or(bits)
}
func (q *nativeQuery) addFragment(fragment nativeFragment) {
	q.fragments[q.count] = fragment
	q.count++
}
func (q *nativeQuery) close(pool *bitmapPool) {
	if q.owned {
		pool.put(q.bits)
	}
	*q = nativeQuery{}
}

// Projection starts from a ready block aggregate and removes rejected positions.
// It never rebuilds a leaf with Add/AddMany. Direct result paths skip it entirely.
func (q *nativeQuery) materialize(dst *roaring.Bitmap, pool *bitmapPool) {
	if q.bits != nil && q.bits != dst {
		dst.Or(q.bits)
	}
	for i := 0; i < q.count; i++ {
		f := q.fragments[i]
		bits := f.project(pool)
		dst.Or(bits)
		pool.put(bits)
	}
}

type nativeQuerySource[T any] interface {
	buildNativeQuery(T, *bitmapPool) nativeQuery
	buildNativeSmallQuery(T, *bitmapPool) nativeQuery
}

func (q *nativeQuery) smallSlots(slots []uint32) []uint32 {
	for i := 0; i < q.sourceCount; i++ {
		q.sources[i].Iterate(func(id uint32) bool {
			if !slices.Contains(slots, id) {
				slots = append(slots, id)
			}
			return true
		})
	}
	for i := 0; i < q.count; i++ {
		pos := 0
		for id, ok := q.fragments[i].next(&pos); ok; id, ok = q.fragments[i].next(&pos) {
			if !slices.Contains(slots, id) {
				slots = append(slots, id)
			}
		}
	}
	slices.Sort(slots)
	return slots
}
