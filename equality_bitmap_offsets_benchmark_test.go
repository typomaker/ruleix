package ruleix

import (
	"fmt"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
)

// Isolate compilation over inline-only dictionaries. The same source runs at
// the parent and candidate, excluding data construction from the timer.
// Publication and normal Search remain separate acceptance measurements.
// M1 Max/Go1.27.3/GOMAXPROCS=1, 3 paired processes, 300ms x count3:
// 1M values 24,922,278/641.3ns, 111,838,192/1,216 B/op, 8,206/14 allocs.
// See docs/equality-bitmap-directory.md for all sizes and production controls.
func BenchmarkEqualityInlineMetadata(b *testing.B) {
	for _, size := range []int{1000, 100000, 1000000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			get := func(v int) (int, bool) { return v, true }
			left := &eqRule[int, int, int]{get: get, values: newEqualityIndex[int](size), wildcard: roaring.New()}
			right := &eqRule[int, int, int]{get: get, values: newEqualityIndex[int](size), wildcard: roaring.New()}
			for n := range size {
				left.values.add(n, uint32(n))
				right.values.add(n, uint32(n))
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				root := &allRule[int]{children: []Rule[int]{left, right}}
				interner := newBitmapInterner()
				internRuleWith(interner, root)
				compileAllEqualityClasses[int](root)
				left.prepareSearch()
				right.prepareSearch()
			}
		})
	}
}
