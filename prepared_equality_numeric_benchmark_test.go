package ruleix

import (
	"fmt"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
)

// Three pairs at 1K/100K/1M keys: 10501/840842/10283413ns before versus
// 216.0/226.6/209.2ns numeric preparation; 192/136 B and 5/3 allocs per op.
// M1 Max, Go1.27.3, GOMAXPROCS=1, -benchtime=200ms, -benchmem.
// One removal from a two-member posting; see docs/equality-numeric-preparation.md.
func BenchmarkSelectedEqualityPreparation(b *testing.B) {
	for _, size := range []int{1000, 100000, 1000000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			index := newEqualityIndex[int](size)
			for key := range size {
				index.add(key, uint32(key))
				index.add(key, uint32(key+size))
			}
			offset, _ := equalityMutationOffset(&index, size-1)
			selected := map[uint32]struct{}{offset: {}}
			removed := roaring.BitmapOf(uint32(size - 1))
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				plan := planSelectedEqualityMutation(&index, removed, nil, nil, selected)
				if len(plan.entries) != 1 {
					b.Fatal("expected one changed posting")
				}
			}
		})
	}
}
