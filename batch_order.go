package ruleix

import (
	"math"
	"math/bits"
)

type operandOrder uint8

const (
	originalOrder operandOrder = iota
	geoFirst
	selectiveFirst
	costFirst
	reuseFirst
)

const defaultOrder = reuseFirst

// Place the proof in existing All padding. A bit identifies an exact
// equality partition for which every eligible posting has a single common
// circle. Different postings may have entirely different circles.
func (r *allRule[T]) prepareOrder(mode operandOrder) {
	if !r.narrowMaskPrepared || !r.directIDComplete || mode == originalOrder {
		return
	}
	r.order = mode
	if r.geoLimit == 0 {
		if mode == geoFirst {
			r.order = originalOrder
		}
		return
	}
	for i, op := range r.children {
		geo, ok := op.(*geoRule[T])
		if !ok {
			continue
		}
		r.circleChild = uint8(i + 1)
		if geo.tree.post != nil && geo.wildcard.IsEmpty() {
			r.geoBatch = uint8(i + 1)
		}
		if !geo.wildcard.IsEmpty() {
			continue
		}
		anchor, sets := groupAnchor(r)
		if anchor >= 0 && uniformCircles(&geo.tree, sets) {
			r.uniformKeys = 1 << anchor
			return
		}
	}
}

func uniformCircles(tree *geoTree, sets []equalitySet) bool {
	var buf [wideLimit]uint32
	proved := false
	for i := range sets {
		k := sets[i].cardinality()
		if k <= allCandidateScanLimit || k > wideLimit {
			continue
		}
		var first *geoCircle
		for _, id := range batchPostingIDs(&sets[i], buf[:0]) {
			if uint64(id) >= uint64(len(tree.heads)) || tree.heads[id] == 0 {
				return false
			}
			c := &tree.circles[tree.heads[id]-1]
			// Signed zero distinguishes a zero radius from a full sphere.
			if c.next != 0 || first != nil && (c.center != first.center ||
				math.Float64bits(c.chord2) != math.Float64bits(first.chord2)) {
				return false
			}
			first = c
		}
		proved = true
	}
	return proved
}

func (r *allRule[T]) useOrder(anchor int, k, rows int) bool {
	if r.order == originalOrder || k <= allCandidateScanLimit || len(r.children) < 3 {
		return false
	}
	if r.order != reuseFirst {
		return true
	}
	// One cheap residual can clear a short group before planning pays.
	if r.uniformKeys&(1<<anchor) != 0 {
		return len(r.children) > 3 || k > batchCandidateLimit && rows > 1
	}
	// A changed expensive leading key can justify sampling. A uniform
	// family of cheap probes does not cover the planning work.
	return k >= 128 && rows >= 4 && r.maskEqualityOrder&^(1<<anchor) != 0
}

// Evaluation order references slots in the immutable equality-first plan.
type batchOrder struct {
	slots [7]uint8
	count int
}

func (r *allRule[T]) residuals(anchor int) (children [7]uint8) {
	n := 0
	mask := uint8(1<<len(r.children)-1) &^ (1 << anchor)
	for _, pending := range [2]uint8{mask & r.maskEqualityOrder, mask &^ r.maskEqualityOrder} {
		for ; pending != 0; pending &= pending - 1 {
			children[n] = uint8(bits.TrailingZeros8(pending))
			n++
		}
	}
	return children
}

// A sample is only a cost signal. No sample is used as a proof of absence.
func orderScore(p *wideCheck, ids []uint32, mode operandOrder, repeat int) int {
	if mode == geoFirst {
		if p.geo.tree != nil {
			return 1
		}
		return 0
	}
	ids = ids[:min(8, len(ids))]
	rejected := len(ids) - bits.OnesCount64(p.filter(ids, batchAllBits(len(ids))))
	if mode == selectiveFirst {
		return rejected
	}
	cost := 4
	if p.bounds != nil {
		cost = 2
	}
	if p.geo.tree != nil {
		cost = 6
	}
	if p.set != nil && p.set.bits != nil {
		cost = 12
	}
	if p.wildcard != nil {
		cost += 8
	}
	return rejected * 24 * repeat / cost
}

func (r *allRule[T]) screenGroup(values []T, rows []int, id uint32, anchor int, keep []int) (int, []int) {
	skip := -1
	if r.order == reuseFirst && r.uniformKeys&(1<<anchor) != 0 {
		skip = int(r.circleChild) - 1
		geo := r.children[skip].(*geoRule[T])
		rows = geo.commonRows(values, rows, id, keep)
	}
	return skip, rows
}

func (r *allRule[T]) planGroup(
	values []T, rows []int, ids []uint32, skip int, children [7]uint8, sample *orderSample,
) batchOrder {
	var order batchOrder
	var scores [7]int
	for j, child := range children[:len(r.children)-1] {
		if int(child) == skip {
			continue
		}
		score := 0
		if skip < 0 || sample != nil && len(r.children) > 3 && len(rows) > 1 {
			op := r.children[child].(wideOperand[T])
			score = rankProbe(sample, j, op, values, rows, ids, r.order)
		}
		pos := order.count
		for pos > 0 && scores[pos-1] < score {
			scores[pos] = scores[pos-1]
			order.slots[pos] = order.slots[pos-1]
			pos--
		}
		scores[pos] = score
		order.slots[pos] = uint8(j)
		order.count++
	}
	if sample != nil {
		sample.slots = order.slots
	}
	return order
}

// The common predicate has only two possible masks, full and empty.
// Reuse that exact decision for consecutive identical query points.
func (r *geoRule[T]) commonRows(values []T, rows []int, id uint32, dst []int) []int {
	c := &r.tree.circles[r.tree.heads[id]-1]
	var prev GeoPoint
	var match, have bool
	for _, row := range rows {
		p, ok := r.point(values[row])
		if !ok {
			continue
		}
		if !have || p != prev {
			match = p.valid() && c.contains(p.vector())
			prev, have = p, true
		}
		if match {
			dst = append(dst, row)
		}
	}
	return dst
}

// Samples are indexed by the original column number. Wide evaluation
// consumes them exactly once instead of calling a query getter again.
type orderSample struct {
	slots    [7]uint8
	n        int
	leadOnly bool
	probes   [2][7]wideCheck
}

// Two equal leading keys give the existing Wide prefix cache a head
// start. Preserve it without sampling or sorting the other operands.
func repeatedLead[T any](s *orderSample, op wideOperand[T], values []T, rows []int) bool {
	s.n = 2
	s.leadOnly = true
	s.probes[0][0] = op.prepareWide(values[rows[0]])
	s.probes[1][0] = op.prepareWide(values[rows[1]])
	return s.probes[0][0] == s.probes[1][0]
}

func rankProbe[T any](
	s *orderSample, j int, op wideOperand[T], values []T, rows []int, ids []uint32, mode operandOrder,
) int {
	if s != nil && j == 0 && s.leadOnly {
		s.leadOnly = false
		return orderScore(&s.probes[0][0], ids, mode, 1)
	}
	p := op.prepareWide(values[rows[0]])
	if s != nil {
		s.probes[0][j] = p
		s.n = 1
	}
	repeat := 1
	if mode == reuseFirst && len(rows) > 1 {
		second := op.prepareWide(values[rows[1]])
		if s != nil {
			s.probes[1][j] = second
			s.n = 2
		}
		if p == second {
			repeat = min(8, len(rows))
		}
	}
	return orderScore(&p, ids, mode, repeat)
}
