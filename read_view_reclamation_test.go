package ruleix

import (
	"runtime"
	"testing"
	"weak"

	"github.com/stretchr/testify/require"
)

func readViewPoolProbe(t *testing.T, ix *Index[syncConstraint, int]) (
	weak.Pointer[allRule[syncConstraint]], weak.Pointer[eqRule[syncConstraint, int, int]], *bitmapPool,
) {
	t.Helper()
	view := ix.captureReadView()
	root := view.root.(*allRule[syncConstraint])
	leaf := root.children[0].(*eqRule[syncConstraint, int, int])
	context := view.batchContext()
	pool := context.pool
	var found []int
	for range 20 {
		found = found[:0]
		view.search(syncConstraint{a: 1, b: 1}, &found, pool)
	}
	context.close()
	return weak.Make(root), weak.Make(leaf), pool
}

func TestClosedReadViewContextsDoNotRetainOldCompiledGraph(t *testing.T) {
	ix, err := New[syncConstraint, int](All(Include(syncA), Include(syncB))).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 128), make([][]syncConstraint, 128)
	for id := range ids {
		ids[id] = id
		rows[id] = []syncConstraint{{a: id % 7, b: id % 9}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	oldRoot, oldLeaf, pool := readViewPoolProbe(t, ix)
	require.NotNil(t, pool)
	runtime.GC()
	require.Nil(t, oldRoot.Value())
	require.Nil(t, oldLeaf.Value())
	// Keep the actual recycled context and its owner strongly alive: clearing
	// sync.Pool during GC cannot hide a retained rule pointer inside the context.
	runtime.KeepAlive(pool)
	runtime.KeepAlive(ix)
}
