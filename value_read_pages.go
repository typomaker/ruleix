package ruleix

// freezeForReads adds a compact directory of immutable data pages. It avoids
// directory traversal and repeated slice bounds checks while materializing IDs.
// Only a short final page may need a bounded copy; full pages remain shared.
func (v *versionedVector[T]) freezeForReads() versionedVector[T] {
	v.freeze()
	if v.frozen.isFlat() {
		return v.freeze()
	}
	if v.readPages != nil || v.frozen.length == 0 {
		return v.freeze()
	}
	count := (v.frozen.length + vectorPageSize - 1) >> vectorPageBits
	// Sparse vectors retain their ordinary zero-default lookup behavior.
	for i := uint64(0); i < count; i++ {
		page := v.frozen.page(uint32(i))
		needed := min(uint64(vectorPageSize), v.frozen.length-i*vectorPageSize)
		if page == nil || uint64(len(page.items)) < needed {
			return v.freeze()
		}
	}
	pages := make([]*[vectorPageSize]T, count)
	for i := range pages {
		page := v.frozen.page(uint32(i))
		if cap(page.items) >= vectorPageSize {
			pages[i] = (*[vectorPageSize]T)(page.items[:vectorPageSize])
		} else {
			pages[i] = new([vectorPageSize]T)
			copy(pages[i][:], page.items)
		}
	}
	v.readPages = pages
	return v.freeze()
}
