package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func lookupInternedSource(canonical map[bitmapFingerprint]internedBitmap,
	collisions map[bitmapFingerprint][]internedBitmap, fingerprint bitmapFingerprint, bits *roaring.Bitmap,
) (internedBitmap, bool) {
	first := canonical[fingerprint]
	if first.bits == nil {
		return internedBitmap{}, false
	}
	if first.bits == bits || first.bits.Equals(bits) {
		return first, true
	}
	for _, entry := range collisions[fingerprint] {
		if entry.bits == bits || entry.bits.Equals(bits) {
			return entry, true
		}
	}
	return internedBitmap{}, false
}

func storeInternedSource(canonical map[bitmapFingerprint]internedBitmap,
	collisions *map[bitmapFingerprint][]internedBitmap, fingerprint bitmapFingerprint, entry internedBitmap,
) {
	if canonical[fingerprint].bits == nil {
		canonical[fingerprint] = entry
		return
	}
	if *collisions == nil {
		*collisions = make(map[bitmapFingerprint][]internedBitmap)
	}
	(*collisions)[fingerprint] = append((*collisions)[fingerprint], entry)
}

// Persistent records belong only to equality/exclusion bindings. Ordered and
// derived sources use a separate pass table and do not consume reusable IDs.
// A later equality binding can promote a pass canonical without copying it.
func (i *bitmapInterner) bindSource(
	target **roaring.Bitmap, fingerprint bitmapFingerprint, retained bool, readiness ...bool,
) physicalSourceID {
	ready := firstReady(readiness)
	bits := *target
	if i.singletonRefs != nil && fingerprint.cardinality == 1 {
		i.singletonRefs[bits.Minimum()]++
	}
	if i.registry != nil {
		if entry, found := lookupInternedSource(i.registry.canonical, i.registry.collisions, fingerprint, bits); found {
			i.readyCanonical(&entry, i.registry.canonical, i.registry.collisions, fingerprint)
			*target = entry.bits
			return entry.id
		}
	}
	if entry, found := lookupInternedSource(i.canonical, i.collisions, fingerprint, bits); found {
		i.readyCanonical(&entry, i.canonical, i.collisions, fingerprint)
		*target = entry.bits
		if i.registry != nil && retained {
			entry.id = i.allocateSourceID()
			storeInternedSource(i.registry.canonical, &i.registry.collisions, fingerprint, entry)
		}
		return entry.id
	}
	if i.cloneNew {
		bits = snapshotPosting(bits)
		*target = bits
		ready = true
	}
	i.prepareNewSource(bits, ready)
	entry := internedBitmap{bits: bits, ready: true}
	if i.registry != nil && retained {
		entry.id = i.allocateSourceID()
		storeInternedSource(i.registry.canonical, &i.registry.collisions, fingerprint, entry)
	} else {
		if i.registry == nil {
			entry.id = i.allocateSourceID()
		}
		storeInternedSource(i.canonical, &i.collisions, fingerprint, entry)
	}
	return entry.id
}
