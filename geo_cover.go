package ruleix

import (
	"cmp"
	"math"
	"math/bits"
	"slices"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
)

// The zero policy keeps the original planner available to comparison tests.
// These bits affect construction only. No configuration is read by Search.
type coverPolicy uint16

const (
	coverSmall coverPolicy = 1 << iota
	coverExact
	coverGlobal
	coverWiden
	coverWide
	coverAnchor
	coverGroups
	coverLimited
	coverMulti
	coverScan
	coverPack
)
const defaultCover = coverAll
const coverAll = coverSmall | coverExact | coverGlobal | coverWiden | coverWide |
	coverAnchor | coverGroups | coverLimited | coverMulti | coverScan | coverPack

// Each page supplies the high bits of a wide offset. The lower 23 bits
// and the subcell masks stay in the same four-byte posting as small grids.
// Offsets always address the original array, including for shared shapes.
type coverPage struct {
	base int
	grid geoGrid
	box  geoNode
}

type geoCover struct {
	uniform  *coverUniform
	pages    []coverPage
	world    *roaring.Bitmap
	residual []int
	credit   int64
	tiny     *tinyCover
}

func (c *geoCover) groupBudget() int64 { return c.credit }
func (c *geoCover) query(t *geoTree, q geoVector, out geoOutput) {
	if !t.box.contains(q) {
		return
	}
	if c.tiny != nil {
		for mask := c.tiny.mask(q); mask != 0; mask &= mask - 1 {
			t.coverHit(bits.TrailingZeros64(mask), q, out, false)
		}
		return
	}
	if c.uniform != nil && c.uniform.shape.contains(q) {
		if out.bitmap != nil {
			out.bitmap.Or(c.uniform.ids)
		} else {
			c.uniform.ids.Iterate(func(id uint32) bool { out.add(id); return true })
		}
		return
	}
	if c.world != nil {
		if out.bitmap != nil && c.world.GetCardinality() > 256 {
			out.bitmap.Or(c.world)
		} else {
			c.world.Iterate(func(id uint32) bool { out.add(id); return true })
		}
	}
	for _, i := range c.residual {
		t.coverHit(i, q, out, false)
	}
	for i := range c.pages {
		p := &c.pages[i]
		if !p.box.contains(q) {
			continue
		}
		refs, mask := p.grid.candidates(q)
		for _, ref := range refs {
			if ref&mask == mask {
				t.coverHit(p.base+int(ref&gridOffset), q, out, ref&gridInside != 0)
			}
		}
	}
}

func (t *geoTree) coverHit(i int, q geoVector, out geoOutput, inside bool) {
	c := &t.circles[i]
	if !inside && !c.contains(q) {
		return
	}
	if t.post == nil || t.post.features&geoIntern == 0 {
		out.add(c.id)
		return
	}
	for _, id := range t.post.owners.links(c.id) {
		out.add(id)
	}
}

func planCovers[T any](rule Rule[T], policy coverPolicy, limited bool, anchor bool, fallback func(*geoTree)) {
	switch r := rule.(type) {
	case *geoRule[T]:
		if policy != 0 {
			r.tree.planCover(policy, limited, anchor)
		}
		if fallback != nil {
			fallback(&r.tree)
		}
	case *allRule[T]:
		short := policy&coverAnchor != 0 && !limited && boundedGeoAnchor(r)
		if policy&coverPack != 0 {
			packCoverGroups(r, limited)
		}
		for _, child := range r.children {
			planCovers(child, policy, limited, short, fallback)
		}
	case *inspectedRuntimeRule[T]:
		planCovers(r.child, policy, limited, anchor, fallback)
	case *inspectionDetailsRule[T]:
		planCovers(r.child, policy, true, anchor, fallback)
	}
}

// A wildcard-free equality key bounds every possible candidate list.
// Only admit cheap residuals for which the direct ID executor already
// supports the complete bound. Avoid scanning keys in non-geographic All.
func boundedGeoAnchor[T any](r *allRule[T]) bool {
	if len(r.children) > 8 {
		return false
	}
	hasGeo := false
	for _, child := range r.children {
		switch child.(type) {
		case *geoRule[T]:
			hasGeo = true
		case groupProjector:
		default:
			return false
		}
	}
	if !hasGeo {
		return false
	}
	for _, child := range r.children {
		src, ok := child.(groupSource)
		if !ok || !child.(emptyKeyOperand[T]).supportsEmptyKeyCheck() {
			continue
		}
		sets := src.groupSets()
		if !slices.ContainsFunc(sets, func(s equalitySet) bool { return s.cardinality() > allCheapDirectIDScanLimit }) {
			return true
		}
	}
	return false
}

// Direct keeps the root bounds used by cardinality and wide predicates.
// A single leaf needs no sort, split, or auxiliary traversal directory.
func (t *geoTree) directCover() {
	box := geoNode{low: geoVector{1, 1, 1}, high: geoVector{-1, -1, -1}}
	for i := range t.circles {
		c := &t.circles[i]
		if math.Signbit(c.chord2) {
			box.low = geoVector{-2, -2, -2}
			box.high = geoVector{2, 2, 2}
			break
		}
		d := math.Sqrt(c.chord2) + 1e-14
		for j, v := range c.center {
			box.low[j] = min(box.low[j], v-d)
			box.high[j] = max(box.high[j], v+d)
		}
	}
	t.box = &box
}

func (t *geoTree) planCover(policy coverPolicy, limited, anchor bool) {
	n := len(t.circles)
	if n <= geoLeafSize || t.box != nil || t.grid != nil || t.post != nil && t.post.features&geoExactCells != 0 {
		return
	}
	if limited && policy&coverLimited == 0 {
		return
	}
	if policy&coverSmall != 0 && n <= 64 && !anchor && t.planTiny() {
		return
	}
	if anchor && t.post == nil {
		t.directCover()
		return
	}
	budget := gridBudget(n) - int(unsafe.Sizeof(geoNode{})) - 128
	if limited {
		budget = min(budget, 12*n)
	}
	if policy&coverMulti != 0 && t.post == nil && n >= 256 && n <= gridOffset && mixedScale(t.circles) {
		base, largest := typicalRadius(t.circles)
		if !math.IsInf(largest, 1) && largest >= 8*base {
			// This is an access path for unanchored searches only.
			// Preserve the existing equality-first batch executor.
			p := &geoPostings{features: geoExactCells, broad: true}
			if p.tryLevels(t.circles, max(base, levelSpacing(t.circles)/3), largest, budget*3/4, false) {
				t.post = p
				return
			}
		}
	}
	if n < 256 && t.post == nil && policy&coverExact != 0 {
		if stats, ok := gridSummary(t.circles); ok {
			if g := stats.coverGrid(t.circles, budget, policy); g != nil {
				t.grid = g
				box := stats.box
				t.box = &box
				return
			}
		}
	}
	if t.buildCover(policy, budget, gridOffset) {
		return
	}
	if policy&coverScan != 0 {
		t.directCover()
	}
}

func (t *geoTree) buildCover(policy coverPolicy, budget, pageSize int) bool {
	n := len(t.circles)
	if budget <= 0 || n > pageSize && policy&coverWide == 0 {
		return false
	}
	// Balance the last page as well. A one-entry tail would otherwise
	// have too little budget even for its directory header.
	pages := 1 + (n-1)/pageSize
	pageSize = 1 + (n-1)/pages
	c := &geoCover{}
	root := geoNode{low: geoVector{1, 1, 1}, high: geoVector{-1, -1, -1}}
	for start := 0; start < n; start += pageSize {
		end := min(start+pageSize, n)
		cs := t.circles[start:end]
		allowance := int(int64(budget) * int64(len(cs)) / int64(n))
		if !c.appendPage(t, cs, start, policy, allowance, &root) {
			return false
		}
	}
	if c.world != nil || len(c.residual) > 0 {
		root.low = geoVector{-2, -2, -2}
		root.high = geoVector{2, 2, 2}
	}
	if c.world != nil {
		prepareBitmapForSearch(c.world)
	}
	// In-place partitioning can scramble IDs. Keep residual insertion
	// monotone so Roaring can append without shifting an array per hit.
	if len(c.residual) > 1 && (t.post == nil || t.post.features&geoIntern == 0) {
		slices.SortFunc(c.residual, func(i, j int) int { return cmp.Compare(t.circles[i].id, t.circles[j].id) })
	}
	used := c.bytes()
	if used > budget {
		return false
	}
	if policy&coverGroups != 0 {
		c.credit = int64(max(0, budget-used-8192))
	}
	t.cover = c
	t.box = &root
	return true
}

func (c *geoCover) bytes() int {
	b := int(unsafe.Sizeof(*c)) + cap(c.pages)*int(unsafe.Sizeof(coverPage{})) + cap(c.residual)*int(unsafe.Sizeof(int(0)))
	if c.uniform != nil {
		b += 320 + int(c.uniform.ids.GetSizeInBytes())
	}
	if c.tiny != nil {
		b += int(unsafe.Sizeof(*c.tiny))
		if c.tiny.slots != nil {
			b += int(unsafe.Sizeof(*c.tiny.slots))
		}
	}
	if c.world != nil {
		b += 256 + int(c.world.GetSizeInBytes())
	}
	for i := range c.pages {
		g := &c.pages[i].grid
		b += 4*(cap(g.start)+cap(g.refs)) + 8*cap(g.keys)
	}
	return b
}

func (c *geoCover) appendPage(t *geoTree, cs []geoCircle, start int, policy coverPolicy,
	budget int, root *geoNode) bool {
	stats, ok := gridSummary(cs)
	var offsets []uint32
	single := len(cs) == len(t.circles)
	if !ok {
		if policy&coverGlobal == 0 {
			return false
		}
		cs, offsets = c.split(t, cs, start)
		if len(cs) == 0 {
			return true
		}
		stats, _ = gridSummary(cs)
	} else if policy&(coverExact|coverWide|coverLimited|coverWiden) == 0 {
		return false
	}
	if single && c.uniformPage(t, cs) {
		root.low = stats.box.low
		root.high = stats.box.high
		return true
	}
	budget -= int(unsafe.Sizeof(coverPage{})) + int(unsafe.Sizeof(geoCover{}))
	if start == 0 {
		budget -= c.bytes() - int(unsafe.Sizeof(geoCover{}))
	}
	g := stats.coverGrid(cs, budget, policy)
	if g == nil {
		return false
	}
	if offsets != nil {
		for i, ref := range g.refs {
			g.refs[i] = ref&^gridOffset | offsets[ref&gridOffset]
		}
	}
	c.pages = append(c.pages, coverPage{start, *g, stats.box})
	for i := range root.low {
		root.low[i] = min(root.low[i], stats.box.low[i])
		root.high[i] = max(root.high[i], stats.box.high[i])
	}
	return true
}

// Whole-sphere hits have no positional dependency for a valid point.
// Other large caps still need the original signed distance comparison.
func (c *geoCover) split(t *geoTree, cs []geoCircle, start int) ([]geoCircle, []uint32) {
	// Keep continent-scale positive caps alongside antipodal caps
	// when the typical radius is much smaller. Otherwise the RMS of just
	// a few such caps can collapse the local directory to a single key.
	base, _ := typicalRadius(cs)
	cutoff := max(64*base, 1.0/(1<<19))
	cutoff *= cutoff
	// Partition before creating the ID chains. Interned shapes must keep
	// their offsets because reverse links already point at them.
	shared := t.post != nil && t.post.features&geoIntern != 0
	ordinary := cs[:0]
	var offsets []uint32
	if shared {
		ordinary = make([]geoCircle, 0, len(cs))
		offsets = make([]uint32, 0, len(cs))
	} else {
		for i, s := range cs {
			if !math.Signbit(s.chord2) && s.chord2 < cutoff {
				j := len(ordinary)
				cs[i], cs[j] = cs[j], s
				ordinary = cs[:j+1]
			}
		}
		start += len(ordinary)
		cs = cs[len(ordinary):]
	}
	for i, s := range cs {
		switch {
		case !math.Signbit(s.chord2) && s.chord2 < cutoff:
			ordinary = append(ordinary, s)
			offsets = append(offsets, uint32(i))
		case s.chord2 != 0:
			c.residual = append(c.residual, start+i)
		default:
			if c.world == nil {
				c.world = roaring.New()
			}
			if shared {
				for _, id := range t.post.owners.links(s.id) {
					c.world.Add(id)
				}
			} else {
				c.world.Add(s.id)
			}
		}
	}
	return ordinary, offsets
}

func (s *gridStats) coverGrid(cs []geoCircle, budget int, policy coverPolicy) *geoGrid {
	if budget < 4*len(cs)+8 {
		return nil
	}
	p := s.chooseBudget(cs, gridAuto, 0, budget-4)
	spacing := max(s.rms, levelSpacing(cs), 1.0/(1<<26))
	for attempt := 0; attempt < 16; attempt++ {
		if p.slots > 0 {
			g := geoGrid{gridFrame: p.gridFrame, start: make([]uint32, p.slots+1)}
			if p.sparse {
				g.keys = make([]uint64, p.slots)
			}
			if g.fill(cs, &s.box, p.limit) {
				return &g
			}
		}
		if policy&coverWiden == 0 {
			break
		}
		if p.sparse && attempt < 6 {
			p = s.sparsePlan(len(cs), budget-4, gridAuto, 2/p.scale, gridPlan{})
			continue
		}
		step := spacing * math.Ldexp(2, attempt)
		f := s.frame(step)
		slots := int64(f.width) * int64(f.height)
		if slots > int64(budget/4-len(cs)-1) {
			p = gridPlan{}
			continue
		}
		p = gridPlan{gridFrame: f, slots: int(slots), limit: budget/4 - int(slots) - 1}
	}
	return nil
}
