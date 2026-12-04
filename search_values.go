package ruleix

// A read accessor belongs to a pinned view. Flat and paged storage share the
// native ID data; this descriptor only caches pointers, never a second ID copy.
type searchValues[T any] struct {
	flat      []T
	frozen    persistentVector[T]
	readPages []*[vectorPageSize]T
}

func (v versionedVector[T]) searchValues() searchValues[T] {
	view := v.view()
	out := searchValues[T]{frozen: view, readPages: v.readPages}
	if view.isFlat() {
		out.flat = view.flatValues()
	}
	return out
}

func (v *searchValues[T]) get(index uint32) T {
	if v.flat != nil {
		return v.flat[index]
	}
	if v.readPages != nil && uint64(index) < v.frozen.length {
		return v.readPages[index>>vectorPageBits][uint8(index)]
	}
	return v.frozen.Get(index)
}

func (v *searchValues[T]) reader() pagedValueReader[T] {
	return pagedValueReader[T]{view: v.frozen, number: ^uint32(0)}
}

// Real publications prepare this field before Store. The fallback supports
// internal static fixtures that construct an Index without the public builder.
func (ix *Index[C, ID]) borrowValues() *searchValues[ID] {
	if ix.readOwner != nil || ix.readValues.frozen.length == uint64(ix.values.Len()) {
		return &ix.readValues
	}
	values := ix.values.searchValues()
	return &values
}
