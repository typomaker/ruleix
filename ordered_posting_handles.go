package ruleix

import (
	"fmt"
	"github.com/RoaringBitmap/roaring/v2"
)

// A flat ordinal addresses existing sorted items without storing another copy of
// their keys. The retained handle vector contains only uint32 IDs. Old index
// headers below are transaction-local and share immutable posting payloads.
type orderedHandleCursor[V any] struct {
	index       *orderedIndex[V]
	block, item int
}

func (c *orderedHandleCursor[V]) next() *orderedItem[V] {
	if c.index == nil {
		return nil
	}
	for c.block < len(c.index.blocks) {
		block := &c.index.blocks[c.block]
		if c.item < len(block.items) {
			item := block.items[c.item]
			c.item++
			return item
		}
		c.block++
		c.item = 0
	}
	return nil
}

// matchOrderedHandles walks the old and new sorted dictionaries together. It
// retains identities for equal keys, including items moved to another block.
func matchOrderedHandles[V any](index, previous *orderedIndex[V], handles []postingHandle,
	visit func(uint32, postingHandle),
) error {
	old, current := orderedHandleCursor[V]{index: previous}, orderedHandleCursor[V]{index: index}
	before := old.next()
	var oldOffset, offset uint32
	for item := current.next(); item != nil; item = current.next() {
		for before != nil && index.compare(before.value, item.value) < 0 {
			oldOffset++
			before = old.next()
		}
		var handle postingHandle
		if before != nil && index.compare(before.value, item.value) == 0 {
			if int(oldOffset) >= len(handles) {
				return fmt.Errorf("ruleix: inconsistent ordered posting handles")
			}
			handle = handles[oldOffset]
		}
		visit(offset, handle)
		offset++
	}
	return nil
}

func planOrderedHandles[V any](index *orderedIndex[V], key postingOwnerKey,
	owners map[postingOwnerKey]*postingComponent, snapshots map[postingOwnerKey]any,
) (postingHandleUpdate, error) {
	owner := owners[key]
	var previous *orderedIndex[V]
	if owner == nil {
		owner = &postingComponent{}
	} else {
		var ok bool
		previous, ok = snapshots[key].(*orderedIndex[V])
		if !ok {
			return postingHandleUpdate{}, fmt.Errorf("ruleix: missing ordered posting snapshot")
		}
		count := 0
		if previous != nil {
			for _, block := range previous.blocks {
				count += len(block.items)
			}
		}
		if count != len(owner.ordered) {
			return postingHandleUpdate{}, fmt.Errorf("ruleix: inconsistent ordered posting handles")
		}
	}
	keep := roaring.New()
	var total, needed uint64
	invalid := false
	unchanged := true
	err := matchOrderedHandles(index, previous, owner.ordered, func(offset uint32, handle postingHandle) {
		total++
		if handle == 0 {
			needed++
		} else {
			_, live := owner.handles.position(handle)
			invalid = invalid || !live || keep.Contains(uint32(handle))
			keep.Add(uint32(handle))
		}
		if int(offset) >= len(owner.ordered) || owner.ordered[offset] != handle || handle == 0 {
			unchanged = false
		}
	})
	if err != nil {
		return postingHandleUpdate{}, err
	}
	if invalid {
		return postingHandleUpdate{}, fmt.Errorf("ruleix: inconsistent ordered posting handles")
	}
	unchanged = unchanged && total == uint64(len(owner.ordered))
	available := availablePostingHandles(&owner.handles, owner.handles.live-keep.GetCardinality())
	if total > uint64(^uint32(0)) || needed > available {
		return postingHandleUpdate{}, fmt.Errorf("ruleix: posting handle space exhausted")
	}
	return postingHandleUpdate{key: key, owner: owner, apply: func() {
		applyOrderedHandles(index, previous, owner, keep, unchanged, total)
	}}, nil
}

func orderedHandleBlockStarts[V any](index *orderedIndex[V], previous []uint32) []uint32 {
	if index == nil || len(index.blocks) == 0 {
		return nil
	}
	starts := previous
	if len(starts) != len(index.blocks)+1 {
		starts = make([]uint32, len(index.blocks)+1)
	}
	starts[0] = 0
	for block := range index.blocks {
		starts[block+1] = starts[block] + uint32(len(index.blocks[block].items))
	}
	return starts
}

func applyOrderedHandles[V any](index, previous *orderedIndex[V], owner *postingComponent,
	keep *roaring.Bitmap, unchanged bool, total uint64,
) {
	next := owner.ordered
	if !unchanged {
		next = make([]postingHandle, total)
		if err := matchOrderedHandles(index, previous, owner.ordered,
			func(offset uint32, handle postingHandle) { next[offset] = handle }); err != nil {
			panic(err)
		}
	}
	owner.handles.visit(func(handle postingHandle) {
		if !keep.Contains(uint32(handle)) {
			owner.handles.release(handle)
		}
	})
	for offset := range next {
		if next[offset] == 0 {
			handle, err := owner.handles.reserve(uint32(offset))
			if err != nil {
				panic(err)
			}
			next[offset] = handle
		} else {
			owner.handles.move(next[offset], uint32(offset))
		}
	}
	owner.ordered = next
	owner.blockStarts = orderedHandleBlockStarts(index, owner.blockStarts)
	owner.handles.compactFree()
}
