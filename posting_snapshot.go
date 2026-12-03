package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// snapshotPosting prepares an independently writable bitmap without writing
// source ownership flags. Roaring Clone marks source flags even when already
// set. Or into a fresh non-COW receiver instead clones unmarked containers and
// shares already-marked containers with destination-local COW flags. The source
// must remain immutable for the operation. Only the private destination is then
// marked COW and cloned: this trims its container directory and lets later
// aggregation share immutable containers without marking the source flags.
// Mutable Upsert uses this during source-only posting preparation; fitting and
// compilation still hold the lock.
func snapshotPosting(source *roaring.Bitmap) *roaring.Bitmap {
	prepared := roaring.New()
	prepared.Or(source)
	prepared.SetCopyOnWrite(true)
	return prepared.Clone()
}
