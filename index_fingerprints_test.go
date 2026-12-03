package ruleix

import (
	"cmp"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func assertLiveFingerprints(t *testing.T, ix *Index[syncConstraint, int]) {
	t.Helper()
	live := make(map[*roaring.Bitmap]struct{})
	require.NoError(t, visitPostingOwners(ix.writeRoot, func(rule Rule[syncConstraint]) error {
		rule.(interface{ visitMutationBitmaps(func(*roaring.Bitmap)) }).visitMutationBitmaps(func(bits *roaring.Bitmap) {
			if bits != nil {
				live[bits] = struct{}{}
			}
		})
		return nil
	}))
	for bits, actual := range ix.sourceFingerprints {
		require.Contains(t, live, bits, "retired bitmap retained")
		require.GreaterOrEqual(t, bits.GetCardinality(), uint64(bitmapFingerprintCacheMinCardinality))
		expected := bitmapFingerprint{checksum: bits.Checksum(), cardinality: bits.GetCardinality()}
		require.Equal(t, expected, actual.fingerprint())
	}
}

func TestLiveFingerprintCacheTracksNativeReplacementsSyncAndRename(t *testing.T) {
	schemas := []Rule[syncConstraint]{Include(syncA), Exclude(syncA), GreaterOrEqual(syncA, cmp.Compare[int]),
		Between(syncA, syncB, cmp.Compare[int]), CompareBy(syncA, syncOp, cmp.Compare[int]),
		All(Include(syncA), Include(syncB), Between(syncA, syncB, cmp.Compare[int]))}
	for _, schema := range schemas {
		ix, err := New[syncConstraint, int](schema).Build()
		require.NoError(t, err)
		ids, rows := make([]int, 4096), make([][]syncConstraint, 4096)
		for i := range ids {
			ids[i] = i
			rows[i] = []syncConstraint{{a: i % 4, b: i%4 + 1, op: Operator(i % 5), missingA: i%7 == 0}}
		}
		require.NoError(t, ix.Upsert(ids, rows))
		require.NotEmpty(t, ix.sourceFingerprints)
		assertLiveFingerprints(t, ix)
		for step := range 12 {
			value := step % 4
			require.NoError(t, ix.Upsert([]int{step}, [][]syncConstraint{{{a: value, b: value + 1, op: Operator(step % 5)}}}))
			assertLiveFingerprints(t, ix)
		}
		previous := ix.sourceFingerprints
		require.Error(t, ix.Upsert([]int{1}, nil))
		require.Equal(t, previous, ix.sourceFingerprints)
		require.NoError(t, ix.Upsert(ids[:3072], make([][]syncConstraint, 3072)))
		require.Equal(t, 1024, ix.values.Len())
		assertLiveFingerprints(t, ix)
		require.NoError(t, ix.Sync())
		assertLiveFingerprints(t, ix)
		require.NoError(t, ix.Sync())
		assertLiveFingerprints(t, ix)
		require.Empty(t, ix.sourceFingerprints)
	}
}

func TestLiveFingerprintCacheReusesSourceButNotPrivateAfterImage(t *testing.T) {
	bits := roaring.New()
	bits.AddRange(0, 512)
	fingerprint := bitmapFingerprint{checksum: 123, cardinality: 512}
	m := &indexMutation[int]{sources: map[*roaring.Bitmap]bitmapSourceState{bits: newBitmapSourceState(fingerprint, true)},
		fingerprints: make(map[*roaring.Bitmap]bitmapFingerprint)}
	// A deliberately different checksum proves reuse without a timing assertion.
	m.cacheFingerprint(bits)
	require.NotContains(t, m.fingerprints, bits)
	interner := newBitmapInterner()
	interner.cacheFingerprints = true
	interner.sources = m.sources
	target := bits
	interner.intern(&target)
	require.Same(t, bits, interner.canonical[fingerprint].bits)
	private := snapshotPosting(bits)
	private.Add(900)
	m.cacheFingerprint(private)
	require.Equal(t, private.Checksum(), m.fingerprints[private].checksum)
	require.Equal(t, uint64(513), m.fingerprints[private].cardinality)
}

func TestLiveFingerprintCacheSkipsMemoryLimitAndReclaimsUnknownSources(t *testing.T) {
	ix, err := New[syncConstraint, int](Lossy(Include(syncA), MemoryLimit(100000))).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 512), make([][]syncConstraint, 512)
	for i := range ids {
		ids[i] = i
		rows[i] = []syncConstraint{{a: 1}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	require.Nil(t, ix.sourceFingerprints)
	require.NoError(t, ix.Sync())
	require.Nil(t, ix.sourceFingerprints)
	exact, err := New[syncConstraint, int](Include(syncA)).Build()
	require.NoError(t, err)
	orphan := roaring.New()
	orphan.AddRange(0, 512)
	exact.sourceFingerprints = map[*roaring.Bitmap]bitmapSourceState{
		orphan: newBitmapSourceState(bitmapFingerprint{checksum: orphan.Checksum(), cardinality: 512}, true),
	}
	exact.retainLiveFingerprints(nil)
	require.Nil(t, exact.sourceFingerprints)
}
