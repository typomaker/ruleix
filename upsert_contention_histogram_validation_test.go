package ruleix_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestContentionHistogramBoundsAndMerge(t *testing.T) {
	for _, ns := range []int64{1, 31, 63, 64, 100, 1000, 1000000, 2000000000} {
		var histogram contentionHistogram
		histogram.add(time.Duration(ns))
		upper := histogram.percentile(1)
		require.GreaterOrEqual(t, upper, float64(ns))
		require.LessOrEqual(t, upper, float64(ns)*1.03125+1)
		require.Equal(t, ns, histogram.maximum)
	}
	var left, right contentionHistogram
	left.add(time.Nanosecond)
	right.add(20 * time.Microsecond)
	right.add(20*time.Microsecond + 1)
	left.merge(&right)
	require.Equal(t, uint64(3), left.count)
	require.Equal(t, uint64(1), left.slow)
	require.GreaterOrEqual(t, left.percentile(.99), float64(20*time.Microsecond+1))
	require.Equal(t, float64(1), left.percentile(.01))
}
