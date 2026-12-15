package ruleix

import (
	"hash/maphash"
	"math/bits"
)

// Large rebuilds already own the external keys in values. Store ordinals
// plus one in the temporary table and verify collisions against those keys.
// Slots are never deleted, so an overflow key always revisits a full probe
// sequence. Bound the work even if the previous build underestimated size.
type rebuildIDs struct {
	slots []uint32
	seed  maphash.Seed
}

func newRebuildIDs(expected int) *rebuildIDs {
	if expected < 65536 || expected > 1<<29 {
		return nil
	}
	return &rebuildIDs{slots: make([]uint32, 1<<bits.Len(uint(expected+expected/3))), seed: maphash.MakeSeed()}
}

func resolveID[ID comparable](table *rebuildIDs, fallback map[ID]uint32, values []ID, id ID) (uint32, bool) {
	if table != nil {
		hash := int(maphash.Comparable(table.seed, id))
		for i := range 16 {
			slot := &table.slots[(hash+i)&(len(table.slots)-1)]
			if *slot == 0 {
				next := uint32(len(values))
				*slot = next + 1
				return next, false
			}
			if values[*slot-1] == id {
				return *slot - 1, true
			}
		}
	}
	ordinal, ok := fallback[id]
	if !ok {
		ordinal = uint32(len(values))
		fallback[id] = ordinal
	}
	return ordinal, ok
}
