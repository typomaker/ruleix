package ruleix

import (
	"encoding/binary"
	"runtime"
	"testing"
	"unsafe"
)

// Measure dictionary storage separately from public Search and complete Index
// memory. Use GOMAXPROCS=4, -benchtime=1x, benchmem, and interleaved exact leaves.
// Three interleaved exact-leaf pairs, native/paged retained bytes:
// uint64 151,328,056/111,863,688; UUID 178,590,920/201,517,064.
// UUID page backing rounding is an open memory cost; production whole-Index
// memory is a different control. See docs/paged-storage-census.md.
func BenchmarkPersistentOffsetsStorage(b *testing.B) {
	b.Run("uint64", func(b *testing.B) {
		benchmarkOffsetsStorage(b, func(n uint32) uint64 { return uint64(n) * 0x9e3779b97f4a7c15 })
	})
	b.Run("uuid", func(b *testing.B) {
		benchmarkOffsetsStorage(b, func(n uint32) [16]byte {
			var key [16]byte
			binary.LittleEndian.PutUint64(key[:], uint64(n)*0x9e3779b97f4a7c15)
			return key
		})
	})
}

func benchmarkOffsetsStorage[K comparable](b *testing.B, key func(uint32) K) {
	for _, mode := range []string{"native", "paged"} {
		b.Run(mode, func(b *testing.B) {
			if b.N != 1 {
				b.Fatal("dictionary retained-space control requires -benchtime=1x")
			}
			runtime.GC()
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			var native map[K]uint32
			var paged persistentOffsets[K]
			b.ReportAllocs()
			b.ResetTimer()
			if mode == "native" {
				native = make(map[K]uint32, 5_000_000)
				for n := range uint32(5_000_000) {
					native[key(n)] = n
				}
			} else {
				edit := paged.Edit()
				edit.Reserve(5_000_000)
				for n := range uint32(5_000_000) {
					edit.Set(key(n), n)
				}
				paged = edit.Freeze()
			}
			b.StopTimer()
			runtime.GC()
			runtime.GC()
			runtime.ReadMemStats(&after)
			if after.HeapAlloc >= before.HeapAlloc {
				b.ReportMetric(float64(after.HeapAlloc-before.HeapAlloc), "retained-map-B")
			}
			if mode == "paged" {
				c := &pagedStorageCensus{seen: make(map[any]bool), stats: make(map[string]uint64)}
				censusVectorNode(c, "dictionary-", paged.groups.root)
				censusOffsetReadDirectory(c, &paged)
				for name, value := range c.stats {
					b.ReportMetric(float64(value), name)
				}
				b.ReportMetric(float64(unsafe.Sizeof(paged)), "dictionary-root-B")
				if paged.Len() != 5_000_000 {
					b.Fatal("dictionary lost keys")
				}
			}
			runtime.KeepAlive(native)
			runtime.KeepAlive(paged)
		})
	}
}
