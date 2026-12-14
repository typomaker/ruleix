package ruleix

import "slices"

// A bounded direct-mapped table trades missed sharing for constant workspace.
// Hash collisions only evict a candidate. Equality always checks every ID.
// Store positions instead of pointers so the temporary table needs no GC scan.
func internShortLists(sets []equalitySet) {
	if len(sets) < 128 {
		return
	}
	var positions [4096]uint32
	for i := range sets {
		set := &sets[i]
		if set.size == 0 {
			continue
		}
		ids := set.smallIDs()
		hash := shortListHash(ids)
		slot := &positions[hash>>20]
		if *slot != 0 {
			other := &sets[*slot-1]
			if other.size == set.size && slices.Equal(ids, other.smallIDs()) {
				set.data, set.capacity = other.data, other.size
				continue
			}
		}
		*slot = uint32(i + 1)
	}
}

// Inspect a bounded prefix before paying for the large table and a complete
// scan. Input order can change sharing opportunities but never query results.
func repeatedShortLists(sets []equalitySet) bool {
	if len(sets) < 128 {
		return false
	}
	var sample [128]uint8
	matches := 0
	for i := range sets[:128] {
		set := &sets[i]
		if set.size == 0 {
			continue
		}
		ids := set.smallIDs()
		slot := &sample[shortListHash(ids)>>25]
		if *slot != 0 && slices.Equal(ids, sets[*slot-1].smallIDs()) {
			matches++
			if matches == 4 {
				return true
			}
		}
		*slot = uint8(i + 1)
	}
	return false
}

func shortListHash(ids []uint32) uint32 {
	return ids[0]*0x9e3779b1 ^ ids[len(ids)-1]*0x85ebca77 ^ uint32(len(ids))*0xc2b2ae3d
}
