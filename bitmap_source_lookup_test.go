package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestTemporarySourcesDoNotConsumePersistentIDs(t *testing.T) {
	interner := newBitmapInterner()
	interner.useRegistry(nil)
	ordered := roaring.BitmapOf(7)
	interner.singletonRefs = make([]uint32, 9)
	interner.intern(&ordered)
	require.Empty(t, interner.registry.canonical)
	require.Equal(t, physicalSourceID(1), interner.nextID)
	equality := ordered.Clone()
	id := interner.internSource(&equality)
	require.Equal(t, physicalSourceID(1), id)
	require.Same(t, ordered, equality)
	require.Equal(t, uint32(2), interner.singletonRefs[7])
	require.Len(t, interner.registry.canonical, 1)
	another := roaring.BitmapOf(8)
	interner.intern(&another)
	require.Equal(t, physicalSourceID(2), interner.nextID)
	registry := interner.finishRegistry()
	require.Len(t, registry.canonical, 1)
	registry.retain(roaring.BitmapOf(uint32(id)))
	require.Nil(t, registry.free)
}

func TestTemporaryCollisionPromotesWithoutChangingItsPayload(t *testing.T) {
	interner := newBitmapInterner()
	interner.useRegistry(nil)
	fingerprint := bitmapFingerprint{checksum: 17, cardinality: 1}
	first, temporary := roaring.BitmapOf(1), roaring.BitmapOf(2)
	firstID := interner.internSourceWithFingerprint(&first, fingerprint)
	require.Zero(t, interner.bindSource(&temporary, fingerprint, false))
	promoted := temporary.Clone()
	secondID := interner.internSourceWithFingerprint(&promoted, fingerprint)
	require.NotEqual(t, firstID, secondID)
	require.Same(t, temporary, promoted)
	require.Len(t, interner.registry.collisions[fingerprint], 1)
	alias := first.Clone()
	require.Equal(t, firstID, interner.internSourceWithFingerprint(&alias, fingerprint))
	require.Same(t, first, alias)
}
