package ruleix

import (
	"runtime"

	"github.com/RoaringBitmap/roaring/v2"
)

func (ix *Index[C, ID]) finishWriterPublication(maintenance *func(), prepared **bitmapSearchPreparation) {
	if *maintenance != nil {
		// Freeze after posting-handle edits too. Freezing earlier would make
		// installing new handles copy pages just published to Search.
		ix.published.Store(ix.captureReadView())
	}
	ix.mu.Unlock()
	// Yield before writer-only cache maintenance. Search already owns an
	// immutable version and does not acquire this writer-state lock.
	runtime.Gosched()
	ix.retainLiveFingerprints(*prepared)
	ix.retainBitmapSourceRegistry()
	if *maintenance != nil {
		(*maintenance)()
	}
}

func (ix *Index[C, ID]) repairUnchangedInverse(m *indexMutation[C]) {
	if ix.inverseColumns == nil || m.inverse != nil && !m.inverse.valid {
		ix.rebuildInverse()
	}
}

func (ix *Index[C, ID]) inverseAfterUpsert(m *indexMutation[C], added []mutationEntry[C],
	pendingIDs int, renamed bool,
) func() {
	// Read preparation eligibility before the caller releases fingerprint scratch.
	full := m.fingerprints == nil || ix.inverseColumns == nil || renamed || pendingIDs > inversePatchIDs ||
		m.inverse != nil && !m.inverse.valid
	// Bootstrap, bulk and fitting rebuilds need no temporary source constraints.
	if full {
		added = nil
	}
	return func() { ix.maintainInverse(m.removed, added, full) }
}

func (ix *Index[C, ID]) inverseAfterSync(removed *roaring.Bitmap, renamed bool) func() {
	return func() {
		if renamed || !removed.IsEmpty() || ix.inverseColumns == nil || inverseRequiresRebuild(ix.writeRoot) {
			ix.rebuildInverse()
		}
	}
}
