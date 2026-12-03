package ruleix

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func buildEqualityReplacementFixture(b *testing.B, size int) *Index[int, int] {
	b.Helper()
	ix, err := New[int, int](Include(func(value int) (int, bool) { return value, true })).Build()
	if err != nil {
		b.Fatal(err)
	}
	ids, values, rows := make([]int, size), make([]int, size), make([][]int, size)
	for n := range size {
		ids[n], values[n] = n, n
		rows[n] = values[n : n+1]
	}
	if err = ix.Upsert(ids, rows); err != nil {
		b.Fatal(err)
	}
	return ix
}

// Exercise real key retirement, packing and insertion in a large inline-only
// dictionary. The first replacement packs a tail survivor; later writes replace
// the same ID at the tail. Construction and final correctness checks are untimed.
// M1 Max/Go1.27.3/GOMAXPROCS=4, 3 interleaved pairs, 20x/size, parent1b836f3:
// 100k: total4.681/1.800ms, mean hold2893.217/11.015us, 102062/35927B136/100alloc.
// 1M: total63.765/21.120ms, mean hold42375.790/27.934us, 569135/37239B450/156alloc.
// 5M: total345.528/100.261ms, mean hold245080.337/39.585us, 2606775/43087B1801/400alloc.
// Frozen source and complete scope are in docs/equality-handle-deltas.md.
// Diagnostic binaries optionally report mean publication hold; this metric is
// distinct from total Upsert and carries no concurrent-reader latency claim.
func BenchmarkEqualityKeyReplacement(b *testing.B) {
	for _, size := range []int{100000, 1000000, 5000000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			ix := buildEqualityReplacementFixture(b, size)
			runtime.GC()
			ids, values := []int{0}, [][]int{{size}}
			probe, measured := any(ix).(interface {
				TestPublicationDurations() (time.Duration, time.Duration)
			})
			var before time.Duration
			if measured {
				_, before = probe.TestPublicationDurations()
			}
			b.ReportAllocs()
			b.ResetTimer()
			for n := range b.N {
				values[0][0] = size + n%2
				if err := ix.Upsert(ids, values); err != nil {
					b.Fatal(err)
				}
			}
			b.StopTimer()
			if measured {
				_, after := probe.TestPublicationDurations()
				b.ReportMetric(float64(after-before)/float64(b.N), "hold-ns/op")
			}
			found := make([][]int, 2)
			if !ix.Search([]int{values[0][0], 1}, found) ||
				len(found[0]) != 1 || found[0][0] != 0 || len(found[1]) != 1 || found[1][0] != 1 {
				b.Fatal("replacement changed Search results")
			}
		})
	}
}
