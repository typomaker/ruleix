package ruleix

import (
	"fmt"
	"os"
	"runtime"
	"testing"
)

// Use the same probes as BenchmarkSizing. A smaller previous index is held
// alive during growth, but cannot be an oracle for a different input.
// M1 Max, Go 1.27.3, P1 GOGC100, 1024x, RULEIX_SIZE_WIDE=1. The 1M to 10
// refresh allocated 3560 bytes in 17 us before the getter lifetime adjustment.
func BenchmarkSizingChange(b *testing.B) {
	cases := [][3]int{{100000, 100000, 100000}, {100000, 105000, 0}, {100000, 110000, 0},
		{100000, 200000, 0}, {100000, 10000, 0}, {100000, 10, 0}, {100000, 10, 10},
		{100000, 100000, 10000}, {100000, 100000, 1000000}, {0, 100000, 1000000}, {0, 100000, 10000}}
	if os.Getenv("RULEIX_SIZE_WIDE") != "" {
		cases = append(cases, [3]int{1000000, 10, 0}, [3]int{1000000, 1000000, 0}, [3]int{10000000, 100000, 0})
	}
	for _, c := range cases {
		prior, n, hint := c[0], c[1], c[2]
		b.Run(fmt.Sprintf("%d-%d-%d", prior, n, hint), func(b *testing.B) {
			rows, ids := coverFixture("wide", max(prior, n))
			s := New[geoRow, int](geoSchema())
			old, err := s.Build(Zip(rows[:prior], ids[:prior]))
			if err != nil {
				b.Fatal(err)
			}
			if prior == 1000000 && n == prior {
				small, err := s.Build(Zip(rows[:10], ids[:10]))
				if err != nil {
					b.Fatal(err)
				}
				runtime.KeepAlive(small)
			}
			sizingPass(b, s, rows[:n], ids[:n], sizingBank(rows[:n], 1), nil, hint)
			runtime.KeepAlive(old)
		})
	}
}

// Compare storage and random candidate refinement independently of directories.
// Use -benchtime=1000000x. The extra indirection is paid on every candidate.
// M1 Max, Go 1.27.3, P1 GOGC100, five runs. Compact, segmented and flattened
// used 41.94/41.95/83.89 MB with 13.22/15.59/13.44 ns per refinement.
func BenchmarkSizingLayout(b *testing.B) {
	const n = 1 << 20
	const shift = 15
	rows, _ := coverFixture("wide", n)
	q := rows[0].p.vector()
	for _, mode := range []string{"compact", "segmented", "flatten"} {
		b.Run(mode, func(b *testing.B) {
			var a, z runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			flat, blocks := sizingLayout(rows, mode, shift)
			runtime.ReadMemStats(&z)
			hits := 0
			b.ResetTimer()
			if flat != nil {
				for j := range b.N {
					i := (j * 7919) & (n - 1)
					if flat[i].contains(q) {
						hits++
					}
				}
			} else {
				for j := range b.N {
					i := (j * 7919) & (n - 1)
					if blocks[i>>shift][i%(1<<shift)].contains(q) {
						hits++
					}
				}
			}
			b.StopTimer()
			b.ReportMetric(float64(z.TotalAlloc-a.TotalAlloc), "build-B")
			b.ReportMetric(float64(hits), "matches")
		})
	}
}

func sizingLayout(rows []geoRow, mode string, shift uint) ([]geoCircle, [][]geoCircle) {
	n := len(rows)
	var blocks [][]geoCircle
	var flat []geoCircle
	if mode == "compact" {
		flat = make([]geoCircle, n)
	}
	for i, row := range rows {
		c := newGeoCircle(row.p, row.meters, uint32(i))
		if mode == "compact" {
			flat[i] = c
			continue
		}
		if i%(1<<shift) == 0 {
			blocks = append(blocks, make([]geoCircle, 1<<shift))
		}
		blocks[i>>shift][i%(1<<shift)] = c
	}
	if mode == "flatten" {
		flat = make([]geoCircle, 0, n)
		for _, block := range blocks {
			flat = append(flat, block...)
		}
		blocks = nil
	}
	return flat, blocks
}

// Replay one growth step or a single small refresh followed by recovery.
// Only the forecast varies. Generation and the first build are outside timing.
// M1 Max, Go 1.27.3, P1 GOGC100, 1024x, three runs. With 80% retention
// the 100k recovery used 14.65 MB in 14.76 ms vs 19.05 MB with a reset.
func BenchmarkSizingPolicy(b *testing.B) {
	const base = 100000
	rows, ids := coverFixture("wide", 2*base)
	for _, growth := range []int{0, 5, 10, 100} {
		for _, margin := range []int{0, 5, 10, 25} {
			b.Run(fmt.Sprintf("growth-%d/margin-%d", growth, margin), func(b *testing.B) {
				n := base * (100 + growth) / 100
				s := New[geoRow, int](geoSchema())
				old, err := s.Build(Zip(rows[:base], ids[:base]))
				if err != nil {
					b.Fatal(err)
				}
				s.hints.nodes[0].circles = uint32(base * (100 + margin) / 100)
				sizingPass(b, s, rows[:n], ids[:n], sizingBank(rows[:n], 1), nil, 0)
				runtime.KeepAlive(old)
			})
		}
	}
	for _, n := range []int{10, base} {
		for _, weight := range []int{0, 50, 80, 90, 100} {
			b.Run(fmt.Sprintf("return-%d/keep-%d", n, weight), func(b *testing.B) {
				s := New[geoRow, int](geoSchema())
				old, err := s.Build(Zip(rows[:10], ids[:10]))
				if err != nil {
					b.Fatal(err)
				}
				forecast := 10 + (base-10)*weight/100
				s.hints.forecast, s.hints.uniqueIDs, s.hints.nodes[0].circles = forecast, forecast, uint32(forecast)
				sizingPass(b, s, rows[:n], ids[:n], sizingBank(rows[:n], 1), nil, 0)
				runtime.KeepAlive(old)
			})
		}
	}
}
