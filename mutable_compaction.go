package ruleix

import (
	"github.com/RoaringBitmap/roaring/v2"
	"slices"
)

type idCompaction struct {
	slots []uint32
	seen  map[*roaring.Bitmap]*roaring.Bitmap
}

// A rename creates one new payload per old bitmap identity. Every alias binds
// to the same replacement; old read versions retain their original payloads.
func (c *idCompaction) bitmap(bits *roaring.Bitmap) *roaring.Bitmap {
	if bits == nil {
		return nil
	}
	if previous := c.seen[bits]; previous != nil {
		return previous
	}
	next := roaring.New()
	bits.Iterate(func(id uint32) bool { next.Add(c.slots[id]); return true })
	next.RunOptimize()
	preparePrivatePosting(next)
	c.seen[bits] = next
	return next
}

func compactEquality[K comparable](c *idCompaction, values *equalityIndex[K]) {
	for i := range values.sets.indices() {
		set := values.sets.mutable(uint32(i))
		if set.bits != nil {
			set.bits = c.bitmap(set.bits)
		} else if set.small != nil {
			set.small = slices.Clone(set.small)
			for j, id := range set.small {
				set.small[j] = c.slots[id]
			}
		} else {
			set.single = c.slots[set.single]
		}
		set.source, set.class = 0, 0
	}
}

func (r *eqRule[T, V, K]) compactIDs(c *idCompaction) {
	r.wildcard = c.bitmap(r.wildcard)
	r.wildcardSource, r.wildcardClass = 0, 0
	compactEquality(c, &r.values)
}
func (r *notRule[T, V]) compactIDs(c *idCompaction) { compactEquality(c, &r.values) }
func compactOrdered[V any](c *idCompaction, index *orderedIndex[V]) {
	oldSingletons := index.singletons
	var singletons map[*orderedItem[V]][]uint32
	if len(oldSingletons) != 0 {
		singletons = make(map[*orderedItem[V]][]uint32, len(oldSingletons))
	}
	index.blocks = slices.Clone(index.blocks)
	index.headersShared = false
	for bi := range index.blocks {
		block := &index.blocks[bi]
		block.bits = c.bitmap(block.bits)
		block.items = slices.Clone(block.items)
		for pos, previous := range block.items {
			item := *previous
			item.bits = c.bitmap(item.bits)
			block.items[pos] = &item
			if ids, found := oldSingletons[previous]; found {
				mapped := make([]uint32, len(ids))
				for n, id := range ids {
					mapped[n] = c.slots[id]
				}
				singletons[&item] = mapped
			}
		}
	}
	index.singletons = singletons
	index.accountingValid = false
	index.metadataPrepared, index.rangesPrepared = false, false
	index.blockPrefix = nil
	index.routing = orderedRouting{}
	index.rangeBlocks = nil
	if cap(index.blocks) > max(16, len(index.blocks)*4) {
		index.blocks = append([]orderedBlock[V](nil), index.blocks...)
	}
}
func (r *orderedRule[T, V]) compactIDs(c *idCompaction) {
	r.wildcard = c.bitmap(r.wildcard)
	compactOrdered(c, &r.index)
}
func (r *betweenRule[T, V]) compactIDs(c *idCompaction) {
	r.compact = nil
	r.from.compactIDs(c)
	r.until.compactIDs(c)
}
func (r *compareByRule[T, V]) compactIDs(c *idCompaction) {
	r.wildcard = c.bitmap(r.wildcard)
	for _, index := range r.indexes {
		if index != nil {
			compactOrdered(c, index)
		}
	}
}

func compactRuleIDs[C any](rule Rule[C], c *idCompaction, seen map[Rule[C]]bool) {
	if seen[rule] {
		return
	}
	seen[rule] = true
	switch r := rule.(type) {
	case *allRule[C]:
		for _, child := range r.children {
			compactRuleIDs(child, c, seen)
		}
	case *inspectRule[C]:
		compactRuleIDs(r.child, c, seen)
	case *inspectionDetailsRule[C]:
		compactRuleIDs(r.child, c, seen)
	case *streamingAdaptiveLeaf[C]:
		compactRuleIDs(r.child, c, seen)
	default:
		rule.(interface{ compactIDs(*idCompaction) }).compactIDs(c)
	}
}

func (ix *Index[C, ID]) compactSlots() {
	if ix.values.Len() <= max(64, int(ix.live.GetCardinality())*2) {
		return
	}
	// No rollback is needed after a validated commit. Discard compiled metadata
	// before reclaiming postings; it must not retain obsolete representations.
	ix.root, ix.observedRoot = nil, nil
	ix.exclusions, ix.observedExclusions = nil, nil
	c := &idCompaction{slots: make([]uint32, ix.values.Len()), seen: make(map[*roaring.Bitmap]*roaring.Bitmap)}
	values := newIndexValues[ID]()
	clear(ix.slots)
	var counts []uint32
	if ix.trackEntries {
		counts = make([]uint32, 0, int(ix.live.GetCardinality()))
	}
	ix.live.Iterate(func(old uint32) bool {
		id := ix.values.get(old)
		slot := uint32(values.Len())
		c.slots[old] = slot
		values.append(id)
		ix.slots[id] = slot
		if ix.trackEntries {
			counts = append(counts, ix.counts[old])
		}
		return true
	})
	compactRuleIDs(ix.writeRoot, c, make(map[Rule[C]]bool))
	ix.live = c.bitmap(ix.live)
	ix.touched = c.bitmap(ix.touched)
	ix.values, ix.counts = values, counts
}
