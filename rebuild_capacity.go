package ruleix

// Saturation affects reservation only, never the number of inserted keys.
func saturatedCount(count int) uint32 {
	return uint32(min(uint64(count), uint64(^uint32(0))))
}

func (n nodeBuildStatistics) equalityCapacity() int { return capacityHint(int(n.equalityValues)) }
