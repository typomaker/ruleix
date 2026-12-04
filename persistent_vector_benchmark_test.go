package ruleix

import (
	"encoding/binary"
	"runtime"
	"slices"
	"testing"
	"unsafe"
)

// Initial component controls: 5M 16-byte IDs, separate processes per leaf,
// GOMAXPROCS=4, -benchtime=1x for Storage and 100x for Patch16. Lookup uses
// -benchtime=1s. These are storage/lookup diagnostics, not Search evidence.
// Three interleaved pairs: retained flat/paged 80,003,296/80,809,688 B;
// immutable patch16 2.845ms/13.150us, 80,003,090/78,161 B/op. Lookup is
// 5.214/15.150ns, zero alloc; paged build 90.739ms vs flat 8.789ms. Build and
// lookup costs remain open; no end-to-end Search gain is claimed.
// Exact sources/raws: docs/immutable-vector.md.
func BenchmarkPersistentVectorStorage(b *testing.B) {
	for _, mode := range []string{"flat", "paged"} {
		b.Run(mode, func(b *testing.B) {
			if b.N != 1 {
				b.Fatal("storage census requires -benchtime=1x")
			}
			runtime.GC()
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			var flat [][16]byte
			var paged persistentVector[[16]byte]
			b.ResetTimer()
			if mode == "flat" {
				flat = make([][16]byte, 5_000_000)
				for n := range flat {
					binary.LittleEndian.PutUint64(flat[n][:], uint64(n))
				}
			} else {
				paged = benchmarkIDVector(5_000_000)
			}
			b.StopTimer()
			runtime.GC()
			runtime.GC()
			runtime.ReadMemStats(&after)
			if after.HeapAlloc >= before.HeapAlloc {
				b.ReportMetric(float64(after.HeapAlloc-before.HeapAlloc), "retained-B")
			}
			if mode == "paged" {
				nodes, pages, capacity := vectorStorageCensus(paged.root)
				b.ReportMetric(float64(nodes), "directory-nodes")
				b.ReportMetric(float64(pages), "pages")
				b.ReportMetric(float64(capacity), "accounted-capacity-B")
			}
			runtime.KeepAlive(flat)
			runtime.KeepAlive(paged)
		})
	}
}

func benchmarkIDVector(size uint32) persistentVector[[16]byte] {
	edit := (persistentVector[[16]byte]{}).Edit()
	for n := range size {
		var id [16]byte
		binary.LittleEndian.PutUint64(id[:], uint64(n))
		edit.Set(n, id)
	}
	return edit.Freeze()
}

func vectorStorageCensus[T any](node *vectorNode[T]) (nodes, pages, capacity uint64) {
	if node == nil {
		return 0, 0, 0
	}
	nodes = 1
	capacity = uint64(unsafe.Sizeof(*node)) + uint64(cap(node.children))*uint64(unsafe.Sizeof(node)) +
		uint64(cap(node.pages))*uint64(unsafe.Sizeof(vectorPage[T]{}))
	for _, child := range node.children {
		n, p, c := vectorStorageCensus(child)
		nodes, pages, capacity = nodes+n, pages+p, capacity+c
	}
	for _, page := range node.pages {
		if page.owner != nil {
			pages++
			var value T
			capacity += uint64(cap(page.items)) * uint64(unsafe.Sizeof(value))
		}
	}
	return nodes, pages, capacity
}

func BenchmarkPersistentVectorPatch16(b *testing.B) {
	for _, mode := range []string{"flat-snapshot", "paged"} {
		b.Run(mode, func(b *testing.B) {
			var flat, lastFlat [][16]byte
			var paged, lastPaged persistentVector[[16]byte]
			if mode == "flat-snapshot" {
				flat = make([][16]byte, 5_000_000)
				for n := range flat {
					binary.LittleEndian.PutUint64(flat[n][:], uint64(n))
				}
			} else {
				paged = benchmarkIDVector(5_000_000)
			}
			var value [16]byte
			value[0] = 123
			b.ResetTimer()
			for range b.N {
				if mode == "flat-snapshot" {
					lastFlat = slices.Clone(flat)
					for n := range uint32(16) {
						lastFlat[n*300_007] = value
					}
				} else {
					edit := paged.Edit()
					for n := range uint32(16) {
						edit.Set(n*300_007, value)
					}
					lastPaged = edit.Freeze()
				}
			}
			b.StopTimer()
			runtime.KeepAlive(flat)
			runtime.KeepAlive(lastFlat)
			runtime.KeepAlive(paged)
			runtime.KeepAlive(lastPaged)
		})
	}
}

func BenchmarkPersistentVectorLookup(b *testing.B) {
	for _, mode := range []string{"flat", "paged"} {
		b.Run(mode, func(b *testing.B) {
			var flat [][16]byte
			var paged persistentVector[[16]byte]
			if mode == "flat" {
				flat = make([][16]byte, 5_000_000)
				for n := range flat {
					binary.LittleEndian.PutUint64(flat[n][:], uint64(n))
				}
			} else {
				paged = benchmarkIDVector(5_000_000)
			}
			position := uint32(0)
			var sum uint64
			b.ResetTimer()
			if mode == "flat" {
				for range b.N {
					position = (position + 7919) % 5_000_000
					sum += binary.LittleEndian.Uint64(flat[position][:])
				}
			} else {
				for range b.N {
					position = (position + 7919) % 5_000_000
					id := paged.Get(position)
					sum += binary.LittleEndian.Uint64(id[:])
				}
			}
			b.StopTimer()
			if b.N > 0 && sum == 0 {
				b.Fatal("lookup checksum is zero")
			}
			runtime.KeepAlive(flat)
			runtime.KeepAlive(paged)
		})
	}
}
