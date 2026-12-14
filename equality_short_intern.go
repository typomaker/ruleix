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
		hash := ids[0]*0x9e3779b1 ^ ids[len(ids)-1]*0x85ebca77 ^ uint32(set.size)*0xc2b2ae3d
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
