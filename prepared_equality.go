package ruleix

import (
	"github.com/RoaringBitmap/roaring/v2"
	"slices"
)

// Read-only preparation keeps only changed posting payloads and numeric/small
// dictionary metadata. It never clones the complete equality dictionary.
func prepareEqualityMutation[K comparable](i *equalityIndex[K], removed *roaring.Bitmap,
	added map[K][]uint32, addedKeys []K, collect ...func(*roaring.Bitmap),
) func() func() {
	return planEqualityMutation(i, removed, added, addedKeys, collect...).apply
}

func planEqualityMutation[K comparable](i *equalityIndex[K], removed *roaring.Bitmap,
	added map[K][]uint32, addedKeys []K, collect ...func(*roaring.Bitmap),
) equalityMutationPlan[K] {
	return planSelectedEqualityMutation(i, removed, added, addedKeys, nil, collect...)
}

func planSelectedEqualityMutation[K comparable](i *equalityIndex[K], removed *roaring.Bitmap,
	added map[K][]uint32, addedKeys []K, selected map[uint32]struct{}, collect ...func(*roaring.Bitmap),
) equalityMutationPlan[K] {
	if selected != nil {
		if plan, ok := planNumericEqualityMutation(i, removed, added, addedKeys, selected, collect); ok {
			return plan
		}
	}
	return planResolvedEqualityMutation(i, removed, added, addedKeys, selected, collect...)
}

func planResolvedEqualityMutation[K comparable](i *equalityIndex[K], removed *roaring.Bitmap,
	added map[K][]uint32, addedKeys []K, selected map[uint32]struct{}, collect ...func(*roaring.Bitmap),
) equalityMutationPlan[K] {
	var journal []equalityMutationEntry[K]
	changed := make(map[K]struct{})
	var keys []K
	if selected == nil {
		i.visit(func(key K, set *equalitySet) {
			if _, exists := added[key]; set.intersects(removed) || exists {
				changed[key] = struct{}{}
				keys = append(keys, key)
			}
		})
	} else {
		visitSelectedEqualityKeys(i, selected, func(key K) {
			changed[key] = struct{}{}
			keys = append(keys, key)
		})
	}
	for _, key := range addedKeys {
		if _, exists := changed[key]; !exists {
			keys = append(keys, key)
		}
	}
	for _, key := range keys {
		offset, existed := equalityMutationOffset(i, key)
		var old *equalitySet
		if existed {
			old = i.sets.at(offset)
		}
		if old != nil && unchangedEqualityMembership(old, removed, added[key]) {
			continue
		}
		entry := equalityMutationEntry[K]{key: key, offset: offset, existed: existed, after: equalitySet{small: []uint32{}}}
		if old != nil {
			entry.before = *old
			entry.after = snapshotEqualitySet(old)
			entry.after.subtract(removed)
		}
		for _, id := range added[key] {
			if entry.after.cardinality() == 0 {
				entry.after = equalitySet{single: id}
			} else {
				entry.after.add(id)
			}
		}
		preparePrivatePosting(entry.after.bits)
		entry.after.handle = entry.before.handle
		for _, visit := range collect {
			visit(entry.after.bits)
		}
		journal = append(journal, entry)
	}
	empty := make(map[K]struct{})
	for _, entry := range journal {
		if entry.after.cardinality() == 0 {
			empty[entry.key] = struct{}{}
		}
	}
	var moves []equalityOffsetMove
	erase := prepareEqualityErasure(i, empty, func(from, to uint32) {
		moves = append(moves, equalityOffsetMove{from, to})
	})
	return equalityMutationPlan[K]{index: i, entries: journal, erase: erase, moves: moves}
}

func snapshotEqualitySet(source *equalitySet) equalitySet {
	next := *source
	next.source, next.class = 0, 0
	next.small = slices.Clone(source.small)
	if source.bits != nil {
		next.bits = snapshotPosting(source.bits)
	}
	return next
}

func unchangedEqualityMembership(current *equalitySet, removed *roaring.Bitmap, added []uint32) bool {
	for _, id := range added {
		if !removed.Contains(id) || !current.contains(id) {
			return false
		}
	}
	var count uint64
	if current.bits != nil {
		count = current.bits.AndCardinality(removed)
	} else if current.small != nil {
		for _, id := range current.small {
			if removed.Contains(id) {
				count++
			}
		}
	} else if removed.Contains(current.single) {
		count = 1
	}
	if len(added) <= 1 {
		return count == uint64(len(added))
	}
	unique := roaring.New()
	for _, id := range added {
		unique.Add(id)
	}
	return count == unique.GetCardinality()
}

func prepareWildcardMutation(bits **roaring.Bitmap, removed *roaring.Bitmap, added []uint32,
	collect ...func(*roaring.Bitmap),
) func() func() {
	old := *bits
	if unchangedEqualityMembership(&equalitySet{bits: old}, removed, added) {
		return func() func() { return func() {} }
	}
	next := snapshotPosting(old)
	next.AndNot(removed)
	for _, id := range added {
		next.Add(id)
	}
	preparePrivatePosting(next)
	for _, visit := range collect {
		visit(next)
	}
	return func() func() {
		*bits = next
		return func() { *bits = old }
	}
}
