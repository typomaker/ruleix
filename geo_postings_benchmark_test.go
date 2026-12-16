package ruleix

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

// Run with -benchtime=1x -v. Keep the fixture and query bank outside the
// measured regions. Each query changes the first location in the batch.
// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, 512 shapes at .003 degrees:
// 100 distinct points, median 179.88 us original and 26.54 us adaptive.
func BenchmarkGeoPostingMatrix(b *testing.B) {
	for _, layout := range []struct {
		homes   int
		spacing float64
	}{{128, .003}, {512, .003}, {4096, .003}, {128, .0003}, {128, .00001}} {
		rows, ids := postingFixture(layout.homes, layout.spacing)
		for mode := geoFeatures(0); mode <= geoAdaptive; mode++ {
			var ix *Index[geoRow, int]
			cost := sampleBuild(func() { ix = postingIndex(b, postingSchema(), rows, ids, mode) })
			tree := ix.root.(*allRule[geoRow]).children[1].(*geoRule[geoRow])
			fmt.Println("INDEX", layout.homes, layout.spacing, mode, len(tree.tree.circles),
				cost.ns, cost.bytes, cost.objects, cost.retained, cost.peak)
			for _, points := range []int{1, 4, 100} {
				postingSamples(ix, rows, points, mode, layout.homes, layout.spacing)
			}
			runtime.KeepAlive(ix)
		}
	}
}

func postingSamples(ix *Index[geoRow, int], rows []geoRow, points int, mode geoFeatures, homes int, spacing float64) {
	var q [100]geoRow
	var dst [100][]int
	for j := range dst {
		dst[j] = make([]int, 0, 512)
	}
	ix.Search(q[:], dst[:])
	var a, z runtime.MemStats
	var samples [256]int64
	runtime.ReadMemStats(&a)
	for i := range samples {
		for j := range q {
			q[j] = rows[i+j%points]
			q[j].group = j % 7
			dst[j] = dst[j][:0]
		}
		start := time.Now()
		ix.Search(q[:], dst[:])
		samples[i] = time.Since(start).Nanoseconds()
	}
	runtime.ReadMemStats(&z)
	slices.Sort(samples[:])
	fmt.Println("POST", homes, spacing, mode, points, samples[128], samples[243], samples[253], samples[255],
		z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
}

// Pair BenchmarkGeoSearch's fixed point with a rotating point sample and
// isolate Build's retained heap from the fixture. Run with -benchtime=1x -v.
// Same environment, 1M rows, adaptive p50 132.25 us and 79.40 MB live.
// See docs/geo-postings.md for all modes and the fixed-point control.
func BenchmarkGeoPostingScale(b *testing.B) {
	for _, n := range []int{1000, 10000, 100000, 1000000} {
		rows, ids := geoFixture(n)
		for mode := geoFeatures(0); mode <= geoAdaptive; mode++ {
			var ix *Index[geoRow, int]
			cost := sampleBuild(func() { ix = postingIndex(b, geoSchema(), rows, ids, mode) })
			dst := [][]int{make([]int, 0, n)}
			ix.Search(rows[:1], dst)
			var a, z runtime.MemStats
			var samples [1024]int64
			runtime.ReadMemStats(&a)
			for j := range samples {
				k := j % len(rows)
				dst[0] = dst[0][:0]
				start := time.Now()
				ix.Search(rows[k:k+1], dst)
				samples[j] = time.Since(start).Nanoseconds()
			}
			runtime.ReadMemStats(&z)
			slices.Sort(samples[:])
			fmt.Println("SCALE", n, mode, cost.ns, cost.bytes, cost.objects, cost.retained, cost.peak,
				samples[512], samples[972], samples[1013], samples[1022], z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
			runtime.KeepAlive(ix)
			runtime.KeepAlive(ids)
		}
	}
}
