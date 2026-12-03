package ruleix

import (
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

// eraseKeys packs surviving sets in place. Only tail survivors move; map keys
// need not be duplicated in a persistent reverse dictionary.
func (i *equalityIndex[K]) eraseKeys(keys map[K]struct{}) {
	if len(keys) == 0 {
		return
	}
	if i.offsets == nil {
		n := 0
		for j := range int(i.count) {
			if _, drop := keys[i.keys[j]]; !drop {
				i.keys[n], i.sets[n] = i.keys[j], i.sets[j]
				n++
			}
		}
		clear(i.keys[n:])
		clear(i.sets[n:])
		i.sets = i.sets[:n]
		i.count = uint8(n)
		return
	}
	holes := make([]int, 0, len(keys))
	for key := range keys {
		if offset, ok := i.offsets[key]; ok {
			holes = append(holes, int(offset))
			delete(i.offsets, key)
		}
	}
	n := len(i.sets) - len(holes)
	position := 0
	for key, offset := range i.offsets {
		if int(offset) < n {
			continue
		}
		for holes[position] >= n {
			position++
		}
		dst := holes[position]
		position++
		i.sets[dst] = i.sets[offset]
		i.offsets[key] = uint32(dst)
	}
	clear(i.sets[n:])
	i.sets = i.sets[:n]
	if n <= len(i.keys) {
		clear(i.keys[:])
		for key, offset := range i.offsets {
			i.keys[offset] = key
		}
		i.count = uint8(n)
		i.offsets = nil
		i.hint = 0
	}
}

func (i *equalityIndex[K]) assign(key K, set equalitySet) {
	if i.get(key) == nil {
		i.add(key, 0)
	}
	*i.get(key) = set
}

func (s *equalitySet) subtract(ids *roaring.Bitmap) {
	if s.bits != nil {
		s.bits.AndNot(ids)
		if s.bits.GetCardinality() <= equalityArrayLimit {
			s.small = s.bits.ToArray()
			s.bits = nil
		}
	} else if s.small != nil {
		s.small = slices.DeleteFunc(s.small, ids.Contains)
	} else if ids.Contains(s.single) {
		s.small = []uint32{}
	}
	if len(s.small) == 1 {
		s.single = s.small[0]
		s.small = nil
	}
	s.source, s.class = 0, 0
}

func (s *equalitySet) intersects(ids *roaring.Bitmap) bool {
	if s.bits != nil {
		return s.bits.Intersects(ids)
	}
	if s.small != nil {
		for _, id := range s.small {
			if ids.Contains(id) {
				return true
			}
		}
		return false
	}
	return ids.Contains(s.single)
}

func mutateEquality[K comparable](
	i *equalityIndex[K], removed *roaring.Bitmap, added map[K][]uint32, addedKeys []K,
) func() {
	type saved struct {
		key     K
		value   equalitySet
		existed bool
	}
	var journal []saved
	changed := make(map[K]struct{})
	var keys []K
	i.visit(func(key K, set *equalitySet) {
		hit := set.intersects(removed)
		if _, exists := added[key]; hit || exists {
			changed[key] = struct{}{}
			keys = append(keys, key)
		}
	})
	for _, key := range addedKeys {
		if _, exists := changed[key]; !exists {
			keys = append(keys, key)
		}
	}
	empty := make(map[K]struct{})
	for _, key := range keys {
		old := i.get(key)
		entry := saved{key: key, existed: old != nil}
		next := equalitySet{small: []uint32{}}
		if old != nil {
			entry.value = *old
			next = old.clone()
			next.subtract(removed)
		}
		journal = append(journal, entry)
		for _, id := range added[key] {
			if next.cardinality() == 0 {
				next = equalitySet{single: id}
			} else {
				next.add(id)
			}
		}
		next.handle = entry.value.handle
		if next.cardinality() == 0 {
			empty[key] = struct{}{}
		} else {
			i.assign(key, next)
		}
	}
	i.eraseKeys(empty)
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
				i.assign(entry.key, entry.value)
			} else {
				inserted[entry.key] = struct{}{}
			}
		}
		i.eraseKeys(inserted)
	}
}

func mutateWildcard(bits **roaring.Bitmap, removed *roaring.Bitmap, added []uint32) func() {
	old := *bits
	if len(added) == 0 && !old.Intersects(removed) {
		return func() {}
	}
	next := old.Clone()
	next.AndNot(removed)
	for _, id := range added {
		next.Add(id)
	}
	*bits = next
	return func() { *bits = old }
}

func (r *eqRule[T, V, K]) mutate(m *indexMutation[T]) {
	added := make(map[K][]uint32)
	var keys []K
	var wild []uint32
	for _, entry := range m.added {
		if value, ok := r.get(entry.value); ok {
			key := r.equalityKey(value)
			if _, exists := added[key]; !exists {
				keys = append(keys, key)
			}
			added[key] = append(added[key], entry.id)
		} else {
			wild = append(wild, entry.id)
		}
	}
	m.undo = append(m.undo, mutateEquality(&r.values, m.removed, added, keys),
		mutateWildcard(&r.wildcard, m.removed, wild))
	// Lossy fitting can replace the dictionary and quantizer after mutation.
	values, quantizer := r.values, r.quantizer
	m.undo = append(m.undo, func() { r.values, r.quantizer = values, quantizer })
}

func (r *notRule[T, V]) mutate(m *indexMutation[T]) {
	added := make(map[V][]uint32)
	var keys []V
	for _, entry := range m.added {
		if value, ok := r.get(entry.value); ok {
			if _, exists := added[value]; !exists {
				keys = append(keys, value)
			}
			added[value] = append(added[value], entry.id)
		}
	}
	m.undo = append(m.undo, mutateEquality(&r.values, m.removed, added, keys))
}
