package ruleix

import (
	"iter"
	"maps"
)

// A native writer owns this adapter. Published leaves receive a distinct box
// containing only a frozen dictionary; they never share its editor fields.
// Small dictionaries use native maps, sealed on publication and copied on the
// first subsequent mutation. Large dictionaries use paged copy on write instead
// of cloning the whole map. Only one key representation is retained per box.
type versionedOffsets[K comparable] struct {
	frozen     persistentOffsets[K]
	editor     *offsetsEditor[K]
	small      map[K]uint32
	smallOwned bool
	hint       int
}

func newVersionedOffsets[K comparable](capacity int) *versionedOffsets[K] {
	if capacity < 0 {
		panic("ruleix: negative dictionary capacity")
	}
	return &versionedOffsets[K]{small: make(map[K]uint32, min(capacity, 32)), smallOwned: true, hint: capacity}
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
	if v.small != nil {
		return len(v.small)
	}
	if v.editor != nil {
		return int(v.editor.view.count)
	}
	return int(v.frozen.count)
}

func (v *versionedOffsets[K]) get(key K) (uint32, bool) {
	if v.small != nil {
		value, found := v.small[key]
		return value, found
	}
	if v.editor != nil {
		view := v.editor.current()
		return view.Get(key)
	}
	return v.frozen.Get(key)
}

func (v *versionedOffsets[K]) edit() *offsetsEditor[K] {
	if v.editor == nil {
		v.editor = v.frozen.Edit()
	}
	return v.editor
}

const nativeOffsetLimit = 1024

func (v *versionedOffsets[K]) ownSmall() {
	if !v.smallOwned {
		v.small = maps.Clone(v.small)
		v.smallOwned = true
	}
}

func (v *versionedOffsets[K]) put(key K, offset uint32) {
	if v.small == nil {
		v.edit().Set(key, offset)
		return
	}
	v.ownSmall()
	v.small[key] = offset
	if len(v.small) <= nativeOffsetLimit {
		return
	}
	editor := (persistentOffsets[K]{}).Edit()
	editor.Reserve(uint64(max(v.hint, len(v.small))))
	for key, value := range v.small {
		editor.Set(key, value)
	}
	v.small, v.smallOwned, v.editor, v.hint = nil, false, editor, 0
}
func (v *versionedOffsets[K]) drop(key K) bool {
	if v == nil {
		return false
	}
	if v.small != nil {
		if _, found := v.small[key]; !found {
			return false
		}
		v.ownSmall()
		delete(v.small, key)
		return true
	}
	return v.edit().Delete(key)
}

func (v *versionedOffsets[K]) all() iter.Seq2[K, uint32] {
	if v == nil {
		return func(func(K, uint32) bool) {}
	}
	if v.small != nil {
		return maps.All(v.small)
	}
	view := v.view()
	return func(yield func(K, uint32) bool) { view.Range(yield) }
}

func (v *versionedOffsets[K]) readonly() *versionedOffsets[K] {
	if v == nil {
		return nil
	}
	if v.small != nil {
		v.smallOwned = false
		return &versionedOffsets[K]{small: v.small}
	}
	if v.editor != nil {
		v.frozen = v.editor.Freeze()
		v.editor = nil
	}
	if v.frozen.count <= nativeOffsetLimit/2 {
		small := make(map[K]uint32, int(v.frozen.count))
		v.frozen.Range(func(key K, value uint32) bool { small[key] = value; return true })
		v.small, v.smallOwned, v.frozen = small, false, persistentOffsets[K]{}
		return &versionedOffsets[K]{small: small}
	}
	return &versionedOffsets[K]{frozen: v.frozen}
}
