package ruleix

// A reader belongs to one request and pins its chosen root. Sorted result IDs
// reuse a page pointer instead of traversing the directory for every match.
type pagedValueReader[T any] struct {
	view   persistentVector[T]
	page   *vectorPage[T]
	number uint32
}

func (v *versionedVector[T]) reader() pagedValueReader[T] {
	return pagedValueReader[T]{view: v.view(), number: ^uint32(0)}
}

func (r *pagedValueReader[T]) get(index uint32) T {
	if uint64(index) >= r.view.length {
		panic("ruleix: paged value reader index out of range")
	}
	if r.view.isFlat() {
		return r.view.flatValues()[index]
	}
	number := index >> vectorPageBits
	if r.number != number {
		r.page, r.number = r.view.page(number), number
	}
	offset := int(index & (vectorPageSize - 1))
	if r.page == nil || offset >= len(r.page.items) {
		var zero T
		return zero
	}
	return r.page.items[offset]
}
