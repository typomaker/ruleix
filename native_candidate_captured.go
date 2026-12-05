package ruleix

// Cache misses already hold the query key. Keep this resolver separate from
// the uncached path so cached lookup never reads or copies the query twice.
func (r *compareByRule[T, V]) nativeCandidateForValue(value optionalValue[V]) (nativeCandidate, bool) {
	if !r.nativeEqualityOnly() {
		return nativeCandidate{}, false
	}
	result := nativeCandidate{wildcard: r.wildcard, wildcardIDs: r.nativeWildcard}
	index := r.indexes[OperatorEQ]
	if !value.ok || index == nil || len(index.blocks) == 0 {
		return result, true
	}
	bi := index.blockFor(value.value)
	block := &index.blocks[bi]
	pos := index.searchBlock(block, value.value)
	if pos == len(block.items) || !r.nativeCeiling && index.compare(block.items[pos].value, value.value) != 0 {
		return result, true
	}
	if native := index.nativeBlock(bi); native != nil {
		fragment := native.leaf(pos)
		result.ids, result.single, result.one = fragment.ids, fragment.single, fragment.one
	} else {
		result.bits = block.items[pos].bits
	}
	return result, true
}
