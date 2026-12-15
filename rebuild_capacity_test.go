package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRebuildCapacity(t *testing.T) {
	for _, c := range [][3]int{{100, 100, 105},
		{0, 100000, 105000},
		{100000, 100000, 105000},
		{100000, 110000, 121100},
		{100000, 90000, 94500},
		{5, 100000, 125000},
		{100000, 101000, 106050}} {
		n := nodeBuildStatistics{previousEquality: uint32(c[0]), equalityValues: uint32(c[1])}
		require.Equal(t, c[2], n.equalityCapacity())
	}
	first := buildStatistics{nodes: []nodeBuildStatistics{{equalityValues: 100000}}}
	next := buildStatistics{nodes: []nodeBuildStatistics{{equalityValues: 110000},
		{equalityValues: 9}}}
	next.rememberEquality(&first)
	require.Equal(t, 121100, next.nodes[0].equalityCapacity())
	require.Zero(t, next.nodes[1].previousEquality)
}
