package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Only the serialized writer uses this registry. Source IDs remain stable for
// retained equality sources; Search uses dense All-local classes, never these
// IDs or maps. Ordinary bitmap payloads are shared, not copied by the registry.
type bitmapSourceRegistry struct {
	canonical       map[bitmapFingerprint]internedBitmap
	collisions      map[bitmapFingerprint][]internedBitmap
	nextID          physicalSourceID
	free            *roaring.Bitmap
	peak            int
	owners          map[any]struct{}
	equalityClasses *equalityClassCache
}

func (i *bitmapInterner) useRegistry(registry *bitmapSourceRegistry) {
	if registry == nil {
		registry = &bitmapSourceRegistry{}
	}
	if registry.canonical == nil {
		registry.canonical = make(map[bitmapFingerprint]internedBitmap)
	}
	if registry.nextID == 0 && len(registry.canonical) == 0 && registry.free == nil {
		registry.nextID = 1
	}
	i.registry = registry
	i.nextID = registry.nextID
}

func (i *bitmapInterner) finishRegistry() *bitmapSourceRegistry {
	registry := i.registry
	if registry == nil {
		return nil
	}
	registry.nextID = i.nextID
	registry.peak = max(registry.peak, len(registry.canonical))
	return registry
}

func (r *bitmapSourceRegistry) retire(id physicalSourceID) {
	if r.free == nil {
		r.free = roaring.New()
	}
	r.free.Add(uint32(id))
}

// Reclamation is outside the Search lock. Promote a surviving collision without
// changing its ID and release obsolete pointers, ranges and excess map capacity.
func (r *bitmapSourceRegistry) retain(live *roaring.Bitmap) {
	for fingerprint, canonical := range r.canonical {
		originalID := canonical.id
		keepCanonical := live.Contains(uint32(canonical.id))
		if !keepCanonical {
			r.retire(canonical.id)
		}
		bucket := r.collisions[fingerprint]
		if len(bucket) == 0 {
			if !keepCanonical {
				delete(r.canonical, fingerprint)
			}
			continue
		}
		survivors := bucket[:0]
		for _, entry := range bucket {
			if !live.Contains(uint32(entry.id)) {
				r.retire(entry.id)
				continue
			}
			if !keepCanonical {
				canonical, keepCanonical = entry, true
				continue
			}
			survivors = append(survivors, entry)
		}
		clear(bucket[len(survivors):])
		if !keepCanonical {
			delete(r.canonical, fingerprint)
		} else if canonical.id != originalID {
			r.canonical[fingerprint] = canonical
		}
		if len(survivors) == 0 {
			delete(r.collisions, fingerprint)
		} else {
			if cap(survivors) > max(8, len(survivors)*4) {
				survivors = append([]internedBitmap(nil), survivors...)
			}
			r.collisions[fingerprint] = survivors
		}
	}
	r.compact()
}

func (r *bitmapSourceRegistry) compact() {
	if len(r.canonical) == 0 {
		*r = bitmapSourceRegistry{}
		return
	}
	if r.peak > max(64, len(r.canonical)*4) {
		canonical := make(map[bitmapFingerprint]internedBitmap, len(r.canonical))
		for fingerprint, entry := range r.canonical {
			canonical[fingerprint] = entry
		}
		r.canonical = canonical
		collisions := make(map[bitmapFingerprint][]internedBitmap, len(r.collisions))
		for fingerprint, bucket := range r.collisions {
			collisions[fingerprint] = bucket
		}
		r.collisions = collisions
		r.peak = len(canonical)
	}
	if r.free != nil {
		r.free.RunOptimize()
	}
}
