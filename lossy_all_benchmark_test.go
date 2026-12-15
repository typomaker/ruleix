package ruleix

import (
	"cmp"
	"fmt"
	"testing"
)

const lossyAllBenchmarkEntries = 10_000

type lossyAllBenchmarkConstraint struct {
	values     [16]string
	thresholds [16]int
	present    [16]bool
}

func lossyAllOrderedBenchmarkSchema(children int) Rule[lossyAllBenchmarkConstraint] {
	rules := make([]Rule[lossyAllBenchmarkConstraint], children)
	for field := range rules {
		field := field
		rules[field] = GreaterOrEqual(func(value lossyAllBenchmarkConstraint) (int, bool) {
			return value.thresholds[field], value.present[field]
		}, cmp.Compare[int])
	}
	return All(rules...)
}

var lossyAllBenchmarkIndex *Index[lossyAllBenchmarkConstraint, int]

func lossyAllBenchmarkData(entries int) ([]lossyAllBenchmarkConstraint, []int) {
	constraints := make([]lossyAllBenchmarkConstraint, entries)
	ids := make([]int, entries)
	for i := range constraints {
		ids[i] = i
		for field := range constraints[i].values {
			// Coprime multipliers keep each leaf's distribution distinct while
			// retaining enough overlap to exercise composite false positives.
			constraints[i].values[field] = fmt.Sprintf("f%d-v%d", field, (i*(field*2+3)+field)%entries)
			constraints[i].thresholds[field] = (i*(field*2+3) + field) % entries
			constraints[i].present[field] = true
		}
	}
	return constraints, ids
}

func lossyAllBenchmarkSchema(children int) Rule[lossyAllBenchmarkConstraint] {
	rules := make([]Rule[lossyAllBenchmarkConstraint], children)
	for field := range rules {
		field := field
		rules[field] = Include(func(value lossyAllBenchmarkConstraint) (string, bool) {
			return value.values[field], value.present[field]
		})
	}
	return All(rules...)
}

func lossySelectionBenchmarkSchema(
	operator string,
	children int,
	inspectors []Inspector,
) Rule[lossyAllBenchmarkConstraint] {
	rules := make([]Rule[lossyAllBenchmarkConstraint], children)
	for field := range rules {
		field := field
		var rule Rule[lossyAllBenchmarkConstraint]
		ordered := operator == "Ordered" || operator == "Mixed" && field%2 == 1
		if ordered {
			rule = GreaterOrEqual(func(value lossyAllBenchmarkConstraint) (int, bool) {
				return value.thresholds[field], value.present[field]
			}, cmp.Compare[int])
		} else {
			rule = Include(func(value lossyAllBenchmarkConstraint) (string, bool) {
				return value.values[field], value.present[field]
			})
		}
		if inspectors != nil {
			rule = Inspect(&inspectors[field], rule)
		}
		rules[field] = rule
	}
	return All(rules...)
}

func BenchmarkLossyAllOrderedPlanning(b *testing.B) {
	constraints, ids := lossyAllBenchmarkData(lossyAllBenchmarkEntries)
	for _, children := range []int{2, 4} {
		exactBytes := lossyAllBenchmarkExactBytesForSchema(
			b,
			constraints,
			ids,
			lossyAllOrderedBenchmarkSchema(children),
		)
		b.Run(fmt.Sprintf("Children%d/Budget75", children), func(b *testing.B) {
			limit := exactBytes * 3 / 4
			builder := New[lossyAllBenchmarkConstraint, int](
				Lossy(lossyAllOrderedBenchmarkSchema(children), MemoryLimit(limit)),
			)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				index, err := builder.Build(Zip(constraints, ids))
				if err != nil {
					b.Fatal(err)
				}
				lossyAllBenchmarkIndex = index
			}
			b.ReportMetric(float64(limit), "limit-bytes")
		})
	}
}

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (Exact)
// 3267 ns/op, 1136 B/op, 9 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkLossyAllSearchQuality(b *testing.B) {
	constraints, ids := lossyAllBenchmarkData(lossyAllBenchmarkEntries)
	const children = 4
	exactBytes := lossyAllBenchmarkExactBytes(b, constraints, ids, children)
	for _, tc := range []struct {
		name    string
		percent uint64
	}{
		{name: "Exact", percent: 100},
		{name: "Budget50", percent: 50},
		{name: "Budget25", percent: 25},
	} {
		b.Run(tc.name, func(b *testing.B) {
			schema := lossyAllBenchmarkSchema(children)
			if tc.percent != 100 {
				schema = Lossy(schema, MemoryLimit(exactBytes*tc.percent/100))
			}
			index, err := New[lossyAllBenchmarkConstraint, int](schema).Build(Zip(constraints, ids))
			if err != nil {
				b.Fatal(err)
			}
			queries := constraints[:256]
			var matches []int
			var totalMatches uint64
			for _, query := range queries {
				matches = matches[:0]
				matchesRows := [][]int{matches}
				index.Search([]lossyAllBenchmarkConstraint{query}, matchesRows)
				matches = matchesRows[0]
				totalMatches += uint64(len(matches))
			}
			exactMatches := uint64(len(queries))
			falsePositives := totalMatches - exactMatches
			possibleFalsePositives := uint64(len(queries)) * uint64(len(constraints)-1)
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				matches = matches[:0]
				matchesRows := [][]int{matches}
				index.Search([]lossyAllBenchmarkConstraint{queries[i%len(queries)]}, matchesRows)
				matches = matchesRows[0]
			}
			b.ReportMetric(float64(totalMatches)/float64(len(queries)), "candidates/query")
			b.ReportMetric(float64(falsePositives)/float64(possibleFalsePositives), "false-positive-rate")
			lossyAllBenchmarkIndex = index
		})
	}
}

// Repeated and rotating inputs each cover 100 conditions per operation.
// M1 Max, Go 1.27.3, CPU=1, 10x smoke (Budget100/Repeated/Batch=100)
// 8525 ns/op, 0 B/op, 0 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkLossyAllSearchRuntime(b *testing.B) {
	constraints, ids := lossyAllBenchmarkData(lossyAllBenchmarkEntries)
	const children = 4
	exactBytes := lossyAllBenchmarkExactBytes(b, constraints, ids, children)
	queries := constraints[:256]
	for _, percent := range []uint64{100, 50, 25} {
		b.Run(fmt.Sprintf("Budget%d", percent), func(b *testing.B) {
			schema := lossyAllBenchmarkSchema(children)
			if percent != 100 {
				schema = Lossy(schema, MemoryLimit(exactBytes*percent/100))
			}
			index, err := New[lossyAllBenchmarkConstraint, int](schema).Build(Zip(constraints, ids))
			if err != nil {
				b.Fatal(err)
			}
			for _, mode := range []string{"Repeated", "Rotating"} {
				for _, size := range []int{1, 100} {
					b.Run(fmt.Sprintf("%s/Batch=%d", mode, size), func(b *testing.B) {
						benchmarkLossyAllBatch(b, index, queries, mode, size)
					})
				}
			}
			lossyAllBenchmarkIndex = index
		})
	}
}

func benchmarkLossyAllBatch(
	b *testing.B, index *Index[lossyAllBenchmarkConstraint, int],
	queries []lossyAllBenchmarkConstraint, mode string, size int,
) {
	sequence := make([]lossyAllBenchmarkConstraint, len(queries)+99)
	for i := range sequence {
		sequence[i] = queries[0]
		if mode == "Rotating" {
			sequence[i] = queries[i%len(queries)]
		}
	}
	found := make([][]int, 100)
	index.Search(sequence[:100], found)
	b.ReportAllocs()
	b.ResetTimer()
	for n := range b.N {
		start := n * 100 % len(queries)
		batch := sequence[start : start+100]
		for i := range found {
			found[i] = found[i][:0]
		}
		for i := 0; i < len(batch); i += size {
			index.Search(batch[i:i+size], found[i:i+size])
		}
	}
}

// BenchmarkLossyScaleSearch measures latency, allocation traffic, candidate
// amplification, and observed false positives over the same scale matrix.
//
// M1 Max, Go 1.27.3, CPU=1, 1x smoke (Entries10000/Equality/Budget100)
// 7209 ns/op, 1144 B/op, 9 allocs/op. See docs/production-public-benchmark.md.
//
//nolint:gocognit // The benchmark matrix stays together to preserve comparability.
func BenchmarkLossyScaleSearch(b *testing.B) {
	for _, entries := range []int{10_000, 100_000, 1_000_000} {
		constraints, ids := lossyAllBenchmarkData(entries)
		queries := constraints[:16]
		for _, operator := range []struct {
			name   string
			schema Rule[lossyAllBenchmarkConstraint]
		}{
			{name: "Equality", schema: lossyAllBenchmarkSchema(4)},
			{name: "Ordered", schema: lossyAllOrderedBenchmarkSchema(4)},
		} {
			exactBytes := lossyAllBenchmarkExactBytesForSchema(b, constraints, ids, operator.schema)
			exactIndex, err := New[lossyAllBenchmarkConstraint, int](operator.schema).Build(Zip(constraints, ids))
			if err != nil {
				b.Fatal(err)
			}
			var exactMatches []int
			var exactTotal uint64
			for _, query := range queries {
				exactMatches = exactMatches[:0]
				exactMatchesRows := [][]int{exactMatches}
				exactIndex.Search([]lossyAllBenchmarkConstraint{query}, exactMatchesRows)
				exactMatches = exactMatchesRows[0]
				exactTotal += uint64(len(exactMatches))
			}

			for _, percent := range []uint64{100, 50, 25} {
				b.Run(fmt.Sprintf("Entries%d/%s/Budget%d", entries, operator.name, percent), func(b *testing.B) {
					schema := operator.schema
					if percent != 100 {
						schema = Lossy(schema, MemoryLimit(exactBytes*percent/100))
					}
					accountedBytes := exactBytes
					if percent != 100 {
						accountedBytes = lossyAllBenchmarkAccountedBytes(b, constraints, ids, schema)
					}
					index, err := New[lossyAllBenchmarkConstraint, int](schema).Build(Zip(constraints, ids))
					if err != nil {
						b.Fatal(err)
					}
					var matches []int
					var totalMatches uint64
					for _, query := range queries {
						matches = matches[:0]
						matchesRows := [][]int{matches}
						index.Search([]lossyAllBenchmarkConstraint{query}, matchesRows)
						matches = matchesRows[0]
						totalMatches += uint64(len(matches))
					}
					falsePositives := totalMatches - exactTotal
					possibleFalsePositives := uint64(len(queries)*entries) - exactTotal

					b.ReportAllocs()
					b.ResetTimer()
					for i := range b.N {
						matches = matches[:0]
						matchesRows := [][]int{matches}
						index.Search([]lossyAllBenchmarkConstraint{queries[i%len(queries)]}, matchesRows)
						matches = matchesRows[0]
					}
					b.ReportMetric(float64(totalMatches)/float64(len(queries)), "candidates/query")
					b.ReportMetric(float64(accountedBytes), "accounted-B/index")
					if possibleFalsePositives != 0 {
						b.ReportMetric(float64(falsePositives)/float64(possibleFalsePositives), "false-positive-rate")
					}
					lossyAllBenchmarkIndex = index
				})
			}
		}
	}
}

func lossyAllBenchmarkExactBytes(
	b testing.TB,
	constraints []lossyAllBenchmarkConstraint,
	ids []int,
	children int,
) uint64 {
	b.Helper()
	return lossyAllBenchmarkExactBytesForSchema(b, constraints, ids, lossyAllBenchmarkSchema(children))
}

func lossyAllBenchmarkExactBytesForSchema(
	b testing.TB,
	constraints []lossyAllBenchmarkConstraint,
	ids []int,
	schema Rule[lossyAllBenchmarkConstraint],
) uint64 {
	b.Helper()
	var inspector Inspector
	_, err := New[lossyAllBenchmarkConstraint, int](Inspect(
		&inspector,
		Lossy(schema, MemoryLimit(^uint64(0))),
	)).Build(Zip(constraints, ids))
	if err != nil {
		b.Fatal(err)
	}
	usage, ok := inspector.Snapshot().MemoryUsage()
	if !ok {
		b.Fatal("exact memory usage is unavailable")
	}
	return usage
}

func lossyAllBenchmarkAccountedBytes(
	b testing.TB,
	constraints []lossyAllBenchmarkConstraint,
	ids []int,
	schema Rule[lossyAllBenchmarkConstraint],
) uint64 {
	b.Helper()
	var inspector Inspector
	_, err := New[lossyAllBenchmarkConstraint, int](Inspect(&inspector, schema)).Build(Zip(constraints, ids))
	if err != nil {
		b.Fatal(err)
	}
	usage, ok := inspector.Snapshot().MemoryUsage()
	if !ok {
		b.Fatal("accounted memory usage is unavailable")
	}
	return usage
}
