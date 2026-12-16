package ruleix

import (
	"math"
	"math/bits"
)

// Each level owns a disjoint set of physical circles. All frames share
// two Cartesian axes and the same zero, so every coarser coordinate is
// an unsigned right shift of the finest one.
type geoLevels struct {
	owners []uint16
	frame  gridFrame
	grids  []geoLevel
	direct []uint32
}

type geoLevel struct {
	geoGrid
	shift uint
}

// These private controls also let benchmarks vary one decision at a time.
type levelPolicy struct {
	stride, count         int
	bySpan, merge, direct bool
}

const maxGeoLevels = 8

func (m *geoLevels) collect(t *geoTree, q geoVector, out geoOutput) {
	u, v := m.frame.cell(q, 0)
	for i := range m.grids {
		refs, mask := m.grids[i].lookup(u, v)
		for _, ref := range refs {
			if ref&mask == mask {
				m.expand(t, ref&gridOffset, q, out)
			}
		}
	}
	for _, ref := range m.direct {
		m.expand(t, ref, q, out)
	}
}

// Interned adaptive plans have at most geoWordLimit logical IDs.
func (m *geoLevels) expand(t *geoTree, i uint32, q geoVector, out geoOutput) {
	if m.owners == nil {
		t.expandCircle(i, q, out)
		return
	}
	c := &t.circles[i]
	if c.contains(q) {
		start := t.post.owners.start
		for _, id := range m.owners[start[c.id]:start[c.id+1]] {
			out.add(uint32(id))
		}
	}
}

func (g *geoLevel) lookup(u, v int) ([]uint32, uint32) {
	u, v = u>>g.shift, v>>g.shift
	x, y := u>>2, v>>2
	if x < g.originX || x >= g.originX+g.width || y < g.originY || y >= g.originY+g.height {
		return nil, 0
	}
	slot := (y-g.originY)*g.width + x - g.originX
	if g.keys != nil {
		key := gridKey(x, y)
		slot = gridSlot(g.keys, key)
		if g.keys[slot] == 0 {
			return nil, 0
		}
	}
	mask := uint32(1<<(23+(u&3)) | 1<<(27+(v&3)))
	return g.refs[g.start[slot]:g.start[slot+1]], mask
}

type levelBuckets [maxGeoLevels][]uint32

// Width retries share temporary storage. Only grid arrays and the Direct
// list escape into the immutable plan.
type levelScratch struct {
	groups levelBuckets
	local  []geoCircle
}

// The median power-of-two radius is insensitive to isolated large caps.
// Count antipodal caps separately. They must use the original signed test.
func typicalRadius(cs []geoCircle) (float64, float64) {
	var bins [28]int
	var largest float64
	for i := range cs {
		d := cs[i].chord2
		if math.Signbit(d) {
			largest = math.Inf(1)
			continue
		}
		r := math.Sqrt(d)
		largest = max(largest, r)
		bins[max(0, math.Ilogb(max(r, 1.0/(1<<26)))+26)]++
	}
	n := 0
	for i, k := range bins {
		n += k
		if n*2 >= len(cs) {
			return math.Ldexp(1, i-26), largest
		}
	}
	return 1, largest
}

func (p levelPolicy) bucket(f gridFrame, c *geoCircle) int {
	if math.Signbit(c.chord2) {
		return -1
	}
	r := math.Sqrt(c.chord2)
	for j := 0; j < p.count; j++ {
		if p.bySpan {
			s := f.span(c)
			if s.right-s.left < 2 && s.top-s.bottom < 2 {
				return j
			}
		} else if r*f.scale <= 0.5 {
			return j
		}
		f.scale /= float64(int(1) << p.stride)
	}
	if p.direct {
		return -1
	}
	return p.count - 1
}

func (p levelPolicy) assign(f gridFrame, cs []geoCircle, groups levelBuckets) (levelBuckets, []uint32) {
	for i := range groups {
		groups[i] = groups[i][:0]
	}
	var direct []uint32
	for i := range cs {
		j := p.bucket(f, &cs[i])
		if j < 0 {
			direct = append(direct, uint32(i))
		} else {
			groups[j] = append(groups[j], uint32(i))
		}
	}
	if p.merge {
		for i := p.count - 1; i > 0; i-- {
			if len(groups[i]) == 0 {
				continue
			}
			if p.direct && len(groups[i]) <= 8 {
				direct = append(direct, groups[i]...)
				groups[i] = nil
			} else if len(groups[i]) < 32 && i+1 < p.count && len(groups[i+1]) > 0 {
				groups[i+1] = append(groups[i+1], groups[i]...)
				groups[i] = nil
			}
		}
	}
	return groups, direct
}

// A group is materialized in a temporary local order solely to reuse
// the packed Exact directory builder. Restore original offsets before
// publication. Neither adjacency table nor the circle array is permuted.
func (s *levelScratch) makeLevel(f gridFrame, cs []geoCircle, ids []uint32, shift uint, budget int) (geoLevel, bool) {
	local := s.levelCircles(cs, ids)
	stats, _ := gridSummary(local)
	stats.x, stats.y = f.x, f.y
	frame := gridFrame{x: f.x, y: f.y, scale: math.Ldexp(f.scale, -int(shift))}
	frame.originX, frame.originY = frame.cell(stats.box.low, 0)
	right, top := frame.cell(stats.box.high, 0)
	frame.width, frame.height = right-frame.originX+1, top-frame.originY+1
	g := geoLevel{geoGrid: geoGrid{gridFrame: frame}, shift: shift}
	slots := int64(frame.width) * int64(frame.height)
	sparse := 1 << bits.Len(uint(len(ids)*2))
	if slots > int64(3*sparse) {
		for sparse > 8 && sparse*12+6*len(ids) > budget {
			sparse /= 2
		}
		if sparse*12 > budget {
			return geoLevel{}, false
		}
		slots = int64(sparse)
		g.keys = make([]uint64, sparse)
	}
	budget -= int(slots)*4 + len(g.keys)*8 + 4
	if budget < 4*len(ids) {
		return geoLevel{}, false
	}
	g.start = make([]uint32, int(slots)+1)
	if !g.fill(local, &stats.box, min(budget/4, len(ids)*4)) {
		return geoLevel{}, false
	}
	for i, ref := range g.refs {
		g.refs[i] = ref&^gridOffset | ids[ref&gridOffset]
	}
	return g, true
}

func (g *geoLevel) bytes() int { return 8*len(g.keys) + 4*(len(g.start)+len(g.refs)) }

func (p levelPolicy) build(cs []geoCircle, step float64, budget int, tmp *levelScratch) *geoLevels {
	// Keep a common projection even if one of the caps spans a hemisphere.
	var weight geoVector
	for i := range cs {
		for j, v := range cs[i].center {
			weight[j] += math.Abs(v)
		}
	}
	z := 0
	for i := 1; i < 3; i++ {
		if weight[i] > weight[z] {
			z = i
		}
	}
	f := gridFrame{x: (z + 1) % 3, y: (z + 2) % 3, scale: min(1<<26, 1/step)}
	groups, direct := p.assign(f, cs, tmp.groups)
	tmp.groups = groups
	budget -= 4*cap(direct) + 256
	if budget < 0 {
		return nil
	}
	active := 0
	for _, ids := range groups {
		if len(ids) > 0 {
			active++
		}
	}
	m := &geoLevels{frame: f, direct: direct, grids: make([]geoLevel, 0, active)}
	m.frame.scale *= 4
	for j, ids := range groups {
		if len(ids) == 0 {
			continue
		}
		g, ok := tmp.makeLevel(f, cs, ids, uint(j*p.stride), budget-192)
		if !ok {
			return nil
		}
		budget -= 192 + g.bytes()
		m.grids = append(m.grids, g)
	}
	return m
}

// A zero-count override keeps the previous single-grid policy for controls.
func (p *geoPostings) planCells(cs []geoCircle, links int, auto bool, policy *levelPolicy) bool {
	if policy != nil && policy.count > 0 {
		base, _ := typicalRadius(cs)
		var tmp levelScratch
		for step := base * 6; step <= 16; step *= 2 {
			p.levels = policy.build(cs, step, 256<<20, &tmp)
			if p.levels != nil {
				return true
			}
		}
		return false
	}
	ok := p.chooseCells(cs, links, auto)
	if !auto || policy != nil || len(cs) < 128 || !mixedScale(cs) {
		return ok
	}
	base, largest := typicalRadius(cs)
	if largest < base*8 {
		return ok
	}
	budget := gridBudget(len(cs)) * 3 / 4
	if ok && len(cs) < links {
		// Charge the replaced directory conservatively. Interned owner
		// offsets fit in 16 bits and release two more bytes per edge.
		budget = 48*cap(p.cells.sets) + 2*len(cs)
	}
	budget += 2 * len(p.owners.ids)
	return p.tryLevels(cs, base, largest, budget, ok) || ok
}

func (p *geoPostings) tryLevels(cs []geoCircle, base, largest float64, budget int, single bool) bool {
	cfg := levelPolicy{stride: 2, count: 6, merge: true, direct: true}
	if largest > base*1024 {
		cfg.stride = 3
	}
	var tmp levelScratch
	// The fallback starts at six typical radii. Most links usually
	// belong to its finest level, including across width retries.
	if p.broad && p.features == geoExactCells {
		tmp.groups[0] = make([]uint32, 0, len(cs))
	}
	for _, factor := range []float64{6, 12, 24, 48, 96} {
		m := cfg.build(cs, base*factor, budget, &tmp)
		if m == nil || len(m.direct) > 32 {
			continue
		}
		if len(m.grids) == 0 || len(m.grids) == 1 && len(m.direct) == 0 {
			return false
		}
		if single && !m.improves(p, cs) {
			return false
		}
		if len(p.owners.ids) > 0 {
			m.owners = make([]uint16, len(p.owners.ids))
			for j, k := range p.owners.ids {
				m.owners[j] = uint16(k)
			}
			p.owners.ids = nil
		}
		p.levels = m
		p.cells = equalityIndex[uint64]{}
		return true
	}
	return false
}

// Sample stored centers to price the additional lookups against the
// candidates avoided. A sample can only select a complete physical plan.
func (m *geoLevels) improves(p *geoPostings, cs []geoCircle) bool {
	const probes = 32
	before, after := 0, 0
	for i := range probes {
		q := cs[i*(len(cs)-1)/(probes-1)].center
		x, y := p.frame.cell(q, 0)
		if set := p.cells.get(gridKey(x, y)); set != nil {
			before += int(set.cardinality())
		}
		after += len(m.direct) + 8*(len(m.grids)-1)
		u, v := m.frame.cell(q, 0)
		for j := range m.grids {
			refs, mask := m.grids[j].lookup(u, v)
			after += len(refs) / 4
			for _, ref := range refs {
				if ref&mask == mask {
					after++
				}
			}
		}
	}
	return after < before
}

// Ordinary single-link indexes already have a compact grid. A cap
// larger than a hemisphere disables that planner. Keep rare such caps
// separate only if the resulting levels fit within the directory budget.
func (t *geoTree) planLargeCaps() {
	cs := t.circles
	if t.post != nil || len(cs) < 256 || len(cs) > gridOffset {
		return
	}
	for i := range cs {
		if math.Signbit(cs[i].chord2) {
			base, largest := typicalRadius(cs)
			base = max(base, levelSpacing(cs)/3)
			p := &geoPostings{features: geoExactCells | geoAdaptive}
			if p.tryLevels(cs, base, largest, gridBudget(len(cs))*3/4, false) {
				t.post = p
			}
			return
		}
	}
}

func mixedScale(cs []geoCircle) bool {
	lo, hi := math.Inf(1), float64(0)
	for i := range cs {
		r := cs[i].chord2
		if math.Signbit(r) {
			return true
		}
		lo, hi = min(lo, r), max(hi, r)
	}
	return hi >= 64*max(lo, 1.0/(1<<52))
}

// Dense overlap can favor the ordinary equality anchor. Reconsider
// only long chains with substantially different scales.
func allowDenseLevels(cs []geoCircle, n int, batch bool, policy *levelPolicy) bool {
	if !batch || policy != nil || len(cs) < 8*n {
		return false
	}
	base, largest := typicalRadius(cs)
	return largest >= 32*base
}

// Estimate the spacing of centers without including the bounding boxes
// of antipodal caps. Use the two widest axes as a conservative floor.
func levelSpacing(cs []geoCircle) float64 {
	lo, hi := cs[0].center, cs[0].center
	for i := range cs {
		for j, x := range cs[i].center {
			lo[j] = min(lo[j], x)
			hi[j] = max(hi[j], x)
		}
	}
	x, y, z := hi[0]-lo[0], hi[1]-lo[1], hi[2]-lo[2]
	return math.Sqrt(max(x*y, y*z, z*x) / float64(len(cs)))
}

// A single level in original order can use the input directly. Merged
// buckets may contain every circle in a different order.
func (s *levelScratch) levelCircles(cs []geoCircle, ids []uint32) []geoCircle {
	if len(ids) == len(cs) {
		ordered := true
		for j, k := range ids {
			if uint32(j) != k {
				ordered = false
				break
			}
		}
		if ordered {
			return cs
		}
	}
	if cap(s.local) < len(ids) {
		s.local = make([]geoCircle, len(ids))
	}
	local := s.local[:len(ids)]
	for j, k := range ids {
		local[j] = cs[k]
	}
	return local
}
