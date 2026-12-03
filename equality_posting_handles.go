package ruleix

import (
	"fmt"
	"math"

	"github.com/RoaringBitmap/roaring/v2"
)

type postingOwnerKey struct {
	node nodeID
	part uint8
}

type postingComponent struct {
	handles     postingHandles
	precision   uint32
	ordered     []postingHandle
	blockStarts []uint32
}

type postingHandleUpdate struct {
	key   postingOwnerKey
	owner *postingComponent
	apply func()
}

// Plan does not alter tags or directories. Fitting and every component's
// capacity check must succeed before any directory is published.
func planEqualityHandles[K comparable](index *equalityIndex[K], key postingOwnerKey,
	precision uint32, owners map[postingOwnerKey]*postingComponent,
) (postingHandleUpdate, error) {
	owner := owners[key]
	reset := owner == nil || owner.precision != precision
	if owner == nil {
		owner = &postingComponent{}
	}
	keep := roaring.New()
	var needed uint64
	for _, set := range index.sets.all() {
		if reset || set.handle == 0 {
			needed++
			continue
		}
		if _, found := owner.handles.position(set.handle); !found || keep.Contains(uint32(set.handle)) {
			return postingHandleUpdate{}, fmt.Errorf("ruleix: inconsistent equality posting handle")
		}
		keep.Add(uint32(set.handle))
	}
	retiring := owner.handles.live - keep.GetCardinality()
	if needed > availablePostingHandles(&owner.handles, retiring) {
		return postingHandleUpdate{}, fmt.Errorf("ruleix: posting handle space exhausted")
	}
	update := postingHandleUpdate{key: key, owner: owner}
	update.apply = func() {
		owner.handles.visit(func(handle postingHandle) {
			if !keep.Contains(uint32(handle)) {
				owner.handles.release(handle)
			}
		})
		for offset := range index.sets.indices() {
			set := index.sets.at(uint32(offset))
			if reset || set.handle == 0 {
				handle, err := owner.handles.reserve(uint32(offset))
				if err != nil {
					panic(err) // Capacity was checked before publication under writer exclusion.
				}
				index.sets.mutable(uint32(offset)).handle = handle
			} else {
				owner.handles.move(set.handle, uint32(offset))
			}
		}
		owner.precision = precision
		owner.handles.compactFree()
	}
	return update, nil
}

func availablePostingHandles(directory *postingHandles, retiring uint64) uint64 {
	if retiring != 0 && retiring == directory.live {
		return math.MaxUint32
	}
	available := retiring
	if directory.free != nil {
		available += directory.free.GetCardinality()
	}
	if next := max(directory.next, 1); next <= math.MaxUint32 {
		available += math.MaxUint32 - next + 1
	}
	return available
}

func restoreEqualityHandlePositions[K comparable](index *equalityIndex[K], owner *postingComponent) {
	if owner == nil {
		return
	}
	for offset, set := range index.sets.all() {
		owner.handles.move(set.handle, uint32(offset))
	}
}

func (r *eqRule[T, V, K]) planPostingHandles(owners map[postingOwnerKey]*postingComponent,
	_ map[postingOwnerKey]any,
) ([]postingHandleUpdate, error) {
	update, err := planEqualityHandles(&r.values, postingOwnerKey{node: r.nodeID}, r.quantizer.level, owners)
	return []postingHandleUpdate{update}, err
}

func (r *eqRule[T, V, K]) restorePostingHandles(owners map[postingOwnerKey]*postingComponent) {
	restoreEqualityHandlePositions(&r.values, owners[postingOwnerKey{node: r.nodeID}])
}

func (r *notRule[T, V]) planPostingHandles(owners map[postingOwnerKey]*postingComponent,
	_ map[postingOwnerKey]any,
) ([]postingHandleUpdate, error) {
	update, err := planEqualityHandles(&r.values, postingOwnerKey{node: r.nodeID}, 0, owners)
	return []postingHandleUpdate{update}, err
}

func (r *notRule[T, V]) restorePostingHandles(owners map[postingOwnerKey]*postingComponent) {
	restoreEqualityHandlePositions(&r.values, owners[postingOwnerKey{node: r.nodeID}])
}
