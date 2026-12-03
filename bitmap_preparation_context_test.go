package ruleix

import (
	"testing"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestBitmapPreparationSkipsPublishedSourcesAndDeduplicatesPrivateWork(t *testing.T) {
	published := roaring.New()
	published.AddRange(0, 100000)
	prepareBitmapForSearch(published)
	fingerprint := bitmapFingerprint{checksum: published.Checksum(), cardinality: published.GetCardinality()}
	prepared := &bitmapSearchPreparation{
		reuse: true,
		published: map[*roaring.Bitmap]bitmapSourceState{
			published: newBitmapSourceState(fingerprint, true),
		},
		done: make(map[*roaring.Bitmap]struct{}),
	}
	require.Zero(t, testing.AllocsPerRun(100, func() { prepareBitmapForSearchWith(published, prepared) }))
	require.Empty(t, prepared.done)
	private := snapshotPosting(published)
	private.Add(900000) // A new container is not made ready by the root COW flag.
	require.True(t, private.GetCopyOnWrite())
	prepareBitmapForSearchWith(private, prepared)
	require.Contains(t, prepared.done, private)
	require.Zero(t, testing.AllocsPerRun(100, func() { prepareBitmapForSearchWith(private, prepared) }))
	next := private.Clone()
	next.Add(900001)
	require.False(t, private.Contains(900001))
	require.False(t, published.Contains(900000))
	unknown := roaring.BitmapOf(3, 5)
	prepareBitmapForSearchWith(unknown, nil)
	require.True(t, unknown.GetCopyOnWrite())
}

type contextLegacyPreparer struct {
	Rule[int]
	finalizations, preparations int
}

func (r *contextLegacyPreparer) finalizeBuild() { r.finalizations++ }
func (r *contextLegacyPreparer) prepareSearch() { r.preparations++ }

func TestBitmapPreparationPreservesLegacyFinalizationAndObservedTraversal(t *testing.T) {
	legacy := &contextLegacyPreparer{}
	prepared := &bitmapSearchPreparation{done: make(map[*roaring.Bitmap]struct{})}
	observed := &inspectedRuntimeRule[int]{child: legacy}
	prepareRuleSearchWith[int](observed, prepared)
	require.Equal(t, 1, legacy.finalizations)
	require.Equal(t, 1, legacy.preparations)
	prepareSearchObject(struct{}{}, prepared)
}

func TestUnreachableNativeHashesDoNotCertifyReadinessWhenLeafRevives(t *testing.T) {
	ix, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 1024), make([][]syncConstraint, 1024)
	for i := range ids {
		ids[i] = i
		rows[i] = []syncConstraint{{missingA: true}, {a: 1}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	raw := ix.writeRoot.(*eqRule[syncConstraint, int, int])
	require.IsType(t, &matchAllRule[syncConstraint]{}, ix.root)
	require.Contains(t, ix.sourceFingerprints, raw.values.get(1).bits)
	require.False(t, ix.sourceFingerprints[raw.values.get(1).bits].prepared)
	// The leaf stays optimized out while private concrete postings acquire a true
	// root COW flag and new unmarked containers. A hash still is not a certificate.
	require.NoError(t, ix.Upsert([]int{1024}, [][]syncConstraint{{{missingA: true}, {a: 1}}}))
	require.True(t, raw.values.get(1).bits.GetCopyOnWrite())
	require.Contains(t, ix.sourceFingerprints, raw.values.get(1).bits)
	require.False(t, ix.sourceFingerprints[raw.values.get(1).bits].prepared)
	require.NoError(t, ix.Upsert([]int{0}, [][]syncConstraint{{{a: 1}}}))
	require.IsType(t, raw, ix.root)
	require.Contains(t, ix.sourceFingerprints, raw.values.get(1).bits)
	require.True(t, ix.sourceFingerprints[raw.values.get(1).bits].prepared)
	assertLiveFingerprints(t, ix)
	require.Len(t, searchSync(t, ix, []syncConstraint{{a: 1}})[0], 1025)
	require.Len(t, searchSync(t, ix, []syncConstraint{{a: 2}})[0], 1024)
}

func TestCoarsePreparationRecordsActualReadinessWithoutTrustingOldSources(t *testing.T) {
	bits := roaring.BitmapOf(3)
	prepared := &bitmapSearchPreparation{
		published: map[*roaring.Bitmap]bitmapSourceState{bits: {}}, done: make(map[*roaring.Bitmap]struct{}),
	}
	require.False(t, prepared.ready(bits))
	prepareBitmapForSearchWith(bits, prepared)
	require.True(t, prepared.ready(bits))
	require.True(t, bits.GetCopyOnWrite())
}

func TestBitmapSourceStatePreservesFullCardinalityWithoutGrowingCacheValue(t *testing.T) {
	require.Equal(t, unsafe.Sizeof(bitmapFingerprint{}), unsafe.Sizeof(bitmapSourceState{}))
	for _, cardinality := range []uint64{256, 5000000, 1 << 32} {
		fingerprint := bitmapFingerprint{checksum: 17, cardinality: cardinality}
		for _, prepared := range []bool{false, true} {
			source := newBitmapSourceState(fingerprint, prepared)
			require.Equal(t, fingerprint, source.fingerprint())
			require.Equal(t, prepared, source.prepared)
		}
	}
}
