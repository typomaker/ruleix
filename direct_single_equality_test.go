package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDirectEqualitySkipsUnusedContextAndCallsGetterOnce(t *testing.T) {
	calls := 0
	ix, err := New[int, int](Include(func(value int) (int, bool) {
		calls++
		return value, true
	})).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 14), make([][]int, 14)
	for i := range ids {
		ids[i], rows[i] = i+1, []int{10}
	}
	rows[13] = []int{20}
	require.NoError(t, ix.Upsert(ids, rows))
	ix.locals.New = func() any { panic("unexpected request context") }
	ix.observedLocals.New = ix.locals.New
	for _, query := range []int{10, 20, 99} {
		calls = 0
		found := [][]int{{100}}
		matched := ix.Search([]int{query}, found)
		require.Equal(t, 1, calls)
		want := []int{100}
		switch query {
		case 10:
			want = append(want, ids[:13]...)
		case 20:
			want = append(want, 14)
		}
		require.Equal(t, want, found[0])
		require.Equal(t, query != 99, matched)
	}
}

func TestDirectEqualityBitmapBorrowsContextWithoutRepeatingGetter(t *testing.T) {
	calls := 0
	ix, err := New[int, int](Include(func(value int) (int, bool) {
		calls++
		return value, true
	})).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 64), make([][]int, 64)
	for i := range ids {
		ids[i], rows[i] = i+1, []int{10}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	contexts := 0
	ix.locals.New = func() any {
		contexts++
		return newLocalBitmapPool(ix.nodes)
	}
	calls = 0
	found := make([][]int, 1)
	require.True(t, ix.Search([]int{10}, found))
	require.Equal(t, ids, found[0])
	require.Equal(t, 1, calls)
	require.Equal(t, 1, contexts)
}

func TestDirectEqualityPinsVersionAcrossGetterUpdate(t *testing.T) {
	var ix *Index[int, int]
	update := false
	getter := func(value int) (int, bool) {
		if update {
			update = false
			require.NoError(t, ix.Upsert([]int{1, 2}, [][]int{nil, {10}}))
		}
		return value, true
	}
	var err error
	ix, err = New[int, int](Include(getter)).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1}, [][]int{{10}}))
	update = true
	found := make([][]int, 1)
	require.True(t, ix.Search([]int{10}, found))
	require.Equal(t, []int{1}, found[0])
	found[0] = nil
	require.True(t, ix.Search([]int{10}, found))
	require.Equal(t, []int{2}, found[0])
}
