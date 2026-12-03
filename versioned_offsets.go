package ruleix

import "iter"

// A native writer owns this adapter. Published leaves receive a distinct box
// containing only the frozen dictionary; they never share its editor fields.
type versionedOffsets[K comparable] struct {
	frozen persistentOffsets[K]
	editor *offsetsEditor[K]
}

func newVersionedOffsets[K comparable](capacity int) *versionedOffsets[K] {
	if capacity < 0 {
		panic("ruleix: negative dictionary capacity")
	}
	out := &versionedOffsets[K]{editor: (persistentOffsets[K]{}).Edit()}
	out.editor.Reserve(uint64(capacity))
	return out
}

func (v *versionedOffsets[K]) view() persistentOffsets[K] {
	if v.editor != nil {
		return v.editor.current()
	}
	return v.frozen
}

func (v *versionedOffsets[K]) Len() int {
	if v == nil {
		return 0
	}
	if v.editor != nil {
		return int(v.editor.view.count)
	}
	return int(v.frozen.count)
}

func (v *versionedOffsets[K]) get(key K) (uint32, bool) { return v.view().Get(key) }

func (v *versionedOffsets[K]) edit() *offsetsEditor[K] {
	if v.editor == nil {
		v.editor = v.frozen.Edit()
	}
	return v.editor
}

func (v *versionedOffsets[K]) put(key K, offset uint32) { v.edit().Set(key, offset) }
func (v *versionedOffsets[K]) drop(key K) bool {
	if v == nil {
		return false
	}
	return v.edit().Delete(key)
}

func (v *versionedOffsets[K]) all() iter.Seq2[K, uint32] {
	if v == nil {
		return func(func(K, uint32) bool) {}
	}
	view := v.view()
	return func(yield func(K, uint32) bool) { view.Range(yield) }
}

func (v *versionedOffsets[K]) readonly() *versionedOffsets[K] {
	if v == nil {
		return nil
	}
	if v.editor != nil {
		v.frozen = v.editor.Freeze()
		v.editor = nil
	}
	return &versionedOffsets[K]{frozen: v.frozen}
}
