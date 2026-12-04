package ruleix

import "github.com/RoaringBitmap/roaring/v2"

type equalityIndex[V comparable] struct {
	offsets          *versionedOffsets[V]
	sets             versionedVector[equalitySet]
	keys             [3]V
	count            uint8
	bitmapReady      bool
	payloadsPrepared bool
	hint             int
	bitmapOffsets    *roaring.Bitmap
	dirtyBitmaps     *roaring.Bitmap
	singleBitmaps    *roaring.Bitmap
}

func newEqualityIndex[V comparable](capacity int) equalityIndex[V] {
	return equalityIndex[V]{hint: capacity, bitmapReady: true}
}

func (i *equalityIndex[V]) get(value V) *equalitySet {
	if i.offsets == nil {
		for index := range int(i.count) {
			if i.keys[index] == value {
				return i.sets.at(uint32(index))
			}
		}
		return nil
	}
	offset, ok := i.offsets.get(value)
	if !ok {
		return nil
	}
	return i.sets.at(offset)
}

func (i *equalityIndex[V]) add(value V, id uint32) {
	if set := i.mutableGet(value); set != nil {
		hadBitmap := set.bits != nil
		needsTrack := set.source != 0 || i.singleBitmaps != nil
		set.add(id)
		set.source, set.class = 0, 0
		if i.payloadsPrepared {
			preparePrivatePosting(set.bits)
		}
		if set.bits != nil && (!hadBitmap || needsTrack) {
			i.trackBitmapKey(value)
		}
		return
	}
	if i.offsets == nil && i.count < uint8(len(i.keys)) {
		i.keys[i.count] = value
		i.count++
		i.sets.append(equalitySet{single: id})
		return
	}
	if i.offsets == nil {
		capacity := i.hint
		if capacity < len(i.keys)+1 {
			capacity = len(i.keys) + 1
		}
		i.offsets = newVersionedOffsets[V](capacity)
		for index := range int(i.count) {
			i.offsets.put(i.keys[index], uint32(index))
		}
	}
	i.sets.append(equalitySet{single: id})
	i.offsets.put(value, uint32(i.sets.Len()-1))
}

func (i *equalityIndex[V]) addBitmap(value V, id uint32) {
	if set := i.mutableGet(value); set != nil {
		if set.bits == nil {
			bits := roaring.New()
			set.addTo(bits)
			set.bits, set.small = bits, nil
		}
		set.bits.Add(id)
		set.source, set.class = 0, 0
		if i.payloadsPrepared {
			preparePrivatePosting(set.bits)
		}
		i.trackBitmapKey(value)
		return
	}
	i.addSet(value, &equalitySet{bits: roaring.BitmapOf(id)})
}

// addSet publishes a complete posting under an already transformed key.
// Collisions merge into the same equalitySet, just like repeated exact keys.
func (i *equalityIndex[V]) addSet(value V, incoming *equalitySet) {
	if set := i.mutableGet(value); set != nil {
		incoming.addToSet(set)
		set.source, set.class = 0, 0
		if i.payloadsPrepared {
			preparePrivatePosting(set.bits)
		}
		if set.bits != nil {
			i.trackBitmapKey(value)
		}
		return
	}
	if i.offsets == nil && i.count < uint8(len(i.keys)) {
		i.keys[i.count] = value
		i.count++
		i.sets.append(incoming.clone())
		i.trackBitmapOffset(uint32(i.sets.Len()-1), incoming.bits != nil)
		return
	}
	if i.offsets == nil {
		capacity := max(i.hint, len(i.keys)+1)
		i.offsets = newVersionedOffsets[V](capacity)
		for index := range int(i.count) {
			i.offsets.put(i.keys[index], uint32(index))
		}
	}
	i.sets.append(incoming.clone())
	i.offsets.put(value, uint32(i.sets.Len()-1))
	i.trackBitmapOffset(uint32(i.sets.Len()-1), incoming.bits != nil)
}

func (i *equalityIndex[V]) mutableGet(value V) *equalitySet {
	offset, found := equalityMutationOffset(i, value)
	if !found {
		return nil
	}
	set := i.sets.mutable(offset)
	if i.sets.frozen.length != 0 || i.payloadsPrepared {
		copySet := set.clone()
		copySet.source, copySet.class = set.source, set.class
		*set = copySet
	}
	return set
}

func (i *equalityIndex[V]) readonly() equalityIndex[V] {
	i.prepareSources(nil, false)
	sets := i.sets.freeze()
	if sets.Len() >= 32 {
		sets = sets.freezeForReads()
	}
	return equalityIndex[V]{offsets: i.offsets.readonly(), sets: sets,
		keys: i.keys, count: i.count, bitmapReady: true, payloadsPrepared: true}
}
