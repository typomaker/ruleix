package ruleix_test

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"testing"

	"github.com/typomaker/ruleix"
)

// Public one-result Search complements component dictionary controls.5M keys,
// M1 Max/Go1.27.3,GOMAXPROCS=1/GOGC=100,two balanced1s process pairs:
// flat0997375/finaltrial ns: uint64 hot60.605/21.345,stride400/203.35;
// UUID hot72.56/29.98. All zero alloc. An initial UUID-stride +0.1% median
// does not reproduce in three balanced exact-leaf2s pairs:418.6/406ns.
// Exact sources, commands and samples: docs/atomic-publication-validation.md.
// Keep construction and forced collections outside the Search timing window.
func BenchmarkPublicUniqueSearch(b *testing.B) {
	b.Run("uint64", func(b *testing.B) {
		benchmarkPublicUniqueSearch(b, func(n uint32) uint64 { return uint64(n) * 0x9e3779b97f4a7c15 })
	})
	b.Run("uuid", func(b *testing.B) {
		benchmarkPublicUniqueSearch(b, func(n uint32) [16]byte {
			var key [16]byte
			binary.LittleEndian.PutUint64(key[:], uint64(n)*0x9e3779b97f4a7c15)
			return key
		})
	})
}

func benchmarkPublicUniqueSearch[K comparable](b *testing.B, key func(uint32) K) {
	for _, size := range resourceBenchmarkSizes(b) {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			ix := buildPublicUniqueIndex(b, size, key)
			runtime.GC()
			runtime.GC()
			for _, mode := range []string{"hot", "stride"} {
				b.Run(mode, func(b *testing.B) {
					position := uint32(17)
					query := [1]K{key(position)}
					found := [1][]uint32{make([]uint32, 0, 1)}
					ix.Search(query[:], found[:])
					b.ReportAllocs()
					for b.Loop() {
						if mode == "stride" {
							position = (position + 7919) % uint32(size)
							query[0] = key(position)
						}
						found[0] = found[0][:0]
						if !ix.Search(query[:], found[:]) || len(found[0]) != 1 || found[0][0] != position {
							b.Fatal("unique Search returned an incorrect ID")
						}
					}
				})
			}
			runtime.KeepAlive(ix)
		})
	}
}

func buildPublicUniqueIndex[K comparable](
	b *testing.B, size int, key func(uint32) K,
) *ruleix.Index[K, uint32] {
	b.Helper()
	ix, err := ruleix.New[K, uint32](ruleix.Include(func(value K) (K, bool) { return value, true })).Build()
	if err != nil {
		b.Fatal(err)
	}
	ids, values, rows := make([]uint32, size), make([]K, size), make([][]K, size)
	for n := range ids {
		ids[n], values[n] = uint32(n), key(uint32(n))
		rows[n] = values[n : n+1]
	}
	if err = ix.Upsert(ids, rows); err != nil {
		b.Fatal(err)
	}
	return ix
}
