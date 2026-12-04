package ruleix

import "hash/maphash"

type offsetsEditor[K comparable] struct {
	view   persistentOffsets[K]
	groups *vectorEditor[offsetGroup[K]]
	closed bool
}

func (v persistentOffsets[K]) Edit() *offsetsEditor[K] {
	if v.count == 0 {
		v = persistentOffsets[K]{seed: maphash.MakeSeed()}
	}
	v.readPages = nil
	return &offsetsEditor[K]{view: v, groups: v.groups.Edit()}
}

func (e *offsetsEditor[K]) requireOpen() {
	if e.closed {
		panic("ruleix: closed persistent offset editor")
	}
}

func (e *offsetsEditor[K]) current() persistentOffsets[K] {
	view := e.view
	view.groups = e.groups.view
	return view
}

func (e *offsetsEditor[K]) Freeze() persistentOffsets[K] {
	e.requireOpen()
	e.compact()
	e.prepareReadStorage()
	view := e.view
	view.groups = e.groups.Freeze()
	if view.count == 0 {
		view = persistentOffsets[K]{}
	} else {
		view.prepareReadPages()
	}
	e.view, e.groups, e.closed = persistentOffsets[K]{}, nil, true
	return view
}

func (e *offsetsEditor[K]) Set(key K, offset uint32) {
	e.requireOpen()
	hash := maphash.Comparable(e.view.seed, key)
	view := e.current()
	position := view.find(key, hash, true)
	capacity := uint64(e.view.mask) + 1
	if !position.found && e.view.count+e.view.deleted+1 > capacity*offsetGroupLoad {
		if e.view.count+1 > capacity*offsetGroupLoad {
			capacity *= 2
		}
		e.rebuild(capacity)
		view = e.current()
		position = view.find(key, hash, true)
	}
	var group offsetGroup[K]
	if previous := view.group(position.group); previous != nil {
		group = *previous
	}
	if !position.found {
		e.view.count++
		if group.controlAt(position.slot) == offsetDeleted {
			e.view.deleted--
		}
	}
	quartet := &group.quartets[position.slot/4]
	quartet.keys[position.slot%4], quartet.offsets[position.slot%4] = key, offset
	group.setControl(position.slot, uint8(hash&127)+1)
	e.groups.Set(position.group, group)
}

func (e *offsetsEditor[K]) Delete(key K) bool {
	e.requireOpen()
	view := e.current()
	if view.count == 0 {
		return false
	}
	position := view.find(key, maphash.Comparable(view.seed, key), false)
	if !position.found {
		return false
	}
	group := *view.group(position.group)
	var zero K
	quartet := &group.quartets[position.slot/4]
	quartet.keys[position.slot%4], quartet.offsets[position.slot%4] = zero, 0
	group.setControl(position.slot, offsetDeleted)
	e.groups.Set(position.group, group)
	e.view.count--
	e.view.deleted++
	return true
}

func (e *offsetsEditor[K]) Reserve(entries uint64) {
	e.requireOpen()
	if entries > uint64(1)<<32 {
		panic("ruleix: persistent offset capacity exceeds uint32 slots")
	}
	capacity := uint64(e.view.mask) + 1
	for entries > capacity*offsetGroupLoad {
		capacity *= 2
	}
	if capacity > uint64(e.view.mask)+1 {
		e.rebuild(capacity)
	}
}

func (e *offsetsEditor[K]) rebuild(capacity uint64) {
	old := e.view
	old.groups = e.groups.Freeze()
	e.groups = (persistentVector[offsetGroup[K]]{}).Edit()
	e.view.count, e.view.deleted, e.view.mask = 0, 0, uint32(capacity-1)
	old.Range(func(key K, offset uint32) bool {
		e.Set(key, offset)
		return true
	})
}

func (e *offsetsEditor[K]) compact() {
	capacity := uint64(e.view.mask) + 1
	if e.view.count == 0 || capacity <= 16 || e.view.count*4 >= capacity*offsetGroupLoad {
		return
	}
	next := uint64(1)
	for e.view.count > next*offsetGroupLoad {
		next *= 2
	}
	e.rebuild(next)
}
