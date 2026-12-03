package ruleix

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
	numeric bool
	moves   []equalityOffsetMove
}

type equalityOffsetMove struct{ from, to uint32 }

func equalityMutationOffset[K comparable](index *equalityIndex[K], key K) (uint32, bool) {
	if index.offsets != nil {
		offset, found := index.offsets.get(key)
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
			i.storeSet(entry.offset, entry.after, true)
		}
	}
	p.erase()
	for _, entry := range journal {
		if !entry.existed && entry.after.cardinality() != 0 {
			i.assign(entry.key, entry.after, true)
		}
	}

	return p.rollback
}

func (p equalityMutationPlan[K]) rollback() {
	i, journal := p.index, p.entries
	inserted := make(map[K]struct{})
	for _, entry := range journal {
		if entry.existed {
			if !p.numeric {
				i.assign(entry.key, entry.before, true)
			}
		} else {
			inserted[entry.key] = struct{}{}
		}
	}
	i.eraseKeys(inserted)
	if p.numeric {
		for _, entry := range journal {
			if entry.existed {
				i.storeSet(entry.offset, entry.before, true)
			}
		}
	}
}

// Resolve old keys only when erasure requires packing. Surviving-posting
// plans use numeric offsets instead. This fallback does not read unrelated
// posting payloads or retain a second key dictionary.
func visitSelectedEqualityKeys[K comparable](index *equalityIndex[K], selected map[uint32]struct{}, visit func(K)) {
	if len(selected) == 0 {
		return
	}
	if index.offsets != nil {
		for key, offset := range index.offsets.all() {
			if _, found := selected[offset]; found {
				visit(key)
			}
		}
		return
	}
	for offset := range int(index.count) {
		if _, found := selected[uint32(offset)]; found {
			visit(index.keys[offset])
		}
	}
}
