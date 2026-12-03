package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Bitmap offsets are numeric writer metadata, independent of user keys. Search
// keeps its original dictionary lookup. Private literal indexes can use the
// read-only fallback until compilation establishes their directory.
func (i *equalityIndex[V]) visitBitmapSets(visit func(*equalitySet)) {
	if !i.bitmapReady {
		for n := range i.sets.indices() {
			if i.sets.get(uint32(n)).bits != nil {
				visit(i.sets.at(uint32(n)))
			}
		}
		return
	}
	if i.bitmapOffsets != nil {
		i.bitmapOffsets.Iterate(func(n uint32) bool { visit(i.sets.at(n)); return true })
	}
}

func (i *equalityIndex[V]) ensureBitmapOffsets() {
	if i.bitmapReady {
		return
	}
	i.bitmapReady = true
	for n, set := range i.sets.all() {
		i.trackBitmapOffset(uint32(n), set.bits != nil)
	}
}

func (i *equalityIndex[V]) trackBitmapKey(key V) {
	if !i.bitmapReady {
		return
	}
	offset, found := equalityMutationOffset(i, key)
	if found {
		i.trackBitmapOffset(offset, i.sets.get(offset).bits != nil)
	}
}

func (i *equalityIndex[V]) trackBitmapOffset(offset uint32, present bool) {
	if !i.bitmapReady {
		return
	}
	i.trackSourceOffset(offset, present)
	if present {
		if i.bitmapOffsets == nil {
			i.bitmapOffsets = roaring.New()
		}
		i.bitmapOffsets.Add(offset)
	} else if i.bitmapOffsets != nil {
		i.bitmapOffsets.Remove(offset)
		if i.bitmapOffsets.IsEmpty() {
			i.bitmapOffsets = nil
		}
	}
}

func (i *equalityIndex[V]) storeSet(offset uint32, set equalitySet, ready ...bool) {
	if i.payloadsPrepared && !firstReady(ready) {
		preparePrivatePosting(set.bits)
	}
	i.sets.set(offset, set)
	i.trackBitmapOffset(offset, set.bits != nil)
}

func (i *equalityIndex[V]) trimBitmapOffsets(length uint32) {
	trimSourceOffsets(&i.dirtyBitmaps, length)
	trimSourceOffsets(&i.singleBitmaps, length)
	if i.bitmapReady && i.bitmapOffsets != nil {
		i.bitmapOffsets.RemoveRange(uint64(length), 1<<32)
		if i.bitmapOffsets.IsEmpty() {
			i.bitmapOffsets = nil
		}
	}
}

func trimSourceOffsets(bitmap **roaring.Bitmap, length uint32) {
	if *bitmap != nil {
		(*bitmap).RemoveRange(uint64(length), 1<<32)
		if (*bitmap).IsEmpty() {
			*bitmap = nil
		}
	}
}

func (i *equalityIndex[V]) editBitmapSets(visit func(*equalitySet)) {
	i.ensureBitmapOffsets()
	if i.bitmapOffsets != nil {
		i.bitmapOffsets.Iterate(func(offset uint32) bool { visit(i.sets.mutable(offset)); return true })
	}
}
