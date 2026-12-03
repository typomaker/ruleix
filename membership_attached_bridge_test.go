package ruleix

import "unsafe"

func (ix *Index[C, ID]) TestAttachedMembershipCensus() map[string]uint64 {
	ix.writers.Lock()
	defer ix.writers.Unlock()
	stats := ResourceMembershipColumnCensus(ix.inverseColumns)
	if ix.inverseColumns != nil {
		stats["codec-available"] = 1
	}
	stats["index-header-B"] = uint64(unsafe.Sizeof(*ix))
	sourceRegistryCensus(stats, ix.sourceRegistry)
	return stats
}
