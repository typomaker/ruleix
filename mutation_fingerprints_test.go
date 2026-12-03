package ruleix

import (
	"cmp"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestPreparedFingerprintsMatchAppliedNativePayloadsAndRollback(t *testing.T) {
	schemas := []Rule[syncConstraint]{Include(syncA), Exclude(syncA), GreaterOrEqual(syncA, cmp.Compare[int]),
		Between(syncA, syncB, cmp.Compare[int]), CompareBy(syncA, syncOp, cmp.Compare[int]),
		All(Include(syncA), Include(syncB), Between(syncA, syncB, cmp.Compare[int]))}
	for _, schema := range schemas {
		ix, err := New[syncConstraint, int](schema).Build()
		require.NoError(t, err)
		ids, rows := make([]int, 4096), make([][]syncConstraint, 4096)
		for i := range ids {
			ids[i] = i
			rows[i] = []syncConstraint{{a: i % 4, b: i % 4, op: Operator(i % 5), missingA: i%7 == 0}}
		}
		require.NoError(t, ix.Upsert(ids, rows))
		queries := []syncConstraint{{a: 0, b: 0}, {a: 1, b: 2}, {missingA: true}}
		before := searchSync(t, ix, queries)
		pending, _, m, err := ix.planUpsert([]int{0, 1, 2}, [][]syncConstraint{
			{{a: 3, b: 2, op: OperatorGTE}}, {{missingA: true}}, nil,
		})
		require.NoError(t, err)
		require.Len(t, pending, 3)
		m.prepare(ix.writeRoot)
		require.NotEmpty(t, m.fingerprints)
		require.Equal(t, before, searchSync(t, ix, queries))
		ix.mu.Lock()
		next := m.visit(ix.writeRoot)
		checked := 0
		err = visitPostingOwners(next, func(rule Rule[syncConstraint]) error {
			rule.(interface{ visitMutationBitmaps(func(*roaring.Bitmap)) }).visitMutationBitmaps(func(bits *roaring.Bitmap) {
				if bits == nil || bits.GetCardinality() < bitmapFingerprintCacheMinCardinality {
					return
				}
				actual, found := m.fingerprints[bits]
				if !found {
					source, exists := m.sources[bits]
					actual, found = source.fingerprint(), exists
				}
				require.True(t, found)
				require.Equal(t, bitmapFingerprint{checksum: bits.Checksum(), cardinality: bits.GetCardinality()}, actual)
				checked++
			})
			return nil
		})
		require.NoError(t, err)
		require.Positive(t, checked)
		m.rollback()
		ix.restorePostingHandles()
		ix.mu.Unlock()
		require.Equal(t, before, searchSync(t, ix, queries))
	}
}

func TestPreparedFingerprintsDeduplicateAliasesAndSkipPolicyFitting(t *testing.T) {
	bitmap := roaring.New()
	bitmap.AddRange(0, 4096)
	var m indexMutation[int]
	m.cacheFingerprint(bitmap)
	require.Nil(t, m.fingerprints)
	m.fingerprints = make(map[*roaring.Bitmap]bitmapFingerprint)
	m.cacheFingerprint(nil)
	m.cacheFingerprint(roaring.BitmapOf(1))
	require.Empty(t, m.fingerprints)
	m.cacheFingerprint(bitmap)
	m.cacheFingerprint(bitmap)
	require.Len(t, m.fingerprints, 1)

	ix, err := New[syncConstraint, int](Lossy(Include(syncA), MemoryLimit(10000))).Build()
	require.NoError(t, err)
	_, _, mutation, err := ix.planUpsert([]int{1}, [][]syncConstraint{{{a: 1}}})
	require.NoError(t, err)
	mutation.fingerprints = make(map[*roaring.Bitmap]bitmapFingerprint)
	mutation.prepare(ix.writeRoot)
	require.Nil(t, mutation.fingerprints, "fitting roots must not consume unversioned cached payloads")
}

func TestFingerprintPreparationSurvivesLargeSlotRename(t *testing.T) {
	schema := All(Include(syncA), Exclude(syncB), GreaterOrEqual(syncA, cmp.Compare[int]))
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 4096), make([][]syncConstraint, 4096)
	for i := range ids {
		ids[i] = i
		rows[i] = []syncConstraint{{a: i / 1024, b: i % 11}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	deletions := make([][]syncConstraint, 3072)
	require.NoError(t, ix.Upsert(ids[:3072], deletions))
	require.Equal(t, 1024, ix.values.Len())
	require.Equal(t, 3072, ix.values.get(0))
	queries := []syncConstraint{{a: 3, b: 0}, {a: 3, b: 10}, {a: 2, b: 20}}
	reference, _, err := buildIndex[syncConstraint, int](schema, func(yield func(syncConstraint, int) bool) {
		for i := 3072; i < len(ids); i++ {
			if !yield(rows[i][0], ids[i]) {
				return
			}
		}
	}, false, nil)
	require.NoError(t, err)
	require.Equal(t, searchSync(t, reference, queries), searchSync(t, ix, queries))
	checkMutablePostingDirectories(t, ix)
}

func TestPreparedFingerprintsAllowConcurrentLargePostingReaders(t *testing.T) {
	ix, err := New[syncConstraint, int](All(Include(syncA), Include(syncB))).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 2048), make([][]syncConstraint, 2048)
	for i := range ids {
		ids[i] = i
		rows[i] = []syncConstraint{{a: i % 4, b: i % 4}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	queries := []syncConstraint{{a: 3, b: 3}}
	expected := searchSync(t, ix, queries)[0]
	stop := make(chan struct{})
	var workers sync.WaitGroup
	var invalid atomic.Bool
	for range 3 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			found := [][]int{nil}
			for {
				select {
				case <-stop:
					return
				default:
				}
				found[0] = found[0][:0]
				ix.Search(queries, found)
				if !slices.Equal(expected, found[0]) {
					invalid.Store(true)
					return
				}
			}
		}()
	}
	var once sync.Once
	finish := func() { once.Do(func() { close(stop); workers.Wait() }) }
	defer finish()
	for update := range 12 {
		value := update % 2
		require.NoError(t, ix.Upsert([]int{0}, [][]syncConstraint{{{a: value, b: value}}}))
	}
	finish()
	require.False(t, invalid.Load())
}
