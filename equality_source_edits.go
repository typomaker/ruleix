package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Resolve into a local record first. Equal canonical bindings need no page
// edit: an unconditional setter would copy a published page on a no-op Sync.
func (i *equalityIndex[V]) internBitmapOffsets(interner *bitmapInterner, offsets *roaring.Bitmap) {
	if offsets == nil {
		return
	}
	offsets.Iterate(func(offset uint32) bool {
		previous := i.sets.get(offset)
		next := previous
		next.internBitmaps(interner, i.payloadsPrepared)
		if next.bits != previous.bits || next.source != previous.source {
			i.sets.set(offset, next)
		}
		return true
	})
}

func (i *equalityIndex[V]) assignBitmapClasses(wildcard physicalSourceID, classes map[equalitySourcePair]uint32) {
	i.ensureBitmapOffsets()
	if i.bitmapOffsets == nil {
		return
	}
	i.bitmapOffsets.Iterate(func(offset uint32) bool {
		set := i.sets.at(offset)
		if set.source != 0 {
			class := classes[equalitySourcePair{wildcard: wildcard, posting: set.source}]
			if set.class != class {
				i.sets.mutable(offset).class = class
			}
		}
		return true
	})
}
