package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func updateBitmapOffset(bitmap **roaring.Bitmap, offset uint32, present bool) {
	if present {
		if *bitmap == nil {
			*bitmap = roaring.New()
		}
		(*bitmap).Add(offset)
	} else if *bitmap != nil {
		(*bitmap).Remove(offset)
		if (*bitmap).IsEmpty() {
			*bitmap = nil
		}
	}
}

func (i *equalityIndex[V]) trackSourceOffset(offset uint32, present bool) {
	dirty, single := false, false
	if present {
		dirty = i.sets.get(offset).source == 0
		single = i.sets.get(offset).bits.GetCardinality() == 1
	}
	updateBitmapOffset(&i.dirtyBitmaps, offset, dirty)
	updateBitmapOffset(&i.singleBitmaps, offset, single)
}

func (i *equalityIndex[V]) visitDirtyBitmapSets(visit func(*equalitySet)) {
	if i.dirtyBitmaps != nil {
		i.dirtyBitmaps.Iterate(func(offset uint32) bool { visit(i.sets.mutable(offset)); return true })
	}
}

func (r *bitmapSourceRegistry) owns(owner any) bool {
	if r == nil {
		return false
	}
	_, found := r.owners[owner]
	return found
}

func (i *bitmapInterner) countUnchangedSingleton(bits *roaring.Bitmap) {
	if i.singletonRefs == nil {
		return
	}
	if source, found := i.sources[bits]; found {
		if source.fingerprint().cardinality != 1 {
			return
		}
	} else if bits.GetCardinality() != 1 {
		return
	}
	i.singletonRefs[bits.Minimum()]++
}

func (i *equalityIndex[V]) internSources(interner *bitmapInterner, incremental bool) {
	i.ensureBitmapOffsets()
	if !incremental {
		i.editBitmapSets(func(set *equalitySet) { set.internBitmaps(interner, i.payloadsPrepared) })
		i.payloadsPrepared = true
		return
	}
	i.visitDirtyBitmapSets(func(set *equalitySet) { set.internBitmaps(interner, i.payloadsPrepared) })
	i.payloadsPrepared = true
	// The compactor's ownership census must still include untouched forced
	// singleton bitmaps. Ordinary one-ID equality values use the inline form.
	if interner.singletonRefs != nil && i.singleBitmaps != nil {
		i.singleBitmaps.Iterate(func(offset uint32) bool {
			if i.dirtyBitmaps == nil || !i.dirtyBitmaps.Contains(offset) {
				interner.countUnchangedSingleton(i.sets.get(offset).bits)
			}
			return true
		})
	}
}

func (i *equalityIndex[V]) prepareSources(prepared *bitmapSearchPreparation, incremental bool) {
	if i.payloadsPrepared {
		i.dirtyBitmaps = nil
		return
	}
	i.ensureBitmapOffsets()
	visit := func(set *equalitySet) { set.prepareSearchWith(prepared) }
	if incremental {
		i.visitDirtyBitmapSets(visit)
	} else {
		i.visitBitmapSets(visit)
	}
	i.dirtyBitmaps = nil
	i.payloadsPrepared = true
}

func (p *bitmapSearchPreparation) owns(owner any) bool {
	return p != nil && p.registry.owns(owner)
}

func (p *bitmapSearchPreparation) markWildcard(owner any) {
	if p == nil {
		return
	}
	if p.wildcards == nil {
		p.wildcards = make(map[any]struct{})
	}
	p.wildcards[owner] = struct{}{}
}
