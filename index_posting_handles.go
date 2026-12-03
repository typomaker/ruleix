package ruleix

import "math/bits"

func (d *postingHandles) visit(visit func(postingHandle)) {
	for pageID, page := range d.pages {
		for word, live := range page.occupied {
			for live != 0 {
				local := uint32(word*64 + bits.TrailingZeros64(live))
				visit(postingHandle(pageID<<postingHandlePageShift | local))
				live &= live - 1
			}
		}
	}
}

func visitPostingOwners[C any](root Rule[C], visit func(Rule[C]) error) error {
	seen := make(map[Rule[C]]bool)
	var walk func(Rule[C]) error
	walk = func(rule Rule[C]) error {
		if seen[rule] {
			return nil
		}
		seen[rule] = true
		switch r := rule.(type) {
		case *allRule[C]:
			for _, child := range r.children {
				if err := walk(child); err != nil {
					return err
				}
			}
		case *inspectRule[C]:
			return walk(r.child)
		case *inspectionDetailsRule[C]:
			return walk(r.child)
		case *streamingAdaptiveLeaf[C]:
			return walk(r.child)
		default:
			return visit(rule)
		}
		return nil
	}
	return walk(root)
}

func planPostingHandles[C any](root Rule[C], owners map[postingOwnerKey]*postingComponent,
	snapshots map[postingOwnerKey]any,
	stable ...map[postingOwnerKey]bool,
) (
	[]postingHandleUpdate, error,
) {
	var updates []postingHandleUpdate
	err := visitPostingOwners(root, func(rule Rule[C]) error {
		if owner, ok := rule.(interface{ equalityPostingOwner() postingOwnerKey }); ok && len(stable) != 0 {
			if stable[0][owner.equalityPostingOwner()] {
				return nil
			}
		}
		if owner, ok := rule.(interface {
			planPostingHandles(map[postingOwnerKey]*postingComponent, map[postingOwnerKey]any) ([]postingHandleUpdate, error)
		}); ok {
			update, err := owner.planPostingHandles(owners, snapshots)
			if err != nil {
				return err
			}
			updates = append(updates, update...)
		}
		return nil
	})
	return updates, err
}

func (ix *Index[C, ID]) publishPostingHandles(snapshots map[postingOwnerKey]any) {
	updates, err := planPostingHandles(ix.writeRoot, ix.postingOwners, snapshots)
	if err != nil {
		panic(err) // Successful fitting and preflight already validated capacity.
	}
	ix.applyPostingHandleUpdates(updates)
}

// Exact publication preserves logical key positions after preflight. Reuse its
// validated plan instead of repeating dictionary matching under the Search lock.
func (ix *Index[C, ID]) applyPostingHandleUpdates(updates []postingHandleUpdate) {
	if ix.postingOwners == nil {
		ix.postingOwners = make(map[postingOwnerKey]*postingComponent)
	}
	for _, update := range updates {
		update.apply()
		ix.postingOwners[update.key] = update.owner
	}
}

func (ix *Index[C, ID]) restorePostingHandles() {
	_ = visitPostingOwners(ix.writeRoot, func(rule Rule[C]) error {
		if owner, ok := rule.(interface {
			restorePostingHandles(map[postingOwnerKey]*postingComponent)
		}); ok {
			owner.restorePostingHandles(ix.postingOwners)
		}
		return nil
	})
}

func capturePostingHandles[C any](root Rule[C]) map[postingOwnerKey]any {
	snapshots := make(map[postingOwnerKey]any)
	_ = visitPostingOwners(root, func(rule Rule[C]) error {
		if owner, ok := rule.(interface{ capturePostingHandles(map[postingOwnerKey]any) }); ok {
			owner.capturePostingHandles(snapshots)
		}
		return nil
	})
	return snapshots
}
