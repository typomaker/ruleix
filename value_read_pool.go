package ruleix

import "github.com/RoaringBitmap/roaring/v2"

type bitmapReadScratch struct {
	iterator roaring.ManyIntIterator
	ids      [256]uint32
}

// Request-owned iteration storage avoids both per-ID callbacks and per-result
// iterator allocations. Clearing the iterator releases its immutable source.
func appendPoolBitmapValues[ID comparable](
	bits *roaring.Bitmap, values *searchValues[ID], result []ID, pool *bitmapPool,
) []ID {
	if values.flat != nil {
		return appendPoolFlatBitmapValues(bits, values.flat, result, pool)
	}
	if pool.local == nil || values.readPages == nil || bits.IsEmpty() || uint64(bits.Maximum()) >= values.frozen.length {
		return appendBitmapValues(bits, values, result)
	}
	pages := values.readPages
	count := bits.GetCardinality()
	if count >= manyIteratorCardinalityThreshold && uint64(bits.Maximum())+1 == count {
		// Cardinality and maximum prove that every ID in this prefix is present.
		for i := uint64(0); i < count; i += vectorPageSize {
			n := min(uint64(vectorPageSize), count-i)
			result = append(result, pages[i>>vectorPageBits][:n]...)
		}
		return result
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
			for j, id := range ids[:count] {
				chunk[j] = pages[id>>vectorPageBits][uint8(id)]
			}
			continue
		}
		for _, id := range ids[:count] {
			result = append(result, pages[id>>vectorPageBits][uint8(id)])
		}
	}
	return result
}
