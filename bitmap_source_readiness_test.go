package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestSeededCanonicalReadinessTracksCollisionPayloadAndKeepsIDs(t *testing.T) {
	first, second := roaring.BitmapOf(1), roaring.BitmapOf(2)
	fingerprint := bitmapFingerprint{checksum: 99, cardinality: 1}
	interner := newBitmapInterner()
	interner.nextID = 10
	interner.preparation = &bitmapSearchPreparation{}
	interner.canonical[fingerprint] = internedBitmap{bits: first, id: 7}
	interner.collisions = map[bitmapFingerprint][]internedBitmap{
		fingerprint: {{bits: second, id: 9}},
	}
	// Seeded entries are private, unprepared payloads. Collision identity, not
	// the shared synthetic fingerprint, determines which one becomes ready.
	target := roaring.BitmapOf(2)
	require.Equal(t, physicalSourceID(9), interner.internSourceWithFingerprint(&target, fingerprint))
	require.Same(t, second, target)
	requirePreparedPosting(t, second)
	require.False(t, first.GetCopyOnWrite())
	require.True(t, interner.collisions[fingerprint][0].ready)
	require.False(t, interner.canonical[fingerprint].ready)
	target = roaring.BitmapOf(1)
	require.Equal(t, physicalSourceID(7), interner.internSourceWithFingerprint(&target, fingerprint))
	requirePreparedPosting(t, first)
	require.True(t, interner.canonical[fingerprint].ready)
	require.Len(t, interner.preparation.done, 2)

	clear(interner.preparation.done)
	incoming := roaring.BitmapOf(2)
	target = incoming
	require.Equal(t, physicalSourceID(9), interner.internSourceWithFingerprint(&target, fingerprint))
	require.Same(t, second, target)
	require.False(t, incoming.GetCopyOnWrite(), "unselected input is not prepared")
	require.Empty(t, interner.preparation.done, "ready canonical payload needs no ownership writes")
}
