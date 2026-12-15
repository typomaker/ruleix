package ruleix

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

type wideRow struct {
	gate, tag, from, until          int
	point                           GeoPoint
	noTag, noFrom, noUntil, noPoint bool
}

func wideSchema(shape string) Rule[wideRow] {
	rules := []Rule[wideRow]{Include(func(r wideRow) (int, bool) { return r.gate, true })}
	for _, kind := range shape {
		switch kind {
		case 'E':
			rules = append(rules, Include(func(r wideRow) (int, bool) { return r.tag, !r.noTag }))
		case 'B':
			rules = append(rules, Between(
				func(r wideRow) (int, bool) { return r.from, !r.noFrom },
				func(r wideRow) (int, bool) { return r.until, !r.noUntil }, cmp.Compare[int]))
		case 'G':
			rules = append(rules, WithinRadiusBy(func(r wideRow) (GeoPoint, bool) { return r.point, !r.noPoint },
				func(wideRow) (float64, bool) { return 500, true }))
		}
	}
	return All(rules...)
}

type wideCell struct {
	shape                 string
	k, w, g, pct, pattern int
}

// Reserve two padding groups to keep the second equality broader even
// at zero survival. Shuffle insertion order to exercise non-contiguous IDs.
func wideFixture(t testing.TB, shape string, k, pct int, seed uint64) (*Index[wideRow, int], int) {
	rng := rand.New(rand.NewPCG(seed, uint64(k)))
	groups := min(128, 16384/k-2)
	size := max(512, (groups+2)*k)
	rows := make([]wideRow, size)
	ids := make([]int, size)
	permutation := rng.Perm(size)
	for i, j := range permutation {
		row := wideRow{gate: j / k, from: j % 16, until: 5000 + j%16, point: GeoPoint{Lat: 48, Lon: 10}}
		if j%k < (k*pct+50)/100 || j/k >= groups {
			row.tag = 1
		} else {
			row.from += 2000
			if shape == "G" {
				row.point.Lat++
			}
		}
		rows[i] = row
		ids[i] = size - i
	}
	// Vary equality postings independently on the holdout. Rotate the
	// surviving slots so every tag has the same selectivity and anchor.
	if shape == "E" && seed == 7919 {
		for tag := 2; tag <= batchWidth; tag++ {
			for i, j := range permutation {
				if (j+tag-1)%k < (k*pct+50)/100 || j/k >= groups {
					rows = append(rows, wideRow{gate: j / k, tag: tag})
					ids = append(ids, ids[i])
				}
			}
		}
	}
	ix, err := New[wideRow, int](wideSchema(shape)).Build(Zip(rows, ids))
	if err != nil {
		t.Fatal(err)
	}
	if !ix.root.(*allRule[wideRow]).narrowMaskPrepared {
		t.Fatalf("unprepared %s %d", shape, k)
	}
	return ix, groups
}

func (c wideCell) queries(groups int, seed uint64) []wideRow {
	rng := rand.New(rand.NewPCG(seed, uint64(c.w*100+c.g)))
	order := rng.Perm(groups)
	q := make([]wideRow, c.w)
	offset := rng.IntN(700)
	for i := range q {
		delta := 0
		if c.pattern == 0 || c.pattern == 2 && i%2 == 1 {
			delta = offset + i + 1
		}
		tag := 1
		if c.shape == "E" && seed == 7919 && delta != 0 {
			tag = i + 1
		}
		q[i] = wideRow{gate: order[i/c.g%groups], tag: tag, from: 1000 + delta, until: 1000 + delta,
			point: GeoPoint{Lat: 48 + float64(delta)*1e-6, Lon: 10}}
	}
	return q
}

func wideDirect(root *allRule[wideRow], ix *Index[wideRow, int], q []wideRow, dst [][]int) {
	var storage [wideLimit]uint32
	for i, v := range q {
		src := root.children[0].(batchPostingSource[wideRow]).candidateMaskPosting(v)
		var p [2]wideCheck
		for j, op := range root.children[1:] {
			p[j] = op.(wideOperand[wideRow]).prepareWide(v)
		}
		for _, id := range batchPostingIDs(src, storage[:0]) {
			if wideMatches(&p[0], id) && (len(root.children) == 2 || wideMatches(&p[1], id)) {
				dst[i] = append(dst[i], ix.values[id])
			}
		}
	}
}

// The benchmark fixture has no wildcards and always has valid points.
func wideMatches(p *wideCheck, id uint32) bool {
	if p.geo.tree != nil {
		return p.geo.tree.matches(p.geo.q, id)
	}
	if p.bounds != nil {
		pair := p.bounds.values[p.bounds.keys[id]]
		return uint32(uint8(pair)) <= p.key>>16 && pair>>8 >= uint16(p.key)
	}
	return p.set.contains(id)
}

func wideRun(ix *Index[wideRow, int], q []wideRow, dst [][]int, mode, k int) {
	for i := range dst {
		dst[i] = dst[i][:0]
	}
	root := ix.root.(*allRule[wideRow])
	if mode == 4 || mode == 1 && k <= 64 {
		ix.Search(q, dst)
		return
	}

	local := ix.batchContext(len(q))
	if len(q) >= 16 && ix.native && !ix.nativeBounded && !ix.nativeEquality {
		local.pool.searchFlags = nativeBatchFlag
	}
	defer local.close()
	// Every gate in a cell has the same K. Reproduce the old wide
	// fallback including the speculative first anchor for long requests.
	if mode == 1 {
		if len(q) >= 16 {
			batchAnchor(root, q[0], nil)
		}
		batchLocalSearch(&local, q, dst, nil, nil)
		return
	}
	if mode == 0 {
		wideDirect(root, ix, q, dst)
		return
	}
	anchor, source, _ := batchAnchor(root, q[0], nil)
	s := batchScratchPool.Get().(*batchScratch)
	defer func() { clear(s.postings[:]); batchScratchPool.Put(s) }()
	postings := s.postings[:len(q)]
	source.batchPostings(q, postings, nil)
	count, first := batchPreparePostingGroups(postings, 0, postings[0], &s.rows, &s.used, nil)
	if count >= 0 {
		start := 0
		for _, p := range postings[:count] {
			end := s.rows[start] >> batchGroupRowBits
			s.rows[start] &= batchGroupRowMask
			ix.searchWideGroup(root, &local, q, dst, s.rows[start:end], p, anchor, mode == 3, nil)
			start = end
		}
		return
	}
	ix.searchWideGroup(root, &local, q, dst, s.rows[:-count], first, anchor, mode == 3, nil)
	for i, p := range postings {
		if s.used[i] {
			continue
		}
		rows := s.rows[:0]
		for j := i; j < len(q); j++ {
			if postings[j] == p {
				rows = append(rows, j)
				s.used[j] = true
			}
		}
		ix.searchWideGroup(root, &local, q, dst, rows, p, anchor, mode == 3, nil)
	}
}

func (c wideCell) measure(b *testing.B, ix *Index[wideRow, int], groups int, seed uint64) {
	q := c.queries(groups, seed)
	dst := make([][]int, c.w)
	want := make([][]int, c.w)
	for i := range dst {
		dst[i] = make([]int, 0, c.k)
	}
	for mode := range 5 {
		wideRun(ix, q, dst, mode, c.k)
		for i := range dst {
			if mode == 0 {
				want[i] = slices.Clone(dst[i])
			}
			if len(dst[i]) != (c.k*c.pct+50)/100 || !slices.Equal(dst[i], want[i]) {
				b.Fatalf("%+v mode %d row %d got %d want %d", c, mode, i, len(dst[i]), len(want[i]))
			}
		}
	}
	c.timeModes(ix, q, dst)
}

func (c wideCell) timeModes(ix *Index[wideRow, int], q []wideRow, dst [][]int) {
	var samples [5][3]int64
	var alloc [5]uint64
	var before, after runtime.MemStats
	for round := range 3 {
		for m := range samples {
			mode := (m + round + c.g) % len(samples)
			n := max(1, 60000/(c.w*(150+c.k*6)))
			if mode == 1 && c.k > 64 && c.shape == "BG" {
				n = 1
			}
			if round == 0 {
				runtime.ReadMemStats(&before)
			}
			start := time.Now()
			for range n {
				wideRun(ix, q, dst, mode, c.k)
			}
			samples[mode][round] = time.Since(start).Nanoseconds() / int64(n)
			if round == 0 {
				runtime.ReadMemStats(&after)
				alloc[mode] = (after.TotalAlloc - before.TotalAlloc) / uint64(n)
			}
		}
	}
	fmt.Printf("CELL %s %d %d %d %d %d", c.shape, c.k, c.w, c.g, c.pct, c.pattern)
	for _, s := range samples {
		slices.Sort(s[:])
		fmt.Printf(" %d", s[1])
	}
	for _, a := range alloc {
		fmt.Printf(" %d", a)
	}
	fmt.Println()
}

// M1 Max, Go 1.27.3, RULEIX_WIDE_HOLDOUT=1. K>64, W>=5, median
// Adaptive/Current was 0.48 for G and 0.23 for EG. See docs/search-batch.md.
// GOMAXPROCS=1 GOGC=100 go test -run '^$' -bench '^BenchmarkWideMatrix$' -benchtime=1x -v
func BenchmarkWideMatrix(b *testing.B) {
	seed := uint64(11)
	if os.Getenv("RULEIX_WIDE_HOLDOUT") != "" {
		seed = 7919
	}
	for _, k := range []int{1, 8, 16, 32, 63, 64, 65, 96, 128, 192, 256, 384, 512, 1024, 2048} {
		for _, shape := range []string{"E", "B", "G", "EG", "BG"} {
			if only := os.Getenv("RULEIX_WIDE_SHAPE"); only != "" && only != shape {
				continue
			}
			for _, pct := range []int{0, 10, 50, 100} {
				ix, groups := wideFixture(b, shape, k, pct, seed)
				wideWidths(b, ix, wideCell{shape: shape, k: k, pct: pct}, groups, seed)
			}
		}
	}
}

func wideWidths(b *testing.B, ix *Index[wideRow, int], c wideCell, groups int, seed uint64) {
	for _, w := range []int{1, 5, 15, 16, 50, 100, 128} {
		for _, g := range []int{1, 2, 4, 8, 16, 32, 64, 100} {
			if g > w || (w+g-1)/g > groups {
				continue
			}
			for pattern := range 3 {
				c.w, c.g, c.pattern = w, g, pattern
				c.measure(b, ix, groups, seed)
			}
		}
	}
}

// M1 Max, Go 1.27.3, E/K65/G1: Current 172.70 us, Wide 280.50 us.
// GOMAXPROCS=1 GOGC=100, -benchtime=1s -benchmem. The focused
// controls allow collection of separate CPU and allocation profiles.
func BenchmarkWideFocus(b *testing.B) {
	for _, shape := range []string{"E", "B", "G", "EG", "BG"} {
		for _, k := range []int{65, 256, 512, 1024, 2048} {
			ix, groups := wideFixture(b, shape, k, 10, 11)
			for _, g := range []int{1, 8, 100} {
				if g*groups < 100 {
					continue
				}
				c := wideCell{shape, k, 100, g, 10, 0}
				q := c.queries(groups, 11)
				dst := make([][]int, len(q))
				for i := range dst {
					dst[i] = make([]int, 0, k)
				}
				for mode, name := range []string{"Direct", "Current", "Chunked", "Wide", "Adaptive"} {
					b.Run(fmt.Sprintf("%s/K%d/G%d/%s", shape, k, g, name), func(b *testing.B) {
						b.ReportAllocs()
						for b.Loop() {
							wideRun(ix, q, dst, mode, c.k)
						}
					})
				}
			}
		}
	}
}

// M1 Max, Go 1.27.3, K96: Current 10.63 us, streaming 8.27 us.
// GOMAXPROCS=1 GOGC=100, -benchtime=120ms -benchmem. Repeated raw
// bounds, disjoint results and 16 distinct anchor postings.
func BenchmarkWideSingleton(b *testing.B) {
	for _, k := range []int{65, 96, 128, 192, 256, 512} {
		ix, groups := wideFixture(b, "B", k, 0, 7919)
		c := wideCell{"B", k, 16, 1, 0, 1}
		q := c.queries(groups, 7919)
		dst := make([][]int, len(q))
		for _, mode := range []int{1, 4} {
			b.Run(fmt.Sprintf("K%d/M%d", k, mode), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					wideRun(ix, q, dst, mode, k)
				}
			})
		}
	}
}

// M1 Max, Go 1.27.3, B/K512/W100: Current 140.81 us, Adaptive 67.59 us.
// GOMAXPROCS=1 GOGC=100, -benchtime=300ms -benchmem, seed 7919.
// These controls isolate repeated intervals and short geographic queries.
func BenchmarkWideControls(b *testing.B) {
	for _, c := range []wideCell{
		{"B", 512, 100, 4, 50, 1}, {"B", 384, 50, 2, 50, 1},
		{"G", 192, 5, 1, 50, 0}, {"G", 192, 15, 8, 50, 2},
		{"EG", 2048, 5, 1, 0, 0}, {"EG", 192, 5, 1, 100, 0},
	} {
		ix, groups := wideFixture(b, c.shape, c.k, c.pct, 7919)
		q := c.queries(groups, 7919)
		dst := make([][]int, c.w)
		for i := range dst {
			dst[i] = make([]int, 0, c.k)
		}
		for _, mode := range []int{1, 4} {
			name := fmt.Sprintf("%s/K%d/W%d/M%d", c.shape, c.k, c.w, mode)
			b.Run(name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					wideRun(ix, q, dst, mode, c.k)
				}
			})
		}
	}
}
