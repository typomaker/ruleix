package ruleix

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestInverseProjectionDoesNotHoldSearchLock(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	getter := func(c syncConstraint) (int, bool) {
		if c.b == 9999 && calls.Add(1) == 2 {
			close(entered)
			<-release
		}
		return c.a, true
	}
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
	case <-time.After(5 * time.Second):
		t.Fatal("inverse projection was not reached")
	}
	searched := make(chan [][]int, 1)
	go func() {
		found := make([][]int, 2)
		ix.Search([]syncConstraint{{a: 7}, {a: 9}}, found)
		searched <- found
	}()
	select {
	case found := <-searched:
		require.Equal(t, [][]int{nil, {1}}, found)
	case <-time.After(5 * time.Second):
		t.Fatal("Search waited for writer-only inverse maintenance")
	}
	close(release)
	released = true
	require.NoError(t, <-done)
}

func TestPanickingInverseGetterCannotLeaveStaleAcceleration(t *testing.T) {
	var calls atomic.Int32
	getter := func(c syncConstraint) (int, bool) {
		if c.b == 9999 && calls.Add(1) == 2 {
			panic("projection failure")
		}
		return c.a, true
	}
	ix, err := New[syncConstraint, int](Include(getter)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1, 2}, [][]syncConstraint{{{a: 7}}, {{a: 7}}}))
	require.PanicsWithValue(t, "projection failure", func() {
		_ = ix.Upsert([]int{1}, [][]syncConstraint{{{a: 9, b: 9999}}})
	})
	require.Nil(t, ix.inverseColumns)
	require.NoError(t, ix.Upsert([]int{1}, [][]syncConstraint{{{a: 11}}}))
	require.Equal(t, [][]int{{2}, nil, {1}}, searchSync(t, ix, []syncConstraint{{a: 7}, {a: 9}, {a: 11}}))
}

func TestInverseBootstrapReadsLargePostingsAlongsideSearch(t *testing.T) {
	ix, err := New[syncConstraint, int](All(Include(syncA), Include(syncB))).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 8192), make([][]syncConstraint, 8192)
	for i := range ids {
		ids[i], rows[i] = i, []syncConstraint{{a: i % 4, b: i % 7}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	queries := []syncConstraint{{a: 2, b: 3}}
	expected := searchSync(t, ix, queries)
	ix.inverseColumns = nil
	stop, ready, done := make(chan struct{}), make(chan struct{}, 3), make(chan struct{}, 3)
	var incorrect atomic.Bool
	for range 3 {
		go func() {
			defer func() { done <- struct{}{} }()
			found := make([][]int, 1)
			ix.Search(queries, found)
			ready <- struct{}{}
			for {
				select {
				case <-stop:
					return
				default:
				}
				found[0] = found[0][:0]
				ix.Search(queries, found)
				if !slices.Equal(expected[0], found[0]) {
					incorrect.Store(true)
					return
				}
			}
		}()
	}
	var once sync.Once
	finish := func() {
		once.Do(func() {
			close(stop)
			for range 3 {
				<-done
			}
		})
	}
	defer finish()
	for range 3 {
		<-ready
	}
	require.NoError(t, ix.Upsert(ids[:16], rows[:16]))
	finish()
	require.False(t, incorrect.Load())
	checkAttachedInverse(t, ix, len(ids)+3)
}
