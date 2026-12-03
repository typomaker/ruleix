package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Only the serialized writer reads this cache. Search neither reads it nor waits
// for its reclamation. Retired sources and excess map capacity leave together.
func (ix *Index[C, ID]) retainLiveFingerprints() {
	previous := ix.sourceFingerprints
	if previous == nil {
		return
	}
	ix.sourceFingerprints = nil
	current := make(map[*roaring.Bitmap]bitmapFingerprint)
	_ = visitPostingOwners(ix.writeRoot, func(rule Rule[C]) error {
		source := rule.(interface{ visitMutationBitmaps(func(*roaring.Bitmap)) })
		source.visitMutationBitmaps(func(bits *roaring.Bitmap) {
			if fingerprint, exists := previous[bits]; exists {
				current[bits] = fingerprint
			}
		})
		return nil
	})
	if len(current) != 0 {
		ix.sourceFingerprints = current
	}
}
