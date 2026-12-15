//go:build ruleix_exactgrid

package ruleix

import (
	"fmt"
	"math/bits"
	"runtime"
	"slices"
	"testing"
	"time"
)

// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, -benchtime=1x -count=3 -v.
// Standard 1M Current, Single and Multi averaged 118, 220 and 240 µs. See docs/geo-exact.md.
func BenchmarkExactLayouts(b *testing.B) {
	for _, n := range []int{1000, 10000, 100000, 1000000} {
		for _, layout := range []string{"standard", "compact", "islands", "global", "overlap", "skew", "extreme"} {
			if layout != "standard" && n != 10000 {
				continue
			}
			rows, ids := exactFixture(n, layout)
			for _, mode := range []gridMode{gridBVH, gridAuto, gridSingleExact, gridMultiExact, gridAdaptiveExact} {
				exactSample(b, rows, ids, mode, layout)
			}
			runtime.KeepAlive(rows)
			runtime.KeepAlive(ids)
		}
	}
}

func exactSample(b *testing.B, rows []geoRow, ids []int, mode gridMode, layout string) {
	var ix *Index[geoRow, int]
	build := sampleBuild(func() { ix = gridIndex(b, rows, ids, mode) })
	dst := [][]int{make([]int, 0, len(rows))}
	var times [2048]int64
	var total int64
	ix.Search(rows[:1], dst)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for j := range times {
		i := j * 7919 % len(rows)
		dst[0] = dst[0][:0]
		start := time.Now()
		ix.Search(rows[i:i+1], dst)
		times[j] = time.Since(start).Nanoseconds()
		total += times[j]
		if len(dst[0]) == 0 {
			b.Fatal("missing center")
		}
	}
	runtime.ReadMemStats(&after)
	slices.Sort(times[:])
	fmt.Printf("LAYOUT %s %d %d %d %d %d %d %d %d %d %d %d %d ", layout, len(rows), mode,
		build.ns, build.bytes, build.objects, build.peak, build.retained, total/2048, times[2027], times[2045],
		(after.TotalAlloc-before.TotalAlloc)/2048, (after.Mallocs-before.Mallocs)/2048)
	exactWork(ix, rows)
	runtime.KeepAlive(ix)
}

func exactWork(ix *Index[geoRow, int], rows []geoRow) {
	var candidates, checks, levels, keys int
	var links, merged uint64
	if ix.late == nil {
		tree := &ix.root.(*geoRule[geoRow]).tree
		if g := tree.grid; g != nil {
			levels, keys, links = 1, len(g.start)-1, uint64(len(g.refs))
		}
		for j := range 2048 {
			a, c := gridWork(tree, rows[j*7919%len(rows)].p.vector())
			candidates += a
			checks += c
		}
	} else {
		op := ix.late.operands[0]
		levels, keys, merged = bits.OnesCount32(op.levels), len(op.eq.values.sets), op.merged
		for i := range op.eq.values.sets {
			links += op.eq.values.sets[i].cardinality()
		}
		probe := cellProbe{geo: &op.cellGeometry}
		for j := range 2048 {
			v := rows[j*7919%len(rows)]
			op.probe(v, &probe)
			n := int(op.eq.candidateMaskPosting(v).cardinality())
			candidates += n
			checks += n
			if probe.full != nil {
				checks -= int(probe.full.cardinality())
			}
		}
	}
	fmt.Printf("%d %d %d %d %.2f %.2f\n", levels, keys, links, merged, float64(candidates)/2048, float64(checks)/2048)
}

// Measure the planner and ancestor union separately on fresh unmerged cells.
// M1 Max Go 1.27.3, GOMAXPROCS=1 GOGC=100, -benchtime=10x -count=3.
// Standard 10K sizing 64.6 µs, union 2.05 ms and 0.90 MB allocated.
func BenchmarkExactPlanning(b *testing.B) {
	for _, layout := range []string{"standard", "skew", "extreme"} {
		rows, ids := exactFixture(10000, layout)
		cs := gridIndex(b, rows, ids, gridBVH).root.(*geoRule[geoRow]).tree.circles
		b.Run(layout+"/sizes", func(b *testing.B) {
			g := cellGeometry{standalone: true}
			for b.Loop() {
				g.sizes(cs, gridAdaptiveExact)
			}
		})
		b.Run(layout+"/union", func(b *testing.B) {
			for b.Loop() {
				b.StopTimer()
				g := cellGeometry{standalone: true}
				var idx equalityIndex[uint64]
				_, spacing := g.sizes(cs, gridMultiExact)
				for i := range cs {
					level := cellLevel(max(spacing, .65*exactRadius(&cs[i])))
					g.levels |= 1 << level
					g.addCircle(&idx, &cs[i], level)
				}
				b.StartTimer()
				g.mergeLevels(&idx, 128*uint64(len(cs)))
			}
		})
	}
}
