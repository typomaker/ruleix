package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func appendPoolFlatBitmapValues[ID comparable](
	bits *roaring.Bitmap, values []ID, result []ID, pool *bitmapPool,
) []ID {
	if pool.local == nil || bits.IsEmpty() || uint64(bits.Maximum()) >= uint64(len(values)) {
		bits.Iterate(func(id uint32) bool { result = append(result, values[id]); return true })
		return result
	}
	count := bits.GetCardinality()
	if count >= manyIteratorCardinalityThreshold && uint64(bits.Maximum())+1 == count {
		return append(result, values[:count]...)
	}
	if pool.readScratch == nil {
		pool.readScratch = &bitmapReadScratch{}
	}
	iterator := &pool.readScratch.iterator
	iterator.Initialize(bits)
	defer func() { *iterator = roaring.ManyIntIterator{} }()
	ids := pool.readScratch.ids[:]
	for count := iterator.NextMany(ids); count != 0; count = iterator.NextMany(ids) {
		if cap(result)-len(result) >= count {
			start := len(result)
			result = result[:start+count]
			chunk := result[start:]
			for n, id := range ids[:count] {
				chunk[n] = values[id]
			}
			continue
		}
		for _, id := range ids[:count] {
			result = append(result, values[id])
		}
	}
	return result
}
