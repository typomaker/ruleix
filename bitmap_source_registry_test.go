package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestBitmapSourceRegistryStableIDsAndReuse(t *testing.T) {
	first, second, third := roaring.BitmapOf(1), roaring.BitmapOf(2), roaring.BitmapOf(3)
	interner := newBitmapInterner()
	interner.useRegistry(nil)
	firstID, secondID := interner.internSource(&first), interner.internSource(&second)
	registry := interner.finishRegistry()
	registry.retain(roaring.BitmapOf(uint32(firstID), uint32(secondID)))
	next := newBitmapInterner()
	next.useRegistry(registry)
	alias := first.Clone()
	require.Equal(t, firstID, next.internSource(&alias))
	require.Same(t, first, alias)
	thirdID := next.internSource(&third)
	registry = next.finishRegistry()
	registry.retain(roaring.BitmapOf(uint32(firstID), uint32(thirdID)))
	require.True(t, registry.free.Contains(uint32(secondID)))
	fourth := roaring.BitmapOf(4)
	final := newBitmapInterner()
	final.useRegistry(registry)
	require.Equal(t, secondID, final.internSource(&fourth))
	registry = final.finishRegistry()
	registry.retain(roaring.New())
	require.Nil(t, registry.canonical)
	require.Nil(t, registry.free)
	fresh := newBitmapInterner()
	fresh.useRegistry(registry)
	require.Equal(t, physicalSourceID(1), fresh.internSource(&fourth))
	require.Nil(t, newBitmapInterner().finishRegistry())
}

func TestBitmapSourceRegistryCollisionPromotion(t *testing.T) {
	interner := newBitmapInterner()
	interner.useRegistry(nil)
	fingerprint := bitmapFingerprint{checksum: 17, cardinality: 1}
	first, second, third := roaring.BitmapOf(1), roaring.BitmapOf(2), roaring.BitmapOf(3)
	firstID := interner.internSourceWithFingerprint(&first, fingerprint)
	secondID := interner.internSourceWithFingerprint(&second, fingerprint)
	thirdID := interner.internSourceWithFingerprint(&third, fingerprint)
	registry := interner.finishRegistry()
	registry.retain(roaring.BitmapOf(uint32(secondID), uint32(thirdID)))
	require.Same(t, second, registry.canonical[fingerprint].bits)
	require.Equal(t, secondID, registry.canonical[fingerprint].id)
	require.True(t, registry.free.Contains(uint32(firstID)))
	require.Len(t, registry.collisions[fingerprint], 1)
	next := newBitmapInterner()
	next.useRegistry(registry)
	fourth := roaring.BitmapOf(4)
	require.Equal(t, firstID, next.internSourceWithFingerprint(&fourth, fingerprint))
	registry = next.finishRegistry()
	registry.retain(roaring.BitmapOf(uint32(secondID), uint32(firstID)))
	require.True(t, registry.free.Contains(uint32(thirdID)))
	require.Len(t, registry.collisions[fingerprint], 1)
	registry.retain(roaring.BitmapOf(uint32(secondID)))
	require.Empty(t, registry.collisions)
	next = newBitmapInterner()
	next.useRegistry(registry)
	var last physicalSourceID
	for n := range 20 {
		bits := roaring.BitmapOf(uint32(100 + n))
		last = next.internSourceWithFingerprint(&bits, fingerprint)
	}
	registry = next.finishRegistry()
	storage := registry.collisions[fingerprint]
	registry.retain(roaring.BitmapOf(uint32(secondID), uint32(last)))
	require.Len(t, registry.collisions[fingerprint], 1)
	require.LessOrEqual(t, cap(registry.collisions[fingerprint]), 2)
	for _, retired := range storage[1:] {
		require.Nil(t, retired.bits)
	}
}

func TestBitmapSourceRegistryReclaimsCapacityAndBoundsIDs(t *testing.T) {
	interner := newBitmapInterner()
	interner.useRegistry(nil)
	var keep physicalSourceID
	for n := range 256 {
		bits := roaring.BitmapOf(uint32(n))
		keep = interner.internSource(&bits)
	}
	keepBits := roaring.BitmapOf(255)
	fingerprint := bitmapFingerprint{checksum: keepBits.Checksum(), cardinality: 1}
	collision := roaring.BitmapOf(99999)
	collisionID := interner.internSourceWithFingerprint(&collision, fingerprint)
	registry := interner.finishRegistry()
	registry.retain(roaring.BitmapOf(uint32(keep), uint32(collisionID)))
	require.Equal(t, 1, registry.peak)
	require.Len(t, registry.canonical, 1)
	require.Less(t, registry.free.GetSizeInBytes(), uint64(256))
	for n := range 100 {
		next := newBitmapInterner()
		next.useRegistry(registry)
		bits := roaring.BitmapOf(uint32(1000 + n))
		current := next.internSource(&bits)
		registry = next.finishRegistry()
		registry.retain(roaring.BitmapOf(uint32(keep), uint32(current)))
		require.Len(t, registry.canonical, 2)
		require.Equal(t, physicalSourceID(258), registry.nextID)
	}
}

func TestBitmapSourceRegistryPreservesExhaustion(t *testing.T) {
	fingerprint := bitmapFingerprint{checksum: 1, cardinality: 1}
	registry := &bitmapSourceRegistry{canonical: map[bitmapFingerprint]internedBitmap{
		fingerprint: {bits: roaring.BitmapOf(1), id: 1},
	}}
	interner := newBitmapInterner()
	interner.useRegistry(registry)
	require.Panics(t, func() { interner.allocateSourceID() })
	registry.free = roaring.BitmapOf(7)
	interner = newBitmapInterner()
	interner.useRegistry(registry)
	require.Equal(t, physicalSourceID(7), interner.allocateSourceID())
	require.Panics(t, func() { interner.allocateSourceID() })
}
