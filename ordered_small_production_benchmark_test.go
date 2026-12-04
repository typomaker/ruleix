package ruleix_test

import (
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strconv"
	"strings"
	"testing"

	"github.com/typomaker/ruleix"
)

// Apple M1 Max, Go 1.27.3, GOMAXPROCS=1, 500ms x3 interleaved, 38,098 rows:
// Released/bulk-native Search100 medians: 710.2/716.0 us, 332/332 allocations.
// Five-million-row 3x controls: Build 5.265/5.210 s, retained 130.424/130.424 MB.
// No small CompareBy postings occur here; no production benefit is claimed.
// Profiles, exact versions, and commands: docs/ordered-small-postings.md.
func BenchmarkOrderedSmallProduction(b *testing.B) {
	n := productionBenchmarkEntries
	if value := os.Getenv("RULEIX_ORDERED_ENTRIES"); value != "" {
		var err error
		n, err = strconv.Atoi(value)
		if err != nil {
			b.Fatal(err)
		}
	}
	rows, ids := productionBenchmarkDataN(n)
	build := func() *ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID] {
		builder := ruleix.New[productionBenchmarkConstraint, productionBenchmarkID](productionBenchmarkSchema())
		ix, err := builder.Build(ruleix.Zip(rows, ids))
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
	b.Run("Search100", func(b *testing.B) {
		queries := make([]productionBenchmarkConstraint, 100)
		out := make([][]productionBenchmarkID, 100)
		for i := range queries {
			queries[i] = productionBenchmarkQuery(100 + i%7)
			out[i] = make([]productionBenchmarkID, 0, n/100+1)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			for i := range out {
				out[i] = out[i][:0]
			}
			ix.Search(queries, out)
		}
	})
	b.Run("Retained", func(b *testing.B) {
		runtime.GC()
		var a, c runtime.MemStats
		runtime.ReadMemStats(&a)
		indexes := make([]*ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID], b.N)
		b.ResetTimer()
		for i := range indexes {
			indexes[i] = build()
		}
		b.StopTimer()
		runtime.GC()
		runtime.ReadMemStats(&c)
		b.ReportMetric(float64(int64(c.HeapAlloc)-int64(a.HeapAlloc))/float64(b.N), "retained-B/op")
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
		runtime.KeepAlive(indexes)
	})
}

func TestOrderedSmallProductionCardinality(t *testing.T) {
	rows, _ := productionBenchmarkData()
	orders := map[int]int{}
	versions := map[[3]int]int{}
	for _, row := range rows {
		if row.customerOrderCount != nil {
			orders[row.customerOrderCount.total]++
		}
		if row.platform != nil && row.platform.version != nil {
			v := row.platform.version
			versions[[3]int{v.major, v.minor, v.patch}]++
		}
	}
	t.Logf("rows=%d order-count postings=%v version postings=%v", len(rows), orders, versions)
}
