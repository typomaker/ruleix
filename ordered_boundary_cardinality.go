package ruleix

// Monotone native blocks already retain prefix counts for range execution.
// Reuse them for planning. Other blocks keep their existing exact leaf sum;
// no additional per-key metadata is retained solely for cardinality ranking.
func (i *orderedIndex[V]) boundaryCardinality(block, lo, hi int) uint64 {
	var count uint64
	if native := i.nativeBlock(block); native != nil {
		if len(native.prefix) != 0 {
			return uint64(native.prefix[hi] - native.prefix[lo])
		}
		for pos := lo; pos < hi; pos++ {
			count += native.descriptors[pos] >> 32
		}
		return count
	}
	for _, item := range i.blocks[block].items[lo:hi] {
		count += item.bits.GetCardinality()
	}
	return count
}
