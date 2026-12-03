package ruleix

// batchContext acquires a request-owned context without allocating its handle.
func (ix *Index[C, ID]) batchContext() localContext[C, ID] {
	owner := ix.searchOwner()
	observed := false
	if ix.rootMetrics != nil || ix.localInspectors != nil {
		observed = owner.localTelemetry.Add(1)%64 == 0
	}

	pools := &owner.locals
	if observed {
		pools = &owner.observedLocals
	}
	pool, _ := pools.Get().(*bitmapPool)
	if pool == nil || len(pool.local) != ix.nodes {
		if observed {
			pool = newLocalBitmapPool(ix.nodes, ix.localInspectors)
		} else {
			pool = newLocalBitmapPool(ix.nodes)
		}
	}
	if observed {
		pool.bindRootInspector(ix.rootMetrics)
	}
	return localContext[C, ID]{index: ix, pool: pool, observed: observed}
}
