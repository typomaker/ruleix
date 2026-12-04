package ruleix

import (
	"reflect"
	"unsafe"
)

// Counts unique owned capacities, not logical lengths. Go allocator rounding,
// user-owned key backing storage and unrelated maps/bitmaps require heap census.
type pagedStorageCensus struct {
	seen  map[any]bool
	stats map[string]uint64
}

func (c *pagedStorageCensus) claim(object any) bool {
	if c.seen[object] {
		return false
	}
	c.seen[object] = true
	return true
}

func censusVectorNode[T any](c *pagedStorageCensus, prefix string, node *vectorNode[T]) {
	if node == nil || !c.claim(node) {
		return
	}
	c.stats[prefix+"nodes"]++
	c.stats[prefix+"node-header-B"] += uint64(unsafe.Sizeof(*node))
	c.stats[prefix+"node-directory-B"] += uint64(cap(node.children)) * uint64(unsafe.Sizeof(node))
	censusVectorToken(c, node.owner)
	for _, child := range node.children {
		censusVectorNode(c, prefix, child)
	}
	c.stats[prefix+"page-header-B"] += uint64(cap(node.pages)) * uint64(unsafe.Sizeof(vectorPage[T]{}))
	for n := range node.pages {
		page := &node.pages[n]
		if page.owner == nil {
			continue
		}
		censusVectorToken(c, page.owner)
		// Cloned node directories own distinct inline headers but can still
		// reference the same immutable data array.
		var storage any = unsafe.SliceData(page.items)
		if unsafe.Sizeof(*new(T)) == 0 {
			storage = page
		}
		if !c.claim(storage) {
			continue
		}
		c.stats[prefix+"pages"]++
		c.stats[prefix+"data-capacity-B"] += uint64(cap(page.items)) * uint64(unsafe.Sizeof(*new(T)))
		c.stats[prefix+"data-length"] += uint64(len(page.items))
		c.stats[prefix+"data-capacity"] += uint64(cap(page.items))
		censusVectorToken(c, page.owner)
	}
}

func censusVectorToken(c *pagedStorageCensus, token *vectorEditToken) {
	if token != nil && c.claim(token) {
		c.stats["paged-owner-tokens"]++
		c.stats["paged-owner-token-B"] += uint64(unsafe.Sizeof(*token))
	}
}

func censusVersionedVector[T any](c *pagedStorageCensus, prefix string, values *versionedVector[T]) {
	censusVectorNode(c, prefix, values.frozen.root)
	if values.editor != nil {
		if c.claim(values.editor) {
			c.stats[prefix+"editor-B"] += uint64(unsafe.Sizeof(*values.editor))
		}
		censusVectorToken(c, values.editor.token)
		censusVectorNode(c, prefix, values.editor.view.root)
	}
	if len(values.readPages) == 0 {
		return
	}
	if c.claim(&values.readPages[0]) {
		c.stats[prefix+"read-directory-B"] += uint64(cap(values.readPages)) * uint64(unsafe.Sizeof(values.readPages[0]))
	}
	for i, array := range values.readPages {
		page := values.frozen.page(uint32(i))
		if &array[0] != &page.items[0] && c.claim(array) {
			c.stats[prefix+"read-tail-B"] += uint64(unsafe.Sizeof(*array))
		}
	}
}

func censusEqualityStorage[K comparable](c *pagedStorageCensus, index *equalityIndex[K]) {
	censusVersionedVector(c, "paged-record-", &index.sets)
	offsets := index.offsets
	if offsets == nil {
		return
	}
	if c.claim(offsets) {
		c.stats["paged-offset-box-B"] += uint64(unsafe.Sizeof(*offsets))
	}
	if offsets.small != nil && c.claim(reflect.ValueOf(offsets.small).UnsafePointer()) {
		c.stats["native-offset-maps"]++
		c.stats["native-offset-entries"] += uint64(len(offsets.small))
		c.stats["native-offset-key-value-B"] += uint64(len(offsets.small)) *
			(uint64(unsafe.Sizeof(*new(K))) + uint64(unsafe.Sizeof(uint32(0))))
	}
	censusVectorNode(c, "paged-offset-", offsets.frozen.groups.root)
	censusOffsetReadDirectory(c, &offsets.frozen)
	if editor := offsets.editor; editor != nil {
		if c.claim(editor) {
			c.stats["paged-offset-editor-B"] += uint64(unsafe.Sizeof(*editor))
		}
		censusVectorNode(c, "paged-offset-", editor.view.groups.root)
		censusOffsetReadDirectory(c, &editor.view)
		if editor.groups != nil {
			if c.claim(editor.groups) {
				c.stats["paged-offset-vector-editor-B"] += uint64(unsafe.Sizeof(*editor.groups))
			}
			censusVectorNode(c, "paged-offset-", editor.groups.view.root)
			censusVectorToken(c, editor.groups.token)
		}
	}
}

func censusOffsetReadDirectory[K comparable](c *pagedStorageCensus, values *persistentOffsets[K]) {
	if len(values.readPages) != 0 && c.claim(&values.readPages[0]) {
		c.stats["paged-offset-read-directory-B"] += uint64(cap(values.readPages)) *
			uint64(unsafe.Sizeof(values.readPages[0]))
	}
}
