package ruleix

import (
	"cmp"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAtomicSearchPinsOneBatchWithoutBlockingPublication(t *testing.T) {
	entered, resume := make(chan struct{}), make(chan struct{})
	var paused atomic.Bool
	getter := func(value syncConstraint) (int, bool) {
		if value.op == Operator(99) && paused.CompareAndSwap(false, true) {
			close(entered)
			<-resume
		}
		return value.a, true
	}
	ix, err := New[syncConstraint, int](Include(getter)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1, 2}, [][]syncConstraint{{{a: 1}}, {{a: 2}}}))
	before := ix.published.Load()
	require.NotNil(t, before)
	found := make([][]int, 2)
	searchDone := make(chan struct{})
	go func() {
		ix.Search([]syncConstraint{{a: 1, op: Operator(99)}, {a: 2, op: Operator(99)}}, found)
		close(searchDone)
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		close(resume)
		<-searchDone
		t.Fatal("Search did not enter the query getter")
	}
	writeDone := make(chan error, 1)
	go func() {
		writeDone <- ix.Upsert([]int{1, 2}, [][]syncConstraint{{{a: 11}}, {{a: 12}}})
	}()
	var writeErr error
	select {
	case writeErr = <-writeDone:
	case <-time.After(2 * time.Second):
		close(resume)
		<-searchDone
		<-writeDone
		t.Fatal("publication waited for a paused Search")
	}
	after := ix.published.Load()
	close(resume)
	<-searchDone
	require.NoError(t, writeErr)
	require.NotSame(t, before, after)
	require.Same(t, before, before.currentReadView())
	require.Equal(t, [][]int{{1}, {2}}, found)
	require.Equal(t, [][]int{nil, nil}, searchSync(t, ix, []syncConstraint{{a: 1}, {a: 2}}))
}

func TestFailedUpsertKeepsPublishedVersionAndGeneration(t *testing.T) {
	ix, err := New[syncConstraint, int](CompareBy(syncA, syncOp, cmp.Compare[int])).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 4, op: OperatorGTE}}}))
	before, generation := ix.published.Load(), ix.syncedGeneration
	want := searchSync(t, ix, []syncConstraint{{a: 10}})
	require.Error(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 100, op: Operator(99)}}}))
	require.Same(t, before, ix.published.Load())
	require.Equal(t, generation, ix.syncedGeneration)
	require.Equal(t, want, searchSync(t, ix, []syncConstraint{{a: 10}}))
}
