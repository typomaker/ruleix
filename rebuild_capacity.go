package ruleix

// Both observations fit the original 64-bit count slot. Saturation affects
// reservation only, never the number of keys that can be inserted.
func equalityObservation(count int) uint32 {
	return uint32(min(uint64(count), uint64(^uint32(0))))
}

// Keep just two observations. Failed builds never advance the history.
func (s *buildStatistics) rememberEquality(last *buildStatistics) {
	for i := range min(len(last.nodes), len(s.nodes)) {
		s.nodes[i].previousEquality = last.nodes[i].equalityValues
	}
}

// Extrapolate one observed increase, never more than a quarter of the
// current size. A single observation or a reversal keeps the usual margin.
func (n nodeBuildStatistics) equalityCapacity() int {
	size, prior := int(n.equalityValues), int(n.previousEquality)
	if size < 65536 || prior <= 0 || size <= prior {
		return capacityHint(size)
	}
	growth := min(size/4, max(size/20, min(size/4, size-prior)+size/100))
	return size + min(growth, int(^uint(0)>>1)-size)
}
