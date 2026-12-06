package ruleix

import "math/bits"

// Neither reserved state can be a real union of at most two source bits,
// including bit 63. States select kernels; they never enter condition masks.
const batchAdaptiveWide = ^uint64(0)
const batchAdaptiveRows = ^uint64(1)

// Keep one routing value live in the dispatcher. Sparse admission uses only
// contributors to the bounded union proof, avoiding another scan of wide rows.
// A skipped later sparse row keeps the legacy kernel; the choice is a cost hint.
func batchAdaptiveNext(masks []uint64) uint64 {
	var scope uint64
	for _, mask := range masks {
		joined := scope | mask
		if joined == scope {
			continue
		}
		if bits.OnesCount64(joined) > batchAdaptiveGroupLimit {
			// A previous tiny contribution proves that at least one row is sparse.
			if scope != 0 {
				return batchAdaptiveRows
			}
			return batchAdaptiveWide
		}
		scope = joined
	}
	return scope
}
