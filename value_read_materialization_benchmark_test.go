package ruleix

import (
	"fmt"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
)

// Isolate small-result decoding from rule execution. Compare the pooled
// ManyIterator path with Iterate over the same immutable pages and array
// containers. Use GOMAXPROCS=1, -benchtime=1s, benchmem, interleaved leaves.
// Grouped 500ms x3 local medians, pooled/Iterate: 4 IDs 28.75/21.39ns,
// 16 IDs 44.04/61.07ns, 64 IDs 105.4/223.7ns, 256 IDs 359.1/854.1ns.
// Both are zero-allocation below4096; pooled4096 is zero, other path2allocs.
// This diagnostic is not an interleaved public regression result; see
// docs/atomic-dictionary-search.md and its materialization component evidence.
func BenchmarkReadPageMaterialization(b *testing.B) {
	var writer versionedVector[[16]byte]
	for n := range 8192 {
		var id [16]byte
		id[0], id[1] = byte(n), byte(n>>8)
		writer.append(id)
	}
	values := writer.freezeForReads().searchValues()
	for _, size := range []int{4, 16, 64, 256, 1024, 4096} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			bits := roaring.New()
			for n := range size {
				bits.Add(uint32(2 * n))
			}
			for _, mode := range []string{"pooled", "iterate"} {
				b.Run(mode, func(b *testing.B) {
					benchmarkReadPageMode(b, &values, bits, size, mode)
				})
			}
		})
	}
}

func benchmarkReadPageMode(
	b *testing.B, values *searchValues[[16]byte], bits *roaring.Bitmap, size int, mode string,
) {
	result := make([][16]byte, 0, size)
	pool := &bitmapPool{local: make([]localNodeCache, 1)}
	appendPoolBitmapValues(bits, values, result, pool)
	b.ReportAllocs()
	if mode == "pooled" {
		for b.Loop() {
			result = appendPoolBitmapValues(bits, values, result[:0], pool)
		}
	} else {
		for b.Loop() {
			result = appendReadPageValues(bits, values.readPages, result[:0])
		}
	}
	if len(result) != size || result[size-1] != values.get(uint32(2*(size-1))) {
		b.Fatal("materialization returned an incorrect result")
	}
}
