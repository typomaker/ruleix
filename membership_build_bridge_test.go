package ruleix

import (
	"encoding/binary"
	"unsafe"
)

// This test-only bridge measures a fully materialized codec independently
// of the attached writer cache, without retaining original input. The returned maps contain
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
	stats := map[string]uint64{"codec-components": uint64(len(columns))}
	seen := make(map[*membershipPage]bool)
	for _, column := range columns {
		stats["codec-pages"] += uint64(len(column.pages))
		stats["codec-peak-pages"] += uint64(column.peakPages)
		stats["codec-peak-patterns"] += uint64(column.peakPatterns)
		for _, bucket := range column.pool {
			stats["codec-bucket-capacity-B"] += uint64(cap(bucket)) * uint64(unsafe.Sizeof((*membershipPageRef)(nil)))
			for _, owner := range bucket {
				page := owner.page
				stats["codec-patterns"]++
				stats["codec-ref-header-B"] += uint64(unsafe.Sizeof(membershipPageRef{}))
				stats["codec-memberships"] += uint64(owner.refs) * membershipPageCardinality(page)
				if seen[page] {
					continue
				}
				seen[page] = true
				stats["codec-unique-pages"]++
				stats["codec-page-header-B"] += uint64(unsafe.Sizeof(membershipPage{}))
				stats["codec-payload-B"] += uint64(len(page.words)*8 + len(page.records)*4 + len(page.data))
				stats["codec-capacity-B"] += uint64(cap(page.words)*8 + cap(page.records)*4 + cap(page.data))
			}
		}
	}
	return stats
}

func membershipPageCardinality(page *membershipPage) uint64 {
	if !page.multi {
		return uint64(page.present)
	}
	var count uint64
	for slot := range membershipPageSize {
		code := page.code(uint16(slot))
		if code == 0 {
			continue
		}
		if code&1 == 0 {
			count++
			continue
		}
		members, _ := binary.Uvarint(page.record(uint32(code >> 1)))
		count += members
	}
	return count
}
