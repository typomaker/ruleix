//go:build ruleix_exactgrid

package ruleix

import (
	"math"
	"math/bits"

	"github.com/RoaringBitmap/roaring/v2"
)

// A dyadic grid makes every child have exactly one parent at any coarser
// level. The low 58 bits encode its two Cartesian coordinates.
const (
	gridSingleExact gridMode = gridSparse + 1 + iota
	gridMultiExact
	gridAdaptiveExact
	maxCellLevel = 28
	cellBits     = 29
)

type exactShape struct {
	center geoVector
	chord  uint64 // signed zero is significant
}

type cellGeometry struct {
	standalone bool
	wild       *roaring.Bitmap
	frame      gridFrame
	levels     uint32
	depth      float64
	shapes     []geoCircle
	first      []uint32
	extra      map[uint32][]uint32
	inside     equalityIndex[uint64]
	merged     uint64
}

func cellLevel(width float64) int {
	if width <= 1.0/(1<<25) {
		return maxCellLevel
	}
	_, exp := math.Frexp(width)
	return max(0, 3-exp)
}

func levelScale(level int) float64 { return float64(uint32(1)<<level) / 8 }

func exactKey(level, x, y int) uint64 {
	return uint64(level)<<(2*cellBits) | uint64(x)<<cellBits | uint64(y)
}

func ancestorKey(key uint64, level int) uint64 {
	shift := int(key>>(2*cellBits)) - level
	const mask = (1 << cellBits) - 1
	return exactKey(level, int((key>>cellBits)&mask)>>shift, int(key&mask)>>shift)
}

func exactRadius(c *geoCircle) float64 {
	if math.Signbit(c.chord2) {
		return 2
	}
	return math.Sqrt(c.chord2)
}

func (g *cellGeometry) intern(cs []geoCircle) {
	// Compact in place after coverage construction. The write cursor never
	// passes the read cursor. A zero slot is empty, other slots are one-based.
	table := make([]uint32, 1<<bits.Len(uint(len(cs)+len(cs)/2)))
	g.shapes = cs[:0]
	var last uint32
	for i := range cs {
		last = max(last, cs[i].id)
	}
	g.first = make([]uint32, int(last)+1)
	for i := range cs {
		c := cs[i]
		shape := g.shapeIndex(table, c)
		if g.first[c.id] == 0 {
			g.first[c.id] = shape + 1
		} else if g.first[c.id] != shape+1 {
			if g.extra == nil {
				g.extra = make(map[uint32][]uint32)
			}
			g.extra[c.id] = append(g.extra[c.id], shape)
		}
	}
	if len(g.shapes)*2 < cap(cs) {
		g.shapes = append([]geoCircle(nil), g.shapes...)
	}
}

func (g *cellGeometry) shapeIndex(table []uint32, c geoCircle) uint32 {
	key := exactShape{c.center, math.Float64bits(c.chord2)}
	h := key.chord
	for _, v := range c.center {
		if v != 0 {
			h ^= math.Float64bits(v)
		}
		h *= 0x9e3779b97f4a7c15
	}
	mask := len(table) - 1
	slot := int(h^(h>>32)) & mask
	for table[slot] != 0 {
		idx := table[slot] - 1
		a := &g.shapes[idx]
		if a.center == key.center && math.Float64bits(a.chord2) == key.chord {
			return idx
		}
		slot = (slot + 1) & mask
	}
	g.shapes = append(g.shapes, c)
	table[slot] = uint32(len(g.shapes))
	return table[slot] - 1

}

// Use projected density and RMS for one level. A wide radius spread
// justifies probing a hierarchy. Limit scale even for point circles.
func (g *cellGeometry) sizes(cs []geoCircle, mode gridMode) (int, float64) {
	var energy geoVector
	var radius, largest float64
	lo, hi := cs[0].center, cs[0].center
	for i := range cs {
		c := &cs[i]
		r := exactRadius(c)
		radius += r * r
		largest = max(largest, r)
		for j, v := range c.center {
			energy[j] += math.Abs(v)
			lo[j] = min(lo[j], v)
			hi[j] = max(hi[j], v)
		}
	}
	z := 0
	for j := range energy {
		if energy[j] > energy[z] {
			z = j
		}
	}
	x, y := (z+1)%3, (z+2)%3
	g.frame = gridFrame{x: x, y: y}
	g.depth = max(lo[z], -hi[z]) - largest - 1e-14
	rms := math.Sqrt(radius / float64(len(cs)))
	spacing := math.Sqrt((hi[x] - lo[x]) * (hi[y] - lo[y]) / float64(len(cs)))
	if mode == gridMultiExact || mode == gridAdaptiveExact && largest > 4*max(rms, spacing) {
		// Standalone scans visit every member. Avoid replicating the large
		// postings of ordinary-radius populations into tiny descendant cells.
		if g.standalone && largest <= 4*max(rms, spacing) {
			spacing = max(spacing, 0.5*rms)
		}
		return -1, spacing
	}
	return cellLevel(max(spacing, 0.65*rms)), spacing
}

func (g *cellGeometry) cover(cs []geoCircle, mode gridMode) equalityIndex[uint64] {
	defer g.intern(cs)
	fixed, spacing := g.sizes(cs, mode)
	var index equalityIndex[uint64]
	for i := range cs {
		c := &cs[i]
		level := fixed
		if level < 0 {
			level = cellLevel(max(spacing, 0.65*exactRadius(c)))
		}
		g.levels |= 1 << level
		g.addCircle(&index, c, level)
	}
	// Let the forced hierarchy expose its real union cost even where
	// the adaptive plan would abandon it.
	budget := uint64(len(cs)) * 16
	if mode == gridMultiExact {
		budget *= 8
	}
	if bits.OnesCount32(g.levels) > 1 && !g.mergeLevels(&index, budget) {
		// Avoid unbounded ancestor replication. A coarser single Exact
		// directory retains all candidates, including whole-sphere caps.
		level, _ := g.sizes(cs, gridSingleExact)
		g.levels = 1 << level
		g.inside = equalityIndex[uint64]{}
		g.merged = 0
		index = equalityIndex[uint64]{}
		for i := range cs {
			g.addCircle(&index, &cs[i], level)
		}
	}
	return index
}

func (g *cellGeometry) addCircle(index *equalityIndex[uint64], c *geoCircle, level int) {
	f := g.frame
	f.scale = levelScale(level)
	r := exactRadius(c) + 1e-14
	left, bottom := f.cell(c.center, -r)
	right, top := f.cell(c.center, r)
	for y := bottom; y <= top; y++ {
		for x := left; x <= right; x++ {
			key := exactKey(level, x, y)
			index.add(key, c.id)
			// In a standalone scan, a second posting membership test for
			// every ID costs more than the chord test. Retain proofs for All.
			if !g.standalone && (math.Signbit(c.chord2) && c.chord2 == 0 || f.inside(c, x, y, g.depth)) {
				g.inside.add(key, c.id)
			}
		}
	}
}

// Publish a single ordinary equalitySet at every occupied key. Resolve
// ancestors from coarse to fine, so only the closest populated one is
// merged. Never modify a shared or interned bitmap.
func (g *cellGeometry) mergeLevels(index *equalityIndex[uint64], budget uint64) bool {
	for levels := g.levels; levels != 0; levels &= levels - 1 {
		level := bits.TrailingZeros32(levels)
		parents := g.levels & (1<<level - 1)
		if parents == 0 {
			continue
		}
		index.visit(func(key uint64, dst *equalitySet) {
			if int(key>>(cellBits*2)) != level || g.merged > budget {
				return
			}
			g.mergeParent(index, key, dst, parents, budget)
		})
		if g.merged > budget {
			return false
		}
	}
	return true
}

func (g *cellGeometry) mergeParent(
	index *equalityIndex[uint64], key uint64, dst *equalitySet, parents uint32, budget uint64,
) {
	for parents != 0 {
		level := bits.Len32(parents) - 1
		parents &^= 1 << level
		ancestor := ancestorKey(key, level)
		src := index.get(ancestor)
		if src == nil {
			continue
		}
		g.merged += src.cardinality()
		if g.merged > budget {
			return
		}
		src.addToSet(dst)
		if full := g.inside.get(ancestor); full != nil {
			g.inside.addSet(key, full)
		}
		return
	}
}

type cellOperand[T any] struct {
	cellGeometry
	point Getter[T, GeoPoint]
	eq    *eqRule[T, uint64, uint64]
}

func compileCell[T any](r *geoRule[T], mode gridMode, standalone bool) *cellOperand[T] {
	op := &cellOperand[T]{point: r.point}
	op.standalone = standalone
	eq := Include(op.lookup).(*eqRule[T, uint64, uint64])
	eq.nodeID, eq.wildcard = r.nodeID, r.wildcard
	op.eq = eq
	op.wild = nonemptyWildcard(r.wildcard)
	if len(r.tree.circles) > 0 {
		eq.values = op.cover(r.tree.circles, mode)
	}
	return op
}

func (o *cellOperand[T]) lookup(v T) (uint64, bool) {
	p, ok := o.point(v)
	if !ok || !p.valid() {
		return 0, false
	}
	return o.key(p.vector())
}

func (o *cellOperand[T]) key(q geoVector) (uint64, bool) {
	f := o.frame
	for levels := o.levels; levels != 0; {
		level := bits.Len32(levels) - 1
		f.scale = levelScale(level)
		x, y := f.cell(q, 0)
		key := exactKey(level, x, y)
		levels &^= 1 << level
		if levels == 0 || o.eq.values.get(key) != nil {
			return key, true
		}
	}
	return 0, false
}

type latePlan[T any] struct {
	operands []*cellOperand[T]
	inner    *Index[T, uint32]
}

func (p *latePlan[T]) replace(rule Rule[T], mode gridMode, standalone bool) Rule[T] {
	switch r := rule.(type) {
	case *geoRule[T]:
		op := compileCell(r, mode, standalone)
		p.operands = append(p.operands, op)
		return op.eq
	case *allRule[T]:
		for i, child := range r.children {
			r.children[i] = p.replace(child, mode, false)
		}
	}
	return rule
}
