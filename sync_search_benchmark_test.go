package ruleix_test

import (
	"cmp"
	"fmt"
	"testing"

	"github.com/typomaker/ruleix"
)

type syncBenchmarkValue struct{ key, lower, upper int }

func syncBenchmarkKey(v syncBenchmarkValue) (int, bool)   { return v.key, true }
func syncBenchmarkLower(v syncBenchmarkValue) (int, bool) { return v.lower, true }
func syncBenchmarkUpper(v syncBenchmarkValue) (int, bool) { return v.upper, true }
func syncBenchmarkSchema(mode string) ruleix.Rule[syncBenchmarkValue] {
	eq := ruleix.Include(syncBenchmarkKey)
	ordered := ruleix.GreaterOrEqual(syncBenchmarkLower, cmp.Compare[int])
	interval := ruleix.Between(syncBenchmarkLower, syncBenchmarkUpper, cmp.Compare[int])
	switch mode {
	case "equality":
		return eq
	case "ordered":
		return ordered
	case "between":
		return interval
	case "exclusion":
		return ruleix.All(eq, ruleix.Exclude(syncBenchmarkLower))
	case "lossy":
		return ruleix.Lossy(ruleix.All(eq, interval), ruleix.MemoryLimit(1<<16))
	default:
		return ruleix.All(eq, ordered, interval)
	}
}

func syncBenchmarkData() ([]syncBenchmarkValue, []int) {
	values, ids := make([]syncBenchmarkValue, 4096), make([]int, 4096)
	for i := range values {
		values[i] = syncBenchmarkValue{i % 64, i % 128, 256 + i%128}
		ids[i] = i
	}
	return values, ids
}

// Apple M1 Max, Go 1.27.3, GOMAXPROCS=1, three interleaved 200ms runs:
// equality/1: 476.6 -> 234.8 ns, 2 -> 0 allocs; ordered/16: 182.8 -> 78.3 us.
// Baseline/candidate revisions and all modes: docs/incremental-sync-evidence.md.
// This benchmark includes the public Search lock and the request-owned context.
func BenchmarkSyncPublicSearch(b *testing.B) {
	for _, mode := range []string{"equality", "ordered", "between", "composite", "exclusion", "lossy"} {
		b.Run(mode, func(b *testing.B) {
			values, ids := syncBenchmarkData()
			ix, err := buildSyncBenchmarkIndex(ruleix.New[syncBenchmarkValue, int](syncBenchmarkSchema(mode)), values, ids)
			if err != nil {
				b.Fatal(err)
			}
			for _, size := range []int{1, 16, 100} {
				b.Run(fmt.Sprint(size), func(b *testing.B) {
					queries := make([]syncBenchmarkValue, size)
					found := make([][]int, size)
					for i := range queries {
						queries[i] = syncBenchmarkValue{i % 64, 130 + i%32, 250 + i%32}
					}
					ix.Search(queries, found)
					b.ReportAllocs()
					for b.Loop() {
						for i := range found {
							found[i] = found[i][:0]
						}
						ix.Search(queries, found)
					}
				})
			}
		})
	}
}
