package ruleix

import "unsafe"

// A flat ID table is bounded by bytes, not ID count. Larger tables promote to
// the existing page tree. Generic record vectors do not opt into this mode.
const flatIDStorageBytes = 64 << 10
const flatVectorHeight = 255

func flatVectorLimit[T any]() uint64 {
	return flatIDStorageBytes / max(uint64(unsafe.Sizeof(*new(T))), 1)
}

func newIndexValues[T any]() versionedVector[T] {
	if flatVectorLimit[T]() == 0 {
		return versionedVector[T]{}
	}
	root := &vectorNode[T]{pages: make([]vectorPage[T], 1)}
	return versionedVector[T]{frozen: persistentVector[T]{root: root, height: flatVectorHeight}}
}

func (v persistentVector[T]) isFlat() bool { return v.height == flatVectorHeight }

func (v persistentVector[T]) flatValues() []T { return v.root.pages[0].items }

func (e *vectorEditor[T]) flatPage() *vectorPage[T] {
	e.view.root = e.editNode(e.view.root)
	page := &e.view.root.pages[0]
	if page.owner != e.token {
		items := make([]T, len(page.items), cap(page.items))
		copy(items, page.items)
		*page = vectorPage[T]{owner: e.token, items: items}
	}
	return page
}

func (e *vectorEditor[T]) setFlat(index uint32, value T) {
	if uint64(index) >= flatVectorLimit[T]() {
		values := e.view.flatValues()
		e.view = persistentVector[T]{}
		for n, previous := range values {
			e.Set(uint32(n), previous)
		}
		e.Set(index, value)
		return
	}
	page := e.flatPage()
	page.items = growVectorSlice(page.items, int(index)+1, int(flatVectorLimit[T]()))
	page.items[index] = value
	e.view.length = max(e.view.length, uint64(index)+1)
}

func (e *vectorEditor[T]) truncateFlat(length uint64) {
	page := e.flatPage()
	clear(page.items[length:])
	page.items = page.items[:length]
	e.view.length = length
}
