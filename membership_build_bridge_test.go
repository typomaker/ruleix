package ruleix

// This test-only bridge measures a fully materialized codec without attaching
// it to the update path or retaining original input. The returned maps contain
// only numeric pages and node/component keys. Writers are excluded explicitly.
func (ix *Index[C, ID]) TestPrepareMembershipColumns() (map[postingOwnerKey]membershipColumn, error) {
	ix.writers.Lock()
	defer ix.writers.Unlock()
	ix.mu.RLock()
	defer ix.mu.RUnlock()
	return buildMembershipColumns(ix.writeRoot, ix.postingOwners)
}

// ResourceMembershipColumnCensus includes live and allocated numeric payload;
// runtime heap deltas additionally account for maps, headers and allocator size classes.
func ResourceMembershipColumnCensus(columns map[postingOwnerKey]membershipColumn) map[string]uint64 {
	stats := make(map[string]uint64)
	for _, column := range columns {
		stats["codec-pages"] += uint64(len(column.pages))
		for _, bucket := range column.pool {
			for _, owner := range bucket {
				page := owner.page
				stats["codec-patterns"]++
				stats["codec-payload-B"] += uint64(len(page.words)*8 + len(page.records)*4 + len(page.data))
				stats["codec-capacity-B"] += uint64(cap(page.words)*8 + cap(page.records)*4 + cap(page.data))
			}
		}
	}
	return stats
}
