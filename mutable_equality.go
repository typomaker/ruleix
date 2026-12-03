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
				i.keys[n] = i.keys[j]
				i.storeSet(uint32(n), i.sets.get(uint32(j)), true)
				n++
			}
		}
		clear(i.keys[n:])
		i.sets.truncate(n)
		i.trimBitmapOffsets(uint32(n))
		i.count = uint8(n)
		return
	}
	holes := make([]int, 0, len(keys))
	for key := range keys {
		if offset, ok := i.offsets.get(key); ok {
			holes = append(holes, int(offset))
			i.offsets.drop(key)
		}
	}
	n := i.sets.Len() - len(holes)
	position := 0
	for key, offset := range i.offsets.all() {
		if int(offset) < n {
			continue
		}
		for holes[position] >= n {
			position++
		}
		dst := holes[position]
		position++
		i.storeSet(uint32(dst), i.sets.get(offset), true)
		i.offsets.put(key, uint32(dst))
	}
	i.sets.truncate(n)
	i.trimBitmapOffsets(uint32(n))
	if n <= len(i.keys) {
		clear(i.keys[:])
		for key, offset := range i.offsets.all() {
			i.keys[offset] = key
		}
		i.count = uint8(n)
		i.offsets = nil
		i.hint = 0
	}
}

func (i *equalityIndex[K]) assign(key K, set equalitySet, ready ...bool) {
	if i.get(key) == nil {
		i.add(key, 0)
	}
	offset, _ := equalityMutationOffset(i, key)
	i.storeSet(offset, set, ready...)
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
	return prepareEqualityMutation(i, removed, added, addedKeys)()
}

func mutateWildcard(bits **roaring.Bitmap, removed *roaring.Bitmap, added []uint32) func() {
	return prepareWildcardMutation(bits, removed, added)()
}

func (r *eqRule[T, V, K]) mutate(m *indexMutation[T]) { r.prepareMutation(m)() }

func (r *eqRule[T, V, K]) prepareMutation(m *indexMutation[T]) func() Rule[T] {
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
	selected := selectEqualityOffsets(m, postingOwnerKey{node: r.nodeID}, &r.values)
	plan := planSelectedEqualityMutation(&r.values, m.removed, added, keys, selected, m.changedFingerprint)
	prepareEqualityHandleDelta(m, postingOwnerKey{node: r.nodeID}, &r.values, r.quantizer.level, plan)
	// The universe is a membership sum, including wildcard/concrete overlap.
	// Prepare its delta from touched sets before acquiring the Search lock.
	total := r.equalityUniverseCardinality()
	for _, entry := range plan.entries {
		if entry.existed {
			total -= entry.before.cardinality()
		}
		total += entry.after.cardinality()
	}
	oldWildcard := r.wildcard.GetCardinality()
	wildcardChanged := false
	wildcardPlan := prepareWildcardMutation(&r.wildcard, m.removed, wild, m.changedFingerprint,
		func(bits *roaring.Bitmap) {
			total = total - oldWildcard + bits.GetCardinality()
			wildcardChanged = true
		})
	return func() Rule[T] {
		m.undo = append(m.undo, plan.apply(), wildcardPlan())
		// Fitting can replace the dictionary and quantizer after publication.
		values, quantizer := r.values, r.quantizer
		count, ready := r.universeCount, r.universeReady
		wildcardSource := r.wildcardSource
		m.undo = append(m.undo, func() {
			r.values, r.quantizer = values, quantizer
			r.universeCount, r.universeReady = count, ready
			r.wildcardSource = wildcardSource
		})
		if wildcardChanged {
			r.wildcardSource = 0
		}
		r.universeCount, r.universeReady = total, true
		return r
	}
}

func (r *notRule[T, V]) mutate(m *indexMutation[T]) { r.prepareMutation(m)() }

func (r *notRule[T, V]) prepareMutation(m *indexMutation[T]) func() Rule[T] {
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
	selected := selectEqualityOffsets(m, postingOwnerKey{node: r.nodeID}, &r.values)
	prepared := planSelectedEqualityMutation(&r.values, m.removed, added, keys, selected, m.changedFingerprint)
	prepareEqualityHandleDelta(m, postingOwnerKey{node: r.nodeID}, &r.values, 0, prepared)
	plan := prepared.apply
	return func() Rule[T] {
		m.undo = append(m.undo, plan())
		return r
	}
}
