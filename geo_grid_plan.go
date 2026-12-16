package ruleix

import (
	"math"
	"math/bits"
	"unsafe"
)

type gridMode uint8

const (
	gridAuto gridMode = iota
	gridDisabled
	gridDense
	gridSparse
)

// Defer short equality partitions to the bounded planner. They may
// bypass spatial lookup and use the budget for prepared columns.
func planGeoIndexes[T any](rule Rule[T], mode gridMode) {
	switch r := rule.(type) {
	case *geoRule[T]:
		r.tree.planGrid(mode, 0)
	case *allRule[T]:
		if mode == gridAuto {
			for _, child := range r.children {
				if src, ok := child.(groupSource); ok && shortGeoPartition(src.groupSets()) {
					return
				}
			}
		}
		for _, child := range r.children {
			planGeoIndexes(child, mode)
		}
	case *inspectedRuntimeRule[T]:
		planGeoIndexes(r.child, mode)
	}
}

// Inspect a bounded prefix. A coarse partition with only large postings
// still benefits from spatial lookup. This is a cost hint, never a proof.
func shortGeoPartition(sets []equalitySet) bool {
	for i := range min(16, len(sets)) {
		if sets[i].cardinality() <= wideLimit {
			return true
		}
	}
	return false
}

type gridStats struct {
	box       geoNode
	mean, rms float64
	x, y      int
}

func gridSummary(cs []geoCircle) (gridStats, bool) {
	s := gridStats{box: geoNode{low: geoVector{1, 1, 1}, high: geoVector{-1, -1, -1}}}
	var weight geoVector
	for i := range cs {
		c := &cs[i]
		if math.Signbit(c.chord2) {
			return gridStats{}, false
		}
		d := math.Sqrt(c.chord2)
		s.mean += d
		s.rms += c.chord2
		for j, v := range c.center {
			weight[j] += math.Abs(v)
			s.box.low[j] = min(s.box.low[j], v-(d+1e-14))
			s.box.high[j] = max(s.box.high[j], v+(d+1e-14))
		}
	}
	z := 0
	for j := 1; j < 3; j++ {
		if weight[j] > weight[z] {
			z = j
		}
	}
	s.x, s.y = (z+1)%3, (z+2)%3
	s.mean /= float64(len(cs))
	s.rms = math.Sqrt(s.rms / float64(len(cs)))
	return s, true
}

// Preserve the old byte ceiling without building a tree. Each historical
// node held two three-dimensional vectors and three machine integers.
func gridBudget(n int) int {
	leaves := 1
	for n/leaves > geoLeafSize {
		leaves *= 2
	}
	if n/leaves == geoLeafSize {
		leaves += n % leaves
	}
	return (2*leaves - 1) * (48 + 3*int(unsafe.Sizeof(int(0))))
}

type gridPlan struct {
	gridFrame
	slots  int
	sparse bool
	score  float64
	limit  int
}

func (s *gridStats) frame(step float64) gridFrame {
	f := gridFrame{x: s.x, y: s.y, scale: min(1<<26, 1/step)}
	f.originX, f.originY = f.cell(s.box.low, 0)
	right, top := f.cell(s.box.high, 0)
	f.width, f.height = right-f.originX+1, top-f.originY+1
	return f
}

// Estimate square coverage from E[(1+2r/step)^2]. Directory and reference
// limits are checked again against exact counts before publishing a grid.
func (s *gridStats) choose(cs []geoCircle, mode gridMode, step float64) gridPlan {
	n := len(cs)
	budget := gridBudget(n) - 256
	if mode != gridAuto {
		budget = min(128<<20, max(1<<20, 128*n))
	}
	return s.chooseBudget(cs, mode, step, budget)
}
func (s *gridStats) chooseBudget(cs []geoCircle, mode gridMode, step float64, budget int) gridPlan {
	n := len(cs)
	area := (s.box.high[s.x] - s.box.low[s.x]) * (s.box.high[s.y] - s.box.low[s.y])
	base := max(s.rms, math.Sqrt(area/float64(n)), 1.0/(1<<26))
	var best gridPlan
	for _, factor := range []float64{0.5, 0.75, 1, 1.25, 1.5, 2, 2.5, 3, 4, 6, 8, 12, 16} {
		size := factor * base
		if step > 0 {
			size = step
		}
		f := s.frame(size)
		width := 1 / f.scale
		refs := float64(n) * (1 + 4*s.mean/width + 4*s.rms*s.rms/(width*width))
		cells := float64(f.width) * float64(f.height)
		if refs*4 > float64(budget) {
			continue
		}
		if mode != gridSparse && cells*4+refs*4.1 <= float64(budget) {
			p := gridPlan{gridFrame: f, slots: int(cells), limit: budget/4 - int(cells)}
			p.score = refs/cells + cells/float64(n)
			if best.slots == 0 || p.score < best.score {
				best = p
			}
		}
		if step > 0 {
			break
		}
	}
	if mode == gridDense || mode == gridAuto && (s.rms*6 >= base || !best.clustered(cs)) {
		return best
	}
	return s.sparsePlan(n, budget, mode, step, best)
}

// A small deterministic sample detects separated clusters for which
// the overall bounding rectangle badly underestimates local density.
func (p gridPlan) clustered(cs []geoCircle) bool {
	if p.slots == 0 {
		return false
	}
	var keys [512]uint64
	seen := 0
	sample := min(512, len(cs))
	for i := range sample {
		x, y := p.cell(cs[int64(i)*int64(len(cs))/int64(sample)].center, 0)
		key := gridKey(x, y)
		j := (uint64(x)*2654435761 + uint64(y)*2246822519) % 512
		if keys[j] == key {
			seen++
		}
		keys[j] = key
	}
	return seen > sample/3
}

func (s *gridStats) sparsePlan(n, budget int, mode gridMode, step float64, best gridPlan) gridPlan {
	for _, factor := range []float64{0.75, 1, 1.5, 2, 2.5, 3, 3.5, 4, 5, 6, 8} {
		size := max(factor*s.rms, 1.0/(1<<26))
		if step > 0 {
			size = step
		}
		f := s.frame(size)
		refs := float64(n) * (1 + 4*s.mean*f.scale + 4*s.rms*s.rms*f.scale*f.scale)
		if refs*4.1 > float64(budget) {
			continue
		}
		free := budget - 4*int(refs*1.025)
		if free < 12*8 {
			continue
		}
		slots := 1 << (bits.Len(uint(free/12)) - 1)
		cells := min(float64(f.width)*float64(f.height), refs)
		need := 1 << bits.Len(uint(2*cells))
		if mode == gridSparse && slots < need {
			continue
		}
		slots = min(slots, max(8, need))
		if slots < n/6 && mode == gridAuto {
			continue
		}
		return gridPlan{gridFrame: f, slots: slots, sparse: true, limit: (budget - 12*slots) / 4}
	}
	return best
}

func (t *geoTree) planGrid(mode gridMode, step float64) {
	cs := t.circles
	if t.post != nil || mode == gridDisabled || len(cs) <= geoLeafSize || len(cs) > gridOffset ||
		t.heads != nil || t.grid != nil {
		return
	}
	if mode == gridAuto && len(cs) < 256 {
		return
	}
	s, ok := gridSummary(cs)
	if !ok {
		return
	}
	p := s.choose(cs, mode, step)
	if p.slots == 0 {
		return
	}
	g := &geoGrid{gridFrame: p.gridFrame, start: make([]uint32, p.slots+1)}
	if p.sparse {
		g.keys = make([]uint64, p.slots)
	}
	if !g.fill(cs, &s.box, p.limit) {
		return
	}
	t.circles = g.pack(cs)
	t.grid = g
	box := s.box
	t.box = &box
}
