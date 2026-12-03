package ruleix

import (
	"fmt"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
)

// Shared immutable sources model repeated native aliases during publication.
// Compare the same benchmark source at c832776 and the candidate; production
// Search and writer-hold measurements remain separate acceptance controls.
// M1 Max, Go1.27.3, GOMAXPROCS=1, three interleaved process pairs, each
// -benchtime=300ms -count=3: 1 container 389.9/12.08ns, 64 containers
// 25,402/12.10ns, all 0 B/op and 0 allocs/op. Publication/reader gates remain
// separate; see docs/interner-source-identity.md.
func BenchmarkBitmapInternerSharedSource(b *testing.B) {
	for _, containers := range []int{1, 64} {
		b.Run(fmt.Sprint(containers), func(b *testing.B) {
			source := roaring.New()
			for high := range containers {
				for low := uint32(0); low < 1<<16; low += 2 {
					source.Add(uint32(high)<<16 | low)
				}
			}
			interner := newBitmapInterner()
			interner.cacheFingerprints = true
			expected := interner.internSource(&source)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				alias := source
				if interner.internSource(&alias) != expected {
					b.Fatal("shared source identity changed")
				}
			}
		})
	}
}
