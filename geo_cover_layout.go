package ruleix

import (
	"math"

	"github.com/RoaringBitmap/roaring/v2"
)

// If an ordinary cap has many identical copies, adding its owners one at
// a time can cost more than the distance tests. Publish the entire answer
// for that hit, including whole-world IDs. Other points use world alone.
type coverUniform struct {
	shape geoCircle
	ids   *roaring.Bitmap
}

func (c *geoCover) uniformPage(t *geoTree, cs []geoCircle) bool {
	if len(cs) < 256 || len(c.residual) > 0 {
		return false
	}
	first := cs[0]
	for i := 1; i < len(cs); i++ {
		if cs[i].center != first.center || math.Float64bits(cs[i].chord2) != math.Float64bits(first.chord2) {
			return false
		}
	}
	ids := roaring.New()
	if c.world != nil {
		ids.Or(c.world)
	}
	for _, s := range cs {
		if t.post != nil && t.post.features&geoIntern != 0 {
			for _, id := range t.post.owners.links(s.id) {
				ids.Add(id)
			}
		} else {
			ids.Add(s.id)
		}
	}
	prepareBitmapForSearch(ids)
	c.uniform = &coverUniform{first, ids}
	return true
}

// Pack unshared circle chains in the same order as the selective
// equality groups. This preserves locality for projected filters even
// when the spatial index no longer sorts the original circle array.
// A memory-limited operand may supply coarse groups as a locality hint.
// Moving circles never grants membership or bypasses its exact checks.
func packCoverGroups[T any](r *allRule[T], limited bool) {
	var sets []equalitySet
	var tree *geoTree
	for _, op := range r.children {
		if g, ok := op.(*geoRule[T]); ok && g.tree.post == nil && g.tree.grid == nil && len(g.tree.circles) >= 1024 {
			tree = &g.tree
		}
		if src, ok := op.(groupSource); ok && len(src.groupSets()) > len(sets) &&
			(limited || op.(emptyKeyOperand[T]).supportsEmptyKeyCheck()) {
			sets = src.groupSets()
		}
	}
	if tree == nil || len(sets) < 2 || uint64(max(len(sets), len(tree.circles))) > math.MaxUint32 {
		return
	}
	cs := tree.circles
	var last uint32
	for i := range cs {
		last = max(last, cs[i].id)
	}
	if uint64(last) > uint64(len(cs))*2 {
		return
	}
	groups := make([]uint32, int(last)+1)
	var buf [wideLimit]uint32
	for j := range sets {
		if sets[j].cardinality() > wideLimit {
			return
		}
		for _, id := range batchPostingIDs(&sets[j], buf[:0]) {
			if id <= last {
				groups[id] = uint32(j)
			}
		}
	}
	counts := make([]int, len(sets))
	for i := range cs {
		counts[groups[cs[i].id]]++
	}
	next := 0
	for i, k := range counts {
		counts[i] = next
		next += k
	}
	// Assign stable destinations before moving any circle. A permutation
	// takes one integer per link instead of a second full circle array.
	dst := make([]uint32, len(cs))
	for i, shape := range cs {
		g := groups[shape.id]
		dst[i] = uint32(counts[g])
		counts[g]++
	}
	for i := range dst {
		for dst[i] != uint32(i) {
			j := dst[i]
			cs[i], cs[j] = cs[j], cs[i]
			dst[i], dst[j] = dst[j], dst[i]
		}
	}
}

// Four column masks and four row masks share four words up to 32
// circles. Larger sets use one word per cell. All slots are inclusive.
type tinyCover struct {
	global      uint64
	lowZ, highZ float64
	axes        [4]uint64
	slots       *[16]uint64
	sx, sy      float64
	ox, oy      float64
	x, y        uint8
}

func (g *tinyCover) cell(q geoVector) (int, int) {
	return min(3, max(0, int((q[g.x]-g.ox)*g.sx))), min(3, max(0, int((q[g.y]-g.oy)*g.sy)))
}

func (g *tinyCover) mask(q geoVector) uint64 {
	z := q[3-g.x-g.y]
	if z < g.lowZ || z > g.highZ {
		return g.global
	}
	x, y := g.cell(q)
	if g.slots != nil {
		return g.slots[4*y+x]
	}
	return g.axes[x] & (g.axes[y] >> 32)
}

func (t *geoTree) planTiny() bool {
	stats, ok := gridSummary(t.circles)
	if !ok {
		var ordinary [64]geoCircle
		n := 0
		for _, c := range t.circles {
			if !math.Signbit(c.chord2) {
				ordinary[n] = c
				n++
			}
		}
		if n == 0 {
			return false
		}
		stats, _ = gridSummary(ordinary[:n])
	}
	box := stats.box
	g := &tinyCover{x: uint8(stats.x), y: uint8(stats.y)}
	g.lowZ, g.highZ = box.low[3-g.x-g.y], box.high[3-g.x-g.y]
	g.ox, g.oy = box.low[g.x], box.low[g.y]
	g.sx = 4 / (box.high[g.x] - box.low[g.x])
	g.sy = 4 / (box.high[g.y] - box.low[g.y])
	if len(t.circles) > 32 {
		g.slots = new([16]uint64)
	}
	for i, c := range t.circles {
		d := math.Sqrt(c.chord2) + 1e-14
		lo, hi := c.center, c.center
		for j := range lo {
			lo[j] -= d
			hi[j] += d
		}
		x0, y0 := g.cell(lo)
		x1, y1 := g.cell(hi)
		if math.Signbit(c.chord2) {
			g.global |= 1 << i
			x0, y0, x1, y1 = 0, 0, 3, 3
		}
		for x := x0; x <= x1; x++ {
			if g.slots == nil {
				g.axes[x] |= 1 << i
				continue
			}
			for y := y0; y <= y1; y++ {
				g.slots[4*y+x] |= 1 << i
			}
		}
		if g.slots == nil {
			for y := y0; y <= y1; y++ {
				g.axes[y] |= 1 << (32 + i)
			}
		}
	}
	if !ok {
		box.low = geoVector{-2, -2, -2}
		box.high = geoVector{2, 2, 2}
	}
	t.cover = &geoCover{tiny: g}
	t.box = &box
	return true
}
