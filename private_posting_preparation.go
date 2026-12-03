package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Only the owner of a new private bitmap may seal its ownership metadata.
// This must follow its final mutation, before handing it to a publication or
// interner. A content hash and a COW root flag do not establish this property.
func preparePrivatePosting(bits *roaring.Bitmap) {
	if bits != nil {
		prepareBitmapForSearch(bits)
	}
}
