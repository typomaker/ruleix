package ruleix

import (
	"math/bits"

	"github.com/RoaringBitmap/roaring/v2"
)

// A bounded bit vector de-duplicates overlapping circles and restores
// first-insertion order even if the spatial tree visits IDs out of order.
const geoWordLimit = 16384

type geoOutput struct {
	bitmap *roaring.Bitmap
	words  []uint64
}

func (out geoOutput) add(id uint32) {
	if out.bitmap != nil {
		out.bitmap.Add(id)
		return
	}
	out.words[id/64] |= 1 << (id & 63)
}

func (t *geoTree) expandCircle(i uint32, q geoVector, out geoOutput) {
	c := &t.circles[i]
	if !c.contains(q) {
		return
	}
	if t.post.features&geoIntern == 0 {
		out.add(c.id)
		return
	}
	for _, id := range t.post.owners.links(c.id) {
		out.add(id)
	}
}

// Cells store physical shape offsets, so an unrelated circle of a
// multi-location ID is never tested just because that ID is in the cell.
func (t *geoTree) collect(q geoVector, out geoOutput) {
	p := t.post
	if p.features&geoExactCells != 0 {
		x, y := p.frame.cell(q, 0)
		set := p.cells.get(gridKey(x, y))
		if set == nil {
			return
		}
		switch {
		case set.bits != nil:
			set.bits.Iterate(func(i uint32) bool { t.expandCircle(i, q, out); return true })
		case set.data != nil:
			for _, i := range set.smallIDs() {
				t.expandCircle(i, q, out)
			}
		default:
			t.expandCircle(set.single, q, out)
		}
		return
	}
	if len(t.nodes) == 0 {
		for i := range t.circles {
			t.expandCircle(uint32(i), q, out)
		}
		return
	}
	for j := 0; j < len(t.nodes); {
		a := &t.nodes[j]
		if !a.contains(q) {
			j = a.skip
			continue
		}
		for i := a.start; i < a.end; i++ {
			t.expandCircle(uint32(i), q, out)
		}
		j++
	}
}

type pointScratch struct {
	first [256]uint16
	next  [geoWordLimit]uint16
	words [geoWordLimit / 64]uint64
	keys  [batchWidth]GeoPoint
	rows  [batchWidth]int
	ids   [64]uint32
}

func (t *geoTree) usePointBatch(width int, card uint64) bool {
	if t.post.broad {
		return false
	}
	return t.post.features&geoAdaptive == 0 || width >= 8 && card >= 2
}

func (ix *Index[C, ID]) searchPoints(
	root *allRule[C], geo *geoRule[C], anchor int, values []C, found [][]ID, work *batchWork,
) bool {
	// Keep the large integer links on the caller's stack. A pool miss after
	// GC must not allocate a 40 KiB object for the first point in a request.
	var scratch pointScratch
	s := &scratch
	var batch *batchScratch
	if geo.tree.post.partition == nil {
		batch = batchScratchPool.Get().(*batchScratch)
		defer batchScratchPool.Put(batch)
	}
	matched := false
	for start := 0; start < len(values); start += batchWidth {
		end := min(len(values), start+batchWidth)
		matched = ix.pointChunk(root, geo, anchor, values[start:end], found[start:end], s, batch, work) || matched
	}
	return matched
}

func (ix *Index[C, ID]) pointChunk(root *allRule[C], geo *geoRule[C], anchor int, values []C, found [][]ID,
	s *pointScratch, batch *batchScratch, work *batchWork) bool {
	var used [batchWidth]bool
	for i, v := range values {
		p, ok := geo.point(v)
		used[i] = !ok || !p.valid()
		s.keys[i] = p
	}
	matched := false
	words := s.words[:(len(ix.values)+63)/64]
	for i, q := range s.keys[:len(values)] {
		if used[i] {
			continue
		}
		rows := append(s.rows[:0], i)
		if geo.tree.post.features&geoReuse != 0 {
			for j := i + 1; j < len(values); j++ {
				if !used[j] && s.keys[j] == q {
					used[j] = true
					rows = append(rows, j)
				}
			}
		}
		clear(words)
		geo.tree.collect(q.vector(), geoOutput{words: words})
		if part := geo.tree.post.partition; part != nil {
			matched = ix.partitionRows(root, anchor, part, values, found, rows, words, s) || matched
			continue
		}
		copy(batch.rows[:], rows)
		matched = ix.pointRows(root, anchor, values, found, batch.rows[:len(rows)], words, batch, work) || matched
	}
	return matched
}

func (ix *Index[C, ID]) pointRows(root *allRule[C], anchor int, values []C, found [][]ID, rows []int,
	words []uint64, s *batchScratch, work *batchWork) bool {
	ids := s.ids[:0]
	matched := false
	for j, word := range words {
		for ; word != 0; word &= word - 1 {
			ids = append(ids, uint32(j*64+bits.TrailingZeros64(word)))
			if len(ids) == 64 {
				matched = ix.pointBlock(root, anchor, values, found, rows, ids, s.masks[:len(rows)], work) || matched
				ids = ids[:0]
			}
		}
	}
	if len(ids) > 0 {
		matched = ix.pointBlock(root, anchor, values, found, rows, ids, s.masks[:len(rows)], work) || matched
	}
	return matched
}

func (ix *Index[C, ID]) pointBlock(root *allRule[C], anchor int, values []C, found [][]ID, rows []int,
	ids []uint32, masks []uint64, work *batchWork) bool {
	for i := range masks {
		masks[i] = batchAllBits(len(ids))
	}
	if root != nil {
		batchTypedMasks(root, values, rows, ids, masks, anchor, work)
	}
	matched := false
	for i, row := range rows {
		for mask := masks[i]; mask != 0; mask &= mask - 1 {
			id := ids[bits.TrailingZeros64(mask)]
			found[row] = append(found[row], ix.values[id])
			matched = true
		}
	}
	return matched
}
