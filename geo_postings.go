package ruleix

import (
	"math"
	"slices"
	"unsafe"
)

// Private controls permit independent ablations. The default has no mutable
// policy state. The old tagged exact-grid experiment owns its own plans.
type geoFeatures uint8

const (
	geoExactCells geoFeatures = 1 << iota
	geoReuse
	geoIntern
	geoAdaptive
)
const defaultGeoFeatures = geoAdaptive

type geoPostings struct {
	levels    *geoLevels
	partition *geoPartition
	features  geoFeatures
	broad     bool
	frame     gridFrame
	cells     equalityIndex[uint64]
	// The two directions are independent. Scalar validation follows shapes
	// for one ID, while a point lookup expands a shape into every owner.
	owners, shapes geoEdges
}

type geoEdges struct{ start, ids []uint32 }

func (e geoEdges) links(id uint32) []uint32 {
	return e.ids[e.start[id]:e.start[id+1]]
}

// Offset counts by one extra slot. During fill the write cursors become
// the upper bounds, so neither direction needs a per-vertex allocation.
func (e *geoEdges) count(n int, keys []uint32) {
	e.start = make([]uint32, n+2)
	for _, k := range keys {
		e.start[k+2]++
	}
	for i := 1; i < len(e.start); i++ {
		e.start[i] += e.start[i-1]
	}
	e.ids = make([]uint32, len(keys))
}
func (e *geoEdges) add(k, v uint32) {
	e.ids[e.start[k+1]] = v
	e.start[k+1]++
}

type geoIdentity struct {
	center geoVector
	chord  uint64
}

// Reserve a quarter of the original circle storage for the spatial
// directory and allocator rounding. Charge both directions of the graph.
func fitsSharedShapes(unique, links, ids int) bool {
	circle := int(unsafe.Sizeof(geoCircle{}))
	return unique*circle+4*(unique+ids+4+2*links) <= links*(circle*3/4)
}

func (p *geoPostings) compact(t *geoTree, n int, adaptive bool) bool {
	cs := t.circles
	table := make(map[geoIdentity]uint32)
	refs := make([]uint32, len(cs))
	ids := make([]uint32, len(cs))
	var unique []geoCircle
	for i, c := range cs {
		key := geoIdentity{c.center, math.Float64bits(c.chord2)}
		shape, ok := table[key]
		if !ok {
			if adaptive && !fitsSharedShapes(len(unique)+1, len(cs), n) {
				return false
			}
			shape = uint32(len(unique))
			table[key] = shape
			c.id = shape
			unique = append(unique, c)
		}
		refs[i], ids[i] = shape, cs[i].id
	}
	// Leave enough reclaimed circle storage for both adjacency arrays,
	// cell postings and allocator rounding. Unshared data stays untouched.
	if len(unique) == len(cs) {
		return false
	}
	p.owners.count(len(unique), refs)
	p.shapes.count(n, ids)
	for i, k := range refs {
		p.owners.add(k, ids[i])
		p.shapes.add(ids[i], k)
	}
	t.circles = slices.Clone(unique)
	return true
}

func (p *geoPostings) buildCells(cs []geoCircle, factor float64, limit int) bool {
	stats, ok := gridSummary(cs)
	if !ok {
		return false
	}
	// A sphere projects conservatively onto two Cartesian axes. Choose a
	// width from observed radii, widening for skew to bound replication.
	step := max(factor*stats.rms, 1.0/(1<<25))
	for i := 0; i < 24; i++ {
		f := stats.frame(step)
		if fitsGeoCells(f, cs) {
			p.frame = f
			for j := range cs {
				span := f.span(&cs[j])
				for y := span.bottom; y <= span.top; y++ {
					for x := span.left; x <= span.right; x++ {
						p.cells.add(gridKey(x, y), uint32(j))
						if len(p.cells.sets) > limit {
							return false
						}
					}
				}
			}
			for j := range p.cells.sets {
				p.cells.sets[j].prepareSearch()
			}
			return true
		}
		step *= 2
	}
	return false
}

func fitsGeoCells(f gridFrame, cs []geoCircle) bool {
	remaining := 4 * len(cs)
	for i := range cs {
		s := f.span(&cs[i])
		count := int64(s.right-s.left+1) * int64(s.top-s.bottom+1)
		if count > int64(remaining) || count > 64 {
			return false
		}
		remaining -= int(count)
	}
	return true
}

// A single center can lie on the edge of a cluster. Estimate the mean
// link fan-out at multiple stored centers before replacing direct checks.
// Use different sample sizes so query and link strides do not coincide.
func denseGeoCoverage(cs []geoCircle) bool {
	const queries = 16
	links := min(1024, len(cs))
	hits := 0
	for i := range queries {
		q := cs[int(int64(i)*int64(len(cs)-1)/(queries-1))].center
		for j := range links {
			k := int(int64(j) * int64(len(cs)-1) / int64(links-1))
			if cs[k].contains(q) {
				hits++
			}
		}
	}
	return hits*32 >= links*queries
}

// Broadly overlapping caps favor the ordinary exact anchor.
func broadCaps(cs []geoCircle) bool {
	if len(cs) <= 128 {
		return false
	}
	hits := 0
	for i := range 32 {
		// Sample both endpoints to avoid aliasing periodic runs of IDs.
		if cs[int(int64(i)*int64(len(cs)-1)/31)].contains(cs[0].center) {
			hits++
		}
	}
	return hits >= 16
}

func (t *geoTree) planPostings(n int, mode geoFeatures, batch bool, policy *levelPolicy) {
	cs := t.circles
	if len(cs) == 0 || len(cs) > gridOffset || n > gridOffset || mode == 0 {
		return
	}
	auto := mode == geoAdaptive
	dense := false
	if auto {
		// A single short link per ID is already cheap, including the uniform
		// group shortcut. Only consider replacing expensive repeated chains.
		if n < 64 || len(cs) < n*2 || n > geoWordLimit {
			return
		}
		dense = denseGeoCoverage(cs)
		if dense && !allowDenseLevels(cs, n, batch, policy) {
			return
		}
		mode = geoExactCells | geoReuse | geoIntern
	}
	p := &geoPostings{}
	p.broad = broadCaps(cs)
	if auto && p.broad {
		return
	}
	if mode&geoIntern != 0 && !p.compact(t, n, auto) {
		if auto && !batch {
			return
		}
		mode &^= geoIntern
	}
	if mode&geoExactCells != 0 && !p.planCells(t.circles, len(cs), auto, policy) {
		p.cells = equalityIndex[uint64]{}
		mode &^= geoExactCells
	}
	// Dense inputs were admitted solely to try independent levels.
	if dense && p.levels == nil {
		t.circles = cs
		return
	}
	if auto && mode == geoReuse {
		t.post = &reuseTreePostings
		return
	}
	if mode == 0 {
		return
	}
	if auto {
		mode |= geoAdaptive
	}
	p.features = mode
	t.post = p
}

// A shared immutable descriptor adds no per-index directory for BVH
// reuse. It must never own a partition, which is specific to one All.
var reuseTreePostings = geoPostings{features: geoAdaptive | geoReuse}

func (p *geoPostings) chooseCells(cs []geoCircle, links int, auto bool) bool {
	if !auto {
		return p.buildCells(cs, 4, math.MaxInt)
	}
	factor := 4.0
	if len(cs)*8 > links {
		factor = 6
	}
	// Bound new keys before allocating the whole directory. When there is
	// no sharing the only space available is the displaced BVH.
	limit := links / 6
	if len(cs) == links {
		limit = gridBudget(links) / 128
	}
	if !p.buildCells(cs, factor, limit) {
		return false
	}
	if len(cs) != links {
		return true
	}
	used := 128 * cap(p.cells.sets)
	for i := range p.cells.sets {
		set := &p.cells.sets[i]
		used += 4 * int(set.capacity)
		if set.bits != nil {
			used += 256 + int(set.bits.GetSizeInBytes())
		}
	}
	return used+4096 < gridBudget(links)
}

// BVH construction permutes shapes. Rebase reverse edges once. The ID
// carried by each unique circle still identifies its original owner list.
func (p *geoPostings) prepareShared(t *geoTree) {
	if p.features&geoExactCells != 0 || len(t.circles) <= geoLeafSize {
		return
	}
	t.build(0, len(t.circles))
	pos := make([]uint32, len(t.circles))
	for i, c := range t.circles {
		pos[c.id] = uint32(i)
	}
	for i, k := range p.shapes.ids {
		p.shapes.ids[i] = pos[k]
	}
}

func (ix *Index[C, ID]) planGeoPostings(mode geoFeatures, policy *levelPolicy) {
	n := len(ix.values)
	switch root := ix.root.(type) {
	case *geoRule[C]:
		root.tree.planPostings(n, mode, false, policy)
		if mode == geoAdaptive && policy == nil {
			root.tree.planLargeCaps()
		}
	case *allRule[C]:
		for _, op := range root.children {
			if g, ok := op.(*geoRule[C]); ok {
				g.tree.planPostings(n, mode, g.wildcard.IsEmpty() && len(root.children) <= 8, policy)
			}
		}
	}
}
