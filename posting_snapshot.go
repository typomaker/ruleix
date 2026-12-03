package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// snapshotPosting prepares an independently writable bitmap without writing
// source ownership flags. Roaring Clone marks source flags even when already
// set. Or into a fresh non-COW receiver instead clones unmarked containers and
// shares already-marked containers with destination-local COW flags. The source
// must remain immutable for the operation; writer serialization alone does not
// permit concurrent mutation of published payloads. Publication integration is
// still pending; this primitive is not yet used by mutable updates.
func snapshotPosting(source *roaring.Bitmap) *roaring.Bitmap {
	prepared := roaring.New()
	prepared.Or(source)
	return prepared
}
