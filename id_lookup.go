package ruleix

import (
	"hash/maphash"
	"math"
)

// idLookup stores only internal slots; keys already live in Index.values.
// Zero is empty, and slot+1 occupies a cell. The final uint32 slot is handled
// separately so the full internal ID domain remains representable.
type idLookup[ID comparable] struct {
	slots    []uint32
	seed     maphash.Seed
	count    int
	lastLive bool
}

func (t *idLookup[ID]) get(values []ID, id ID) (uint32, bool) {
	if t.lastLive && values[math.MaxUint32] == id {
		return math.MaxUint32, true
	}
	if len(t.slots) == 0 {
		return 0, false
	}
	mask := uint64(len(t.slots) - 1)
	for pos := maphash.Comparable(t.seed, id) & mask; ; pos = (pos + 1) & mask {
		cell := t.slots[pos]
		if cell == 0 {
			return 0, false
		}
		slot := cell - 1
		if values[slot] == id {
			return slot, true
		}
	}
}

func (t *idLookup[ID]) put(values []ID, id ID, slot uint32) {
	if slot == math.MaxUint32 {
		if !t.lastLive {
			t.count++
		}
		t.lastLive = true
		return
	}
	if len(t.slots) == 0 {
		t.seed = maphash.MakeSeed()
		t.slots = make([]uint32, 16)
	}
	if (t.count+1)*8 > len(t.slots)*7 {
		t.grow(values)
	}
	mask := uint64(len(t.slots) - 1)
	for pos := maphash.Comparable(t.seed, id) & mask; ; pos = (pos + 1) & mask {
		cell := t.slots[pos]
		if cell == 0 {
			t.slots[pos] = slot + 1
			t.count++
			return
		}
		if values[cell-1] == id {
			t.slots[pos] = slot + 1
			return
		}
	}
}

func (t *idLookup[ID]) grow(values []ID) {
	previous := t.slots
	t.slots = make([]uint32, len(previous)*2)
	mask := uint64(len(t.slots) - 1)
	for _, cell := range previous {
		if cell == 0 {
			continue
		}
		pos := maphash.Comparable(t.seed, values[cell-1]) & mask
		for t.slots[pos] != 0 {
			pos = (pos + 1) & mask
		}
		t.slots[pos] = cell
	}
}

// Backward-shift deletion leaves no historical tombstones in the lookup table.
func (t *idLookup[ID]) erase(values []ID, id ID) {
	if t.lastLive && values[math.MaxUint32] == id {
		t.lastLive = false
		t.count--
		return
	}
	if len(t.slots) == 0 {
		return
	}
	mask := uint64(len(t.slots) - 1)
	hole := maphash.Comparable(t.seed, id) & mask
	for t.slots[hole] != 0 && values[t.slots[hole]-1] != id {
		hole = (hole + 1) & mask
	}
	if t.slots[hole] == 0 {
		return
	}
	t.count--
	for next := (hole + 1) & mask; t.slots[next] != 0; next = (next + 1) & mask {
		cell := t.slots[next]
		home := maphash.Comparable(t.seed, values[cell-1]) & mask
		if (next-home)&mask >= (next-hole)&mask {
			t.slots[hole] = cell
			hole = next
		}
	}
	t.slots[hole] = 0
}
