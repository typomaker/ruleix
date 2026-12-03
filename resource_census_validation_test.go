package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResourceCensusCountsLogicalMemberships(t *testing.T) {
	type value struct {
		key     int
		present bool
	}
	ix, err := New[value, int](Include(func(v value) (int, bool) { return v.key, v.present })).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{10, 20}, [][]value{
		{{1, true}, {1, true}, {2, true}, {0, false}}, {{1, true}},
	}))
	s := ix.TestResourceCensus()
	require.Equal(t, uint64(2), s.LiveIDs)
	require.Equal(t, uint64(2), s.Components)
	require.Equal(t, uint64(2), s.Postings)
	require.Equal(t, uint64(3), s.ConcreteMemberships)
	require.Equal(t, uint64(3), s.PackedHandleBits)
	require.Equal(t, uint64(1), s.WildcardMemberships)
	require.NoError(t, ix.Upsert([]int{10}, [][]value{nil}))
	s = ix.TestResourceCensus()
	require.Equal(t, uint64(1), s.ConcreteMemberships)
	require.Zero(t, s.WildcardMemberships)
}

func TestResourceCensusIncludesPackedBounds(t *testing.T) {
	type value struct {
		lower, upper int
		present      bool
	}
	ix, err := New[value, int](Between(
		func(v value) (int, bool) { return v.lower, v.present },
		func(v value) (int, bool) { return v.upper, v.present }, cmp.Compare[int],
	)).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 129), make([][]value, 129)
	for i := range ids {
		ids[i] = i
		rows[i] = []value{{i, i + 1000, i != 128}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	s := ix.TestResourceCensus()
	require.Equal(t, uint64(256), s.Postings)
	require.Equal(t, uint64(256), s.ConcreteMemberships)
	require.Equal(t, uint64(1792), s.PackedHandleBits)
	require.Equal(t, uint64(2), s.WildcardMemberships)
}
