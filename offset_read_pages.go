package ruleix

// Normalize only existing pages in a large table. The unused final group of a
// short allocation is empty; growing it through the editor preserves COW and
// avoids a second key representation in the eventual read directory.
func (e *offsetsEditor[K]) prepareReadStorage() {
	if e.view.count == 0 || uint64(e.view.mask)+1 < vectorPageSize {
		return
	}
	count := (e.groups.view.length + vectorPageSize - 1) >> vectorPageBits
	for i := uint64(0); i < count; i++ {
		if e.groups.view.page(uint32(i)) == nil {
			return
		}
	}
	for i := uint64(0); i < count; i++ {
		if cap(e.groups.view.page(uint32(i)).items) < vectorPageSize {
			e.groups.Set(uint32((i+1)*vectorPageSize-1), offsetGroup[K]{})
		}
	}
}

// Only full existing allocations are cached: no keys are copied to create a
// directory. Small or sparse maps retain their ordinary radix lookup path.
func (v *persistentOffsets[K]) prepareReadPages() {
	count := (v.groups.length + vectorPageSize - 1) >> vectorPageBits
	if count == 0 {
		return
	}
	for i := uint64(0); i < count; i++ {
		page := v.groups.page(uint32(i))
		if page == nil || cap(page.items) < vectorPageSize {
			return
		}
	}
	pages := make([]*[vectorPageSize]offsetGroup[K], count)
	for i := range pages {
		page := v.groups.page(uint32(i))
		pages[i] = (*[vectorPageSize]offsetGroup[K])(page.items[:vectorPageSize])
	}
	v.readPages = pages
}
