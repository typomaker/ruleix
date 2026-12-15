package ruleix

import (
	"math/bits"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
)

// A group owns its decoded IDs and one row's masks on the goroutine stack.
// No index references escape the call, even when the caller recycles scratch.
const wideLimit = 2048

// Equality alone already has a fast bitmap intersection path. Multiword
// evaluation amortizes compiled boundary and geographic probes.
func (r *allRule[T]) useWidePosting(card uint64) bool {
	return card <= wideLimit && (r.orderedCandidates != 0 || r.geoLimit != 0)
}

type wideWords [wideLimit / batchCandidateLimit]uint64

type wideOperand[T any] interface{ prepareWide(T) wideCheck }

// All fields are comparable. Within one group the operand identity and its
// dictionary are fixed, so equality also proves identical query results.
type wideCheck struct {
	set             *equalitySet
	wildcard, until *roaring.Bitmap
	bounds          *betweenSmallBounds
	key             uint32
	geo             geoProbe
}

func nonemptyWildcard(b *roaring.Bitmap) *roaring.Bitmap {
	if b.IsEmpty() {
		return nil
	}
	return b
}

func (r *eqRule[T, V, K]) prepareWide(v T) wideCheck {
	set, w := r.resolveCandidatePosting(v)
	return wideCheck{set: set, wildcard: nonemptyWildcard(w)}
}

func (r *smallBetweenRule[T, V]) prepareWide(v T) wideCheck {
	a, ok := r.from.get(v)
	b, present := r.until.get(v)
	return wideCheck{
		bounds: r.bounds, key: r.batchBoundaryKey(a, b, ok, present),
		wildcard: nonemptyWildcard(r.from.wildcard), until: nonemptyWildcard(r.until.wildcard),
	}
}

func (r *geoRule[T]) prepareWide(v T) wideCheck {
	p := r.prepareGeoProbe(v)
	p.wildcard = nonemptyWildcard(p.wildcard)
	if p.valid && len(p.tree.nodes) > 0 && !p.tree.nodes[0].contains(p.q) {
		p.valid = false
	}
	return wideCheck{geo: p}
}

func (p *wideCheck) filter(ids []uint32, active uint64) uint64 {
	if p.geo.tree != nil {
		return filterGeoWord(&p.geo, ids, active)
	}
	if p.bounds != nil {
		return p.filterBounds(ids, active)
	}
	if p.set != nil && p.wildcard == nil {
		return p.set.intersectSlots(ids, active)
	}
	result := active
	if p.set == nil && p.wildcard == nil {
		return 0
	}
	for ; active != 0; active &= active - 1 {
		i := bits.TrailingZeros64(active)
		id := ids[i]
		if (p.set == nil || !p.set.contains(id)) && (p.wildcard == nil || !p.wildcard.Contains(id)) {
			result &^= 1 << i
		}
	}
	return result
}

func filterGeoWord(g *geoProbe, ids []uint32, active uint64) uint64 {
	result := active
	if !g.valid && g.wildcard == nil {
		return 0
	}
	for ; active != 0; active &= active - 1 {
		i := bits.TrailingZeros64(active)
		id := ids[i]
		if (!g.valid || !g.tree.matches(g.q, id)) && (g.wildcard == nil || !g.wildcard.Contains(id)) {
			result &^= 1 << i
		}
	}
	return result
}

func (p *wideCheck) matchesBounds(id uint32) bool {
	var pair uint16
	if uint64(id) < uint64(len(p.bounds.keys)) {
		pair = p.bounds.values[p.bounds.keys[id]]
	}
	a, b := uint16(uint8(pair)), pair>>8
	return (a != 0 && a <= uint16(p.key>>16) || p.wildcard != nil && p.wildcard.Contains(id)) &&
		(b >= uint16(p.key) || p.until != nil && p.until.Contains(id))
}

func (p *wideCheck) filterBounds(ids []uint32, active uint64) uint64 {
	// A contiguous low prefix needs no sparse bit walk. Positions are
	// 0..255 and query limits 0..256, so bit 31 records unsigned underflow
	// in any of the three tests (a >= 1, a <= upper, b >= lower).
	if p.wildcard == nil && p.until == nil && active != 0 && active&(active+1) == 0 {
		block := ids[:bits.OnesCount64(active)]
		if uint64(block[len(block)-1]) < uint64(len(p.bounds.keys)) {
			upper, lower := p.key>>16, p.key&0xffff
			var rejected uint64
			for i, id := range block {
				pair := p.bounds.values[p.bounds.keys[id]]
				a, b := uint32(uint8(pair)), uint32(pair>>8)
				failures := (a - 1) | (upper - a) | (b - lower)
				rejected |= uint64(failures>>31) << i
			}
			return active &^ rejected
		}
	}
	result := active
	for ; active != 0; active &= active - 1 {
		i := bits.TrailingZeros64(active)
		if !p.matchesBounds(ids[i]) {
			result &^= 1 << i
		}
	}
	return result
}

// With one interval and a single row there is no mask reuse. Stream
// directly from the ordered source without decoding into group storage.
func appendWideBounds[ID comparable](p wideCheck, posting *equalitySet, values []ID, dst *[]ID) bool {
	result := *dst
	posting.bits.Iterate(func(id uint32) bool {
		if p.matchesBounds(id) {
			result = append(result, values[id])
		}
		return true
	})
	matched := len(result) > len(*dst)
	*dst = result
	return matched
}

// Chunked keeps just one live word through the entire predicate chain.
func (g *preparedGroup) chunkedFilter(ids []uint32, checks []wideCheck, out []uint64) {
	for i := range out {
		block := ids[i*64 : min(len(ids), i*64+64)]
		mask := batchAllBits(len(block))
		for j := range checks {
			mask = g.filter(&checks[j], j, i, block, mask)
			if mask == 0 {
				break
			}
		}
		out[i] = mask
	}
}

// Wide applies each operand to all live words before advancing. Cache the
// first operand independently when later queries change only the suffix.
func (g *preparedGroup) wideFilter(
	posting *equalitySet, ids []uint32, checks []wideCheck, out, prefix []uint64, reuse bool,
) {
	if !reuse && checks[0].wildcard == nil {
		reuse = intersectPrefix(posting, checks[0].set, ids, prefix)
	}
	if !reuse {
		for i := range prefix {
			block := ids[i*64 : min(len(ids), i*64+64)]
			prefix[i] = g.filter(&checks[0], 0, i, block, batchAllBits(len(block)))
		}
	}
	copy(out, prefix)
	for j := 1; j < len(checks); j++ {
		alive := false
		for i, mask := range out {
			if mask != 0 {
				out[i] = g.filter(&checks[j], j, i, ids[i*64:], mask)
				alive = alive || out[i] != 0
			}
		}
		if !alive {
			break
		}
	}
}

func wideOperands[C any](root *allRule[C], anchor int, ops *[7]wideOperand[C]) int {
	n := 0
	for pass := range 2 {
		for i, child := range root.children {
			if i == anchor || (root.maskEqualityOrder&(1<<i) != 0) != (pass == 0) {
				continue
			}
			op, ok := child.(wideOperand[C])
			if !ok {
				return 0
			}
			ops[n] = op
			n++
		}
	}
	return n
}

func prepareWideRow[C any](
	g *preparedGroup, ops []wideOperand[C], checks []wideCheck, value C, row int, sample *orderSample,
) (same, reuse bool) {
	same = row != 0
	for j, op := range ops {
		var p wideCheck
		if sample != nil && row < sample.n && (!sample.leadOnly || j == 0) {
			p = sample.probes[row][sample.slots[j]]
		} else {
			p = op.prepareWide(value)
		}
		if p.geo.valid && g != nil && g.columns != nil {
			if box := g.columns[j].box; box != nil && !box.contains(p.geo.q) {
				p.geo.valid = false
			}
		}
		same = same && p == checks[j]
		if j == 0 {
			reuse = same
		}
		checks[j] = p
	}
	return same, reuse
}

func (ix *Index[C, ID]) searchWideGroup(
	root *allRule[C], local *localContext[C, ID], values []C, found [][]ID, rows []int,
	posting *equalitySet, anchor int, wide bool, work *batchWork,
) bool {
	var buf [7]wideOperand[C]
	ops := ix.prepared.operands(root, anchor, &buf)
	n := len(ops)
	g := ix.prepared.lookup(anchor, posting)
	// Build disables native masks for exclusions. Reusing the previous output
	// also requires that there be no per-condition exclusion at the output edge.
	if n == 0 || len(ix.exclusions) != 0 {
		return batchLocalSearch(local, values, found, rows, work)
	}
	var storage [wideLimit]uint32
	if root.useOrder(anchor, int(posting.cardinality()), len(rows)) {
		return ix.orderedWide(root, values, found, rows, posting, anchor, wide, work, ops, g, storage[:0])
	}
	return ix.runWideGroup(values, found, rows, posting, wide, work, ops, g, nil, storage[:0])
}

func (ix *Index[C, ID]) runWideGroup(
	values []C, found [][]ID, rows []int, posting *equalitySet, wide bool, work *batchWork,
	ops []wideOperand[C], g *preparedGroup, sample *orderSample, storage []uint32,
) bool {
	n := len(ops)
	var ids []uint32
	if g != nil {
		ids = g.ids
	}
	large := posting.cardinality() > allCheapDirectIDScanLimit
	var result, first wideWords
	var checks [7]wideCheck
	if work != nil {
		work.groups++
		scratch := unsafe.Sizeof(batchScratch{}) + unsafe.Sizeof([wideLimit]uint32{}) + 2*unsafe.Sizeof(result) +
			unsafe.Sizeof(checks) + unsafe.Sizeof([7]wideOperand[C]{})
		work.peakScratchBytes = max(work.peakScratchBytes, uint64(scratch))
	}
	var last []ID
	var disjoint bool
	matched := false
	for k, row := range rows {
		same, reuse := prepareWideRow(g, ops, checks[:n], values[row], k, sample)
		// Beyond the direct Geo limit the bitmap planner can prove an
		// empty equality intersection cheaply. Preserve that shortcut and
		// memoize the proof until the leading posting changes.
		if !reuse && large {
			set := checks[0].set
			disjoint = set != nil && checks[0].wildcard == nil && posting.bits != nil &&
				set.bits != nil && intersectionMode(set.capacity) != intersectionFull &&
				intersectionMode(posting.capacity) != intersectionFull && !posting.bits.Intersects(set.bits)
		}
		if disjoint {
			continue
		}
		if same {
			found[row] = append(found[row], last...)
			continue
		}
		if ids == nil {
			ids = batchPostingIDs(posting, storage[:0])
		}
		words := (len(ids) + 63) / 64
		if wide {
			g.wideFilter(posting, ids, checks[:n], result[:words], first[:words], reuse)
		} else {
			g.chunkedFilter(ids, checks[:n], result[:words])
		}
		dst := found[row]
		for i, mask := range result[:words] {
			for ; mask != 0; mask &= mask - 1 {
				id := ids[64*i+bits.TrailingZeros64(mask)]
				dst = append(dst, ix.values[id])
			}
		}
		last = dst[len(found[row]):]
		matched = matched || len(last) != 0
		found[row] = dst
	}
	return matched
}

func (ix *Index[C, ID]) searchMultiwordGroup(
	root *allRule[C], local *localContext[C, ID], values []C, found [][]ID, rows []int,
	posting *equalitySet, anchor int, work *batchWork,
) bool {
	if len(rows) != 1 || len(root.children) != 2 || root.orderedCandidates == 0 ||
		posting.bits == nil || ix.prepared.lookup(anchor, posting) != nil {
		reusePrefix := len(rows) > 1 && len(root.children) > 2
		return ix.searchWideGroup(root, local, values, found, rows, posting, anchor, reusePrefix, work)
	}
	op, ok := root.children[1-anchor].(wideOperand[C])
	if !ok {
		return batchLocalSearch(local, values, found, rows, work)
	}
	row := rows[0]
	p := op.prepareWide(values[row])
	if p.bounds == nil {
		return batchLocalSearch(local, values, found, rows, work)
	}
	if work != nil {
		work.groups++
	}
	return appendWideBounds(p, posting, ix.values, &found[row])
}
