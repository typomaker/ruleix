package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Only finalized changed after-images invoke this callback. Source traversal
// uses cacheFingerprint directly and must not mark unchanged payloads dirty.
func (m *indexMutation[C]) changedFingerprint(bits *roaring.Bitmap) {
	m.changed = true
	m.cacheFingerprint(bits)
}

func orderedIndexChanged[V any](before, after *orderedIndex[V]) bool {
	if before == nil || after == nil {
		return before != after
	}
	if len(before.blocks) != len(after.blocks) {
		return true
	}
	// Native mutation retains the block slice only when memberships are unchanged.
	// Any edit detaches it before changing blocks, even when its length is stable.
	return len(before.blocks) != 0 && &before.blocks[0] != &after.blocks[0]
}

func orderedPayloadChanged[T, V any](before, after *orderedRule[T, V]) bool {
	return before.wildcard != after.wildcard || orderedIndexChanged(&before.index, &after.index)
}

// The caller owns writers. Search never reads touched or syncedGeneration.
// A physically identical batch can mark its IDs without publishing anything.
func (ix *Index[C, ID]) markUnchangedUpsert(pending map[ID]*pendingID[C, ID], m *indexMutation[C]) bool {
	if m.changed || m.fingerprints == nil || ix.trackEntries {
		return false
	} // Policy fitting and Inspector publication stay coarse.
	for _, entry := range pending {
		if !entry.existed {
			if len(entry.values) != 0 {
				return false
			}
			continue
		}
		if len(entry.values) == 0 || entry.slot != entry.previous {
			return false
		}
	}
	ix.ensureNextGeneration()
	for _, entry := range pending {
		if entry.existed {
			ix.touched.Add(entry.previous)
		}
	}
	return true
}
