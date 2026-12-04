package ruleix

import (
	"hash/maphash"
	"math/bits"
)

const (
	offsetGroupSlots = 8
	offsetGroupLoad  = 7
	offsetDeleted    = 255
)

// Keys occur only in group pages; the directory contains no duplicate key map.
// Frozen groups and their directory paths are shared between read versions.
type persistentOffsets[K comparable] struct {
	groups    persistentVector[offsetGroup[K]]
	seed      maphash.Seed
	count     uint64
	deleted   uint64
	mask      uint32
	readPages []*[vectorPageSize]offsetGroup[K]
}

type offsetGroup[K comparable] struct {
	control  [1]uint64
	quartets [offsetGroupSlots / 4]offsetQuartet[K]
}

// Four keys share offsets without per-entry alignment padding, including odd-sized keys.
// This keeps a successful key and its offset closer without growing the group.
type offsetQuartet[K comparable] struct {
	keys    [4]K
	offsets [4]uint32
}

type offsetPosition struct {
	group  uint32
	slot   uint8
	found  bool
	offset uint32
}

func (v persistentOffsets[K]) Len() uint64 { return v.count }

func (v *persistentOffsets[K]) Get(key K) (uint32, bool) {
	if v.count == 0 {
		return 0, false
	}
	position := v.find(key, maphash.Comparable(v.seed, key), false)
	return position.offset, position.found
}

func (v *persistentOffsets[K]) group(number uint32) *offsetGroup[K] {
	if uint64(number) >= v.groups.length {
		return nil
	}
	return v.groups.pointer(number)
}

func (v *persistentOffsets[K]) find(key K, hash uint64, insert bool) offsetPosition {
	number := uint32(hash>>7) & v.mask
	tag := uint8(hash&127) + 1
	var deleted offsetPosition
	seenDeleted := false
	for step := uint32(1); ; step++ {
		var group *offsetGroup[K]
		if v.readPages != nil && uint64(number) < v.groups.length {
			group = &v.readPages[number>>vectorPageBits][uint8(number)]
		} else {
			group = v.group(number)
		}
		if group == nil {
			return offsetVacancy(number, 0, deleted, seenDeleted)
		}
		for word, control := range group.control {
			matches := offsetByteMatches(control, tag)
			for matches != 0 {
				byteIndex := uint8(bits.TrailingZeros64(matches) / 8)
				slot := uint8(word*8) + byteIndex
				quartet := &group.quartets[slot/4]
				if uint8(control>>(byteIndex*8)) == tag && quartet.keys[slot%4] == key {
					return offsetPosition{group: number, slot: slot, found: true, offset: quartet.offsets[slot%4]}
				}
				matches &= matches - 1
			}
		}
		if insert && !seenDeleted {
			if slot, found := group.firstControl(offsetDeleted); found {
				deleted, seenDeleted = offsetPosition{group: number, slot: slot}, true
			}
		}
		if slot, found := group.firstControl(0); found {
			return offsetVacancy(number, slot, deleted, seenDeleted)
		}
		number = (number + step) & v.mask
	}
}

// Borrow propagation may produce an extra candidate byte. Callers verify its
// actual control byte before inspecting a key or treating it as empty/deleted.
func offsetByteMatches(word uint64, tag uint8) uint64 {
	x := word ^ uint64(tag)*0x0101010101010101
	return (x - 0x0101010101010101) & ^x & 0x8080808080808080
}

func (g *offsetGroup[K]) firstControl(tag uint8) (uint8, bool) {
	for word, control := range g.control {
		matches := offsetByteMatches(control, tag)
		for matches != 0 {
			position := uint8(bits.TrailingZeros64(matches) / 8)
			if uint8(control>>(position*8)) == tag {
				return uint8(word*8) + position, true
			}
			matches &= matches - 1
		}
	}
	return 0, false
}

func (g *offsetGroup[K]) controlAt(slot uint8) uint8 {
	return uint8(g.control[slot/8] >> ((slot % 8) * 8))
}

func (g *offsetGroup[K]) setControl(slot, tag uint8) {
	shift := (slot % 8) * 8
	word := &g.control[slot/8]
	*word = *word&^(uint64(255)<<shift) | uint64(tag)<<shift
}

func (v persistentOffsets[K]) Range(visit func(K, uint32) bool) {
	if v.count == 0 {
		return
	}
	for number := uint64(0); number <= uint64(v.mask); number++ {
		group := v.group(uint32(number))
		if group == nil {
			continue
		}
		for slot := range uint8(offsetGroupSlots) {
			if control := group.controlAt(slot); control != 0 && control != offsetDeleted {
				quartet := &group.quartets[slot/4]
				if !visit(quartet.keys[slot%4], quartet.offsets[slot%4]) {
					return
				}
			}
		}
	}
}

func offsetVacancy(group uint32, slot uint8, deleted offsetPosition, seenDeleted bool) offsetPosition {
	if seenDeleted {
		return deleted
	}
	return offsetPosition{group: group, slot: slot}
}
