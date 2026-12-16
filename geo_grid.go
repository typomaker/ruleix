package ruleix

import (
	"math"

	"github.com/RoaringBitmap/roaring/v2"
)

// Project onto two Cartesian axes of the unit sphere. Cells can contain
// both hemispheres. Only a root box wholly on one side permits a full hit.
type geoGrid struct {
	gridFrame
	keys  []uint64 // Sparse only. Zero denotes an unused slot.
	start []uint32
	refs  []uint32 // circle offset, with the top bit marking proven containment
}

const (
	gridInside = 1 << 31
	gridOffset = 1<<23 - 1
)

// Each posting encodes two four-bit axis masks. Testing one subcell
// avoids fetching the circle on most boundary misses.
func (s gridSpan) mask(x, y int) uint32 {
	cols := (uint32(15) << max(0, s.left-4*x)) & (15 >> max(0, 4*x+3-s.right))
	rows := (uint32(15) << max(0, s.bottom-4*y)) & (15 >> max(0, 4*y+3-s.top))
	return cols<<23 | rows<<27
}

type gridFrame struct {
	x, y             int
	scale            float64
	width, height    int
	originX, originY int
}

func (f gridFrame) cell(p geoVector, delta float64) (int, int) {
	return int((p[f.x] + delta + 3) * f.scale), int((p[f.y] + delta + 3) * f.scale)
}

type gridSpan struct{ left, bottom, right, top int }

func (f gridFrame) span(c *geoCircle) gridSpan {
	d := math.Sqrt(c.chord2) + 1e-14
	x, y := f.cell(c.center, -d)
	u, v := f.cell(c.center, d)
	return gridSpan{x, y, u, v}
}

// The omitted coordinate z obeys |dz| = |d(x²)+d(y²)| / |z+z'|.
// Round outwards, including the unit-vector norm and cell conversion error.
// Ambiguous cells require the original inclusive chord test.
func (f gridFrame) inside(c *geoCircle, x, y int, depth float64) bool {
	if depth <= 0 || c.chord2*f.scale*f.scale < 0.5 {
		return false
	}
	h := 0.5 / f.scale
	a, b := c.center[f.x], c.center[f.y]
	dx := math.Abs((float64(x)+0.5)/f.scale-3-a) + h + 1e-14
	dy := math.Abs((float64(y)+0.5)/f.scale-3-b) + h + 1e-14
	dz := (dx*(2*math.Abs(a)+dx) + dy*(2*math.Abs(b)+dy) + 1e-14) / (depth + math.Abs(c.center[3-f.x-f.y]))
	return dx*dx+dy*dy+dz*dz < c.chord2
}

func gridKey(x, y int) uint64 {
	return 1 + (uint64(uint32(x))<<32 | uint64(uint32(y)))
}

func gridSlot(keys []uint64, key uint64) int {
	// Mix both coordinates before probing the power-of-two table.
	hash := (key ^ (key >> 33)) * 0xff51afd7ed558ccd
	mask := len(keys) - 1
	slot := int(hash^(hash>>32)) & mask
	for keys[slot] != 0 && keys[slot] != key {
		slot = (slot + 1) & mask
	}
	return slot
}

func (g *geoGrid) candidates(q geoVector) ([]uint32, uint32) {
	fine := g.gridFrame
	fine.scale *= 4
	u, v := fine.cell(q, 0)
	mask := uint32(1<<(23+(u&3)) | 1<<(27+(v&3)))
	x, y := u/4, v/4
	var i int
	if g.keys == nil {
		i = (y-g.originY)*g.width + x - g.originX
	} else {
		key := gridKey(x, y)
		i = gridSlot(g.keys, key)
		if g.keys[i] == 0 {
			return nil, 0
		}
	}
	return g.refs[g.start[i]:g.start[i+1]], mask
}

func (g *geoGrid) search(t *geoTree, q geoVector, dst *roaring.Bitmap) {
	if !t.box.contains(q) {
		return
	}
	refs, mask := g.candidates(q)
	for _, ref := range refs {
		if ref&mask != mask {
			continue
		}
		c := &t.circles[ref&gridOffset]
		if ref&gridInside != 0 || c.contains(q) {
			dst.Add(c.id)
		}
	}
}

// Count references, prefix sum the slot counts and fill backwards in
// reverse input order. The same array becomes the immutable start table.
func (g *geoGrid) fill(cs []geoCircle, box *geoNode, limit int) bool {
	total, used := 0, 0
	for i := range cs {
		s := g.span(&cs[i])
		n := int64(s.right-s.left+1) * int64(s.top-s.bottom+1)
		if n > int64(limit-total) {
			return false
		}
		total += int(n)
		for y := s.bottom; y <= s.top; y++ {
			for x := s.left; x <= s.right; x++ {
				slot := g.insert(x, y, &used)
				if slot < 0 {
					return false
				}
				g.start[slot]++
			}
		}
	}
	var sum uint32
	for i, n := range g.start {
		sum += n
		g.start[i] = sum
	}
	g.refs = make([]uint32, total)
	z := 3 - g.x - g.y
	depth := max(box.low[z], -box.high[z])
	fine := g.gridFrame
	fine.scale *= 4
	for i := len(cs) - 1; i >= 0; i-- {
		c := &cs[i]
		s := g.span(c)
		sub := fine.span(c)
		for y := s.bottom; y <= s.top; y++ {
			for x := s.left; x <= s.right; x++ {
				slot := (y-g.originY)*g.width + x - g.originX
				if g.keys != nil {
					slot = gridSlot(g.keys, gridKey(x, y))
				}
				ref := uint32(i) | sub.mask(x, y)
				if g.inside(c, x, y, depth) {
					ref |= gridInside
				}
				g.start[slot]--
				g.refs[g.start[slot]] = ref
			}
		}
	}
	return true
}

func (g *geoGrid) insert(x, y int, used *int) int {
	if g.keys == nil {
		return (y-g.originY)*g.width + x - g.originX
	}
	key := gridKey(x, y)
	i := gridSlot(g.keys, key)
	if g.keys[i] == 0 {
		if *used >= len(g.keys)*3/4 {
			return -1
		}
		*used++
		g.keys[i] = key
	}
	return i
}

// A long posting can otherwise fetch each circle from a different cache
// line in a large array. Cluster centers stably but preserve posting order
// for ordered bitmap inserts. The ordinary ID chains are built afterwards.
func (g *geoGrid) pack(cs []geoCircle) []geoCircle {
	if g.keys != nil || len(g.refs)/len(g.start) < 128 || len(cs) < 32768 {
		return cs
	}
	next := make([]int, len(g.start))
	for i := range cs {
		x, y := g.cell(cs[i].center, 0)
		next[(y-g.originY)*g.width+x-g.originX]++
	}
	n := 0
	for i, count := range next {
		next[i] = n
		n += count
	}

	for i := range cs {
		x, y := g.cell(cs[i].center, 0)
		j := (y-g.originY)*g.width + x - g.originX
		cs[i].next = uint32(next[j])
		next[j]++
	}
	for i, ref := range g.refs {
		g.refs[i] = ref&^gridOffset | cs[ref&gridOffset].next
	}
	// Move each circle to its final position before reusing next for ID chains.
	permuteCircles(cs)
	return cs
}

func permuteCircles(cs []geoCircle) {
	for i := range cs {
		for int(cs[i].next) != i {
			j := cs[i].next
			cs[i], cs[j] = cs[j], cs[i]
		}
		cs[i].next = 0
	}
}
