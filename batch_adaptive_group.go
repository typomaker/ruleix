package ruleix

// Keep the crossover outside the legacy wide dispatcher. Bit positions stay
// tied to the original source IDs; only the set considered by a later operand
// shrinks. No already executed equality or range operand is replayed.
// Two retains global boundary-class reuse for wider unions. Threshold eight
// regresses small-condition queries sharing one boundary class; see
// docs/adaptive-between.md for measured thresholds and corrections.
const batchAdaptiveGroupLimit = 2

// Keep the established tiny-union interface and call site on that hot path.
// Row masks use the wider Build-proved bundle only after tiny admission fails.
type unionBatchMaskOperand[T any] interface {
	applyUnionBatchMasks([]T, []int, []uint32, []uint64, uint64, *batchWork)
}

func batchTypedAdaptiveGroups[T any](
	root *allRule[T], values []T, rows []int, ids []uint32, masks []uint64, anchor int, work *batchWork,
) {
	active := batchAdaptiveWide
	remaining := len(root.children) - 1
	for pass := range 2 {
		for child, rule := range root.children {
			if child == anchor {
				continue
			}
			_, cheap := rule.(candidateMaskSource[T])
			if cheap != (pass == 0) {
				continue
			}
			if !cheap && active < batchAdaptiveRows {
				rule.(unionBatchMaskOperand[T]).applyUnionBatchMasks(values, rows, ids, masks, active, work)
			} else if !cheap && active == batchAdaptiveRows {
				rule.(tinyBatchMaskOperand[T]).applyRowBatchMasks(values, rows, ids, masks, work)
			} else {
				rule.(batchMaskOperand[T]).applyBatchMasks(values, rows, ids, masks, work)
			}
			// No later operand needs another union or alive scan.
			remaining--
			if remaining == 0 {
				return
			}
			active = batchAdaptiveNext(masks)
			if active == 0 {
				return
			}
		}
	}
}
