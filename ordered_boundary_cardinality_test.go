package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOrderedBoundaryCountRepresentations(t *testing.T) {
	for _, kind := range []string{"bitmap", "native-prefix", "native-no-prefix"} {
		t.Run(kind, func(t *testing.T) {
			index := newOrderedIndex(cmp.Compare[int])
			for key := range 64 {
				for duplicate := range 2 {
					index.insert(key, uint32(key*2+duplicate))
				}
			}
			index.prepareSearch()
			if kind != "bitmap" {
				index.packNativeBlock(0, 128, 128, kind == "native-prefix")
			}
			for value := -1; value <= 65; value++ {
				for _, ascending := range []bool{false, true} {
					for _, inclusive := range []bool{false, true} {
						want := countBoundaryOracle(value, ascending, inclusive)
						require.Equal(t, want, index.estimateCardinality(value, ascending, inclusive),
							"query %d ascending %t inclusive %t", value, ascending, inclusive)
					}
				}
			}
		})
	}
}

func countBoundaryOracle(value int, ascending, inclusive bool) uint64 {
	var want uint64
	for key := range 64 {
		matches := key < value || inclusive && key == value
		if ascending {
			matches = key > value || inclusive && key == value
		}
		if matches {
			want += 2
		}
	}
	return want
}
