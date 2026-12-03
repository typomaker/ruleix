package ruleix

import (
	"encoding/binary"
	"runtime"
	"testing"
)

// Initial dictionary controls use 5M keys and identical native/paged fixtures.
// Run each exact leaf separately with GOMAXPROCS=4, -benchtime=1s and benchmem;
// interleave three process pairs. Native/paged hot uint64 5.409/15.800ns,
// stride 49.440/135.300ns; hot UUID 8.861/12.970ns, stride 150.300/135.200ns.
// Zero alloc; remaining costs are open. See docs/immutable-offsets.md.
// These diagnostics do not establish end-to-end Search performance.
func BenchmarkPersistentOffsetsLookup(b *testing.B) {
	b.Run("uint64", func(b *testing.B) {
		benchmarkOffsetsLookup(b, func(n uint32) uint64 { return uint64(n) * 0x9e3779b97f4a7c15 })
	})
	b.Run("uuid", func(b *testing.B) {
		benchmarkOffsetsLookup(b, func(n uint32) [16]byte {
			var key [16]byte
			binary.LittleEndian.PutUint64(key[:], uint64(n)*0x9e3779b97f4a7c15)
			return key
		})
	})
}

func benchmarkOffsetsLookup[K comparable](b *testing.B, key func(uint32) K) {
	for _, query := range []string{"hot", "stride"} {
		b.Run(query, func(b *testing.B) {
			for _, mode := range []string{"native", "paged"} {
				b.Run(mode, func(b *testing.B) {
					var native map[K]uint32
					var paged persistentOffsets[K]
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
					runtime.GC()
					runtime.GC()
					benchmarkOffsetsLookupWindow(b, native, paged, key, query, mode)
					runtime.KeepAlive(native)
					runtime.KeepAlive(paged)
				})
			}
		})
	}

}

//nolint:nestif // Separate loops keep native/paged dispatch outside timed lookups.
func benchmarkOffsetsLookupWindow[K comparable](b *testing.B,
	native map[K]uint32, paged persistentOffsets[K], key func(uint32) K, query, mode string,
) {
	position := uint32(17)
	hot := key(position)
	var sum uint64
	b.ResetTimer()
	if mode == "native" {
		for range b.N {
			lookup := hot
			if query == "stride" {
				position = (position + 7919) % 5_000_000
				lookup = key(position)
			}
			value, found := native[lookup]
			if !found {
				b.Fatal("native dictionary lost a key")
			}
			sum += uint64(value)
		}
	} else {
		for range b.N {
			lookup := hot
			if query == "stride" {
				position = (position + 7919) % 5_000_000
				lookup = key(position)
			}
			value, found := paged.Get(lookup)
			if !found {
				b.Fatal("paged dictionary lost a key")
			}
			sum += uint64(value)
		}
	}
	b.StopTimer()
	if sum == 0 {
		b.Fatal("dictionary lookup checksum is zero")
	}
}
