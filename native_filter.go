package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func (f nativeFragment) project(pool *bitmapPool) *roaring.Bitmap {
	bits := pool.get()
	bits.Or(f.block.aggregate)
	if f.block.prefix != nil && len(f.ids) != 0 {
		bits.RemoveRange(0, uint64(f.ids[0]))
		bits.RemoveRange(uint64(f.ids[len(f.ids)-1])+1, 1<<32)
		return bits
	}
	start := uint64(0)
	removing := false
	for pos, id := range f.block.ids {
		value := int(f.block.positions[pos])
		keep := value >= f.lo && value < f.hi
		if !keep && !removing {
			start = uint64(id)
			removing = true
		}
		if keep && removing {
			bits.RemoveRange(start, uint64(id))
			removing = false
		}
	}
	if removing {
		bits.RemoveRange(start, uint64(f.block.ids[len(f.block.ids)-1])+1)
	}
	return bits
}
func filterNativeQuery(q *nativeQuery, dst *roaring.Bitmap, pool *bitmapPool) {
	var temporary [5]*roaring.Bitmap
	count := 0
	for i := 0; i < q.count; i++ {
		f := q.fragments[i]
		if dst.Intersects(f.block.aggregate) {
			bits := f.project(pool)
			temporary[count] = bits
			count++
			*q.collect = append(*q.collect, bits)
		}
	}
	if len(*q.collect) == 0 {
		dst.Clear()
	} else {
		dst.AndAny((*q.collect)...)
	}
	for i := 0; i < count; i++ {
		pool.put(temporary[i])
	}
}
