package ruleix

import "github.com/RoaringBitmap/roaring/v2"

type equalityIndex[V comparable] struct {
	offsets       map[V]uint32
	sets          []equalitySet
	keys          [3]V
	count         uint8
	bitmapReady   bool
	hint          int
	bitmapOffsets *roaring.Bitmap
	dirtyBitmaps  *roaring.Bitmap
	singleBitmaps *roaring.Bitmap
}

func newEqualityIndex[V comparable](capacity int) equalityIndex[V] {
	return equalityIndex[V]{sets: make([]equalitySet, 0, capacity), hint: capacity, bitmapReady: true}
}

func (i *equalityIndex[V]) get(value V) *equalitySet {
	if i.offsets == nil {
		for index := range int(i.count) {
			if i.keys[index] == value {
				return &i.sets[index]
			}
		}
		return nil
	}
	offset, ok := i.offsets[value]
	if !ok {
		return nil
	}
	return &i.sets[offset]
}

func (i *equalityIndex[V]) add(value V, id uint32) {
	if set := i.get(value); set != nil {
		hadBitmap := set.bits != nil
		needsTrack := set.source != 0 || i.singleBitmaps != nil
		set.add(id)
		set.source, set.class = 0, 0
		if set.bits != nil && (!hadBitmap || needsTrack) {
			i.trackBitmapKey(value)
		}
		return
	}
	if i.offsets == nil && i.count < uint8(len(i.keys)) {
		i.keys[i.count] = value
		i.count++
		i.sets = append(i.sets, equalitySet{single: id})
		return
	}
	if i.offsets == nil {
		capacity := i.hint
		if capacity < len(i.keys)+1 {
			capacity = len(i.keys) + 1
		}
		i.offsets = make(map[V]uint32, capacity)
		for index := range int(i.count) {
			i.offsets[i.keys[index]] = uint32(index)
		}
	}
	i.sets = append(i.sets, equalitySet{single: id})
	i.offsets[value] = uint32(len(i.sets) - 1)
}

func (i *equalityIndex[V]) addBitmap(value V, id uint32) {
	if set := i.get(value); set != nil {
		if set.bits == nil {
			bits := roaring.New()
			set.addTo(bits)
			set.bits, set.small = bits, nil
		}
		set.bits.Add(id)
		set.source, set.class = 0, 0
		i.trackBitmapKey(value)
		return
	}
	i.addSet(value, &equalitySet{bits: roaring.BitmapOf(id)})
}

// addSet publishes a complete posting under an already transformed key.
// Collisions merge into the same equalitySet, just like repeated exact keys.
func (i *equalityIndex[V]) addSet(value V, incoming *equalitySet) {
	if set := i.get(value); set != nil {
		incoming.addToSet(set)
		set.source, set.class = 0, 0
		if set.bits != nil {
			i.trackBitmapKey(value)
		}
		return
	}
	if i.offsets == nil && i.count < uint8(len(i.keys)) {
		i.keys[i.count] = value
		i.count++
		i.sets = append(i.sets, incoming.clone())
		i.trackBitmapOffset(uint32(len(i.sets)-1), incoming.bits != nil)
		return
	}
	if i.offsets == nil {
		capacity := max(i.hint, len(i.keys)+1)
		i.offsets = make(map[V]uint32, capacity)
		for index := range int(i.count) {
			i.offsets[i.keys[index]] = uint32(index)
		}
	}
	i.sets = append(i.sets, incoming.clone())
	i.offsets[value] = uint32(len(i.sets) - 1)
	i.trackBitmapOffset(uint32(len(i.sets)-1), incoming.bits != nil)
}
