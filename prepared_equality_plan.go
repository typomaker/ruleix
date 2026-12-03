package ruleix

import "slices"

type equalityMutationEntry[K comparable] struct {
	key     K
	before  equalitySet
	after   equalitySet
	offset  uint32
	existed bool
}

// The journal retains physical offsets, not pointers into a resizable set
// slice. Only publication uses them, while the writer owns the Search lock.
type equalityMutationPlan[K comparable] struct {
	index   *equalityIndex[K]
	entries []equalityMutationEntry[K]
	erase   func()
}

func equalityMutationOffset[K comparable](index *equalityIndex[K], key K) (uint32, bool) {
	if index.offsets != nil {
		offset, found := index.offsets[key]
		return offset, found
	}
	for offset := range int(index.count) {
		if index.keys[offset] == key {
			return uint32(offset), true
		}
	}
	return 0, false
}

func (p equalityMutationPlan[K]) apply() func() {
	i, journal := p.index, p.entries
	// Store survivors at their original offsets first. Packing then moves their
	// updated after-images with the keys; new keys are inserted only afterward.
	for _, entry := range journal {
		if entry.existed && entry.after.cardinality() != 0 {
			i.sets[entry.offset] = entry.after
		}
	}
	p.erase()
	for _, entry := range journal {
		if !entry.existed && entry.after.cardinality() != 0 {
			i.assign(entry.key, entry.after)
		}
	}
	if cap(i.sets) > max(64, len(i.sets)*4) {
		i.sets = slices.Clone(i.sets)
		if i.offsets != nil {
			offsets := make(map[K]uint32, len(i.offsets))
			for key, offset := range i.offsets {
				offsets[key] = offset
			}
			i.offsets = offsets
		}
	}
	return func() {
		inserted := make(map[K]struct{})
		for _, entry := range journal {
			if entry.existed {
				i.assign(entry.key, entry.before)
			} else {
				inserted[entry.key] = struct{}{}
			}
		}
		i.eraseKeys(inserted)
	}
}
