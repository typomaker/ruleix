//nolint:lll // Migration benchmarks keep legacy pointer getters inline.
package ruleix_test

import (
	"cmp"
	"fmt"
	"testing"

	"github.com/typomaker/ruleix"
)

func buildGenerated[C any, ID comparable](
	b *testing.B,
	schema ruleix.Rule[C],
	count int,
	entry func(int) (C, ID),
) *ruleix.Index[C, ID] {
	b.Helper()
	ix, err := ruleix.New[C, ID](schema).Build(func(yield func(C, ID) bool) {
		for n := 0; n < count; n++ {
			value, id := entry(n)
			if !yield(value, id) {
				return
			}
		}
	})
	if err != nil {
		b.Fatal(err)
	}
	return ix
}

func benchmarkEqIndex(b *testing.B, highCardinality bool) *ruleix.Index[benchmarkEquality, int] {
	b.Helper()
	schema := ruleix.Include(ruleix.GetterFromPointer(func(v benchmarkEquality) *int { return v.optional }))
	return buildGenerated(b, schema, benchmarkEntries, func(n int) (benchmarkEquality, int) {
		value := n
		if highCardinality {
			value %= benchmarkCardinality
		}
		return benchmarkEquality{optional: benchmarkPtr(value)}, n
	})
}

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (LowCardinality/Hit)
// 1200 ns/op, 426 B/op, 6 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkEq(b *testing.B) {
	for _, high := range []bool{false, true} {
		cardinality := "LowCardinality"
		if high {
			cardinality = "HighCardinality"
		}
		b.Run(cardinality+"/Hit", func(b *testing.B) {
			ix := benchmarkEqIndex(b, high)
			query := benchmarkEquality{optional: benchmarkPtr(42)}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkIntResult = benchmarkIntResult[:0]
				found := [][]int{benchmarkIntResult}
				ix.Search([]benchmarkEquality{query}, found)
				benchmarkIntResult = found[0]
			}
		})
		b.Run(cardinality+"/Miss", func(b *testing.B) {
			ix := benchmarkEqIndex(b, high)
			query := benchmarkEquality{optional: benchmarkPtr(benchmarkEntries + 1)}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkIntResult = benchmarkIntResult[:0]
				found := [][]int{benchmarkIntResult}
				ix.Search([]benchmarkEquality{query}, found)
				benchmarkIntResult = found[0]
			}
		})
	}
	b.Run("Wildcard", func(b *testing.B) {
		ix := buildGenerated(b, ruleix.Include(ruleix.GetterFromPointer(func(v benchmarkEquality) *int { return v.optional })), benchmarkEntries,
			func(n int) (benchmarkEquality, int) { return benchmarkEquality{}, n })
		query := benchmarkEquality{optional: benchmarkPtr(42)}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			benchmarkIntResult = benchmarkIntResult[:0]
			found := [][]int{benchmarkIntResult}
			ix.Search([]benchmarkEquality{query}, found)
			benchmarkIntResult = found[0]
		}
	})
}

// Both cases process the same 100 conditions per operation. Only the batch
// can share request-local work. Reuse caller-owned result storage in both.
func benchmarkSearchRequests[C any, ID comparable](b *testing.B, index *ruleix.Index[C, ID], queries []C) {
	b.Helper()
	const width = 100
	if len(queries) == 0 || len(queries)%width != 0 {
		b.Fatal("expected complete 100-condition requests")
	}
	for _, size := range []int{1, width} {
		b.Run(fmt.Sprintf("Batch=%d", size), func(b *testing.B) {
			found := make([][]ID, width)

			for start := 0; start < len(queries); start += width {
				index.Search(queries[start:start+width], found)
				for i := range found {
					found[i] = found[i][:0]
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for n := range b.N {
				start := n % (len(queries) / width) * width
				batch := queries[start : start+width]
				for i := range found {
					found[i] = found[i][:0]
				}
				for i := 0; i < len(batch); i += size {
					index.Search(batch[i:i+size], found[i:i+size])
				}
			}
			b.ReportMetric(width, "conditions/op")
		})
	}
}

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (Batch=100)
// 103050 ns/op, 58896 B/op, 34 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkBatchEqualityReuse(b *testing.B) {
	type query struct{ store, region *int }
	ix := buildGenerated(b, ruleix.All(
		ruleix.Include(ruleix.GetterFromPointer(func(v query) *int { return v.store })),
		ruleix.Include(ruleix.GetterFromPointer(func(v query) *int { return v.region })),
	), benchmarkEntries, func(n int) (query, int) {
		switch {
		case n < 10:
			return query{store: benchmarkPtr(10), region: benchmarkPtr(20)}, n
		case n < 20:
			return query{store: benchmarkPtr(10), region: benchmarkPtr(30)}, n
		case n < 2_000:
			return query{region: benchmarkPtr(99)}, n
		case n < 4_000:
			return query{store: benchmarkPtr(11)}, n
		case n < 7_000:
			return query{store: benchmarkPtr(10), region: benchmarkPtr(99)}, n
		default:
			return query{store: benchmarkPtr(11), region: benchmarkPtr(20 + 10*(n&1))}, n
		}
	})
	store, regions := 10, [2]int{20, 30}

	queries := make([]query, 100)
	for n := range queries {
		queries[n] = query{store: &store, region: &regions[n&1]}
	}
	benchmarkSearchRequests(b, ix, queries)
}

func benchmarkOrderedIndex(b *testing.B, kind string) *ruleix.Index[benchmarkRange, int] {
	b.Helper()
	var schema ruleix.Rule[benchmarkRange]
	switch kind {
	case "GTE":
		schema = ruleix.GreaterOrEqual(ruleix.GetterFromPointer(func(v benchmarkRange) *int { return v.value }), cmp.Compare[int])
	case "LTE":
		schema = ruleix.LessOrEqual(ruleix.GetterFromPointer(func(v benchmarkRange) *int { return v.value }), cmp.Compare[int])
	case "CompareBy":
		schema = ruleix.CompareBy(ruleix.GetterFromPointer(func(v benchmarkRange) *int { return v.value }), ruleix.GetterFromPointer(func(v benchmarkRange) *ruleix.Operator { return v.operator }), cmp.Compare[int])
	default:
		b.Fatalf("unknown ordered benchmark %q", kind)
	}
	return buildGenerated(b, schema, benchmarkEntries, func(n int) (benchmarkRange, int) {
		return benchmarkRange{operator: ptr(ruleix.OperatorGTE), value: benchmarkPtr(n)}, n
	})
}

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (GTE/Start)
// 1250 ns/op, 72 B/op, 1 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkOrdered(b *testing.B) {
	positions := []struct {
		name  string
		value int
	}{{"Start", 0}, {"Middle", benchmarkEntries / 2}, {"End", benchmarkEntries - 1}}
	for _, kind := range []string{"GTE", "LTE", "CompareBy"} {
		for _, position := range positions {
			b.Run(kind+"/"+position.name, func(b *testing.B) {
				ix := benchmarkOrderedIndex(b, kind)
				query := benchmarkRange{operator: ptr(ruleix.OperatorGTE), value: benchmarkPtr(position.value)}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					benchmarkIntResult = benchmarkIntResult[:0]
					found := [][]int{benchmarkIntResult}
					ix.Search([]benchmarkRange{query}, found)
					benchmarkIntResult = found[0]
				}
			})
		}
	}
}

// Eleven complete requests include every key in the 1,024-key working set.
const benchmarkSequenceLength = 11 * 100

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (Repeat/Batch=100)
// 2025592 ns/op, 155133 B/op, 211 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkBatchOrderedReuse(b *testing.B) {
	ix := benchmarkOrderedIndex(b, "GTE")
	modes := []struct {
		name  string
		value func(int) int
	}{
		{"Repeat", func(int) int { return benchmarkEntries / 2 }},
		{"Alternate", func(n int) int { return benchmarkEntries/2 + (n & 1) }},
		{"Cycle3", func(n int) int { return benchmarkEntries/2 + n%3 }},
		{"Cycle4", func(n int) int { return benchmarkEntries/2 + n%4 }},
		{"HotWithInterlopers", func(n int) int { return benchmarkEntries/2 + [...]int{0, 1, 0, 2}[n&3] }},
		{"WorkingSet1024", func(n int) int { return n % 1_024 }},
	}
	for _, mode := range modes {
		b.Run(mode.name, func(b *testing.B) {
			queries := make([]benchmarkRange, benchmarkSequenceLength)
			for n := range queries {
				value := mode.value(n)
				queries[n] = benchmarkRange{value: &value}
			}
			benchmarkSearchRequests(b, ix, queries)
		})
	}
}

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (Repeat/Batch=100)
// 1812204 ns/op, 146128 B/op, 208 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkBatchCompareByReuse(b *testing.B) {
	ix := benchmarkOrderedIndex(b, "CompareBy")
	modes := []struct {
		name  string
		value func(int) int
	}{
		{"Repeat", func(int) int { return benchmarkEntries / 2 }},
		{"Alternate", func(n int) int { return benchmarkEntries/2 + (n & 1) }},
		{"HotWithInterlopers", func(n int) int { return benchmarkEntries/2 + [...]int{0, 1, 0, 2}[n&3] }},
		{"WorkingSet1024", func(n int) int { return n % 1_024 }},
	}
	for _, mode := range modes {
		b.Run(mode.name, func(b *testing.B) {
			queries := make([]benchmarkRange, benchmarkSequenceLength)
			for n := range queries {
				value := mode.value(n)
				queries[n] = benchmarkRange{value: &value}
			}
			benchmarkSearchRequests(b, ix, queries)
		})
	}
}

// M1 Max, Go 1.27.3, CPU=1, 10x smoke
// 127433 ns/op, 57437 B/op, 24 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkBetweenManyUniqueBounds(b *testing.B) {
	ix := buildGenerated(b, ruleix.Between(ruleix.GetterFromPointer(func(v benchmarkInterval) *int { return v.from }), ruleix.GetterFromPointer(func(v benchmarkInterval) *int { return v.until }), cmp.Compare[int]), benchmarkEntries, func(n int) (benchmarkInterval, int) {
		return benchmarkInterval{from: benchmarkPtr(n), until: benchmarkPtr(benchmarkEntries*2 - n)}, n
	})
	query := benchmarkInterval{
		from:  benchmarkPtr(benchmarkEntries / 2),
		until: benchmarkPtr(benchmarkEntries + benchmarkEntries/2),
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkIntResult = benchmarkIntResult[:0]
		found := [][]int{benchmarkIntResult}
		ix.Search([]benchmarkInterval{query}, found)
		benchmarkIntResult = found[0]
	}
}

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (Specialized)
// 2654 ns/op, 8400 B/op, 7 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkBetweenNarrowIntersection(b *testing.B) {
	from := func(v benchmarkInterval) *int { return v.from }
	until := func(v benchmarkInterval) *int { return v.until }
	for _, tt := range []struct {
		name   string
		schema ruleix.Rule[benchmarkInterval]
	}{
		{"Specialized", ruleix.Between(ruleix.GetterFromPointer(from), ruleix.GetterFromPointer(until), cmp.Compare[int])},
		{"Composed", ruleix.All(
			ruleix.GreaterOrEqual(ruleix.GetterFromPointer(from), cmp.Compare[int]),
			ruleix.LessOrEqual(ruleix.GetterFromPointer(until), cmp.Compare[int]),
		)},
	} {
		b.Run(tt.name, func(b *testing.B) {
			ix := buildGenerated(b, tt.schema, benchmarkEntries, func(n int) (benchmarkInterval, int) {
				switch {
				case n == 0:
					return benchmarkInterval{from: benchmarkPtr(0), until: benchmarkPtr(10_000)}, n
				case n < benchmarkEntries/2:
					return benchmarkInterval{from: benchmarkPtr(0), until: benchmarkPtr(6_000)}, n
				default:
					return benchmarkInterval{from: benchmarkPtr(6_000), until: benchmarkPtr(10_000)}, n
				}
			})
			query := benchmarkInterval{from: benchmarkPtr(5_000), until: benchmarkPtr(7_000)}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkIntResult = benchmarkIntResult[:0]
				found := [][]int{benchmarkIntResult}
				ix.Search([]benchmarkInterval{query}, found)
				benchmarkIntResult = found[0]
			}
		})
	}
}

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (Repeat/Batch=100)
// 6717 ns/op, 8251 B/op, 4 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkBatchBetweenReuse(b *testing.B) {
	ix := buildGenerated(b, ruleix.Between(ruleix.GetterFromPointer(func(v benchmarkInterval) *int { return v.from }), ruleix.GetterFromPointer(func(v benchmarkInterval) *int { return v.until }), cmp.Compare[int]), benchmarkEntries, func(n int) (benchmarkInterval, int) {
		switch {
		case n == 0:
			return benchmarkInterval{from: benchmarkPtr(0), until: benchmarkPtr(10_000)}, n
		case n < benchmarkEntries/2:
			return benchmarkInterval{from: benchmarkPtr(0), until: benchmarkPtr(6_000)}, n
		default:
			return benchmarkInterval{from: benchmarkPtr(6_000), until: benchmarkPtr(10_000)}, n
		}
	})
	modes := []struct {
		name  string
		value func(int) (int, int)
	}{
		{"Repeat", func(int) (int, int) { return 5_000, 7_000 }},
		{"Alternate", func(n int) (int, int) { return 5_000, 7_000 + (n & 1) }},
		{"Cycle3", func(n int) (int, int) { return 5_000, 7_000 + n%3 }},
		{"Cycle4", func(n int) (int, int) { return 5_000, 7_000 + n%4 }},
		{"HotWithInterlopers", func(n int) (int, int) { return 5_000, 7_000 + [...]int{0, 1, 0, 2}[n&3] }},
		{"WorkingSet1024", func(n int) (int, int) { return n % 1_024, 7_000 }},
	}
	for _, mode := range modes {
		b.Run(mode.name, func(b *testing.B) {
			queries := make([]benchmarkInterval, benchmarkSequenceLength)
			for n := range queries {
				from, until := mode.value(n)
				queries[n] = benchmarkInterval{from: &from, until: &until}
			}
			benchmarkSearchRequests(b, ix, queries)
		})
	}
}

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (Repeat/Batch=100)
// 603125 ns/op, 1659990 B/op, 1017 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkBatchExcludeReuse(b *testing.B) {
	const entries = 32
	ix := buildGenerated(b, ruleix.Exclude(ruleix.GetterFromPointer(func(v benchmarkRange) *int { return v.value })), entries, func(n int) (benchmarkRange, int) {
		value := n & 1
		return benchmarkRange{value: benchmarkPtr(value)}, n
	})
	modes := []struct {
		name  string
		value func(int) int
	}{
		{"Repeat", func(int) int { return 0 }},
		{"Alternate", func(n int) int { return n & 1 }},
		{"HotWithInterlopers", func(n int) int { return [...]int{0, 1, 0, 2}[n&3] }},
		{"WorkingSet1024", func(n int) int { return n % 1_024 }},
	}
	for _, mode := range modes {
		b.Run(mode.name, func(b *testing.B) {
			queries := make([]benchmarkRange, benchmarkSequenceLength)
			for n := range queries {
				value := mode.value(n)
				queries[n] = benchmarkRange{value: &value}
			}
			benchmarkSearchRequests(b, ix, queries)
		})
	}
}

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (Specialized)
// 36788 ns/op, 19645 B/op, 17 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkBetweenSelectiveSide(b *testing.B) {
	from := func(v benchmarkInterval) *int { return v.from }
	until := func(v benchmarkInterval) *int { return v.until }
	for _, tt := range []struct {
		name   string
		schema ruleix.Rule[benchmarkInterval]
	}{
		{"Specialized", ruleix.Between(ruleix.GetterFromPointer(from), ruleix.GetterFromPointer(until), cmp.Compare[int])},
		{"Composed", ruleix.All(
			ruleix.GreaterOrEqual(ruleix.GetterFromPointer(from), cmp.Compare[int]),
			ruleix.LessOrEqual(ruleix.GetterFromPointer(until), cmp.Compare[int]),
		)},
	} {
		b.Run(tt.name, func(b *testing.B) {
			ix := buildGenerated(b, tt.schema, benchmarkEntries, func(n int) (benchmarkInterval, int) {
				return benchmarkInterval{from: benchmarkPtr(n), until: benchmarkPtr(benchmarkEntries + n)}, n
			})
			query := benchmarkInterval{from: benchmarkPtr(31), until: benchmarkPtr(benchmarkEntries)}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkIntResult = benchmarkIntResult[:0]
				found := [][]int{benchmarkIntResult}
				ix.Search([]benchmarkInterval{query}, found)
				benchmarkIntResult = found[0]
			}
		})
	}
}

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (GTE)
// 35938 ns/op, 1250 B/op, 4 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkFilterWildcard(b *testing.B) {
	tests := []struct {
		name   string
		schema ruleix.Rule[benchmarkRange]
	}{
		{"GTE", ruleix.GreaterOrEqual(ruleix.GetterFromPointer(func(v benchmarkRange) *int { return v.value }), cmp.Compare[int])},
		{"LTE", ruleix.LessOrEqual(ruleix.GetterFromPointer(func(v benchmarkRange) *int { return v.value }), cmp.Compare[int])},
		{"CompareBy", ruleix.CompareBy(ruleix.GetterFromPointer(func(v benchmarkRange) *int { return v.value }), ruleix.GetterFromPointer(func(v benchmarkRange) *ruleix.Operator { return v.operator }), cmp.Compare[int])},
		{"Not", ruleix.Exclude(ruleix.GetterFromPointer(func(v benchmarkRange) *int { return v.value }))},
	}
	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			ix := buildGenerated(b, tt.schema, benchmarkEntries,
				func(n int) (benchmarkRange, int) { return benchmarkRange{}, n })
			op := ruleix.OperatorGTE
			query := benchmarkRange{operator: &op, value: benchmarkPtr(42)}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkIntResult = benchmarkIntResult[:0]
				found := [][]int{benchmarkIntResult}
				ix.Search([]benchmarkRange{query}, found)
				benchmarkIntResult = found[0]
			}
		})
	}
}
