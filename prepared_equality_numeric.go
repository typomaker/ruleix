package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Surviving old postings need only their offsets. If a posting disappears,
// preparation falls back to resolving keys for packing and its rollback journal.
func planNumericEqualityMutation[K comparable](index *equalityIndex[K], removed *roaring.Bitmap,
	added map[K][]uint32, addedKeys []K, selected map[uint32]struct{}, collect []func(*roaring.Bitmap),
) (equalityMutationPlan[K], bool) {
	entries := make([]equalityMutationEntry[K], 0, len(selected)+len(addedKeys))
	positions := make(map[uint32]int, len(selected)+len(addedKeys))
	for offset := range selected {
		positions[offset] = len(entries)
		entries = append(entries, equalityMutationEntry[K]{offset: offset, existed: true})
	}
	for _, key := range addedKeys {
		offset, exists := equalityMutationOffset(index, key)
		if position, found := positions[offset]; exists && found {
			entries[position].key = key
			// Only added keys carry incoming IDs; an old key's zero value is
			// otherwise deliberately unknown and must never index added.
			entries[position].after.small = added[key]
			continue
		}
		if exists {
			positions[offset] = len(entries)
		}
		entries = append(entries, equalityMutationEntry[K]{key: key, offset: offset,
			existed: exists, after: equalitySet{small: added[key]}})
	}
	journal := entries[:0]
	for _, entry := range entries {
		incoming := entry.after.small
		if entry.existed {
			old := index.sets.at(entry.offset)
			if unchangedEqualityMembership(old, removed, incoming) {
				continue
			}
			entry.before = *old
			entry.after = snapshotEqualitySet(old)
			entry.after.subtract(removed)
		} else {
			entry.after = equalitySet{small: []uint32{}}
		}
		for _, id := range incoming {
			if entry.after.cardinality() == 0 {
				entry.after = equalitySet{single: id}
			} else {
				entry.after.add(id)
			}
		}
		if entry.after.cardinality() == 0 {
			return equalityMutationPlan[K]{}, false
		}
		preparePrivatePosting(entry.after.bits)
		entry.after.handle = entry.before.handle
		journal = append(journal, entry)
	}
	for _, entry := range journal {
		for _, visit := range collect {
			visit(entry.after.bits)
		}
	}
	return equalityMutationPlan[K]{index: index, entries: journal, erase: func() {}, numeric: true}, true
}
