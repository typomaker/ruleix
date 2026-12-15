package ruleix

import (
	"math/bits"
	"slices"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
)

// Visit disjoint windows once, leaving recent keys mutable until they have
// aged by two windows. This lag is only a prediction. A later insert into
// either owner detaches the list before changing a single element.
const rebuildWindow = 8192

func shareMatureLists(sets []equalitySet, b *equalityBuildBuffers) {
	if len(sets) < 3*rebuildWindow {
		return
	}
	start := len(sets) - 3*rebuildWindow
	window := sets[start : start+rebuildWindow]
	if !repeatedShortLists(window) {
		return
	}
	var table [4096]uint16
	for i := range window {
		set := &window[i]
		if set.size == 0 {
			continue
		}
		ids := set.smallIDs()
		slot := &table[shortListHash(ids)>>20]
		if *slot != 0 {
			owner := &window[*slot-1]
			if slices.Equal(ids, owner.smallIDs()) {
				b.release(unsafe.Slice(set.data, set.capacity))
				owner.capacity = 0
				set.data, set.capacity = owner.data, 0
				continue
			}
		}
		*slot = uint16(i + 1)
	}
}

// Zero capacity with non-nil data denotes immutable shared storage. Neither
// detaching nor converting it to Roaring may release another posting's array.
func (s *equalitySet) extendShared(id uint32, b *equalityBuildBuffers) {
	ids := s.smallIDs()
	at, found := slices.BinarySearch(ids, id)
	if found {
		return
	}
	if len(ids) == equalityArrayLimit {
		s.bits = roaring.New()
		for _, v := range ids {
			s.bits.Add(v)
		}
		s.bits.Add(id)
		s.setSmall(nil)
		return
	}
	dst := b.acquire(1 << bits.Len(uint(len(ids))))[:len(ids)+1]
	copy(dst, ids[:at])
	dst[at] = id
	copy(dst[at+1:], ids[at:])
	s.setSmall(dst)
}
