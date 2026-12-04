package ruleix

import (
	"fmt"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestAppendWideBitmapValuesPreservesPrefixAndOrder(t *testing.T) {
	for _, count := range []int{0, 1, 64, 4095, 4096, 5000} {
		for _, spare := range []int{0, 20, 300, 6000} {
			t.Run(fmt.Sprintf("%d/%d", count, spare), func(t *testing.T) {
				values := make([][2]int, count*2)
				bits := roaring.New()
				prefix := [2]int{-1, -2}
				want := [][2]int{prefix}
				for i := range count {
					values[i*2] = [2]int{i, i + 100}
					bits.Add(uint32(i * 2))
					want = append(want, values[i*2])
				}
				dst := make([][2]int, 1, 1+spare)
				dst[0] = prefix
				storage := versionedVectorFrom(values).searchValues()
				require.Equal(t, want, appendBitmapValues(bits, &storage, dst))
				require.Equal(t, uint64(count), bits.GetCardinality())
			})
		}
	}
}
