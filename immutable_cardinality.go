package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Zero means unprepared or too large for the compact encoding. Empty postings
// encode as one; the largest counts keep the exact Roaring fallback.
func encodeImmutableCardinality(count uint64) uint32 {
	if count >= uint64(^uint32(0)) {
		return 0
	}
	return uint32(count) + 1
}

func immutableBitmapCardinality(bits *roaring.Bitmap, encoded uint32) uint64 {
	if encoded != 0 {
		return uint64(encoded - 1)
	}
	return bits.GetCardinality()
}

func (s *equalitySet) prepareSearch() {
	if s.bits != nil {
		prepareBitmapForSearch(s.bits)
	}
}
func (s *equalitySet) internBitmaps(interner *bitmapInterner) {
	if s.bits != nil {
		fingerprint := bitmapFingerprint{checksum: s.bits.Checksum(), cardinality: s.bits.GetCardinality()}
		s.source = interner.internSourceWithFingerprint(&s.bits, fingerprint)
		s.single = encodeImmutableCardinality(fingerprint.cardinality)
	}
}
