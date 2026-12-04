package ruleix

// A frozen record pointer is read-only. Private engine code must route writes
// through an editor; exposing the pointer does not grant mutation ownership.
func (v persistentVector[T]) pointer(index uint32) *T {
	if uint64(index) >= v.length {
		panic("ruleix: persistent vector index out of range")
	}
	if v.isFlat() {
		return &v.flatValues()[index]
	}
	page := v.page(index >> vectorPageBits)
	if page == nil || int(index&(vectorPageSize-1)) >= len(page.items) {
		return nil
	}
	return &page.items[index&(vectorPageSize-1)]
}
