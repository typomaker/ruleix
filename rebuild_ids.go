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
	ordinal, ok := fallback[id]
	if !ok {
		ordinal = uint32(len(values))
		fallback[id] = ordinal
	}
	return ordinal, ok
}

// Delay large reservations until enough distinct IDs arrive. Rehashing only
// needs the ordered output keys, including keys in the overflow map.
func (b *Builder[C, ID]) growIDs() {
	n := len(b.values)
	expected := n + 1
	if b.reservation > 0 && b.reservation == b.options.expected && b.entries > n+n/16 && n < 65536 {
		b.reservation = 0
		return
	}
	if b.reservation > 0 && n >= reserveAt(b.reservation) {
		expected = max(expected, b.reservation)
		b.reservation = 0
	}
	if n == 65536 && b.table == nil {
		// Leave room for growth when switching from the ordinary map.
		expected = max(expected, 2*n)
	}
	if expected > 1<<29 {
		return
	}
	table := newRebuildIDs(expected)
	if table == nil {
		m := make(map[ID]uint32, expected)
		for key, id := range b.internalIDs {
			m[key] = id
		}
		b.internalIDs = m
	} else {
		fallback := make(map[ID]uint32)
		for j, id := range b.values {
			resolveID(table, fallback, b.values[:j], id)
		}
		b.table, b.internalIDs = table, fallback
	}
	if expected > cap(b.values) {
		b.values = resizeBuffer(b.values, max(expected, 2*n))
	}
}

// Before switching tables, let the Go map absorb small or very repetitive
// inputs. Rebuild the ordinal table at 75 percent occupancy at most.
func nextPromotion(reservation int, table *rebuildIDs) int {
	n := 65536
	if table != nil {
		n = len(table.slots) / 4 * 3
	}
	if reservation > 0 {
		n = min(n, reserveAt(reservation))
	}
	return n
}
