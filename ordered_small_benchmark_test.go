package ruleix

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"testing"
)

type orderedSmallFixture struct {
	value int
	op    Operator
}

func orderedSmallSchema(compareBy bool) Rule[orderedSmallFixture] {
	get := func(v orderedSmallFixture) (int, bool) { return v.value, true }
	if compareBy {
		return CompareBy(get, func(v orderedSmallFixture) (Operator, bool) { return v.op, true }, cmp.Compare[int])
	}
	return GreaterOrEqual(get, cmp.Compare[int])
}

// Apple M1 Max, Go 1.27.3, GOMAXPROCS=1, ca9231c/0ad967a, three interleaved samples:
// EQ-eight: 221.2/181.0 ns, 0/0 allocs (1M calls); range-eight: 120.97/110.29 us,
// 11/7 allocs (4096 identical queries). Native packing retains about 25% less heap.
// Exact checkpoints, profiles and limits: docs/native-ordered-search.md.
func BenchmarkOrderedSmall(b *testing.B) {
	for _, compareBy := range []bool{false, true} {
		for _, count := range []int{1, 8, 32, 128} {
			b.Run(fmt.Sprintf("CompareBy=%t/Slots=%d", compareBy, count), func(b *testing.B) {
				const keys = 4096
				rows := make([]orderedSmallFixture, keys*count)
				ids := make([]int, len(rows))
				for i := range rows {
					rows[i] = orderedSmallFixture{value: i / count, op: OperatorEQ}
					ids[i] = i
				}
				build := func() *Index[orderedSmallFixture, int] {
					ix, err := New[orderedSmallFixture, int](orderedSmallSchema(compareBy)).Build(Zip(rows, ids))
					if err != nil {
						b.Fatal(err)
					}
					return ix
				}
				b.Run("Build", func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						runtime.KeepAlive(build())
					}
				})
				ix := build()
				b.Run("Search", func(b *testing.B) {
					q := []orderedSmallFixture{{value: keys / 2, op: OperatorEQ}}
					out := [][]int{make([]int, 0, len(rows))}
					b.ReportAllocs()
					b.ResetTimer()
					for i := range b.N {
						q[0].value = (i * 17) % keys
						out[0] = out[0][:0]
						ix.Search(q, out)
					}
				})
				b.Run("Retained", func(b *testing.B) {
					runtime.GC()
					var a, c runtime.MemStats
					runtime.ReadMemStats(&a)
					indexes := make([]*Index[orderedSmallFixture, int], b.N)
					b.ResetTimer()
					for i := range indexes {
						indexes[i] = build()
					}
					b.StopTimer()
					runtime.GC()
					runtime.ReadMemStats(&c)
					b.ReportMetric(float64(int64(c.HeapAlloc)-int64(a.HeapAlloc))/float64(b.N), "retained-B/op")
					writeOrderedSmallHeap(b)
					runtime.KeepAlive(indexes)
				})
			})
		}
	}
}

func writeOrderedSmallHeap(b *testing.B) {
	if dir := os.Getenv("RULEIX_ORDERED_HEAP"); dir != "" {
		file, err := os.Create(filepath.Join(dir, strings.ReplaceAll(b.Name(), "/", "-")+".heap.pb.gz"))
		if err != nil {
			b.Fatal(err)
		}
		if err = pprof.WriteHeapProfile(file); err != nil {
			b.Fatal(err)
		}
		if err = file.Close(); err != nil {
			b.Fatal(err)
		}
	}
}
