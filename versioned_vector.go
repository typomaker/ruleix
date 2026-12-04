package ruleix

// versionedVector is the native writer's adapter. Read views contain only a
// frozen root; an editor is private to the next publication, never shared.
type versionedVector[T any] struct {
	frozen    persistentVector[T]
	editor    *vectorEditor[T]
	readPages []*[vectorPageSize]T
}

func (v *versionedVector[T]) view() persistentVector[T] {
	if v.editor != nil {
		return v.editor.view
	}
	return v.frozen
}

func (v *versionedVector[T]) Len() int { return int(v.view().length) }
func (v *versionedVector[T]) get(index uint32) T {
	if v.readPages != nil && uint64(index) < v.frozen.length {
		return v.readPages[index>>vectorPageBits][uint8(index)]
	}
	return v.view().Get(index)
}

// at borrows read-only storage; writers use mutable or set.
func (v *versionedVector[T]) at(index uint32) *T {
	if v.readPages != nil && uint64(index) < v.frozen.length {
		return &v.readPages[index>>vectorPageBits][uint8(index)]
	}
	return v.view().pointer(index)
}

func (v *versionedVector[T]) edit() *vectorEditor[T] {
	v.readPages = nil
	if v.editor == nil {
		v.editor = v.frozen.Edit()
	}
	return v.editor
}

func (v *versionedVector[T]) set(index uint32, value T) { v.edit().Set(index, value) }

func (v *versionedVector[T]) append(value T) uint32 {
	length := v.view().length
	if length >= uint64(1)<<32 {
		panic("ruleix: vector exceeds uint32 slots")
	}
	v.set(uint32(length), value)
	return uint32(length)
}

func (v *versionedVector[T]) grow(length uint64) {
	if length > uint64(1)<<32 {
		panic("ruleix: vector exceeds uint32 slots")
	}
	if length > v.view().length {
		var zero T
		v.set(uint32(length-1), zero)
	}
}

func (v *versionedVector[T]) mutable(index uint32) *T {
	if uint64(index) >= v.view().length {
		panic("ruleix: mutable vector index out of range")
	}
	if v.view().isFlat() {
		return &v.edit().flatPage().items[index]
	}
	page := v.edit().editPage(index >> vectorPageBits)
	offset := int(index & (vectorPageSize - 1))
	page.items = growVectorSlice(page.items, offset+1, vectorPageSize)
	return &page.items[offset]
}

func (v *versionedVector[T]) truncate(length int) {
	if length < 0 {
		panic("ruleix: negative vector length")
	}
	v.edit().Truncate(uint64(length))
}

func (v *versionedVector[T]) freeze() versionedVector[T] {
	if v.editor != nil {
		v.frozen = v.editor.Freeze()
		v.editor = nil
	}
	return versionedVector[T]{frozen: v.frozen, readPages: v.readPages}
}

func versionedVectorFrom[T any](items []T) versionedVector[T] {
	var out versionedVector[T]
	for _, item := range items {
		out.append(item)
	}
	return out.freeze()
}
