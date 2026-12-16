package ruleix

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"testing"
)

func coverName(t *geoTree) string {
	if _, ok := t.cover.(*referenceBVH); ok {
		return "bvh"
	}
	c, _ := t.cover.(*geoCover)
	switch {
	case c != nil:
		if c.tiny != nil {
			return "tiny"
		}
		if c.world != nil || len(c.residual) > 0 {
			return "global"
		}
		if len(c.pages) > 1 {
			return "wide"
		}
		return "cells"
	case t.grid != nil:
		if t.grid.keys != nil {
			return "sparse"
		}
		return "dense"
	case t.post != nil && t.post.levels != nil:
		return "levels"
	case t.post != nil && t.post.features&geoExactCells != 0:
		return "single"

	default:
		return "direct"
	}
}

func coverWork(t *geoTree, q geoVector) (int, int) {
	if !t.box.contains(q) {
		return 0, 0
	}
	c := t.cover.(*geoCover)
	if c.tiny != nil {
		n := bits.OnesCount64(c.tiny.mask(q))
		return n, n
	}
	if c.uniform != nil {
		return 1, 1
	}
	checks := len(c.residual)
	n := checks
	for i := range c.pages {
		p := &c.pages[i]
		if !p.box.contains(q) {
			continue
		}
		refs, mask := p.grid.candidates(q)
		n += len(refs)
		for _, ref := range refs {
			if ref&mask == mask && ref&gridInside == 0 {
				checks++
			}
		}
	}
	return n, checks
}

func reportCover(b *testing.B, t *geoTree) {
	c := t.cover.(*geoCover)
	keys, links := 0, 0
	if c.tiny != nil {
		for k := range 16 {
			var slot uint64
			if c.tiny.slots != nil {
				slot = c.tiny.slots[k]
			} else {
				slot = c.tiny.axes[k%4] & (c.tiny.axes[k/4] >> 32)
			}
			if slot != 0 {
				keys++
				links += bits.OnesCount64(slot)
			}
		}
	}
	for i := range c.pages {
		g := &c.pages[i].grid
		links += len(g.refs)
		for j := range len(g.start) - 1 {
			if g.start[j] != g.start[j+1] {
				keys++
			}
		}
	}
	b.ReportMetric(float64(len(c.pages)), "pages")
	b.ReportMetric(float64(c.bytes()), "directory-B")
	b.ReportMetric(float64(keys), "keys")
	b.ReportMetric(float64(links), "links")
	b.ReportMetric(float64(links)/float64(len(t.circles)), "links/shape")
	b.ReportMetric(float64(len(c.residual)), "residual")
	if c.world != nil {
		b.ReportMetric(float64(c.world.GetCardinality()), "global-ids")
	}
}

func coverOptions(mode string) buildOptions {
	o := levelOptions("adaptive")
	switch mode {
	case "old":
		o.cover = 0
	case "bvh":
		o.grid = gridBVH
		o.geo = 0
		o.cover = 0
	case "scan":
		o.cover = coverScan
	case "small":
		o.cover = coverSmall
	case "cells":
		o.cover = coverExact
	case "widen":
		o.cover = coverExact | coverWiden
	case "global":
		o.cover = coverGlobal
	case "wide":
		o.cover = coverWide
	case "anchor":
		o.cover = coverAnchor
	case "limited":
		o.cover = coverLimited
	case "levels":
		o.cover = coverMulti
	case "unpacked":
		o.cover = coverAll &^ coverPack
	case "groups":
		o.cover = coverAll &^ coverGroups
	case "combined":
		o.cover = coverAll
	case "hybrid":
		o.cover = coverAll &^ coverScan
	case "auto":
	default:
		panic(mode)
	}
	if o.cover&coverScan == 0 {
		o.fallback = referenceGeo
	}
	return o
}

// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, -benchtime=1024x -benchmem.
// Remote 10k mean 8.22 us old and 1.65 us combined (three passes).
// Wide requires RULEIX_COVER_WIDE=1. See docs/geo-cover.md.
func BenchmarkGeoCover(b *testing.B) {
	for _, n := range []int{1, 12, 13, 16, 24, 32, 48, 64, 96, 128, 192, 255, 256, 512} {
		b.Run(fmt.Sprintf("small/%d", n), func(b *testing.B) {
			coverSample(b, "small", n, []string{"old", "bvh", "small", "scan", "cells", "widen",
				"combined", "hybrid", "auto"})
		})
	}
	for _, name := range []string{"regional", "remote", "linear", "empty", "compact", "identical",
		"outliers", "polar", "islands", "world1", "world10", "world100",
		"world500", "world1000", "partial", "signed", "mixed", "cm", "dispersed", "clustered", "overlap",
		"short", "medium", "long", "tiers", "full", "nested", "inspect", "exclude", "wild", "limited", "tight",
		"loose", "shared", "chains"} {
		b.Run(name, func(b *testing.B) {
			coverSample(b, name, 10000, []string{"old", "bvh", "cells", "widen", "global", "levels",
				"anchor", "groups", "limited", "combined", "hybrid", "auto"})
		})
	}
	if os.Getenv("RULEIX_COVER_WIDE") == "1" {
		for _, n := range []int{gridOffset, gridOffset + 1, gridOffset + 2, 10000000} {
			b.Run(fmt.Sprintf("wide/%d", n), func(b *testing.B) {
				coverSample(b, "wide", n, []string{"old", "bvh", "wide", "combined", "hybrid", "auto"})
			})
		}
	}
}

func coverFixture(name string, n int) ([]geoRow, []int) {
	rows, ids := geoFixture(n)
	rates := map[string]int{"world1": 1, "world10": 10, "world100": 100, "world500": 500, "world1000": 1000}
	for i := range rows {
		r := &rows[i]
		r.meters = 30
		if i%1000 < rates[name] {
			r.meters = math.Pi * earthRadiusMeters
		}
		switch name {
		case "regional", "remote", "linear", "empty", "compact", "identical", "outliers", "polar", "islands":
			coverStress(r, i, name)
		case "partial":
			if i%10 == 0 {
				r.meters = 1.4e7
			}
		case "signed":
			r.meters = 1.2e7
		case "cm":
			r.meters = .01
			if i%100 == 0 {
				r.meters = 2.1e7
			}
		case "mixed":
			r.meters = LevelRadiusForTest("balanced", i)
		case "overlap":
			r.meters = 2e6
		case "dispersed":
			r.p.Lat *= 17
			r.p.Lon *= 35
		case "clustered":
			r.p.Lat = r.p.Lat*.001 + float64(i%13)
			r.p.Lon *= .001
		case "short":
			r.group = i / 8
		case "medium":
			r.group = i / 128
		case "tiers":
			r.group = i / 1024
			r.p.Lat *= 0.01
			r.p.Lon *= 0.01
			if i%100 == 0 {
				r.meters = 1000
			}
		case "long":
			r.group = i / 1024
		case "full":
			r.group = 1
		case "wild":
			r.missing = i%73 == 0
		case "shared", "chains":
			ids[i] = i % 1000
			if name == "shared" {
				r.p = rows[i%500].p
			}
			if i%100 == 0 {
				r.meters = 1.5e7
			}
		case "wide":
			r.meters = 100
		case "small":
			r.meters = 1000
		}
		r.banned = i % 3
	}
	return rows, ids
}

func coverSchema(name string) Rule[geoRow] {
	get := func(r geoRow) (int, bool) { return r.banned, true }
	switch name {
	case "short", "medium", "long", "tiers", "full", "wild", "mixed", "overlap", "dispersed", "clustered":
		return All(geoGroup(), geoSchema())
	case "nested":
		return All(geoGroup(), All(Include(get), geoSchema()))
	case "inspect":
		return All(geoGroup(), Inspect(new(Inspector), geoSchema()))
	case "exclude":
		return All(geoGroup(), geoSchema(), Exclude(get))
	case "limited", "tight", "loose":
		limit := map[string]uint64{"tight": 1 << 16, "limited": 1 << 20, "loose": 1 << 26}[name]
		return All(Lossy(geoGroup(), MemoryLimit(limit)), geoSchema())
	default:
		return geoSchema()
	}
}

func coverSample(b *testing.B, name string, n int, modes []string) {
	rows, ids := coverFixture(name, n)
	rng := rand.New(rand.NewPCG(11, 313))
	bank := make([][]geoRow, 1024)
	width := 1
	switch name {
	case "short", "medium", "long", "tiers", "full", "nested", "inspect", "exclude", "wild", "limited",
		"tight", "loose", "shared", "chains":
		width = 100
	}
	for i := range bank {
		bank[i] = make([]geoRow, width)
		for j := range bank[i] {
			q := rows[rng.IntN(n)]
			if j > 0 && j%20 != 0 {
				q.p = bank[i][0].p
			}
			q.missing = false
			if name == "empty" {
				q.p = GeoPoint{Lat: 0, Lon: 180}
			}
			if name == "exclude" {
				q.banned = (q.banned + 1) % 3
			}
			bank[i][j] = q
		}
	}
	want := make([][][]int, min(32, max(1, 10000000/(n*width))))
	for i := range want {
		want[i] = coverOracle(name, rows, ids, bank[i])
	}
	for _, mode := range modes {
		b.Run(mode, func(b *testing.B) { runLevels(b, coverSchema(name), rows, ids, bank, want, coverOptions(mode)) })
	}
}

func coverOracle(name string, rows []geoRow, ids []int, queries []geoRow) [][]int {
	dst := make([][]int, len(queries))
	for j, q := range queries {
		matches := make([]bool, len(rows))
		for i, r := range rows {
			switch name {
			case "short", "medium", "long", "tiers", "full", "nested", "inspect", "exclude", "wild", "limited",
				"tight", "loose", "mixed", "overlap", "dispersed", "clustered":
				if q.group != r.group || name == "nested" && q.banned != r.banned || name == "exclude" && q.banned == r.banned {
					continue
				}
			}
			if r.missing || !q.missing && q.p.valid() && geoDistance(r.p, q.p) <= r.meters {
				matches[ids[i]] = true
			}
		}
		for i, v := range matches {
			if v {
				dst[j] = append(dst[j], i)
			}
		}
	}
	return dst
}

// M1 Max Go 1.27.3, GOMAXPROCS=1 GOGC=100, -benchtime=1024x -count=3.
// At 16,384 rows, radii averaged 171.91 us old and 123.94 us combined.
func BenchmarkGeoCoverGroups(b *testing.B) {
	for _, layout := range []string{"cluster", "scatter", "radii", "blocks", "mixed"} {
		b.Run(layout, func(b *testing.B) {
			const n = 16384
			shape := "G"
			if layout == "mixed" {
				shape = "EBG"
			}
			var rows []wideRow
			var ids []int
			for r, id := range preparedEntries(n, layout) {
				rows = append(rows, r)
				ids = append(ids, id)
			}
			bank := preparedBank(n)
			base := levelIndex(b, preparedSchema(shape, layout), rows, ids, coverOptions("old"))
			want := make([][][]int, len(bank))
			for j, q := range bank {
				want[j] = make([][]int, len(q))
				base.Search(q, want[j])
			}
			for _, mode := range []string{"old", "bvh", "groups", "unpacked", "combined", "hybrid", "auto"} {
				b.Run(mode, func(b *testing.B) {
					runLevels(b, preparedSchema(shape, layout), rows, ids, bank, want, coverOptions(mode))
				})
			}
		})
	}
}

func coverStress(r *geoRow, i int, name string) {
	r.p.Lat *= .01
	r.p.Lon *= .01
	switch name {
	case "polar":
		r.p.Lat += 89.9
		r.p.Lon *= 3000
	case "islands":
		r.p.Lat += float64(i%12) * 5
		r.p.Lon += float64(i%10) * 15
	case "remote":
		if i%7 == 0 {
			r.p.Lat *= 1600
			r.p.Lon *= 3100
		}
	case "identical":
		r.p = GeoPoint{}
	case "linear":
		r.p = GeoPoint{Lat: -80 + float64(i)*.016}
	}
	if i%100 == 0 {
		r.meters = 2.1e7
		if name == "empty" {
			r.meters = 1.1e7
		}
	}
	if i%100 == 1 {
		switch name {
		case "regional":
			r.meters = 1e6
		case "outliers", "polar", "islands":
			r.meters = 9e6
		}
	}
}

// M1 Max Go 1.27.3, GOMAXPROCS=1 GOGC=100, -benchtime=100000x -count=3.
// With 48 circles, signed-cap misses averaged 174.2 ns old and 161.2 ns combined.
func BenchmarkGeoCoverTail(b *testing.B) {
	for _, n := range []int{13, 24, 32, 48, 64, 65, 96, 128, 192, 255, 256, 512} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			coverSample(b, "empty", n, []string{"old", "combined", "hybrid", "auto"})
		})
	}
}
