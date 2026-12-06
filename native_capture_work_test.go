package ruleix

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNativeCapturedGetterReadsOnce(t *testing.T) {
	testNativeCapturedGetter[[0]uint64](t)
	testNativeCapturedGetter[[32]uint64](t)
}

func testNativeCapturedGetter[P any](t *testing.T) {
	t.Helper()
	for _, kind := range []string{"Ordered", "Compare"} {
		for _, op := range []Operator{OperatorEQ, OperatorLT, OperatorLTE, OperatorGT, OperatorGTE} {
			if kind == "Ordered" && op != OperatorGTE {
				continue
			}
			testNativeCapturedGetterOperator[P](t, kind, op)
		}
	}
}

func testNativeCapturedGetterOperator[P any](t *testing.T, kind string, op Operator) {
	t.Helper()
	for _, mode := range []string{"empty", "small", "broad", "unique", "wildcard"} {
		rows, ids := nativeCaptureData[P](kind, mode)
		for i := range rows {
			rows[i].op = op
		}
		calls := 0
		get := func(v nativeCaptureValue[P]) (int, bool) { calls++; return v.key, v.present }
		schema := nativeCaptureSchema(kind, get)
		index, err := New[nativeCaptureValue[P], int](schema).Build(Zip(rows, ids))
		require.NoError(t, err)
		require.True(t, index.native)
		for _, width := range []int{1, 2, 5, 15, 16, 100} {
			queries := nativeCaptureQueries[P](mode, width)
			if mode == "small" && (op == OperatorLT || op == OperatorLTE) {
				for i := range queries {
					queries[i].key = 1020 + i%4
				}
			}
			found := make([][]int, width)
			for i := range found {
				found[i] = []int{-7}
			}
			calls = 0
			index.Search(queries, found)
			require.Equal(t, width, calls,
				"kind=%s op=%d mode=%s width=%d", kind, op, mode, width)
			for i, query := range queries {
				require.Equal(t, nativeCaptureWant(kind, rows, ids, query), found[i])
			}
		}
	}
}

func TestNativePreparedScratchDoesNotReuseStaleIDs(t *testing.T) {
	for _, kind := range []string{"Ordered", "Compare"} {
		index, _ := nativeCaptureCheck[[0]uint64](t, kind, "small", 16)
		context := index.batchContext(16)
		pool := context.pool
		source := index.nativeExecutionRoot().(nativePreparedBatchSource[nativeCaptureValue[[0]uint64]])
		bits, bitmap := source.prepareNativeBatch(nativeCaptureValue[[0]uint64]{key: 7, present: true}, pool)
		require.Nil(t, bits)
		require.False(t, bitmap)
		require.Equal(t, uint8(8), pool.partial.count)
		for range 2 {
			bits, bitmap = source.prepareNativeBatch(
				nativeCaptureValue[[0]uint64]{key: 500, present: true}, pool,
			)
			require.True(t, bitmap)
			require.Equal(t, uint64(501), bits.GetCardinality())
		}
		bits, bitmap = source.prepareNativeBatch(nativeCaptureValue[[0]uint64]{}, pool)
		require.Nil(t, bits)
		require.False(t, bitmap)
		require.Zero(t, pool.partial.count)
		found := []int{-7}
		require.False(t, appendPreparedNativeBatch(index.values, &found, &pool.partial))
		require.Equal(t, []int{-7}, found)
		context.close()
		require.Equal(t, localAllIntersection{}, pool.partial)
	}
}

// A provider with the original query capability remains valid without adopting
// captured standalone execution. This exercises the actual compatibility route.
type nativeQueryOnlyRoot[T any] struct {
	Rule[T]
	source nativeQuerySource[T]
}

func (r nativeQueryOnlyRoot[T]) buildNativeQuery(v T, pool *bitmapPool) nativeQuery {
	return r.source.buildNativeQuery(v, pool)
}
func (r nativeQueryOnlyRoot[T]) buildNativeSmallQuery(v T, pool *bitmapPool) nativeQuery {
	return r.source.buildNativeSmallQuery(v, pool)
}
func (r nativeQueryOnlyRoot[T]) estimateCardinality(v T) uint64 {
	return r.Rule.(cardinalityEstimator[T]).estimateCardinality(v)
}

func TestNativeCapturedOptionalProviderFallback(t *testing.T) {
	index, queries := nativeCaptureCheck[[0]uint64](t, "Ordered", "small", 1)
	original := index.root
	index.root = nativeQueryOnlyRoot[nativeCaptureValue[[0]uint64]]{
		Rule: original, source: original.(nativeQuerySource[nativeCaptureValue[[0]uint64]]),
	}
	index.prepareNativeRootDispatch()
	require.Zero(t, index.nativeRootFlags&nativeCapturedQueryFlag)
	rows, ids := nativeCaptureData[[0]uint64]("Ordered", "small")
	found := [][]int{{-7}}
	require.True(t, index.Search(queries, found))
	require.Equal(t, nativeCaptureWant("Ordered", rows, ids, queries[0]), found[0])
}

func TestNativeCapturedConcurrentContexts(t *testing.T) {
	index, _ := nativeCaptureCheck[[0]uint64](t, "Compare", "small", 16)
	rows, ids := nativeCaptureData[[0]uint64]("Compare", "small")
	failures := make(chan error, 8)
	var wg sync.WaitGroup
	for worker := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			found := make([][]int, 16)
			for i := range found {
				found[i] = make([]int, 1, 1025)
				found[i][0] = -7
			}
			for turn := range 24 {
				mode := []string{"small", "broad", "empty"}[(worker+turn)%3]
				queries := nativeCaptureQueries[[0]uint64](mode, len(found))
				for i := range found {
					found[i] = found[i][:1]
				}
				changed := index.Search(queries, found)
				wantChanged := false
				for i, query := range queries {
					want := nativeCaptureWant("Compare", rows, ids, query)
					wantChanged = wantChanged || len(want) > 1
					if !equalIntSlices(found[i], want) {
						failures <- fmt.Errorf(
							"worker %d turn %d row %d differs", worker, turn, i,
						)
						return
					}
				}
				if changed != wantChanged {
					failures <- fmt.Errorf("worker %d bool differs", worker)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		require.NoError(t, err)
	}
}

func equalIntSlices(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
