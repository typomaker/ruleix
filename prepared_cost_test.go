package ruleix

import (
	"fmt"
	"iter"
	"math/rand/v2"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"testing"
	"time"
)

// The scale fixture streams entries so the input corpus does not count
// towards the index's live heap. Gate membership is independent of slot
// order. Every 31st ID in the mixed fixture gets a second stored circle.
func preparedEntries(n int, layout string) iter.Seq2[wideRow, int] {
	return func(yield func(wideRow, int) bool) {
		rng := rand.New(rand.NewPCG(1234, 17))
		groups := n / 256
		for i := range n {
			gate, slot := i%groups, i/groups
			lat := float64(gate%120) - 60
			if layout == "scatter" {
				lat = 150*rng.Float64() - 75
			}
			if layout == "blocks" {
				lat += float64(slot/64) * 3
			}
			v := wideRow{gate: gate, tag: i % 3, from: i % 16, until: 20 + i%16,
				point: GeoPoint{Lat: lat + rng.Float64()*.006, Lon: 10 + rng.Float64()*.006}}
			if layout == "mixed" {
				v.noTag = i%13 == 0
				v.noPoint = i%17 == 0
				v.noFrom = i%11 == 0
				v.noUntil = i%19 == 0
			}
			if !yield(v, i) {
				return
			}
			if layout == "mixed" && i%31 == 0 {
				v.point.Lat -= 2
				if !yield(v, i) {
					return
				}
			}
		}
	}
}

func preparedSchema(shape, layout string) Rule[wideRow] {
	if layout != "radii" {
		return wideSchema(shape)
	}
	return All(Include(func(v wideRow) (int, bool) { return v.gate, true }),
		WithinRadiusBy(func(v wideRow) (GeoPoint, bool) { return v.point, true },
			func(v wideRow) (float64, bool) { return []float64{0, 100, 500, 5000, 10000000}[v.from%5], true }))
}

func preparedBank(n int) [][]wideRow {
	rng := rand.New(rand.NewPCG(3, 19))
	bank := make([][]wideRow, 32)
	for j := range bank {
		q := make([]wideRow, 100)
		for i := range q {
			gate := (j*19 + i/8) % (n / 256)
			lat := float64(gate%120) - 60
			if i%4 == 0 {
				lat += 10
			}
			q[i] = wideRow{gate: gate, tag: i % 3, from: i % 24, until: 18 + i%20,
				point: GeoPoint{Lat: lat + .007*rng.Float64(), Lon: 10 + .007*rng.Float64()}}
		}
		bank[j] = q
	}
	return bank
}

func trialIndex(
	b testing.TB, schema Rule[wideRow], entries iter.Seq2[wideRow, int], f groupFeatures,
) *Index[wideRow, int] {
	ix, _, err := buildIndexPhysicalAliases[wideRow, int](schema, entries, true, &buildStatistics{}, buildOptions{
		fallback:               referenceGeo,
		compilePhysicalAliases: true, compileStrictAntonyms: true, enableStreaming: true, groups: f,
	})
	if err != nil {
		b.Fatal(err)
	}
	return ix
}

type buildSample struct {
	ns             int64
	bytes, objects uint64
	retained, peak int64
}

func sampleBuild(build func()) buildSample {
	runtime.GC()
	runtime.GC()
	old := debug.SetGCPercent(-1)
	var a, b, live runtime.MemStats
	runtime.ReadMemStats(&a)
	start := time.Now()
	build()
	elapsed := time.Since(start).Nanoseconds()
	runtime.ReadMemStats(&b)
	debug.SetGCPercent(old)
	runtime.GC()
	runtime.ReadMemStats(&live)
	return buildSample{elapsed, b.TotalAlloc - a.TotalAlloc, b.Mallocs - a.Mallocs,
		int64(live.HeapAlloc) - int64(a.HeapAlloc), int64(b.HeapAlloc) - int64(a.HeapAlloc)}
}

func sampleQueries(ix *Index[wideRow, int], bank [][]wideRow) (int64, int64, uint64, uint64) {
	dst := make([][]int, 100)
	for i := range dst {
		dst[i] = make([]int, 0, 512)
	}
	for _, q := range bank {
		preparedSearch(ix, q, dst)
	}
	var times [256]int64
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	for j := range times {
		q := bank[j%len(bank)]
		start := time.Now()
		preparedSearch(ix, q, dst)
		times[j] = time.Since(start).Nanoseconds()
	}
	runtime.ReadMemStats(&b)
	slices.Sort(times[:])
	return times[128], times[253], (b.TotalAlloc - a.TotalAlloc) / 256, (b.Mallocs - a.Mallocs) / 256
}

func printTrial(name, shape, layout string, n int, build buildSample, ix *Index[wideRow, int], bank [][]wideRow) {
	median, p99, bytes, objects := sampleQueries(ix, bank)
	fmt.Printf("COST %s %s %s %d %d %d %d %d %d %d %d %d %d\n", name, shape, layout, n,
		build.ns, build.bytes, build.objects, build.retained, build.peak, median, p99, bytes, objects)
}

// M1 Max Go 1.27.3 EBG mixed Base vs H. Build 13.49 -> 16.22 ms,
// live 100.19 -> 97.39 B/ID, median W100 Search 1497.08 -> 275.75 us.
// GOMAXPROCS=1 GOGC=100, -benchtime=1x -v, three processes. Cold builds
// with GC suspended measure incremental peak Go heap. See docs/prepared-groups.md.
func BenchmarkPreparedCost(b *testing.B) {
	for _, c := range []struct{ shape, layout string }{
		{"EBG", "mixed"}, {"B", "cluster"}, {"G", "cluster"}, {"EG", "cluster"}, {"BG", "cluster"},
		{"G", "scatter"}, {"G", "blocks"}, {"G", "radii"},
	} {
		const n = 16384
		entries := preparedEntries(n, c.layout)
		bank := preparedBank(n)
		schema := preparedSchema(c.shape, c.layout)
		for _, t := range groupTrials {
			var ix *Index[wideRow, int]
			sample := sampleBuild(func() { ix = trialIndex(b, schema, entries, t.f) })
			printTrial(t.name, c.shape, c.layout, n, sample, ix, bank)
		}
	}
}

// M1 Max, Go 1.27.3, 10M IDs, Base vs H. Estimated Build 18.97 -> 19.51 s,
// live 134.85 -> 131.64 B/ID, median W100 Search 360.63 -> 237.54 us.
// All modes share the identical build prefix. Measure its cold heap peak
// separately, then time each terminal pass in isolation before publication.
// Run with GOMAXPROCS=1 GOGC=100 -benchtime=1x -v.
func BenchmarkPreparedScale(b *testing.B) {
	for _, n := range []int{100000, 1000000, 10000000} {
		if only := os.Getenv("RULEIX_SCALE"); only != "" && only != fmt.Sprint(n) {
			continue
		}
		bank := preparedBank(n)
		entries := preparedEntries(n, "cluster")
		schema := preparedSchema("G", "cluster")
		var ix *Index[wideRow, int]
		prefix := sampleBuild(func() { ix = trialIndex(b, schema, entries, 0) })
		root := ix.root.(*allRule[wideRow])
		for _, t := range groupTrials {
			ix.prepared = nil
			phase := sampleBuild(func() { ix.prepared = root.prepareGroups(t.f) })
			phase.ns += prefix.ns
			phase.bytes += prefix.bytes
			phase.objects += prefix.objects
			phase.retained += prefix.retained
			phase.peak += prefix.peak
			printTrial(t.name, "G", "scale", n, phase, ix, bank)
		}
		runtime.KeepAlive(ix)
	}
}
