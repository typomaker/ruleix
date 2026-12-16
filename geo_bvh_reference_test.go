package ruleix

import (
	"cmp"
	"math"
	"slices"
)

const gridBVH = gridDisabled

type referenceNode struct {
	geoNode
	start, end, skip int
}

type referenceBVH struct{ nodes []referenceNode }

func (r *referenceBVH) groupBudget() int64 { return spareBytes(r.nodes) }

func referenceGeo(t *geoTree) {
	if t.box != nil || t.grid != nil || t.cover != nil || len(t.circles) <= geoLeafSize ||
		t.post != nil && t.post.features&geoExactCells != 0 {
		return
	}
	r := &referenceBVH{}
	r.build(t, 0, len(t.circles))
	t.cover = r
	t.box = &r.nodes[0].geoNode
	if p := t.post; p != nil && p.features&geoIntern != 0 {
		pos := make([]uint32, len(t.circles))
		for i, c := range t.circles {
			pos[c.id] = uint32(i)
		}
		for i, k := range p.shapes.ids {
			p.shapes.ids[i] = pos[k]
		}
	}
}

func (r *referenceBVH) next(q geoVector, i int) (int, int, int) {
	for i < len(r.nodes) {
		a := &r.nodes[i]
		if !a.contains(q) {
			i = a.skip
			continue
		}
		if a.end != 0 {
			return a.start, a.end, i + 1
		}
		i++
	}
	return 0, 0, -1
}

func (r *referenceBVH) build(t *geoTree, start, end int) {
	idx := len(r.nodes)
	n := referenceNode{geoNode: geoNode{low: geoVector{1, 1, 1}, high: geoVector{-1, -1, -1}}}
	entries := t.circles[start:end]
	lo, hi := entries[0].center, entries[0].center
	for i := range entries {
		c := &entries[i]
		radius := math.Sqrt(math.Abs(c.chord2))
		if math.Signbit(c.chord2) {
			radius = 2
		}
		// Round the enclosing box outwards so pruning cannot drop a tangent hit.
		for d, v := range c.center {
			lo[d] = min(lo[d], v)
			hi[d] = max(hi[d], v)
			n.low[d] = min(n.low[d], v-radius-1e-15)
			n.high[d] = max(n.high[d], v+radius+1e-15)
		}
	}
	r.nodes = append(r.nodes, n)
	if len(entries) <= geoLeafSize {
		n.start, n.end = start, end
	} else {
		axis := 0
		for d := range lo {
			if hi[d]-lo[d] > hi[axis]-lo[axis] {
				axis = d
			}
		}
		slices.SortFunc(entries, func(a, b geoCircle) int { return cmp.Compare(a.center[axis], b.center[axis]) })
		mid := start + len(entries)/2
		r.build(t, start, mid)
		r.build(t, mid, end)
	}
	n.skip = len(r.nodes)
	r.nodes[idx] = n
}
