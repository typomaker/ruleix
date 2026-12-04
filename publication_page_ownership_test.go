package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPublicationFreezesFinalHandlesAndNoopSyncSharesRecordPages(t *testing.T) {
	for _, combined := range []bool{false, true} {
		schema := Include(syncA)
		if combined {
			schema = All(schema, Include(syncB))
		}
		ix, err := New[syncConstraint, int](schema).Build()
		require.NoError(t, err)
		ids, rows := make([]int, 1024), make([][]syncConstraint, 1024)
		for id := range ids {
			ids[id] = id
			rows[id] = []syncConstraint{{a: id % 16, b: id % 16}}
		}
		require.NoError(t, ix.Upsert(ids, rows))
		before := checkFinalPublishedRecordPages(t, ix)
		require.NoError(t, ix.Sync())
		after := checkFinalPublishedRecordPages(t, ix)
		require.Equal(t, len(before), len(after))
		for n := range before {
			require.Same(t, before[n], after[n], "unchanged source/class bindings must not edit a frozen page")
		}
	}
}

func checkFinalPublishedRecordPages(t *testing.T, ix *Index[syncConstraint, int]) []*vectorNode[equalitySet] {
	t.Helper()
	native, read := []Rule[syncConstraint]{ix.writeRoot}, []Rule[syncConstraint]{ix.published.Load().root}
	if all, ok := ix.writeRoot.(*allRule[syncConstraint]); ok {
		native = all.children
		read = ix.published.Load().root.(*allRule[syncConstraint]).children
	}
	roots := make([]*vectorNode[equalitySet], len(native))
	for n, rule := range native {
		writer := rule.(*eqRule[syncConstraint, int, int])
		reader := read[n].(*eqRule[syncConstraint, int, int])
		require.Nil(t, writer.values.sets.editor, "handle installation must precede the publication freeze")
		require.Nil(t, writer.values.offsets.editor)
		require.NotZero(t, writer.values.get(1).handle)
		require.Equal(t, writer.values.get(1).handle, reader.values.get(1).handle)
		require.Same(t, writer.values.sets.frozen.root, reader.values.sets.frozen.root)
		roots[n] = writer.values.sets.frozen.root
	}
	return roots
}
