package ruleix

import "math/bits"

// Keep the crossover outside the legacy wide dispatcher. Bit positions stay
// tied to the original source IDs; only the set considered by a later operand
// shrinks. No already executed equality or range operand is replayed.
// Two retains global boundary-class reuse for wider unions. Threshold eight
// regresses small-condition queries sharing one boundary class; see
// docs/adaptive-between.md for measured thresholds and corrections.
const batchAdaptiveGroupLimit = 2

type unionBatchMaskOperand[T any] interface {
	applyUnionBatchMasks([]T, []int, []uint32, []uint64, uint64, *batchWork)
}

func batchTypedAdaptiveGroups[T any](
	root *allRule[T], values []T, rows []int, ids []uint32, masks []uint64, anchor int, work *batchWork,
) {
	active := batchAllBits(len(ids))
	remaining := len(root.children) - 1
	for pass := range 2 {
		for child, rule := range root.children {
			_, cheap := rule.(candidateMaskSource[T])
			if child == anchor || cheap != (pass == 0) {
				continue
			}
			if !cheap && active != batchAllBits(len(ids)) && bits.OnesCount64(active) <= batchAdaptiveGroupLimit {
				rule.(unionBatchMaskOperand[T]).applyUnionBatchMasks(values, rows, ids, masks, active, work)
			} else {
				rule.(batchMaskOperand[T]).applyBatchMasks(values, rows, ids, masks, work)
			}
			// No later operand needs another union or alive scan.
			remaining--
			if remaining == 0 {
				return
			}
			// A wide union needs no exact cardinality: the next operand retains
			// its legacy kernel. Stop as soon as the tiny proof is impossible.
			active = 0
			for _, mask := range masks {
				joined := active | mask
				if joined == active {
					continue
				}
				if bits.OnesCount64(joined) > batchAdaptiveGroupLimit {
					active = batchAllBits(len(ids))
					break
				}
				active = joined
			}
			if active == 0 {
				return
			}
		}
	}
}
