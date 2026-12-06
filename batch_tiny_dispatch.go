package ruleix

// A source group contains at most two IDs throughout both passes. Equality
// retains posting-identity masks; each reached Between uses captured endpoints.
// This separate loop keeps all tiny capability checks and live interfaces out
// of the legacy large-group kernel. Build proves every selected capability.
func batchTypedTinyMasks[T any](
	root *allRule[T], values []T, rows []int, ids []uint32, masks []uint64, anchor int, work *batchWork,
) {
	for pass := range 2 {
		for child, rule := range root.children {
			if child == anchor {
				continue
			}
			_, cheap := rule.(candidateMaskSource[T])
			if cheap != (pass == 0) {
				continue
			}
			if cheap {
				rule.(batchMaskOperand[T]).applyBatchMasks(values, rows, ids, masks, work)
			} else {
				rule.(tinyBatchMaskOperand[T]).applyTinyBatchMasks(values, rows, ids, masks, work)
			}
			alive := false
			for _, mask := range masks {
				alive = alive || mask != 0
			}
			if !alive {
				return
			}
		}
	}
}
