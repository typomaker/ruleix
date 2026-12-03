package ruleix

import (
	"cmp"
	"sync"
	"testing"
	"time"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestPostingPreparationPreservesPublishedNativeContents(t *testing.T) {
	schemas := append(syncSchemas(), Lossy(All(Include(syncA), Between(syncA, syncB, cmp.Compare[int]),
		CompareBy(syncA, syncOp, cmp.Compare[int])), MemoryLimit(12000)))
	for _, schema := range schemas {
		ix, err := New[syncConstraint, int](schema).Build()
		require.NoError(t, err)
		ids, rows := make([]int, 1024), make([][]syncConstraint, 1024)
		for i := range ids {
			ids[i] = i
			rows[i] = []syncConstraint{{a: i % 23, b: i + 2000, op: Operator(i % 5)},
				{a: i % 31, b: i + 4000, op: Operator((i + 1) % 5), missingA: i%7 == 0}}
		}
		require.NoError(t, ix.Upsert(ids, rows))
		queries := []syncConstraint{{a: 1, b: 2001}, {a: 7, b: 2100}, {missingA: true}}
		before := searchSync(t, ix, queries)
		columns, err := buildMembershipColumns(ix.writeRoot, ix.postingOwners)
		require.NoError(t, err)
		m := &indexMutation[syncConstraint]{removed: roaring.BitmapOf(1, 7, 100),
			added: []mutationEntry[syncConstraint]{{value: syncConstraint{a: 50000, b: 60000}, id: 1}},
			seen:  make(map[Rule[syncConstraint]]Rule[syncConstraint])}
		m.prepare(ix.writeRoot)
		require.Equal(t, before, searchSync(t, ix, queries))
		after, err := buildMembershipColumns(ix.writeRoot, ix.postingOwners)
		require.NoError(t, err)
		for key, column := range columns {
			actual := after[key]
			for _, slot := range ids {
				require.Equal(t, column.appendSlot(nil, uint32(slot)), actual.appendSlot(nil, uint32(slot)))
			}
		}
		m.rollback()
		require.Equal(t, before, searchSync(t, ix, queries))
	}
}

func TestPostingPreparationGetterDoesNotBlockSearch(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	getter := func(value syncConstraint) (int, bool) {
		if value.b == 9999 {
			once.Do(func() { close(entered); <-release })
		}
		return value.a, true
	}
	// Include.validate does not invoke its getter. The pause therefore occurs
	// in actual posting preparation, rather than in source-only validation.
	ix, err := New[syncConstraint, int](Include(getter)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 7}}}))
	done := make(chan error, 1)
	go func() { done <- ix.Upsert([]int{1}, [][]syncConstraint{{{a: 9, b: 9999}}}) }()
	released := false
	defer func() {
		if !released {
			close(release)
		}
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("Upsert did not reach posting preparation")
	}
	searchDone := make(chan [][]int, 1)
	go func() {
		found := [][]int{nil}
		ix.Search([]syncConstraint{{a: 7}}, found)
		searchDone <- found
	}()
	select {
	case found := <-searchDone:
		require.Equal(t, [][]int{{1}}, found)
	case <-time.After(2 * time.Second):
		t.Fatal("Search blocked on detached posting preparation")
	}
	close(release)
	released = true
	require.NoError(t, <-done)
	require.Equal(t, [][]int{{1}}, searchSync(t, ix, []syncConstraint{{a: 9}}))
}
