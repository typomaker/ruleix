package ruleix

import "unsafe"

// Typed operands operate on the original slots. A common geographic reject
// clears a row before the remaining operands can consult expensive postings.
func (r *allRule[T]) orderedMasks(
	values []T, rows []int, ids []uint32, masks []uint64, anchor int, work *batchWork,
) {
	children := r.residuals(anchor)
	var keep [batchWidth]int
	skip, live := r.screenGroup(values, rows, ids[0], anchor, keep[:0])
	if len(live) == 0 {
		clear(masks)
		return
	}
	order := r.planGroup(values, live, ids, skip, children, nil)
	if len(live) != len(rows) {
		for i, row := range rows {
			if len(live) > 0 && live[0] == row {
				live = live[1:]
			} else {
				masks[i] = 0
			}
		}
	}
	for _, j := range order.slots[:order.count] {
		rule := r.children[children[j]].(batchMaskOperand[T])
		rule.applyBatchMasks(values, rows, ids, masks, work)
		if batchAdaptiveNext(masks) == 0 {
			return
		}
	}
}

// Reorder operand references and projected columns together in private
// request scratch. Never mutate the published plan or posting storage.
func (ix *Index[C, ID]) orderedWide(
	root *allRule[C], values []C, found [][]ID, rows []int, posting *equalitySet, anchor int,
	wide bool, work *batchWork, ops []wideOperand[C], g *preparedGroup, storage []uint32,
) bool {
	var sample orderSample
	if root.order == reuseFirst && root.uniformKeys&(1<<anchor) == 0 && len(rows) > 1 &&
		repeatedLead(&sample, ops[0], values, rows) {
		return ix.runWideGroup(values, found, rows, posting, wide, work, ops, g, &sample, storage)
	}
	var ids []uint32
	if g != nil {
		ids = g.ids
	}
	var keep [batchWidth]int
	var id uint32
	if root.uniformKeys&(1<<anchor) != 0 {
		if len(ids) > 0 {
			id = ids[0]
		} else if posting.bits != nil {
			id = posting.bits.Minimum()
		} else {
			id = posting.smallIDs()[0]
		}
	}
	skip, live := root.screenGroup(values, rows, id, anchor, keep[:0])
	if len(live) == 0 {
		if work != nil {
			work.groups++
		}
		return false
	}
	if ids == nil {
		ids = batchPostingIDs(posting, storage)
	}
	order := root.planGroup(values, live, ids, skip, root.residuals(anchor), &sample)
	var sorted [7]wideOperand[C]
	var columns [7]groupColumn
	sortedGroup := preparedGroup{ids: ids}
	if g != nil && g.columns != nil {
		sortedGroup.columns = columns[:order.count]
	}
	for i, j := range order.slots[:order.count] {
		sorted[i] = ops[j]
		if sortedGroup.columns != nil {
			columns[i] = g.columns[j]
		}
	}
	if work != nil {
		scratch := unsafe.Sizeof(sample) + unsafe.Sizeof(sorted) + unsafe.Sizeof(keep) + unsafe.Sizeof(columns) +
			unsafe.Sizeof(batchScratch{}) + unsafe.Sizeof([wideLimit]uint32{}) + unsafe.Sizeof([7]wideCheck{}) +
			2*unsafe.Sizeof(wideWords{})
		work.peakScratchBytes = max(work.peakScratchBytes, uint64(scratch))
	}
	return ix.runWideGroup(values, found, live, posting, wide, work, sorted[:order.count], &sortedGroup, &sample, storage)
}
