package ruleix

import (
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCapturedReadViewKeepsEveryFamilyWhileNativeIndexChanges(t *testing.T) {
	for n, schema := range syncSchemas() {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			checkPinnedReadView(t, schema, 128, false)
		})
	}
}

func checkPinnedReadView(t *testing.T, schema Rule[syncConstraint], count int, complement bool) {
	t.Helper()
	ix, err := New[syncConstraint, int](schema).Build()
	require.NoError(t, err)
	ids, rows := make([]int, count), make([][]syncConstraint, count)
	for id := range ids {
		ids[id] = id
		row := syncConstraint{a: id % 11, b: id%17 + 5, op: Operator(id % 5), missingA: id%9 == 0}
		if complement {
			row.missingA, row.missingB = id%2 == 0, id%2 != 0
		}
		rows[id] = []syncConstraint{row}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	queries := make([]syncConstraint, 20)
	for q := range queries {
		queries[q] = syncConstraint{a: q % 13, b: q % 19, op: Operator(q % 5), missingB: q%7 == 0}
	}
	want := searchSync(t, ix, queries)
	view := ix.captureReadView()
	require.Equal(t, want, searchSync(t, view, queries))
	var invalid atomic.Bool
	var reader sync.WaitGroup
	reader.Add(1)
	go func() {
		defer reader.Done()
		for range 30 {
			if view.rootMetrics != nil || view.localInspectors != nil {
				ix.localTelemetry.Store(63)
			}
			found := make([][]int, len(queries))
			view.Search(queries, found)
			for q := range want {
				if !slices.Equal(found[q], want[q]) {
					invalid.Store(true)
				}
			}
		}
	}()
	require.NoError(t, ix.Upsert(ids[:count-32], make([][]syncConstraint, count-32)))
	require.NoError(t, ix.Sync()) // Compacts slots while the old mapping is pinned.
	require.Equal(t, 32, ix.values.Len())
	require.NoError(t, ix.Upsert([]int{1000, 1001}, [][]syncConstraint{{{a: 100, b: 200}}, {{missingA: true}}}))
	require.NoError(t, ix.Sync())
	require.NoError(t, ix.Sync())
	reader.Wait()
	require.False(t, invalid.Load())
	require.Equal(t, want, searchSync(t, view, queries))
}

func TestReadViewsShareContextPoolsAndTelemetryWithOwner(t *testing.T) {
	var inspector Inspector
	ix, err := New[syncConstraint, int](Inspect(&inspector, Include(syncA))).Build()
	require.NoError(t, err)
	first := ix.captureReadView()
	observedPool := newLocalBitmapPool(first.nodes, first.localInspectors)
	ix.observedLocals.New = func() any { return observedPool }
	first.observedLocals.New = func() any { panic("read view used a private observed pool") }
	ix.localTelemetry.Store(63)
	context := first.batchContext()
	require.Same(t, observedPool, context.pool)
	require.True(t, context.observed)
	require.Equal(t, uint64(64), ix.localTelemetry.Load())
	pool := context.pool
	context.close()
	require.Nil(t, context.index)
	require.Nil(t, context.pool)
	// sync.Pool may discard an entry, including under race instrumentation.
	if retained := ix.observedLocals.Get(); retained != nil {
		require.Same(t, pool, retained)
	}
	second := ix.captureReadView()
	plainPool := newLocalBitmapPool(second.nodes)
	ix.locals.New = func() any { return plainPool }
	second.locals.New = func() any { panic("read view used a private plain pool") }
	context = second.batchContext()
	require.Same(t, plainPool, context.pool)
	require.False(t, context.observed)
	require.Equal(t, uint64(65), ix.localTelemetry.Load())
	require.Zero(t, first.localTelemetry.Load())
	require.Zero(t, second.localTelemetry.Load())
	require.Same(t, ix, first.searchOwner())
	require.Same(t, ix, second.searchOwner())
	context.close()
}
