package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestFingerprintCachePreservesCanonicalOwnership(t *testing.T) {
	for _, clone := range []bool{false, true} {
		interner := newBitmapInterner()
		interner.cacheFingerprints = true
		interner.cloneNew = clone
		original := roaring.New()
		original.AddRange(0, 512)
		first := original
		firstID := interner.internSource(&first)
		alias := first
		require.Equal(t, firstID, interner.internSource(&alias))
		require.Same(t, first, alias)
		distinct := first.Clone()
		incoming := distinct
		require.Equal(t, firstID, interner.internSource(&distinct))
		require.Same(t, first, distinct)
		require.Len(t, interner.fingerprints, 1)
		require.Contains(t, interner.fingerprints, first)
		_, retained := interner.fingerprints[incoming]
		require.False(t, retained)
		if clone {
			require.NotSame(t, original, first)
			_, retainedOriginal := interner.fingerprints[original]
			require.False(t, retainedOriginal)
		}
	}
}

func TestFingerprintCacheSkipsSmallPostingsAndKeepsOwnerCounts(t *testing.T) {
	interner := newBitmapInterner()
	interner.cacheFingerprints = true
	interner.singletonRefs = make([]uint32, 512)
	single := roaring.BitmapOf(7)
	id := interner.internSource(&single)
	alias := single
	require.Equal(t, id, interner.internSource(&alias))
	require.Equal(t, uint32(2), interner.singletonRefs[7])
	small := roaring.New()
	small.AddRange(0, bitmapFingerprintCacheMinCardinality-1)
	interner.intern(&small)
	require.Nil(t, interner.fingerprints)
	boundary := roaring.New()
	boundary.AddRange(0, bitmapFingerprintCacheMinCardinality)
	interner.intern(&boundary)
	require.Len(t, interner.fingerprints, 1)
}

func TestFingerprintCacheIsOptInAndDoesNotCrossPasses(t *testing.T) {
	posting := roaring.New()
	posting.AddRange(0, 512)
	disabled := newBitmapInterner()
	disabled.intern(&posting)
	require.Nil(t, disabled.fingerprints)
	enabled := newBitmapInterner()
	enabled.cacheFingerprints = true
	enabled.intern(&posting)
	previous := enabled.fingerprints[posting]
	// The first pass is finished. A later update may modify this object in place
	// during global ID renaming; a new pass must never reuse the previous hash.
	posting.Add(900)
	fresh := newBitmapInterner()
	fresh.cacheFingerprints = true
	fresh.intern(&posting)
	require.NotEqual(t, previous, fresh.fingerprints[posting])
	require.Equal(t, posting.Checksum(), fresh.fingerprints[posting].checksum)
}
