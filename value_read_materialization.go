package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func appendReadPageValues[ID comparable](bits *roaring.Bitmap, pages []*[vectorPageSize]ID, result []ID) []ID {
	if bits.GetCardinality() < manyIteratorCardinalityThreshold {
		bits.Iterate(func(id uint32) bool {
			result = append(result, pages[id>>vectorPageBits][uint8(id)])
			return true
		})
		return result
	}
	iterator := bits.ManyIterator()
	var ids [256]uint32
	for count := iterator.NextMany(ids[:]); count != 0; count = iterator.NextMany(ids[:]) {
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
