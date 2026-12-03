package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func firstReady(ready []bool) bool { return len(ready) != 0 && ready[0] }

// Readiness belongs to a specific immutable payload, not its content hash.
// A new canonical is made ready before any other component can bind it.
func (i *bitmapInterner) prepareNewSource(bits *roaring.Bitmap, ready bool) {
	if i.preparation != nil && i.preparation.done == nil {
		i.preparation.done = make(map[*roaring.Bitmap]struct{})
	}
	if !ready {
		prepareBitmapForSearchWith(bits, i.preparation)
	}
	if i.preparation != nil {
		i.preparation.done[bits] = struct{}{}
	}
}

func (i *bitmapInterner) readyCanonical(entry *internedBitmap,
	canonical map[bitmapFingerprint]internedBitmap, collisions map[bitmapFingerprint][]internedBitmap,
	fingerprint bitmapFingerprint,
) {
	if entry.ready {
		return
	}
	// An unready canonical has never been published. Entries created by this
	// interner are ready immediately; this path also supports seeded tables.
	i.prepareNewSource(entry.bits, false)
	entry.ready = true
	if canonical[fingerprint].bits == entry.bits {
		canonical[fingerprint] = *entry
		return
	}
	for n, previous := range collisions[fingerprint] {
		if previous.bits == entry.bits {
			collisions[fingerprint][n] = *entry
			return
		}
	}
}
