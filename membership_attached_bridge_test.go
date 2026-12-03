package ruleix

func (ix *Index[C, ID]) TestAttachedMembershipCensus() map[string]uint64 {
	ix.writers.Lock()
	defer ix.writers.Unlock()
	stats := ResourceMembershipColumnCensus(ix.inverseColumns)
	if ix.inverseColumns != nil {
		stats["codec-available"] = 1
	}
	return stats
}
