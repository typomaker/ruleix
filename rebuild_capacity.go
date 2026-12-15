package ruleix

// Keep just two observations. Failed builds never advance the history.
func (s *buildStatistics) rememberEquality(last *buildStatistics) {
	for i := range min(len(last.nodes), len(s.nodes)) {
		s.nodes[i].previousEquality = last.nodes[i].equalityValues
	}
}

// Extrapolate one observed increase, never more than a quarter of the
// current size. A single observation or a reversal keeps the usual margin.
func (n nodeBuildStatistics) equalityCapacity() int {
	size, prior := n.equalityValues, n.previousEquality
	if size < 65536 || prior <= 0 || size < prior {
		return capacityHint(size)
	}
	if size == prior {
		return size + min(size/50, int(^uint(0)>>1)-size)
	}
	growth := min(size/4, max(size/20, size-prior+size/100))
	return size + min(growth, int(^uint(0)>>1)-size)
}
