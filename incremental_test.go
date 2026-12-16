package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func incrementalValue(v int) (int, bool) { return v, true }

func TestIncrementalInterleaved(t *testing.T) {
	s := New[int, int](Include(incrementalValue))
	inner, outer := s.NewBuilder(), s.NewBuilder()
	for c, id := range Zip([]int{1, 2, 3, 1, 1, 4}, []int{7, 7, 7, 8, 7, 9}) {
		b := outer
		if c%2 == 1 {
			b = inner
		}
		require.NoError(t, b.Add(c, id))
	}
	require.Zero(t, s.hints.entries)
	a, err := inner.Build()
	require.NoError(t, err)
	require.Equal(t, 4, s.hints.entries)
	require.ErrorIs(t, inner.Add(1, 9), errBuildComplete)
	again, err := inner.Build()
	require.Nil(t, again)
	require.ErrorIs(t, err, errBuildComplete)
	b, err := outer.Build()
	require.NoError(t, err)
	require.Equal(t, 2, s.hints.entries)
	empty, err := s.NewBuilder().Build()
	require.NoError(t, err)
	require.Zero(t, s.hints.entries)
	query := []int{1, 2, 3, 4}
	search := func(ix *Index[int, int]) [][]int {
		dst := make([][]int, len(query))
		ix.Search(query, dst)
		return dst
	}
	require.Equal(t, [][]int{{7, 8}, nil, {7}, nil}, search(a))
	require.Equal(t, [][]int{nil, {7}, nil, {9}}, search(b))
	require.Equal(t, make([][]int, 4), search(empty))
}

func TestIncrementalFailures(t *testing.T) {
	op := func(v int) (Operator, bool) { return OperatorEQ, v >= 0 }
	s := New[int, int](CompareBy(incrementalValue, op, cmp.Compare[int]))
	_, err := s.Build(Zip([]int{1, 2}, []int{1, 2}))
	require.NoError(t, err)
	b := s.NewBuilder()
	require.NoError(t, b.Add(1, 1))
	first := b.Add(-1, 2)
	require.EqualError(t, first, "ruleix: entry 1: ruleix: CompareBy operator is nil")
	require.Same(t, first, b.Add(2, 2))
	ix, err := b.Build()
	require.Nil(t, ix)
	require.Same(t, first, err)
	require.Equal(t, 2, s.hints.entries)
	_, err = s.Build(func(yield func(int, int) bool) {
		require.False(t, yield(-1, 1))
	})
	require.Error(t, err)
	_, err = s.Build(nil)
	require.EqualError(t, err, "ruleix: nil entry sequence")
	bad := New[int, int](Lossy(Include(incrementalValue)))
	_, err = bad.Build(func(func(int, int) bool) { t.Fatal("read input before validating schema") })
	require.Error(t, err)
	b = bad.NewBuilder()
	first = b.Add(1, 1)
	require.Error(t, first)
	_, err = b.Build()
	require.Same(t, first, err)

	var inspector Inspector
	r := Inspect(&inspector, Include(incrementalValue))
	b = New[int, int](All(r, r)).NewBuilder()
	require.NoError(t, b.Add(1, 1))
	_, err = b.Build()
	require.EqualError(t, err, "ruleix: one Inspector cannot inspect multiple rules")
	require.Same(t, err, b.Add(2, 2))
	require.False(t, inspector.Snapshot().Bound())
}

func TestIncrementalRules(t *testing.T) {
	get, compare := incrementalValue, cmp.Compare[int]
	rules := map[string]Rule[int]{
		"include": Include(get), "exclude": Exclude(get),
		"gt": Greater(get, compare), "gte": GreaterOrEqual(get, compare),
		"lt": Less(get, compare), "lte": LessOrEqual(get, compare),
		"between": Between(get, get, compare),
		"compare": CompareBy(get, func(v int) (Operator, bool) { return Operator(v % 5), true }, compare),
		"geo": WithinRadiusBy(func(v int) (GeoPoint, bool) { return GeoPoint{Lat: float64(v % 90)}, true },
			func(int) (float64, bool) { return 100, true }),
		"all":   All(Include(get), GreaterOrEqual(get, compare)),
		"lossy": Lossy(Include(get), MemoryLimit(128*1024)),
	}
	for name, rule := range rules {
		t.Run(name, func(t *testing.T) {
			entries := func(yield func(int, int) bool) {
				for i := range 4096 {
					if !yield(i, i%3072) {
						return
					}
				}
			}
			expected, err := New[int, int](rule).Build(entries)
			require.NoError(t, err)
			queries := []int{0, 3, 2048, 4095, 4096}
			want := make([][]int, len(queries))
			expected.Search(queries, want)
			for _, size := range []int{0, 1, 4096, 1000000} {
				s := New[int, int](rule)
				for range 2 {
					b := s.NewBuilder(WithExpectedRows(size))
					for c, id := range entries {
						require.NoError(t, b.Add(c, id))
					}
					actual, err := b.Build()
					require.NoError(t, err)
					got := make([][]int, len(queries))
					actual.Search(queries, got)
					require.Equal(t, want, got, "expected rows %d", size)
				}
			}
		})
	}
}

func TestIncrementalPressureError(t *testing.T) {
	s := New[int, int](Lossy(Include(incrementalValue), MemoryLimit(2048)))
	b := s.NewBuilder()
	for i := range lossyBuildPressureInterval - 1 {
		require.NoError(t, b.Add(i, i%3072))
	}
	first := b.Add(lossyBuildPressureInterval-1, 1023)
	require.ErrorContains(t, first, "cannot fit the memory limit")
	ix, err := b.Build()
	require.Nil(t, ix)
	require.Same(t, first, err)
	require.Zero(t, s.hints.entries)
}

func TestIncrementalLargeRebuild(t *testing.T) {
	s := New[int, int](Include(incrementalValue))
	s.hints.uniqueIDs = 65536
	b := s.NewBuilder()
	require.Nil(t, b.table)
	require.Equal(t, capacityHint(65536), b.reservation)
	for _, id := range []int{9, 7, 9} {
		require.NoError(t, b.Add(1, id))
	}
	ix, err := b.Build()
	require.NoError(t, err)
	require.Equal(t, []int{9, 7}, ix.values)
}
