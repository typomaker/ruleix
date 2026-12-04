package ruleix_test

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"testing"

	"github.com/typomaker/ruleix"
)

// Public one-result Search complements component dictionary controls. Select
// RULEIX_RESOURCE_SIZE=1000000 or 5000000 and one exact leaf; use GOMAXPROCS=1
// with benchmem, 1s per leaf, GOGC=100 and three balanced process orders.
// Flat 0997375 / frozen recordunique, 5M keys, ns: uint64 hot 60.94/21.17,
// stride 395.6/197.3; UUID hot 72.89/29.97, stride 420.1/397.6, all zero alloc.
// At 1M the same four paths improve; docs/atomic-dictionary-search.md records
// exact sources, matched controls and profiles. Other Search gates remain open.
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
