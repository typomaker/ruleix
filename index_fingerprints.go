package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Only the serialized writer reads this cache. Search neither reads it nor waits
// for its reclamation. Retired sources and excess map capacity leave together.
func (ix *Index[C, ID]) retainLiveFingerprints(prepared *bitmapSearchPreparation) {
	ix.sourceFingerprints = nil
	if prepared == nil || prepared.fingerprints == nil {
		return
	}
	current := make(map[*roaring.Bitmap]bitmapSourceState)
	_ = visitPostingOwners(ix.writeRoot, func(rule Rule[C]) error {
		source := rule.(interface{ visitMutationBitmaps(func(*roaring.Bitmap)) })
		source.visitMutationBitmaps(func(bits *roaring.Bitmap) {
			if fingerprint, exists := prepared.fingerprints[bits]; exists {
				current[bits] = newBitmapSourceState(fingerprint, prepared.ready(bits))
			}
		})
		return nil
	})
	if len(current) != 0 {
		ix.sourceFingerprints = current
	}
}
