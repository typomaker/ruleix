package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func (r *eqRule[T, V, K]) visitRegistrySourceIDs(visit func(physicalSourceID)) {
	visit(r.wildcardSource)
	r.values.visitBitmapSets(func(set *equalitySet) { visit(set.source) })
}

func (r *notRule[T, V]) visitRegistrySourceIDs(visit func(physicalSourceID)) {
	r.values.visitBitmapSets(func(set *equalitySet) { visit(set.source) })
}

// Only equality sources require identity across publications. Ordered and
// temporary derived sources can share their payloads during a pass but leave
// no historical canonical entry afterward. Hidden operands are rebound in full
// before revival, so their obsolete source IDs do not pin retired entries.
func visitRegistrySources[C any](rule any, visit func(physicalSourceID)) {
	switch r := rule.(type) {
	case *allRule[C]:
		for _, child := range r.children {
			visitRegistrySources[C](child, visit)
		}
	case *inspectedRuntimeRule[C]:
		visitRegistrySources[C](r.child, visit)
	case *inspectedExclusionRule[C]:
		visitRegistrySources[C](r.child, visit)
	case interface{ visitRegistrySourceIDs(func(physicalSourceID)) }:
		r.visitRegistrySourceIDs(visit)
	}
}

func (ix *Index[C, ID]) retainBitmapSourceRegistry() {
	if ix.sourceRegistry == nil {
		return
	}
	live := roaring.New()
	visit := func(id physicalSourceID) {
		if id != 0 {
			live.Add(uint32(id))
		}
	}
	visitRegistrySources[C](ix.observedRoot, visit)
	for _, rule := range ix.observedExclusions {
		visitRegistrySources[C](rule, visit)
	}
	ix.sourceRegistry.retain(live)
}
