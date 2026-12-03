package ruleix

import (
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

const inversePatchIDs = membershipPageSize * 16

// Search does not read inverse columns or posting directories. The writer owns
// their maintenance, including the phase after Search publication is unlocked.
type inverseMutationSource struct {
	columns map[postingOwnerKey]membershipColumn
	owners  map[postingOwnerKey]*postingComponent
	valid   bool
}

func selectEqualityOffsets[C any, K comparable](m *indexMutation[C], key postingOwnerKey,
	index *equalityIndex[K],
) map[uint32]struct{} {
	source := m.inverse
	if source == nil || !source.valid {
		return nil
	}
	column, found := source.columns[key]
	owner := source.owners[key]
	if !found || owner == nil {
		source.valid = false
		return nil
	}
	selected := make(map[uint32]struct{})
	var handles []postingHandle
	m.removed.Iterate(func(slot uint32) bool {
		handles = column.appendSlot(handles[:0], slot)
		for _, handle := range handles {
			offset, live := owner.handles.position(handle)
			if !live || uint64(offset) >= uint64(index.sets.Len()) || index.sets.get(offset).handle != handle {
				source.valid = false
				return false
			}
			selected[offset] = struct{}{}
		}
		return true
	})
	if !source.valid {
		return nil
	}
	return selected
}

// Numeric columns are acceleration data. If a resource cannot be encoded or
// its projection is inconsistent, discard the cache; native mutation remains
// authoritative and the next writer rebuilds it. Never return an error after
// an already successful Search publication.
func (ix *Index[C, ID]) maintainInverse(removed *roaring.Bitmap, added []mutationEntry[C], full bool) {
	if full || ix.inverseColumns == nil {
		ix.rebuildInverse()
		return
	}
	columns := ix.inverseColumns
	ix.inverseColumns = nil // A panicking user getter must not leave a stale usable cache.
	slots := removed.ToArray()
	for _, entry := range added {
		slots = append(slots, entry.id)
	}
	slices.Sort(slots)
	slots = slices.Compact(slots)
	projection, err := projectMembershipChanges(ix.writeRoot, ix.postingOwners, slots, added)
	if err != nil {
		ix.inverseColumns = nil
		return
	}
	for key, changes := range projection {
		column := columns[key]
		pending, err := column.prepare(changes)
		if err != nil {
			ix.inverseColumns = nil
			return
		}
		column.publish(pending)
		columns[key] = column
	}
	ix.inverseColumns = columns
}

// Replace one component at a time instead of retaining a second complete set
// of inverse columns. This is bootstrap/coarse maintenance, not ordinary patch
// processing. Payloads and user keys remain solely in the native index.
func (ix *Index[C, ID]) rebuildInverse() {
	columns := ix.inverseColumns
	ix.inverseColumns = nil
	if columns == nil {
		columns = make(map[postingOwnerKey]membershipColumn)
	}
	seen := make(map[postingOwnerKey]bool)
	var stream membershipStream
	err := visitMembershipComponents(ix.writeRoot, ix.postingOwners,
		func(key postingOwnerKey, emitter membershipEmitter) error {
			delete(columns, key)
			column, err := buildMembershipColumn(&stream, emitter)
			if err != nil {
				return err
			}
			columns[key] = column
			seen[key] = true
			return nil
		})
	if err != nil {
		ix.inverseColumns = nil
		return
	}
	for key := range columns {
		if !seen[key] {
			delete(columns, key)
		}
	}
	ix.inverseColumns = columns
}

// Every precision-changing policy currently requires MemoryLimit. Until its
// revision-specific deltas are available, fitting roots rebuild the numeric
// cache after successful publication.
func inverseRequiresRebuild[C any](root Rule[C]) bool {
	return hasMutableMemoryLimit(root)
}
