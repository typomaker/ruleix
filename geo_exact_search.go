//go:build ruleix_exactgrid

package ruleix

import (
	"fmt"
	"sync"
)

type cellPlan[T any] struct{ late *latePlan[T] }
type cellMask struct{ dense []uint64 }

func (m *cellMask) maskHit(id uint32) (bool, bool) {
	if m.dense == nil {
		return false, false
	}
	return true, m.dense[id/64]&(1<<(id%64)) != 0
}
func (ix *Index[C, ID]) hasCells() bool { return ix.late != nil }

func (ix *Index[C, ID]) compileCells(options *buildOptions, restricted bool) error {
	if options.grid == gridDisabled && options.fallback == nil {
		options.fallback = experimentalFallback
	}
	if options.grid < gridSingleExact {
		return nil
	}
	if restricted {
		return fmt.Errorf("ruleix: experimental exact grid requires an unrestricted, unobserved index")
	}
	var p latePlan[C]
	ix.root = p.replace(ix.root, options.grid, true)
	if len(p.operands) > 0 {
		ix.late = &p
		if options.groups == adaptiveGroup {
			options.groups = compileGroup | decodeGroup
		}
	}
	return nil
}

// Bound each membership mask to at most eight bytes per posting ID.
// Roaring remains the source for enumeration and intersections.
func prepareCellMasks[T any](r *allRule[T], n int) {
	for _, child := range r.children {
		src, ok := child.(groupSource)
		if !ok {
			continue
		}
		sets := src.groupSets()
		for i := range sets {
			s := &sets[i]
			if s.bits == nil || s.cardinality() < uint64((n+63)/64) {
				continue
			}
			s.dense = make([]uint64, (n+63)/64)
			s.bits.Iterate(func(id uint32) bool { s.dense[id/64] |= 1 << (id % 64); return true })
		}
	}
}

// Only candidate IDs pass through the ordinary Exact executor. Its local
// result cache and Wide prefix reuse are legal even for distinct points
// with the same key. Convert to public IDs only after final refinement.
func (ix *Index[C, ID]) finishCells() {
	p := ix.late
	if p == nil {
		return
	}
	if root, ok := ix.root.(*allRule[C]); ok {
		prepareCellMasks(root, len(ix.values))
	} else if ix.root == p.operands[0].eq && p.operands[0].wild == nil {
		return
	}
	ids := make([]uint32, len(ix.values))
	for i := range ids {
		ids[i] = uint32(i)
	}
	p.inner = &Index[C, uint32]{root: ix.root, observedRoot: ix.observedRoot, values: ids,
		native: ix.native, nativeBounded: ix.nativeBounded, nativeEquality: ix.nativeEquality,
		nativeRootFlags: ix.nativeRootFlags, pool: ix.pool, nodes: ix.nodes, exclusions: ix.exclusions,
		observedExclusions: ix.observedExclusions, prepared: ix.prepared}
}

type cellScratch struct{ rows [batchWidth][]uint32 }

var cellPool = sync.Pool{New: func() any { return new(cellScratch) }}

type cellProbe struct {
	geo    *cellGeometry
	q      geoVector
	valid  bool
	full   *equalitySet
	shared bool
	// Per-point direct-mapped cache of shared circle decisions.
	tags    [64]uint32
	matches uint64
}

func (o *cellOperand[T]) probe(v T, p *cellProbe) {
	point, ok := o.point(v)
	if !ok || !point.valid() {
		p.valid = false
		return
	}
	q := point.vector()
	if p.valid && p.q == q {
		return
	}
	p.q, p.valid, p.full = q, true, nil
	if p.shared {
		clear(p.tags[:])
	}
	if len(o.inside.sets) == 0 {
		return
	}
	z := 3 - o.frame.x - o.frame.y
	if o.depth > 0 {
		v := q[z]
		if o.shapes[0].center[z] < 0 {
			v = -v
		}
		if v < o.depth {
			return
		}
	}
	key, _ := o.key(q)
	p.full = o.inside.get(key)
}

func (p *cellProbe) test(shape uint32) bool {
	if !p.shared {
		return p.geo.shapes[shape].contains(p.q)
	}
	slot := shape & 63
	bit := uint64(1) << slot
	if p.tags[slot] != shape+1 {
		p.tags[slot] = shape + 1
		p.matches &^= bit
		if p.geo.shapes[shape].contains(p.q) {
			p.matches |= bit
		}
	}
	return p.matches&bit != 0
}

func (p *cellProbe) accepts(id uint32) bool {
	g := p.geo
	if g.wild != nil && g.wild.Contains(id) {
		return true
	}
	if !p.valid {
		return false
	}
	if p.full != nil && p.full.contains(id) {
		return true
	}
	if p.test(g.first[id] - 1) {
		return true
	}
	for _, shape := range g.extra[id] {
		if p.test(shape) {
			return true
		}
	}
	return false
}

func (ix *Index[C, ID]) cellSearch(values []C, found [][]ID, strategy batchStrategy, work *batchWork) bool {
	p := ix.late
	scratch := cellPool.Get().(*cellScratch)
	defer cellPool.Put(scratch)
	matched := false
	for start := 0; start < len(values); start += batchWidth {
		end := min(len(values), start+batchWidth)
		rows := scratch.rows[:end-start]
		for i := range rows {
			rows[i] = rows[i][:0]
		}
		if !p.candidates(values[start:end], rows, strategy, work) {
			continue
		}
		p.refine(values[start:end], rows)
		for i, ids := range rows {
			for _, id := range ids {
				found[start+i] = append(found[start+i], ix.values[id])
				matched = true
			}
			if cap(ids) > wideLimit*4 {
				rows[i] = nil
			}
		}
	}
	return matched
}

var experimentalFallback func(*geoTree)
var defaultGrid = gridAuto

func (p *latePlan[T]) refine(values []T, rows [][]uint32) {
	for _, op := range p.operands {
		probe := cellProbe{geo: &op.cellGeometry, shared: len(op.shapes) < len(op.first)}
		for i, ids := range rows {
			if len(ids) == 0 {
				continue
			}
			op.probe(values[i], &probe)
			live := ids[:0]
			for _, id := range ids {
				if probe.accepts(id) {
					live = append(live, id)
				}
			}
			rows[i] = live
		}
	}
}

func (p *latePlan[T]) candidates(values []T, rows [][]uint32, strategy batchStrategy, work *batchWork) bool {
	if p.inner != nil {
		return p.inner.searchBatch(values, rows, strategy, work)
	}
	matched := false
	for i, v := range values {
		if set := p.operands[0].eq.candidateMaskPosting(v); set != nil {
			rows[i] = batchPostingIDs(set, rows[i])
			matched = true
		}
	}
	return matched
}
