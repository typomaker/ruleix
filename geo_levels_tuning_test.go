package ruleix

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func tuningFixture(profile string) ([]geoRow, []int, [][]geoRow) {
	const homes = 2048
	rng := rand.New(rand.NewPCG(levelSeed(), 313))
	p := rng.Perm(homes)
	rows := make([]geoRow, homes*8)
	ids := make([]int, len(rows))
	for i := range rows {
		k := p[i%homes]
		pos := k
		if profile == "center" {
			pos = k / 5
		}
		id := i / 16
		rows[i] = geoRow{p: GeoPoint{42 + float64(pos/64)*.001, 23 + float64(pos%64)*.0015},
			meters: LevelRadiusForTest(profile, k), group: id % 7, banned: id % 3}
		ids[i] = id
	}
	bank := make([][]geoRow, 256)
	for i := range bank {
		q := make([]geoRow, 100)
		for j := range q {
			q[j] = rows[i+j%4]
			q[j].group = j % 7
			q[j].banned = j % 3
		}
		bank[i] = q
	}
	return rows, ids, bank
}

// GOMAXPROCS=1 GOGC=100, Go 1.27.3 M1 Max, -benchtime=128x -benchmem.
// Seed 11 balanced median us for ratios 2/4/8/16 were 390.6/373.9/383.3/400.9.
// See docs/independent-levels.md for the crossed screen and holdout.
func BenchmarkLevelTuning(b *testing.B) {
	for _, profile := range []string{"mixed", "rare", "extreme", "balanced", "center", "global"} {
		b.Run(profile, func(b *testing.B) {
			runLevelTuning(b, profile)
		})
	}
}

// Isolate the coordinate calculation and a direct-mapped distance cache.
// Repetition is exact and antipodal tests always use the signed predicate.
type distanceSlot struct {
	center   geoVector
	distance float64
	valid    bool
}

func trialContains(c *geoCircle, q geoVector, cache *[64]distanceSlot) bool {
	if cache == nil || math.Signbit(c.chord2) {
		return c.contains(q)
	}
	slot := &cache[math.Float64bits(c.center[0])&63]
	if !slot.valid || slot.center != c.center {
		x, y, z := q[0]-c.center[0], q[1]-c.center[1], q[2]-c.center[2]
		*slot = distanceSlot{c.center, x*x + y*y + z*z, true}
	}
	return slot.distance <= c.chord2
}

func trialLevels(t *geoTree, q geoVector, out geoOutput, mode int) {
	m := t.post.levels
	var store [64]distanceSlot
	var cache *[64]distanceSlot
	if mode&2 != 0 {
		cache = &store
	}
	var u, v int
	if mode&1 != 0 {
		u, v = m.frame.cell(q, 0)
	}
	for i := range m.grids {
		g := &m.grids[i]
		if mode&1 == 0 {
			f := g.gridFrame
			f.scale *= 4
			x, y := f.cell(q, 0)
			u, v = x<<g.shift, y<<g.shift
		}
		refs, mask := g.lookup(u, v)
		for _, ref := range refs {
			c := &t.circles[ref&gridOffset]
			if ref&mask == mask && trialContains(c, q, cache) {
				for _, id := range t.post.owners.links(c.id) {
					out.add(id)
				}
			}
		}
	}
	for _, k := range m.direct {
		t.expandCircle(k, q, out)
	}
}

// Go 1.27.3, M1 Max, GOMAXPROCS=1, -benchtime=150ms -count=3.
// Mixed lookup, containment and expansion took 1317/1280/1584/1554 ns
// for modes 0 through 3. See docs/independent-levels.md.
func BenchmarkLevelDistance(b *testing.B) {
	for _, profile := range []string{"mixed", "rare", "center", "balanced"} {
		rows, ids, bank := tuningFixture(profile)
		ix := levelIndex(b, postingSchema(), rows, ids, levelOptions("multi"))
		t := &levelGeo(ix.root).tree
		for mode := range 4 {
			b.Run(fmt.Sprintf("%s/%d", profile, mode), func(b *testing.B) {
				dst, want := make([]uint64, 16), make([]uint64, 16)
				for _, q := range bank {
					clear(dst)
					clear(want)
					v := q[0].p.vector()
					t.collect(v, geoOutput{words: want})
					trialLevels(t, v, geoOutput{words: dst}, mode)
					if !slices.Equal(dst, want) {
						b.Fatal("trial result differs")
					}
				}
				b.ReportAllocs()
				j := 0
				for b.Loop() {
					clear(dst)
					trialLevels(t, bank[j%len(bank)][0].p.vector(), geoOutput{words: dst}, mode)
					j++
				}
			})
		}
	}
}

func runLevelTuning(b *testing.B, profile string) {
	rows, ids, bank := tuningFixture(profile)
	want := make([][][]int, 2)
	for i := range want {
		want[i] = postingScan(rows, ids, bank[i], 2)
		for j := range want[i] {
			want[i][j] = want[i][j][1:]
		}
	}
	for _, mode := range []string{"current", "bvh", "adaptive"} {
		b.Run(mode, func(b *testing.B) { runLevels(b, postingSchema(), rows, ids, bank, want, levelOptions(mode)) })
	}
	for stride := 1; stride <= 4; stride++ {
		for count := 1; count <= 8; count++ {
			for flags := range 8 {
				if flags != 0 && flags != 7 && (stride != 2 || count != 6) {
					continue
				}
				o := levelOptions("multi")
				o.levels = &levelPolicy{stride: stride, count: count,
					bySpan: flags&1 != 0, merge: flags&2 != 0, direct: flags&4 != 0}
				b.Run(fmt.Sprintf("%d/%d/%d", stride, count, flags), func(b *testing.B) {
					runLevels(b, postingSchema(), rows, ids, bank, want, o)
				})
			}
		}
	}
}

// A collision-free alternative gives every center a Build-time ordinal.
// Query stamps avoid clearing unrelated entries and handle wraparound.
type centerTrial struct {
	ids       []uint32
	stamps    []uint32
	distances []float64
	epoch     uint32
}

func makeCenterTrial(cs []geoCircle) *centerTrial {
	ord := make(map[geoVector]uint32)
	ids := make([]uint32, len(cs))
	for i, c := range cs {
		id, ok := ord[c.center]
		if !ok {
			id = uint32(len(ord))
			ord[c.center] = id
		}
		ids[i] = id
	}
	return &centerTrial{ids: ids, stamps: make([]uint32, len(ord)), distances: make([]float64, len(ord))}
}

func (s *centerTrial) contains(c *geoCircle, i uint32, q geoVector) bool {
	if math.Signbit(c.chord2) {
		return c.contains(q)
	}
	k := s.ids[i]
	if s.stamps[k] != s.epoch {
		x, y, z := c.center[0]-q[0], c.center[1]-q[1], c.center[2]-q[2]
		s.distances[k] = x*x + y*y + z*z
		s.stamps[k] = s.epoch
	}
	return s.distances[k] <= c.chord2
}

func (s *centerTrial) collect(t *geoTree, q geoVector, out geoOutput) {
	s.epoch++
	if s.epoch == 0 {
		clear(s.stamps)
		s.epoch = 1
	}
	m := t.post.levels
	u, v := m.frame.cell(q, 0)
	for i := range m.grids {
		refs, mask := m.grids[i].lookup(u, v)
		for _, ref := range refs {
			j := ref & gridOffset
			c := &t.circles[j]
			if ref&mask == mask && s.contains(c, j, q) {
				for _, id := range t.post.owners.links(c.id) {
					out.add(id)
				}
			}
		}
	}
	for _, k := range m.direct {
		t.expandCircle(k, q, out)
	}
}

// Go 1.27.3, M1 Max, GOMAXPROCS=1, -benchtime=150ms -count=3.
// Center took 15064/14369 ns plain/ordinal. Ordinals added 8192 index
// bytes and 4920 scratch bytes. Extra Build excludes normal construction.
func BenchmarkLevelCenter(b *testing.B) {
	for _, profile := range []string{"mixed", "rare", "center", "balanced"} {
		rows, ids, bank := tuningFixture(profile)
		ix := levelIndex(b, postingSchema(), rows, ids, levelOptions("multi"))
		t := &levelGeo(ix.root).tree
		var s *centerTrial
		cost := sampleBuild(func() { s = makeCenterTrial(t.circles) })
		for _, mode := range []string{"plain", "intern"} {
			b.Run(profile+"/"+mode, func(b *testing.B) {
				dst, want := make([]uint64, 16), make([]uint64, 16)
				for _, q := range bank {
					clear(dst)
					clear(want)
					v := q[0].p.vector()
					t.collect(v, geoOutput{words: want})
					s.collect(t, v, geoOutput{words: dst})
					if !slices.Equal(dst, want) {
						b.Fatal("center trial differs")
					}
				}
				b.ReportAllocs()
				j := 0
				for b.Loop() {
					clear(dst)
					v := bank[j%len(bank)][0].p.vector()
					if mode == "intern" {
						s.collect(t, v, geoOutput{words: dst})
					} else {
						t.collect(v, geoOutput{words: dst})
					}
					j++
				}
				if mode == "intern" {
					b.ReportMetric(float64(cost.ns), "extra-build-ns")
					b.ReportMetric(float64(cost.bytes), "extra-build-B")
					b.ReportMetric(float64(4*len(s.ids)), "index-B")
					b.ReportMetric(float64(12*len(s.distances)), "scratch-B")
				}
			})
		}
	}
}
