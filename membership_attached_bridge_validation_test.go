package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAttachedMembershipCensusMatchesNativeMultiplicity(t *testing.T) {
	ix, err := New[syncConstraint, int](All(Include(syncA), Between(syncA, syncB, cmp.Compare[int]),
		CompareBy(syncA, syncOp, cmp.Compare[int]))).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1, 2}, [][]syncConstraint{
		{{a: 1, b: 20}, {a: 2, b: 21}}, {{a: 2, b: 30}, {missingA: true, b: 40}},
	}))
	stats := ix.TestAttachedMembershipCensus()
	require.EqualValues(t, 1, stats["codec-available"])
	require.Equal(t, ix.TestResourceCensus().ConcreteMemberships, stats["codec-memberships"])
	require.LessOrEqual(t, stats["codec-payload-B"], stats["codec-capacity-B"])
	require.NotZero(t, stats["codec-unique-pages"])
}
