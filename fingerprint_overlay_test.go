package ruleix

import (
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestFingerprintOverlayRetainsOnlyCurrentNativeSources(t *testing.T) {
	old, unchanged, replacement := roaring.New(), roaring.New(), roaring.New()
	old.AddRange(0, 512)
	unchanged.AddRange(512, 1024)
	replacement.AddRange(0, 513)
	fingerprint := func(bits *roaring.Bitmap) bitmapFingerprint {
		return bitmapFingerprint{checksum: bits.Checksum(), cardinality: bits.GetCardinality()}
	}
	rule := &eqRule[int, int, int]{values: newEqualityIndex[int](0), wildcard: roaring.New()}
	rule.values.assign(1, equalitySet{bits: replacement})
	rule.values.assign(2, equalitySet{bits: unchanged})
	ix := &Index[int, int]{writeRoot: rule}
	prepared := &bitmapSearchPreparation{
		reuse:        true,
		fingerprints: map[*roaring.Bitmap]bitmapFingerprint{replacement: fingerprint(replacement)},
		published: map[*roaring.Bitmap]bitmapSourceState{
			old:       newBitmapSourceState(fingerprint(old), true),
			unchanged: newBitmapSourceState(fingerprint(unchanged), false),
		},
		done: map[*roaring.Bitmap]struct{}{replacement: {}},
	}
	ix.retainLiveFingerprints(prepared)
	require.Len(t, ix.sourceFingerprints, 2)
	require.NotContains(t, ix.sourceFingerprints, old)
	require.Equal(t, fingerprint(replacement), ix.sourceFingerprints[replacement].fingerprint())
	require.True(t, ix.sourceFingerprints[replacement].prepared)
	require.False(t, ix.sourceFingerprints[unchanged].prepared)
	require.NotContains(t, prepared.fingerprints, unchanged)
	prepared.fingerprints = nil
	ix.retainLiveFingerprints(prepared)
	require.Len(t, ix.sourceFingerprints, 1)
	require.Contains(t, ix.sourceFingerprints, unchanged)
	prepared.reuse = false
	ix.retainLiveFingerprints(prepared)
	require.Empty(t, ix.sourceFingerprints)
}

func TestFingerprintOverlayInternsCachedAndFreshAliases(t *testing.T) {
	source := roaring.New()
	source.AddRange(0, 1024)
	fingerprint := bitmapFingerprint{checksum: source.Checksum(), cardinality: 1024}
	incoming := source.Clone()
	interner := newBitmapInterner()
	interner.cacheFingerprints = true
	interner.sources = map[*roaring.Bitmap]bitmapSourceState{source: newBitmapSourceState(fingerprint, false)}
	interner.fingerprints = map[*roaring.Bitmap]bitmapFingerprint{incoming: fingerprint}
	oldTarget, newTarget := source, incoming
	oldID := interner.internSource(&oldTarget)
	newID := interner.internSource(&newTarget)
	require.Equal(t, oldID, newID)
	require.Same(t, source, newTarget)
	_, copied := interner.fingerprints[source]
	require.False(t, copied)
	require.False(t, interner.sources[source].prepared, "content identity is not COW readiness")
}

func TestFingerprintOverlayPreparationKeepsOnlyChangedPayloads(t *testing.T) {
	ix, err := New[int, int](Include(func(value int) (int, bool) { return value, true })).Build()
	require.NoError(t, err)
	const count = 32 * 512
	ids, values, rows := make([]int, count), make([]int, count), make([][]int, count)
	for n := range count {
		ids[n], values[n] = n, n%32
		rows[n] = values[n : n+1]
	}
	require.NoError(t, ix.Upsert(ids, rows))
	require.Len(t, ix.sourceFingerprints, 32)
	_, _, mutation, err := ix.planUpsert([]int{0}, [][]int{{1}})
	require.NoError(t, err)
	mutation.prepare(ix.writeRoot)
	require.Len(t, mutation.fingerprints, 2)
	for bits := range mutation.fingerprints {
		_, published := mutation.sources[bits]
		require.False(t, published, "unchanged records must stay in the published source table")
	}
	require.Len(t, ix.sourceFingerprints, 32)
}
