package ruleix

import "iter"

func (v *versionedVector[T]) indices() iter.Seq[int] {
	length := v.Len()
	return func(yield func(int) bool) {
		for n := range length {
			if !yield(n) {
				return
			}
		}
	}
}

func (v *versionedVector[T]) all() iter.Seq2[int, T] {
	view := v.view()
	return func(yield func(int, T) bool) {
		for n := uint64(0); n < view.length; n++ {
			if !yield(int(n), view.Get(uint32(n))) {
				return
			}
		}
	}
}
