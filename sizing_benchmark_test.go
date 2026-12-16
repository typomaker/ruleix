package ruleix

import (
	"cmp"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"testing"
	"time"
)

// SizeBenchForTest shares the exact same lifecycle with the external dump.
func SizeBenchForTest[T any, ID comparable](b *testing.B, rule Rule[T], rows []T, ids []ID, bank [][]T) {
	b.Helper()
	for _, hint := range []bool{false, true} {
		expected := 0
		name := "plain"
		if hint {
			expected = len(rows)
			name = "hint"
		}
		b.Run(name, func(b *testing.B) {
			s := New[T, ID](rule)
			var prior *Index[T, ID]
			for _, phase := range []string{"cold", "repeat"} {
				b.Run(phase, func(b *testing.B) {
					if phase == "cold" || prior == nil {
						s = New[T, ID](rule)
						prior = nil
						if phase == "repeat" {
							var err error
							prior, err = s.Build(Zip(rows, ids))
							if err != nil {
								b.Fatal(err)
							}
						}
					}
					prior = sizingPass(b, s, rows, ids, bank, prior, expected)
				})
			}
			runtime.KeepAlive(prior)
		})
	}
}

func sizingPass[T any, ID comparable](b *testing.B, s *Schema[T, ID], rows []T, ids []ID, bank [][]T,
	prior *Index[T, ID], expected int) *Index[T, ID] {
	b.Helper()
	var a, z, live, mid runtime.MemStats
	runtime.GC()
	runtime.GC()
	gc := os.Getenv("RULEIX_SIZE_GC") != ""
	previous := 0
	if !gc {
		previous = debug.SetGCPercent(-1)
	}
	runtime.ReadMemStats(&a)
	start := time.Now()
	var builder *Builder[T, ID]
	if expected > 0 {
		builder = s.NewBuilder(WithExpectedRows(expected))
	} else {
		builder = s.NewBuilder()
	}
	peak := a.HeapAlloc
	for i, v := range rows {
		if err := builder.Add(v, ids[i]); err != nil {
			b.Fatal(err)
		}
		if gc && (i%65536 == 65535 || i+1 == len(rows)) {
			runtime.ReadMemStats(&mid)
			peak = max(peak, mid.HeapAlloc)
		}
	}
	ix, err := builder.Build()
	elapsed := time.Since(start)
	if err != nil {
		b.Fatal(err)
	}
	runtime.ReadMemStats(&z)
	runtime.GC()
	runtime.ReadMemStats(&live)
	runtime.KeepAlive(prior)
	runtime.KeepAlive(rows)
	runtime.KeepAlive(ids)
	if !gc {
		debug.SetGCPercent(previous)
	}
	sizingSearch(b, ix, prior, bank)
	b.ReportMetric(float64(elapsed.Nanoseconds()), "build-ns")
	b.ReportMetric(float64(z.TotalAlloc-a.TotalAlloc), "build-B")
	b.ReportMetric(float64(z.Mallocs-a.Mallocs), "objects")
	b.ReportMetric(float64(max(peak, z.HeapAlloc)-a.HeapAlloc), "peak-B")
	b.ReportMetric(float64(int64(live.HeapAlloc)-int64(a.HeapAlloc)), "live-B")
	return ix
}

func sizingSearch[T any, ID comparable](b *testing.B, ix, prior *Index[T, ID], bank [][]T) {
	dst := make([][]ID, len(bank[0]))
	want := make([][]ID, len(dst))
	for _, q := range bank {
		for i := range dst {
			dst[i] = dst[i][:0]
			want[i] = want[i][:0]
		}
		ok := ix.Search(q, dst)
		if prior != nil && (ok != prior.Search(q, want) || !slices.EqualFunc(dst, want, slices.Equal[[]ID])) {
			b.Fatal("ordered results changed across builds")
		}
	}
	times := make([]int64, b.N)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		for j := range dst {
			dst[j] = dst[j][:0]
		}
		start := time.Now()
		ix.Search(bank[i%len(bank)], dst)
		times[i] = time.Since(start).Nanoseconds()
	}
	b.StopTimer()
	slices.Sort(times)
	for _, p := range []int{500, 950, 990, 999} {
		b.ReportMetric(float64(times[(p*b.N+999)/1000-1]), fmt.Sprintf("p%g-ns", float64(p)/10))
	}
}

// Go 1.27.3, Apple M1 Max, GOMAXPROCS=1 GOGC=100, -benchtime=1024x -benchmem.
// At 10M with RULEIX_SIZE_WIDE=1, plain cold/repeat allocated 1480/769 MB,
// hinted 765/765 MB. Hinted cold took 3.76 s and retained 639 MB.
func BenchmarkSizing(b *testing.B) {
	sizes := []int{1, 12, 64, 256, 512, 1000, 10000, 100000, 1000000}
	if os.Getenv("RULEIX_SIZE_WIDE") != "" {
		sizes = append(sizes, gridOffset, gridOffset+1, gridOffset+2, 10000000)
	}
	for _, n := range sizes {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rows, ids := coverFixture("wide", n)
			SizeBenchForTest(b, geoSchema(), rows, ids, sizingBank(rows, 1))
		})
	}
}
func sizingBank(rows []geoRow, width int) [][]geoRow {
	bank := make([][]geoRow, 1024)
	for i := range bank {
		bank[i] = make([]geoRow, width)
		for j := range width {
			bank[i][j] = rows[((i*7919)+j)%len(rows)]
		}
	}
	return bank
}

// Same settings as BenchmarkSizing. Exercise the common Build paths.
// With 10k rows and a hint, cold Exact/Between/All used 1.08/0.72/1.50 MB
// in 0.55/1.83/3.51 ms (three 1024x samples, median).
func BenchmarkSizingRules(b *testing.B) {
	for _, name := range []string{"regional", "remote", "linear", "empty", "compact", "identical", "outliers", "polar",
		"islands", "world1", "world10", "world100", "world500", "world1000", "partial", "signed", "mixed", "cm", "dispersed",
		"clustered", "overlap", "short", "medium", "long", "tiers", "full", "nested", "inspect", "exclude", "wild", "limited",
		"tight", "loose", "shared", "chains", "exact", "few", "ordered", "between", "compare", "all"} {
		b.Run(name, func(b *testing.B) {
			rows, ids := coverFixture(name, 10000)
			rule := coverSchema(name)
			key := func(r geoRow) (int, bool) { return r.group, true }
			upper := func(r geoRow) (int, bool) { return r.group + 4, true }
			op := func(r geoRow) (Operator, bool) { return Operator(r.group % 5), true }
			switch name {
			case "exact":
				for i := range rows {
					rows[i].group = i
				}
				rule = Include(key)
			case "few":
				rule = Include(key)
			case "ordered":
				rule = GreaterOrEqual(key, cmp.Compare[int])
			case "between":
				rule = Between(key, upper, cmp.Compare[int])
			case "compare":
				rule = CompareBy(key, op, cmp.Compare[int])
			case "all":
				rule = All(Include(key), Between(key, upper, cmp.Compare[int]), geoSchema())
			}
			SizeBenchForTest(b, rule, rows, ids, sizingBank(rows, 1))
		})
	}
}
