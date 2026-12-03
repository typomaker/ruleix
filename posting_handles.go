package ruleix

import (
	"fmt"
	"math"

	"github.com/RoaringBitmap/roaring/v2"
)

// postingHandle identifies a logical posting within one schema component, not
// an interned bitmap or a slice address. Zero is reserved for an invalid handle.
type postingHandle uint32

const postingHandlePageShift = 8
const postingHandlePageSize = 1 << postingHandlePageShift

type postingHandlePage struct {
	positions [postingHandlePageSize]uint32
	occupied  [postingHandlePageSize / 64]uint64
	count     uint16
}

// postingHandles is writer-owned metadata. It adds no lookup to Search. A
// transaction may retire a handle only after removing its last reverse link;
// writer serialization and the publication fence must precede reuse. There is
// deliberately no independent concurrency or ABA protection in this directory.
// Mutable equality and ordered owners publish these directories after fitting.
type postingHandles struct {
	pages    map[uint32]*postingHandlePage
	free     *roaring.Bitmap
	next     uint64
	live     uint64
	pagePeak uint32
}

func (d *postingHandles) reserve(position uint32) (postingHandle, error) {
	var handle uint32
	if d.free != nil && !d.free.IsEmpty() {
		handle = d.free.Minimum()
		d.free.Remove(handle)
	} else {
		if d.next == 0 {
			d.next = 1
		}
		if d.next > math.MaxUint32 {
			return 0, fmt.Errorf("ruleix: posting handle space exhausted")
		}
		handle = uint32(d.next)
		d.next++
	}
	if d.pages == nil {
		d.pages = make(map[uint32]*postingHandlePage)
	}
	pageID := handle >> postingHandlePageShift
	page := d.pages[pageID]
	if page == nil {
		page = &postingHandlePage{}
		d.pages[pageID] = page
		d.pagePeak = max(d.pagePeak, uint32(len(d.pages)))
	}
	local := handle & (postingHandlePageSize - 1)
	page.positions[local] = position
	page.occupied[local/64] |= uint64(1) << (local % 64)
	page.count++
	d.live++
	return postingHandle(handle), nil
}

func (d *postingHandles) position(handle postingHandle) (uint32, bool) {
	page := d.page(handle)
	if page == nil {
		return 0, false
	}
	return page.positions[uint32(handle)&(postingHandlePageSize-1)], true
}

func (d *postingHandles) move(handle postingHandle, position uint32) bool {
	page := d.page(handle)
	if page == nil {
		return false
	}
	page.positions[uint32(handle)&(postingHandlePageSize-1)] = position
	return true
}

func (d *postingHandles) page(handle postingHandle) *postingHandlePage {
	if handle == 0 {
		return nil
	}
	page := d.pages[uint32(handle)>>postingHandlePageShift]
	local := uint32(handle) & (postingHandlePageSize - 1)
	if page == nil || page.occupied[local/64]&(uint64(1)<<(local%64)) == 0 {
		return nil
	}
	return page
}

func (d *postingHandles) release(handle postingHandle) bool {
	page := d.page(handle)
	if page == nil {
		return false
	}
	local := uint32(handle) & (postingHandlePageSize - 1)
	page.positions[local] = 0
	page.occupied[local/64] &^= uint64(1) << (local % 64)
	page.count--
	if page.count == 0 {
		delete(d.pages, uint32(handle)>>postingHandlePageShift)
	}
	d.live--
	if d.live == 0 {
		*d = postingHandles{}
		return true
	}
	if d.free == nil {
		d.free = roaring.New()
	}
	d.free.Add(uint32(handle))
	return true
}

// compactFree runs between writer batches, outside the Search publication lock.
// Empty directory pages are released eagerly; free ranges must not retain an
// array of every historical handle after mass deletion with a high live handle.
func (d *postingHandles) compactFree() {
	if d.pagePeak > 8 && uint32(len(d.pages))*4 < d.pagePeak {
		pages := make(map[uint32]*postingHandlePage, len(d.pages))
		for id, page := range d.pages {
			pages[id] = page
		}
		d.pages = pages
		d.pagePeak = uint32(len(pages))
	}
	if d.free != nil {
		d.free.RunOptimize()
	}
}
