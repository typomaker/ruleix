package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Bitmap offsets are numeric writer metadata, independent of user keys. Search
// keeps its original dictionary lookup. Private literal indexes can use the
// read-only fallback until compilation establishes their directory.
func (i *equalityIndex[V]) visitBitmapSets(visit func(*equalitySet)) {
	if !i.bitmapReady {
		for n := range i.sets {
			if i.sets[n].bits != nil {
				visit(&i.sets[n])
			}
		}
		return
	}
	if i.bitmapOffsets != nil {
		i.bitmapOffsets.Iterate(func(n uint32) bool { visit(&i.sets[n]); return true })
	}
}

func (i *equalityIndex[V]) ensureBitmapOffsets() {
	if i.bitmapReady {
		return
	}
	i.bitmapReady = true
	for n, set := range i.sets {
		i.trackBitmapOffset(uint32(n), set.bits != nil)
	}
}

func (i *equalityIndex[V]) trackBitmapKey(key V) {
	if !i.bitmapReady {
		return
	}
	offset, found := equalityMutationOffset(i, key)
	if found {
		i.trackBitmapOffset(offset, i.sets[offset].bits != nil)
	}
}

func (i *equalityIndex[V]) trackBitmapOffset(offset uint32, present bool) {
	if !i.bitmapReady {
		return
	}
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

func (i *equalityIndex[V]) storeSet(offset uint32, set equalitySet) {
	i.sets[offset] = set
	i.trackBitmapOffset(offset, set.bits != nil)
}

func (i *equalityIndex[V]) trimBitmapOffsets(length uint32) {
	if i.bitmapReady && i.bitmapOffsets != nil {
		i.bitmapOffsets.RemoveRange(uint64(length), 1<<32)
		if i.bitmapOffsets.IsEmpty() {
			i.bitmapOffsets = nil
		}
	}
}
