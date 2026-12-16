package ruleix

// Saturation affects reservation only, never the number of inserted keys.
func saturatedCount(count int) uint32 {
	return uint32(min(uint64(count), uint64(^uint32(0))))
}

// Reduce spare capacity once a posting vector spans many allocation pages.
func (n nodeBuildStatistics) equalityCapacity() int {
	count := int(min(n.equalityValues, maxReservation))
	if count >= 16384 {
		return count + count/100
	}
	return capacityHint(count)
}
