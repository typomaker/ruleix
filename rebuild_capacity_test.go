package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRebuildCapacity(t *testing.T) {
	for _, c := range [][3]int{{100, 100, 105}, {0, 100000, 105000}, {100000, 110000, 115500},
		{100000, 90000, 102900}, {100000, 101000, 106050}, {1000000, 10, 840002}} {
		first := buildStatistics{nodes: []nodeBuildStatistics{{equalityValues: uint32(c[0])}}}
		next := buildStatistics{nodes: []nodeBuildStatistics{{equalityValues: uint32(c[1])}, {equalityValues: 9}}}
		next.update(&first)
		require.Equal(t, c[2], next.nodes[0].equalityCapacity())
		require.Equal(t, uint32(9), next.nodes[1].equalityValues)
	}
}
