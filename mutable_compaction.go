package ruleix

import "github.com/RoaringBitmap/roaring/v2"

type idCompaction struct {
	slots []uint32
	seen  map[*roaring.Bitmap]struct{}
}

// A global, order-preserving ID rename may mutate shared bitmap objects:
// every alias needs the identical rename. Only one posting is rebuilt at a time.
func (c *idCompaction) bitmap(bits *roaring.Bitmap) {
	if bits == nil {
		return
	}
	if _, done := c.seen[bits]; done {
		return
	}
	c.seen[bits] = struct{}{}
	next := roaring.New()
	bits.Iterate(func(id uint32) bool { next.Add(c.slots[id]); return true })
	next.RunOptimize()
	*bits = *next
}

func compactEquality[K comparable](c *idCompaction, values *equalityIndex[K]) {
	for i := range values.sets {
		set := &values.sets[i]
		if set.bits != nil {
			c.bitmap(set.bits)
		} else if set.small != nil {
			for j, id := range set.small {
				set.small[j] = c.slots[id]
			}
		} else {
			set.single = c.slots[set.single]
		}
	}
	// Release historically large backing arrays after mass deletion.
	if cap(values.sets) > max(64, len(values.sets)*4) {
		values.sets = append([]equalitySet(nil), values.sets...)
	}
	if values.offsets != nil {
		offsets := make(map[K]uint32, len(values.offsets))
		for key, offset := range values.offsets {
			offsets[key] = offset
		}
		values.offsets = offsets
	}
}

func (r *eqRule[T, V, K]) compactIDs(c *idCompaction) {
	c.bitmap(r.wildcard)
	compactEquality(c, &r.values)
}
func (r *notRule[T, V]) compactIDs(c *idCompaction) { compactEquality(c, &r.values) }
func compactOrdered[V any](c *idCompaction, index *orderedIndex[V]) {
	for _, block := range index.blocks {
		c.bitmap(block.bits)
		for _, item := range block.items {
			c.bitmap(item.bits)
		}
	}
	for _, ids := range index.singletons {
		for j, id := range ids {
			ids[j] = c.slots[id]
		}
	}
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
	c.bitmap(r.wildcard)
	compactOrdered(c, &r.index)
}
func (r *betweenRule[T, V]) compactIDs(c *idCompaction) {
	r.compact = nil
	r.from.compactIDs(c)
	r.until.compactIDs(c)
}
func (r *compareByRule[T, V]) compactIDs(c *idCompaction) {
	c.bitmap(r.wildcard)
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
	if len(ix.values) <= max(64, int(ix.live.GetCardinality())*2) {
		return
	}
	// No rollback is needed after a validated commit. Discard compiled metadata
	// before reclaiming postings; it must not retain obsolete representations.
	ix.root, ix.observedRoot = nil, nil
	ix.exclusions, ix.observedExclusions = nil, nil
	c := &idCompaction{slots: make([]uint32, len(ix.values)), seen: make(map[*roaring.Bitmap]struct{})}
	values := make([]ID, 0, int(ix.live.GetCardinality()))
	clear(ix.slots)
	var counts []uint32
	if ix.trackEntries {
		counts = make([]uint32, 0, int(ix.live.GetCardinality()))
	}
	ix.live.Iterate(func(old uint32) bool {
		id := ix.values[old]
		slot := uint32(len(values))
		c.slots[old] = slot
		values = append(values, id)
		ix.slots[id] = slot
		if ix.trackEntries {
			counts = append(counts, ix.counts[old])
		}
		return true
	})
	compactRuleIDs(ix.writeRoot, c, make(map[Rule[C]]bool))
	c.bitmap(ix.live)
	c.bitmap(ix.touched)
	ix.values, ix.counts = values, counts
}
