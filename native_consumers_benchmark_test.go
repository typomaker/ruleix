package ruleix

import (
	"cmp"
	"fmt"
	"runtime"
	"testing"
)

type nativeConsumerFixture struct {
	a, b, group int
	op          Operator
	missing     bool
}

var nativeConsumerShapes = []string{
	"EQ",
	"AllEQ",
	"WideAllEQ",
	"AllNative",
	"AllAlias",
	"AllRange",
	"Mixed",
	"Wildcard",
	"SkewedWildcard",
	"RangeWildcard",
	"Range",
	"CompareGTE",
	"ShuffledRange"}

func nativeConsumerSchema(shape string) Rule[nativeConsumerFixture] {
	a := func(v nativeConsumerFixture) (int, bool) { return v.a, !v.missing }
	b := func(v nativeConsumerFixture) (int, bool) { return v.b, true }
	op := func(v nativeConsumerFixture) (Operator, bool) { return v.op, true }
	switch shape {
	case "EQ", "Wildcard", "SkewedWildcard", "Mixed":
		return CompareBy(a, op, cmp.Compare[int])
	case "WideAllEQ":
		rules := []Rule[nativeConsumerFixture]{CompareBy(a, op, cmp.Compare[int])}
		for range 16 {
			rules = append(rules, Include(func(v nativeConsumerFixture) (int, bool) { return v.group, true }))
		}
		return All(rules...)
	case "CompareGTE":
		return CompareBy(a, op, cmp.Compare[int])
	case "AllEQ":
		group := Include(func(v nativeConsumerFixture) (int, bool) { return v.group, true })
		return All(CompareBy(a, op, cmp.Compare[int]), group)
	case "AllNative":
		return All(CompareBy(a, op, cmp.Compare[int]), CompareBy(b, op, cmp.Compare[int]))
	case "AllAlias":
		return All(CompareBy(a, op, cmp.Compare[int]), CompareBy(a, op, cmp.Compare[int]))
	case "AllRange":
		return All(GreaterOrEqual(a, cmp.Compare[int]), LessOrEqual(b, cmp.Compare[int]))
	default:
		return GreaterOrEqual(a, cmp.Compare[int])
	}
}
func nativeConsumerData(shape string, count int) ([]nativeConsumerFixture, []int) {
	const keys = 1024
	rows := make([]nativeConsumerFixture, keys*count)
	ids := make([]int, len(rows))
	for id := range rows {
		key := id / count
		if shape == "ShuffledRange" {
			key = (key * 613) % keys
		}
		rows[id] = nativeConsumerFixture{a: key, b: (key + id%count) % keys, group: id % 7, op: OperatorEQ}
		ids[id] = id
		if shape == "CompareGTE" {
			rows[id].op = OperatorGTE
		}
		if shape == "Mixed" {
			rows[id].op = Operator(id % 5)
		}
		if shape == "SkewedWildcard" && id < 64 {
			rows[id].a = 500
		}
		if shape == "Wildcard" || shape == "SkewedWildcard" || shape == "RangeWildcard" {
			rows[id].missing = id%97 == 0
		}
	}
	return rows, ids
}

// M1 Max, Go 1.27.3, GOMAXPROCS=1, ca9231c/0ad967a, 200ms x3 matrix plus 1s x3 reviews.
// AllEQ, one slot, repeated 100-condition batch: 18.281/17.389 us, 13/4 allocs.
// Aliased one-slot All: 24.109/18.882 us, 13/4 allocs. Wider controls stay separate.
// Full matrix, interleaving and profiles: docs/native-ordered-search.md.
func BenchmarkNativeConsumers(b *testing.B) {
	for _, shape := range nativeConsumerShapes {
		for _, count := range []int{1, 8, 32} {
			b.Run(fmt.Sprintf("%s/Slots=%d", shape, count), func(b *testing.B) {
				benchmarkNativeConsumerCase(b, shape, count)
			})
		}
	}
}

func benchmarkNativeConsumerCase(b *testing.B, shape string, count int) {
	rows, ids := nativeConsumerData(shape, count)
	ix, err := New[nativeConsumerFixture, int](nativeConsumerSchema(shape)).Build(Zip(rows, ids))
	if err != nil {
		b.Fatal(err)
	}
	for _, width := range []int{1, 100} {
		for _, unique := range []bool{false, true} {
			b.Run(fmt.Sprintf("Batch=%d/Unique=%t", width, unique), func(b *testing.B) {
				queries := make([]nativeConsumerFixture, width)
				found := make([][]int, width)
				for i := range queries {
					key := i % 7
					if unique {
						key = (i * 17) % 1024
					}
					queries[i] = nativeConsumerFixture{a: 500 + key%200, b: (500 + key%200 + i%count) % 1024, group: i % 7}
					found[i] = make([]int, 0, len(rows))
				}
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					for i := range found {
						found[i] = found[i][:0]
					}
					ix.Search(queries, found)
				}
				runtime.KeepAlive(ix)
			})
		}
	}
}
