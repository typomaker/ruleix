package ruleix

import "unsafe"

func (ix *Index[C, ID]) TestPagedStorageCensus() map[string]uint64 {
	ix.writers.Lock()
	defer ix.writers.Unlock()
	c := &pagedStorageCensus{seen: make(map[any]bool), stats: make(map[string]uint64)}
	censusVersionedVector(c, "paged-id-", &ix.values)
	seen := make(map[Rule[C]]bool)
	var visit func(Rule[C])
	visit = func(rule Rule[C]) {
		if rule == nil || seen[rule] {
			return
		}
		seen[rule] = true
		switch r := rule.(type) {
		case *allRule[C]:
			for _, child := range r.children {
				visit(child)
			}
		case *strictEqualityAntonymRule[C]:
			for _, child := range r.rules {
				visit(child)
			}
		case *inspectRule[C]:
			visit(r.child)
		case *inspectedRuntimeRule[C]:
			visit(r.child)
		case *inspectionDetailsRule[C]:
			visit(r.child)
		case *lossyRule[C]:
			visit(r.child)
		case *streamingAdaptiveLeaf[C]:
			visit(r.child)
		default:
			if leaf, ok := rule.(interface{ testPagedStorage(*pagedStorageCensus) }); ok {
				leaf.testPagedStorage(c)
			}
		}
	}
	visit(ix.writeRoot)
	visit(ix.root)
	visit(ix.observedRoot)
	if view := ix.published.Load(); view != nil {
		c.stats["published-index-header-B"] = uint64(unsafe.Sizeof(*view))
		censusVersionedVector(c, "paged-id-", &view.values)
		visit(view.root)
		visit(view.observedRoot)
	}
	c.stats["request-pool-header-B"] = uint64(unsafe.Sizeof(plainLocalBitmapPool{}))
	c.stats["request-read-scratch-B"] = uint64(unsafe.Sizeof(bitmapReadScratch{}))
	return c.stats
}

func (r *eqRule[T, V, K]) testPagedStorage(c *pagedStorageCensus) {
	censusEqualityStorage(c, &r.values)
}

func (r *notRule[T, V]) testPagedStorage(c *pagedStorageCensus) {
	censusEqualityStorage(c, &r.values)
}
