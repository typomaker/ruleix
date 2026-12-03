package ruleix

import (
	"cmp"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWriterValidationAllowsSearchAndSerializesOtherWriters(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	secondEntered := make(chan struct{})
	var firstOnce, secondOnce sync.Once
	operator := func(value syncConstraint) (Operator, bool) {
		if value.b == 1 {
			firstOnce.Do(func() { close(entered); <-release })
		}
		if value.b == 2 {
			secondOnce.Do(func() { close(secondEntered) })
		}
		return value.op, true
	}
	ix, err := New[syncConstraint, int](CompareBy(syncA, operator, cmp.Compare[int])).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{0}, [][]syncConstraint{{{a: 5, op: OperatorGTE}}}))
	firstDone := make(chan error, 1)
	go func() { firstDone <- ix.Upsert([]int{1}, [][]syncConstraint{{{a: 10, b: 1, op: OperatorGTE}}}) }()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("writer did not reach validation")
	}
	var released bool
	defer func() {
		if !released {
			close(release)
		}
	}()
	searchDone := make(chan [][]int, 1)
	go func() {
		found := [][]int{nil}
		ix.Search([]syncConstraint{{a: 20}}, found)
		searchDone <- found
	}()
	select {
	case found := <-searchDone:
		require.Equal(t, [][]int{{0}}, found)
	case <-time.After(2 * time.Second):
		t.Fatal("Search blocked on source-only validation")
	}
	secondDone := make(chan error, 1)
	go func() { secondDone <- ix.Upsert([]int{2}, [][]syncConstraint{{{a: 15, b: 2, op: OperatorGTE}}}) }()
	select {
	case <-secondEntered:
		t.Fatal("second writer entered while first owns preparation")
	case <-time.After(20 * time.Millisecond):
	}
	syncDone := make(chan error, 1)
	go func() { syncDone <- ix.Sync() }()
	select {
	case <-syncDone:
		t.Fatal("Sync bypassed writer preparation")
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	released = true
	for _, done := range []chan error{firstDone, secondDone, syncDone} {
		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(2 * time.Second):
			t.Fatal("writer did not finish")
		}
	}
	<-secondEntered
	found := [][]int{nil}
	ix.Search([]syncConstraint{{a: 20}}, found)
	require.Equal(t, [][]int{{0, 1, 2}}, found)
	checkMutablePostingDirectories(t, ix)
}
