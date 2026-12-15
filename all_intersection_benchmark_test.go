package ruleix

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/RoaringBitmap/roaring/v2"
)

// A fixed candidate slice and independent right-hand set expose the cost
// of projecting global IDs back to slots. Rotate timing order across seeds.
type intersectionFixture struct {
	ids    []uint32
	active uint64
	right  *roaring.Bitmap
}

func makeIntersection(n, k, card int, run bool, seed uint64) intersectionFixture {
	rng := rand.New(rand.NewPCG(seed, uint64(n+card+k)))
	f := intersectionFixture{ids: make([]uint32, k), right: roaring.New(), active: batchAllBits(min(64, k))}
	start := rng.IntN(n - k + 1)
	for i, v := range rng.Perm(n)[:k] {
		if run {
			v = start + i
		}
		f.ids[i] = uint32(v)
	}
	slices.Sort(f.ids)
	for _, v := range rng.Perm(n)[:card] {
		f.right.Add(uint32(v))
	}
	return f
}

func (f intersectionFixture) expected() uint64 {
	var result uint64
	for i, id := range f.ids {
		if f.right.Contains(id) {
			result |= 1 << i
		}
	}
	return result & f.active
}

func (f intersectionFixture) posting(mode intersectionMode, n int) *equalitySet {
	s := &equalitySet{bits: f.right}
	if mode == intersectionAuto {
		s.prepareProjection(mode, n, projectionLimit)
	} else {
		s.project(mode, n)
	}
	return s
}

func (f intersectionFixture) measure(s *equalitySet, loops int, mode intersectionMode) int64 {
	var result uint64
	start := time.Now()
	if mode == intersectionCurrent {
		for range loops {
			result ^= probeSlots(s, f.ids, f.active)
		}
	} else {
		for range loops {
			result ^= s.intersectSlots(f.ids, f.active)
		}
	}
	elapsed := time.Since(start).Nanoseconds()
	runtime.KeepAlive(result)
	return elapsed
}

func (f intersectionFixture) compare(b *testing.B, n, card int, run bool, seed uint64) {
	want := f.expected()
	var timings [7][3]int64
	var bytes, alloc [7]uint64
	for round := range 3 {
		for offset := range len(timings) {
			j := (round + offset + int(seed)) % len(timings)
			mode := intersectionMode(j)
			s := f.posting(mode, n)
			if (mode == intersectionCurrent || mode == intersectionAuto) && card <= equalityArrayLimit {
				s = &equalitySet{}
				s.setSmall(f.right.ToArray())
			}
			if got := s.intersectSlots(f.ids, f.active); got != want {
				b.Fatal(mode, got, want)
			}
			loops := max(8, min(4096, int(1600000/max(f.measure(s, 16, mode), 1))))
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			timings[j][round] = f.measure(s, loops, mode) / int64(loops)
			runtime.ReadMemStats(&z)
			bytes[j] = (z.TotalAlloc - a.TotalAlloc) / uint64(loops)
			alloc[j] = (z.Mallocs - a.Mallocs) / uint64(loops)
		}
	}
	fmt.Printf("EXACT %d %d %d %d %t %d", seed, n, card, len(f.ids), run, bits.OnesCount64(want))
	for i := range timings {
		slices.Sort(timings[i][:])
		fmt.Printf(" %d %d %d", timings[i][1], bytes[i], alloc[i])
	}
	fmt.Println()
}

// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100 -benchtime=1x -v.
// Across 456 cells per seed the adaptive median was 16 ns vs 130.5/129 ns
// for original probes. See docs/all-intersections.md for the seven columns.
func BenchmarkAllIntersectionMatrix(b *testing.B) {
	for _, seed := range []uint64{11, 7919} {
		for _, n := range []int{512, 4096, 65536} {
			for _, card := range []int{8, 16, 32, 64, 128, 256, 512, n / 1000, n / 100, n / 16, n / 4, n / 2, n} {
				if card < 2 || card > n {
					continue
				}
				for _, k := range []int{1, 4, 8, 16, 32, 64} {
					for _, run := range []bool{false, true} {
						f := makeIntersection(n, k, card, run, seed)
						f.compare(b, n, card, run, seed)
					}
				}
			}
		}
	}
}

// Compare the payload and build cost of a physical array cutover with
// a Roaring posting. IDs are already unique and ordered in this kernel.
// The main All planner preserves original bitmaps for Local and full And.
// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100 -benchtime=1x -v.
// At 32/64 the median retained payload was 184576/183552 B per 448 postings.
// See docs/all-intersections.md for timing, allocation and threshold results.
func BenchmarkAllIntersectionStorage(_ *testing.B) {
	for _, limit := range []int{8, 16, 32, 64, 128, 256, 512} {
		for _, n := range []int{512, 4096, 65536} {
			fixtures := make([][]uint32, 0, 7)
			for _, card := range []int{8, 16, 32, 64, 128, 256, 512} {
				f := makeIntersection(n, 64, card, false, 11)
				fixtures = append(fixtures, f.right.ToArray())
			}
			var arrays [][]uint32
			var postings []*roaring.Bitmap
			sample := sampleBuild(func() {
				for range 64 {
					for _, ids := range fixtures {
						if len(ids) <= limit {
							arrays = append(arrays, slices.Clone(ids))
						} else {
							rb := roaring.New()
							for _, id := range ids {
								rb.Add(id)
							}
							postings = append(postings, rb)
						}
					}
				}
			})
			fmt.Printf("STORAGE %d %d %d %d %d %d %d\n", limit, n, sample.ns, sample.bytes,
				sample.objects, sample.peak, sample.retained)
			runtime.KeepAlive(arrays)
			runtime.KeepAlive(postings)
			runtime.KeepAlive(fixtures)
		}
	}
}
